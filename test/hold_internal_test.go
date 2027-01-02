//go:build !wasm

package test

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// testActivity reads Go's stack dump, whose text may change with a Go release. This
// fails on that day, and in the words of the state it no longer knows.
func TestTestActivity(t *testing.T) {
	assert.True(t, isTestGoroutine())
	ask := func() <-chan activityOfTest {
		c := make(chan activityOfTest, 1)
		go func() {
			time.Sleep(20 * time.Millisecond)
			c <- testActivity()
		}()
		return c
	}
	never := make(chan struct{})
	var mu sync.Mutex
	var rw sync.RWMutex
	later := func(f func()) { go func() { time.Sleep(60 * time.Millisecond); f() }() }
	for name, wait := range map[string]func(){
		"receive": func() { c := make(chan int); later(func() { c <- 1 }); <-c },
		"send":    func() { c := make(chan int); later(func() { <-c }); c <- 1 },
		"select": func() {
			select {
			case <-never:
			case <-time.After(60 * time.Millisecond):
			}
		},
		"sleep":     func() { time.Sleep(60 * time.Millisecond) },
		"WaitGroup": func() { var wg sync.WaitGroup; wg.Add(1); later(wg.Done); wg.Wait() },
		"Cond": func() {
			c := sync.NewCond(&sync.Mutex{})
			c.L.Lock()
			later(c.Broadcast)
			c.Wait()
			c.L.Unlock()
		},
		"Mutex":  func() { mu.Lock(); later(mu.Unlock); mu.Lock(); defer mu.Unlock() },
		"RWLock": func() { rw.RLock(); later(rw.RUnlock); rw.Lock(); defer rw.Unlock() },
		"RLock":  func() { rw.Lock(); later(rw.Unlock); rw.RLock(); defer rw.RUnlock() },
	} {
		got := ask()
		wait()
		assert.Equal(t, testWaits, <-got, "%s is not seen as waiting", name)
	}

	got := ask()
	for len(got) == 0 { //nolint:revive // busy, on purpose
	}
	assert.Equal(t, testBusy, <-got, "a busy test")
}

func TestActivityFor(t *testing.T) {
	const app = "example.com/app.TestPage(0xc000102000)\n\t/src/app/page_test.go:12 +0x1c\n"
	const bellui = "github.com/belluikit/bellui/v2/widget.(*FileTree).load(0xc000102000)\n\t/src/bellui/widget/filetree.go:90 +0x1c\n"
	const ownTest = "github.com/belluikit/bellui/v2/widget_test.TestX(0x1)\n\t/src/bellui/widget/x_test.go:9 +0x1c\n"
	const started = "created by github.com/belluikit/bellui/v2/widget.New in goroutine 1\n\t/src/bellui/widget/new.go:2 +0x3b8\n"
	for _, tt := range []struct {
		dump string
		want activityOfTest
	}{
		{"goroutine 7 [chan receive]:\n" + app, testWaits},
		{"goroutine 7 [chan receive, 2 minutes]:\n" + app, testWaits},
		{"goroutine 7 [select (no cases)]:\n" + app, testWaits},
		{"goroutine 7 gp=0xc000 m=nil [sleep, locked to thread]:\n" + app + started, testWaits},
		{"goroutine 7 [chan receive]:\n" + ownTest, testWaits},
		{"goroutine 7 [chan receive]:\n" + bellui + app, testUnclear}, // in the middle of something
		{"goroutine 7 [GC assist marking]:\n" + app, testUnclear},
		{"goroutine 7 [something new]:\n" + app, testUnclear},
		{"goroutine 7 [running]:\n" + app, testBusy},
		{"goroutine 7 [runnable]:\n" + bellui, testBusy},
	} {
		state, frames, ok := parseGoroutine(tt.dump)
		assert.True(t, ok, tt.dump)
		assert.Equal(t, tt.want, activityFor(state, frames), tt.dump)
	}

	const start = "testing.tRunner(0x1, 0x2)\n\t/go/src/testing/testing.go:1934 +0xc8\n"
	_, frames, _ := parseGoroutine("goroutine 7 [running]:\n" + app + "...12 frames elided...\n" + start)
	if assert.Len(t, frames, 2) {
		assert.False(t, startsTest(frames[0]))
		assert.True(t, startsTest(frames[1]), "after the frames that were left out")
	}
	for _, dump := range []string{"", "goroutine", "thread 7 [running]:\n"} {
		_, _, ok := parseGoroutine(dump)
		assert.False(t, ok, dump)
	}
}

// A test that waits inside Bellui, or in a way Go calls by another name, gets the
// call after a while. It would hang else.
func TestRunHeld_UnclearWait(t *testing.T) {
	NewTempApp(t)
	names := waitStates
	waitStates = nil
	defer func() { waitStates = names }()
	done := make(chan struct{})
	start := time.Now()
	go func() { runHeld(func() {}); close(done) }()
	<-done
	assert.GreaterOrEqual(t, time.Since(start), unclearWait)
}

// The last look at the test comes when it can't pass the call any more, or it wakes up
// in between (#2348).
func TestRunUnless_LooksWhileTheTestIsHeld(t *testing.T) {
	NewTempApp(t)
	call := &heldCall{f: func() { t.Error("it ran though the test went on") }, done: make(chan struct{})}
	held.calls = append(held.calls, call)
	defer func() { held.calls = nil }()
	assert.False(t, call.runUnless(func() bool {
		assert.NotZero(t, doOwner.Load(), "a widget's method doesn't wait for the call")
		if !assert.False(t, doMutex.TryLock(), "a frame doesn't wait for the call") {
			doMutex.Unlock()
		}
		return true
	}))
	assert.Same(t, call, firstHeld(), "it keeps its place")
	assert.Zero(t, doOwner.Load())

	ran := false
	call.f = func() { ran = true }
	assert.True(t, call.runUnless(func() bool { return false }))
	assert.True(t, ran)
	<-call.done
}

// A call keeps its place until it runs. One that was taken off the list while the lock
// was busy let a later call run first, and an app whose calls wait for each other hung.
func TestSyncPoint_TakesACallWhenItRuns(t *testing.T) {
	NewTempApp(t)
	var order []int
	calls := []*heldCall{}
	for i := range 2 {
		calls = append(calls, &heldCall{f: func() { order = append(order, i) }, done: make(chan struct{})})
	}
	held.calls = slices.Clone(calls)
	doMutex.Lock() // another goroutine is looking
	early := make(chan bool)
	go func() {
		time.Sleep(50 * time.Millisecond) // the test is at the lock by now
		early <- firstHeld() != calls[0]
	}()
	go func() {
		took := <-early
		doMutex.Unlock()
		early <- took
	}()
	syncPoint()
	assert.False(t, <-early, "it was taken before it could run")
	assert.Equal(t, []int{0, 1}, order)

	// Nor does one that is not first, or that finds the lock busy, hold anything up.
	held.calls = slices.Clone(calls)
	defer func() { held.calls = nil }()
	no := func() bool { t.Error("it looked"); return true }
	assert.False(t, calls[1].runUnless(no), "not its turn")
	doMutex.Lock()
	assert.False(t, calls[0].runUnless(no), "another call runs")
	doMutex.Unlock()
}
