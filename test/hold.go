package test

import (
	"bytes"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"
)

// A real driver runs a call of bellui.Do between two events, so never while the UI
// is in the middle of something. The test driver has no loop: a test uses widgets
// whenever it likes. So a call from another goroutine is held until the test's
// goroutine is at a syncPoint, which runs it there, or is only waiting, for a
// channel say, and then it runs on the goroutine that made it (#2248). That one
// waits until the call was run, in both cases.

// heldCall is a call another goroutine waits for.
type heldCall struct {
	f    func()
	done chan struct{}
}

var held struct {
	sync.Mutex
	calls []*heldCall
}

// unclearWait is how long a call is held while it can't be told whether the test
// waits. After that it is run, as a test that waits for it would hang.
const unclearWait = 2 * time.Second

// runHeld runs f between two uses of widgets by the test, and returns after it.
func runHeld(f func()) {
	if doOwner.Load() == thread.GoroutineID() {
		f() // nested bellui.Do[AndWait] from within a callback we are running
		return
	}
	if isTestGoroutine() {
		doSerialized(func() {
			runAllHeld() // what came before goes first
			f()
		})
		return
	}

	call := &heldCall{f: f, done: make(chan struct{})}
	held.Lock()
	held.calls = append(held.calls, call)
	held.Unlock()

	var unclearSince time.Time
	for pause := 100 * time.Microsecond; ; pause = min(2*pause, 5*time.Millisecond) {
		run, late := false, false
		switch testActivity() {
		case testWaits:
			run = true
		case testBusy:
			unclearSince = time.Time{}
		case testUnclear:
			if unclearSince.IsZero() {
				unclearSince = time.Now()
			}
			late = time.Since(unclearSince) > unclearWait
			run = late
		}
		if run && call.runUnless(func() bool { return !late && testActivity() != testWaits }) {
			return
		}
		select {
		case <-call.done:
			return
		case <-time.After(pause):
		}
	}
}

// The caller is inside doSerialized, and took c off the list there: taken before, a
// later call could get the lock first and run ahead of it.
func (c *heldCall) run() {
	defer close(c.done) // also when it panics or ends the test
	c.f()
}

// runUnless runs c on the goroutine that made it, unless it is not its turn, another
// call runs or the test went on. It asks the last once the test can no longer pass it:
// a test that woke up after it was seen to wait ran at the same time as the call (#2348).
func (c *heldCall) runUnless(wentOn func() bool) (ran bool) {
	// It doesn't wait for the lock. Out of turn it would only be in the way.
	if firstHeld() != c || !doMutex.TryLock() {
		return false
	}
	whileOwner(func() {
		if !wentOn() && takeHeld(c) {
			ran = true
			c.run()
		}
	})
	return ran
}

// takeHeld takes want off the list, if it is the first there: calls run in order.
func takeHeld(want *heldCall) bool {
	held.Lock()
	defer held.Unlock()
	if len(held.calls) == 0 || held.calls[0] != want {
		return false
	}
	held.calls = held.calls[1:]
	return true
}

func firstHeld() *heldCall {
	held.Lock()
	defer held.Unlock()
	if len(held.calls) == 0 {
		return nil
	}
	return held.calls[0]
}

// syncPoint runs the calls other goroutines wait for, when it is the test that gets
// here, and lets one that is already running end. What makes or changes a window,
// and Frame, start with it, as do Do and DoAndWait.
func syncPoint() {
	if doOwner.Load() == thread.GoroutineID() || !isTestGoroutine() {
		return
	}
	doSerialized(runAllHeld) // which also lets one that is running end
}

// runAllHeld runs the calls that wait, in order. The caller is inside doSerialized.
func runAllHeld() {
	for call := firstHeld(); call != nil; call = firstHeld() {
		if takeHeld(call) {
			call.run()
		}
	}
}

// published ends what starts with a syncPoint. A call that runs while the test waits
// comes after all the test did, but the race detector only believes what a lock says:
// without one it reports the test's last changes and the call as a race. Taking the
// lock says it, for all that came before.
func published() {
	if doOwner.Load() != thread.GoroutineID() {
		awaitRunning()
	}
}

// awaitRunning returns when no goroutine is inside a call of Do.
func awaitRunning() {
	doMutex.Lock()
	defer doMutex.Unlock()
}

type activityOfTest int

const (
	testBusy    activityOfTest = iota
	testWaits                  // or there is no test
	testUnclear                // it waits in Bellui, or for something unknown
)

// waitStates are what Go calls a goroutine that waits for another one, or for time
// to pass, in a stack dump. Others, such as those of the garbage collector, end by
// themselves. TestTestActivity fails when Go changes the names.
var waitStates = []string{
	"chan receive", "chan send", "select", "sleep", "IO wait",
	"sync.WaitGroup.Wait", "sync.Cond.Wait",
	"sync.Mutex.Lock", "sync.RWMutex.Lock", "sync.RWMutex.RLock",
}

// testActivity tells what the goroutines that run tests are doing.
func testActivity() activityOfTest {
	buf := make([]byte, 64<<10)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}

	all := testWaits
	for _, g := range bytes.Split(buf, []byte("\n\n")) {
		state, frames, ok := parseGoroutine(string(g))
		if !ok {
			all = testUnclear
			continue
		}
		if !slices.ContainsFunc(frames, startsTest) {
			continue
		}
		switch activityFor(state, frames) {
		case testBusy:
			return testBusy
		case testUnclear:
			all = testUnclear
		}
	}
	return all
}

func activityFor(state string, frames []runtime.Frame) activityOfTest {
	if strings.HasPrefix(state, "running") || strings.HasPrefix(state, "runnable") {
		return testBusy
	}
	for _, f := range frames {
		if own.InBellui(f) {
			return testUnclear // it may be in the middle of a change
		}
	}
	for _, w := range waitStates {
		if state == w || strings.HasPrefix(state, w+" (") || strings.HasPrefix(state, w+",") {
			return testWaits
		}
	}
	return testUnclear
}

// parseGoroutine reads one goroutine of a stack dump:
//
//	goroutine 7 [chan receive, 2 minutes]:
//	example.com/app.TestX(0xc000102000)
//		/src/app/x_test.go:12 +0x1c
//	created by testing.(*T).Run in goroutine 1
//		/go/src/testing/testing.go:2000 +0x3b8
func parseGoroutine(dump string) (state string, frames []runtime.Frame, ok bool) {
	head, rest, _ := strings.Cut(strings.TrimSpace(dump), "\n")
	head, ok = strings.CutPrefix(head, "goroutine ")
	from, to := strings.Index(head, "["), strings.LastIndex(head, "]")
	if !ok || from < 0 || to < from {
		return "", nil, false
	}
	lines := strings.Split(rest, "\n")
	for i := 0; i+1 < len(lines); i += 2 {
		if strings.HasPrefix(lines[i], "...") { // "...12 frames elided..."
			i--
			continue
		}
		if strings.HasPrefix(lines[i], "created by ") {
			break
		}
		file, _, _ := strings.Cut(strings.TrimSpace(lines[i+1]), ".go:")
		name := lines[i]
		if args := strings.LastIndex(name, "("); args > 0 {
			name = name[:args]
		}
		frames = append(frames, runtime.Frame{Function: name, File: file + ".go"})
	}
	return head[from+1 : to], frames, true
}
