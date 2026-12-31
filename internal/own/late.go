package own

import (
	"sync"
	"sync/atomic"

	"github.com/belluikit/bellui/v2/internal/thread"
)

// Late runs what is posted to a driver once its event loop has ended, when the
// main goroutine takes no more work (#2265). It runs one call at a time, each on
// the goroutine that made it, and that goroutine owns the widgets meanwhile.
//
// Such a call is not dropped: one that reads a field to save it would then save
// nothing, and its caller could not tell. The zero value is ready to use.
type Late struct {
	mu    sync.Mutex
	calls []lateCall
	busy  bool // a goroutine runs calls, or is about to

	// owner is the goroutine that runs calls, or holds them back.
	owner atomic.Uint64
}

type lateCall struct {
	f    func()
	done chan struct{}
}

// lateOwners holds the goroutines that run a late call now. There is one for each
// driver at most, and only a test has more than one driver.
var lateOwners sync.Map

func ownsLate() bool {
	_, ok := lateOwners.Load(thread.GoroutineID())
	return ok
}

// Hold keeps calls waiting until Release, while the main goroutine, which calls
// both, ends its own work.
func (l *Late) Hold() {
	l.mu.Lock()
	l.busy = true
	l.mu.Unlock()
	l.owner.Store(thread.GoroutineID())
}

// Release runs the calls that wait since Hold and lets later ones run.
func (l *Late) Release() {
	l.mu.Lock()
	n := len(l.calls)
	l.mu.Unlock()
	l.run(n)
}

// Do runs f, after the calls made before it. With wait it returns once f has run.
// Without, it may return earlier, when another goroutine's call is running.
func (l *Late) Do(f func(), wait bool) {
	if wait && l.owner.Load() == thread.GoroutineID() {
		f() // from within a call that runs here, which f must not wait for
		return
	}

	c := lateCall{f: f, done: make(chan struct{})}
	l.mu.Lock()
	l.calls = append(l.calls, c)
	first := !l.busy // then no call waits, so this one is next
	l.busy = true
	l.mu.Unlock()

	if first {
		l.run(1)
	} else if wait {
		<-c.done
	}
}

// run runs the next n calls here. A goroutine of its own goes on with those that
// came meanwhile: the caller has something else to do, such as ending the app.
func (l *Late) run(n int) {
	id := thread.GoroutineID()
	l.owner.Store(id)
	lateOwners.Store(id, true)
	defer func() { // also when a call panics or ends its goroutine
		lateOwners.Delete(id)
		l.owner.Store(0)
		l.mu.Lock()
		l.busy = len(l.calls) > 0
		more := l.busy
		l.mu.Unlock()
		if more {
			go l.run(1)
		}
	}()
	for range n {
		l.mu.Lock()
		c := l.calls[0]
		l.calls = l.calls[1:]
		l.mu.Unlock()
		c.run()
	}
}

func (c lateCall) run() {
	defer close(c.done)
	c.f()
}
