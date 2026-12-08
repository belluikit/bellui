package flow

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

// within fails the test if f does not return in a second.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("%s never returned", what)
	}
}

// #1829: fn may read the value it modifies. Modify ran fn holding the
// value's write lock, so a Get inside it never returned.
func TestValue_ModifyReadsItself(t *testing.T) {
	v := New(3)
	within(t, "Modify calling Get", func() {
		v.Modify(func(x int) int { return x + v.Get() })
	})
	if got := v.Get(); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
}

// #1829: a panic in fn leaves the value usable. Modify unlocked without a
// defer, so after the panic was recovered every later Get blocked.
func TestValue_ModifyPanics(t *testing.T) {
	v := New(1)
	func() {
		defer func() { _ = recover() }()
		v.Modify(func(int) int { panic("fn failed") })
	}()
	within(t, "Get after a panicking Modify", func() { _ = v.Get() })
	within(t, "Set after a panicking Modify", func() { v.Set(2) })
	if got := v.Get(); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}

// Modify stays atomic against other writers: no increment is lost.
func TestValue_ModifyConcurrent(t *testing.T) {
	v := New(0)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 500 {
				v.Modify(func(x int) int { return x + 1 })
			}
		})
	}
	wg.Wait()
	if got := v.Get(); got != 8*500 {
		t.Fatalf("got %d, want %d", got, 8*500)
	}
}

// #1829: two inputs set from two goroutines, as Value.Set allows, leave the
// derived value matching them. compute ran before the lock, so an older
// result could be stored after a newer one and stay until the next change.
func TestDerived_ConcurrentSets(t *testing.T) {
	stale := 0
	for i := range 500 {
		a, b := New(0), New(0)
		d := Derive(func() int {
			x := a.Get()
			runtime.Gosched() // widen the window between reading a and b
			return x + b.Get()
		}, a, b)

		var wg sync.WaitGroup
		wg.Go(func() { a.Set(i + 1) })
		wg.Go(func() { b.Set(10 * (i + 1)) })
		wg.Wait()

		if d.Get() != a.Get()+b.Get() {
			stale++
		}
		d.Close()
	}
	if stale > 0 {
		t.Fatalf("%d of 500 rounds ended with a stale derived value", stale)
	}
}

// #1829: Close may be called from two goroutines.
func TestDerived_ConcurrentClose(t *testing.T) {
	a := New(0)
	d := Derive(func() int { return a.Get() }, a)
	var wg sync.WaitGroup
	wg.Go(d.Close)
	wg.Go(d.Close)
	wg.Wait()
	a.Set(1)
	if d.Get() != 0 {
		t.Fatal("a closed Derived still recomputes")
	}
}
