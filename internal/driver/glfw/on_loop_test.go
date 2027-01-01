//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"sync"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/own"
)

// onLoop runs test, which is the calling test itself, on the real loop's goroutine
// and reports that it did. A test begins with it:
//
//	if onLoop(t, TestWindow_Something) {
//		return
//	}
//
// The loop owns every widget (#2163). A test that used them from its own goroutine
// did so while the loop painted them (#2195). In one that runs here, frames come
// only when it waits, with pause or arrives. Its subtests need runOnLoop.
func onLoop(t *testing.T, test func(*testing.T)) bool {
	t.Helper()
	if async.IsMainGoroutine() {
		return false
	}
	// As with a real app. A test app sets a rule that lets a test's goroutine use
	// widgets: not for this test, and not for those after it.
	own.SetRule(nil)
	t.Cleanup(func() { own.SetRule(nil) })

	type end struct {
		exited   bool
		panicked any
	}
	ended := make(chan end, 1)
	runOnMainWithWait(func() {
		testsOnLoop++
		returned := false
		defer func() {
			testsOnLoop--
			if returned {
				ended <- end{}
				return
			}
			if p := recover(); p != nil {
				ended <- end{panicked: p}
				return
			}
			// A failed require, or t.Skip, ends the goroutine it is called on. That
			// is the loop, with the tests this one is a subtest of. So they end too,
			// and the loop goes on from here.
			ended <- end{exited: true}
			funcQueue.pending.Add(-1)
			if testsOnLoop == 0 {
				d.runEventLoop()
			}
		}()
		test(t)
		returned = true
	}, false)

	e := <-ended
	if sub, ok := subtests.Load(t); ok && e.exited {
		<-sub.(chan struct{}) // the one that ended this, so that it is reported first
	}
	switch {
	case e.panicked != nil:
		panic(e.panicked)
	case e.exited && t.Failed():
		t.FailNow()
	case e.exited && !t.Skipped():
		t.Fatal("a subtest that skips ends its test on the loop, and those after it do not run: make it a test of its own")
	case e.exited:
		t.SkipNow()
	}
	return true
}

// testsOnLoop is how many tests are running there, each a subtest of the one before.
var testsOnLoop int

// subtests holds, for a *testing.T, a channel that closes when its last subtest ends.
var subtests sync.Map

// runOnLoop is t.Run for a test that runs on the loop. The subtest does too.
func runOnLoop(t *testing.T, name string, test func(*testing.T)) bool {
	t.Helper()
	ran, over := make(chan bool, 1), make(chan struct{})
	subtests.Store(t, over)
	go func() {
		defer wakeMainLoop()
		defer close(over)
		ran <- t.Run(name, func(t *testing.T) { onLoop(t, test) })
	}()
	passed := false
	turnLoop(func() bool {
		select {
		case passed = <-ran:
			return true
		default:
			return false
		}
	})
	return passed
}

// inLoop runs f on the loop's goroutine and waits for it. It may be called there.
func inLoop(f func()) {
	if async.IsMainGoroutine() {
		f()
		return
	}
	runOnMain(f)
}

// afterTest is t.Cleanup for what has to run on the loop too.
func afterTest(t *testing.T, f func()) {
	t.Helper()
	t.Cleanup(func() { inLoop(f) })
}

// useTheme is test.ApplyTheme for a test on the loop: that one puts the theme back
// from the test's own goroutine.
func useTheme(t *testing.T, th bellui.Theme) {
	t.Helper()
	settings := bellui.CurrentApp().Settings()
	was := settings.Theme()
	settings.SetTheme(th)
	afterTest(t, func() { settings.SetTheme(was) })
}

// pause lets d go by. On the loop's goroutine, the loop goes on meanwhile.
func pause(d time.Duration) {
	if !async.IsMainGoroutine() {
		time.Sleep(d)
		return
	}
	turnLoop(after(d))
}

// arrives waits for a value from c, or for its close, for at most d.
func arrives[T any](c <-chan T, d time.Duration) (v T, ok bool) {
	over := after(d)
	turnLoop(func() bool {
		select {
		case v = <-c:
			ok = true
			return true
		default:
			return over()
		}
	})
	return v, ok
}

// after returns whether d has gone by since, and wakes the loop when it has.
func after(d time.Duration) func() bool {
	end := time.Now().Add(d)
	time.AfterFunc(d, wakeMainLoop)
	return func() bool { return !time.Now().Before(end) }
}

// turnLoop lets the loop go on, on its goroutine, until done says so. It asks after
// each turn, of which an idle loop has one a second unless something wakes it.
func turnLoop(done func() bool) {
	for l := newEventLoop(d); !done() && l.turn(); {
	}
}
