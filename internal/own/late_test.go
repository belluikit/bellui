package own_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/own"
)

// within fails the test when f does not return.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal(what)
	}
}

// Late calls never overlap: count is not guarded, so -race reports it if they do.
func TestLate_OneAtATime(t *testing.T) {
	var l own.Late
	count := 0
	within(t, "a late call never ran", func() {
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				for range 200 {
					l.Do(func() { count++ }, i%2 == 0)
				}
			})
		}
		wg.Wait()
		l.Do(func() { assert.Equal(t, 1600, count) }, true) // after all of them
	})
}

// A goroutine owns the widgets while its late call runs, and not after it.
func TestLate_Owns(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	was := own.SetRule(func() bool { return false })
	defer func() { own.SetRule(was) }()

	var l own.Late
	assert.Panics(t, own.Check)
	l.Do(func() {
		assert.NotPanics(t, own.Check)
		within(t, "no check", func() { assert.Panics(t, own.Check, "another goroutine owns nothing") })
	}, true)
	assert.Panics(t, own.Check)
}

func TestLate_Nested(t *testing.T) {
	var l own.Late
	var order []string
	within(t, "a call waits for the one it is made in", func() {
		l.Do(func() {
			l.Do(func() { order = append(order, "nested") }, true)
			l.Do(func() { order = append(order, "after") }, false)
			order = append(order, "outer")
		}, true)
		l.Do(func() {}, true) // after the ones before it
	})
	assert.Equal(t, []string{"nested", "outer", "after"}, order)
}

// Calls made between Hold and Release wait, and have run when Release returns.
func TestLate_Hold(t *testing.T) {
	var l own.Late
	l.Hold()
	var mu sync.Mutex
	ran, released := 0, false
	posted := make(chan struct{})
	go func() {
		defer close(posted)
		for range 3 {
			l.Do(func() {
				mu.Lock()
				defer mu.Unlock()
				assert.True(t, released, "ran before Release")
				ran++
			}, false)
		}
	}()
	<-posted
	mu.Lock()
	released = true
	mu.Unlock()
	l.Release()
	assert.Equal(t, 3, ran)
}

// A call that panics lets go: the next one runs, and those that wait return.
func TestLate_Panic(t *testing.T) {
	var l own.Late
	assert.Panics(t, func() { l.Do(func() { panic("app") }, true) })
	within(t, "a late call never ran after a panic", func() { l.Do(func() {}, true) })
}
