package test

import (
	"bytes"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2/internal/thread"
)

var probe = os.Getenv("DOPROBE")

type held struct {
	f    func()
	done chan struct{}
}

var (
	heldMu sync.Mutex
	queue  []held
)

func isTest() bool {
	id := thread.GoroutineID()
	if _, ok := testGoroutines.Load(id); ok {
		return true
	}
	if runsTest() {
		testGoroutines.Store(id, struct{}{})
		return true
	}
	return false
}

// drain runs what other goroutines asked for, on the test's.
func drain() {
	for {
		heldMu.Lock()
		if len(queue) == 0 {
			heldMu.Unlock()
			return
		}
		h := queue[0]
		queue = queue[1:]
		heldMu.Unlock()
		h.f()
		close(h.done)
	}
}

// option1 holds a call from another goroutine for the test's.
func option1(f func(), wait bool) {
	if isTest() {
		drain()
		f()
		return
	}
	h := held{f, make(chan struct{})}
	heldMu.Lock()
	queue = append(queue, h)
	heldMu.Unlock()
	if wait {
		<-h.done
	}
}

// option4 runs f on the caller, once every test goroutine is blocked. A test
// that goes on meanwhile waits in ownsWidgets.
func option4(f func()) {
	gid := thread.GoroutineID()
	if doOwner.Load() == gid {
		f()
		return
	}
	test := isTest()
	doMutex.Lock()
	doOwner.Store(gid)
	defer func() { doOwner.Store(0); doMutex.Unlock() }()
	for !test && !testsBlocked() {
		doOwner.Store(0) // let it get on
		doMutex.Unlock()
		time.Sleep(200 * time.Microsecond)
		doMutex.Lock()
		doOwner.Store(gid)
	}
	f()
}

func testsBlocked() bool {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	for _, g := range bytes.Split(buf, []byte("\n\n")) {
		rest, ok := bytes.CutPrefix(g, []byte("goroutine "))
		if !ok {
			continue
		}
		num, rest, _ := bytes.Cut(rest, []byte(" "))
		id, _ := strconv.ParseUint(string(num), 10, 64)
		if _, ok := testGoroutines.Load(id); !ok {
			continue
		}
		state, _, _ := bytes.Cut(rest, []byte("]"))
		waits := false
		for _, w := range []string{"chan receive", "chan send", "select", "sleep", "sync.WaitGroup.Wait", "sync.Cond.Wait"} {
			waits = waits || bytes.HasPrefix(bytes.TrimPrefix(state, []byte("[")), []byte(w))
		}
		if !waits || inBellui(g) {
			return false
		}
	}
	return true
}

// option5 holds a call from another goroutine for the test's, and runs it on the
// caller when the test only waits. The caller waits either way, as it does today.
func option5(f func()) {
	gid := thread.GoroutineID()
	if doOwner.Load() == gid {
		f()
		return
	}
	if isTest() {
		drain5()
		doSerialized(f)
		return
	}
	h := held{f, make(chan struct{})}
	heldMu.Lock()
	queue = append(queue, h)
	heldMu.Unlock()
	for start := time.Now(); ; {
		select {
		case <-h.done:
			return
		case <-time.After(500 * time.Microsecond):
		}
		if !testsBlocked() && time.Since(start) < 2*time.Second {
			continue
		}
		heldMu.Lock()
		mine := len(queue) > 0 && queue[0].done == h.done
		if mine {
			queue = queue[1:]
		}
		heldMu.Unlock()
		if mine {
			doSerialized(f)
			return
		}
	}
}

func drain5() {
	for {
		heldMu.Lock()
		if len(queue) == 0 {
			heldMu.Unlock()
			return
		}
		h := queue[0]
		queue = queue[1:]
		heldMu.Unlock()
		func() { defer close(h.done); doSerialized(h.f) }()
	}
}

// inBellui reports whether a goroutine's stack is inside a Bellui call.
func inBellui(stack []byte) bool {
	lines := bytes.Split(stack, []byte("\n"))
	for i := 1; i+1 < len(lines); i += 2 {
		if bytes.HasPrefix(lines[i], []byte("created by")) {
			break
		}
		if bytes.HasPrefix(lines[i], []byte("github.com/belluikit/bellui/v2")) && !bytes.Contains(lines[i+1], []byte("_test.go:")) {
			return true
		}
	}
	return false
}

// syncPoint is where the test's goroutine lets held calls run.
func syncPoint() {
	if probe != "5" || !isTest() || doOwner.Load() == thread.GoroutineID() {
		return
	}
	drain5()
	doMutex.Lock() // a call that is running on its own goroutine ends first
	doMutex.Unlock()
}
