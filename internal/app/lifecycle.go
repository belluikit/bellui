package app

import (
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/async"
)

var _ bellui.ObservableLifecycle = (*Lifecycle)(nil)

// Lifecycle represents the various phases that an app can transition through.
//
// Since: 1.0
type Lifecycle struct {
	onForeground func()
	onBackground func()
	onStarted    func()
	onStopped    func()

	onStoppedHookExecuted func()

	// The handlers added through bellui.ObservableLifecycle, in the order they
	// were added. They run after the slot's handler. Guarded by mu, because a
	// library may add or remove one from any goroutine.
	mu                               sync.Mutex
	addedForeground, addedBackground []*lifecycleHandler
	addedStarted, addedStopped       []*lifecycleHandler

	eventQueue *async.UnboundedChan[func()]
}

// SetOnStoppedHookExecuted is an internal function that lets Bellui schedule a clean-up after
// the user-provided stopped hook. It should only be called once during an application start-up.
func (l *Lifecycle) SetOnStoppedHookExecuted(f func()) {
	l.onStoppedHookExecuted = f
}

// SetOnEnteredForeground hooks into the app becoming foreground.
func (l *Lifecycle) SetOnEnteredForeground(f func()) {
	l.onForeground = f
}

// SetOnExitedForeground hooks into the app having moved to the background.
// Depending on the platform it may still be  visible but will not receive keyboard events.
// On some systems hover or desktop mouse move events may still occur.
func (l *Lifecycle) SetOnExitedForeground(f func()) {
	l.onBackground = f
}

// SetOnStarted hooks into an event that says the app is now running.
func (l *Lifecycle) SetOnStarted(f func()) {
	l.onStarted = f
}

// SetOnStopped hooks into an event that says the app is no longer running.
func (l *Lifecycle) SetOnStopped(f func()) {
	l.onStopped = f
}

// lifecycleHandler is one added handler. It is a pointer so that its remove
// func finds this entry even when the same func value was added twice.
type lifecycleHandler struct{ fn func() }

// AddOnEnteredForeground adds a handler for the app becoming foreground, run
// after the one SetOnEnteredForeground holds.
func (l *Lifecycle) AddOnEnteredForeground(f func()) func() {
	return l.add(&l.addedForeground, f)
}

// AddOnExitedForeground adds a handler for the app moving to the background,
// run after the one SetOnExitedForeground holds.
func (l *Lifecycle) AddOnExitedForeground(f func()) func() {
	return l.add(&l.addedBackground, f)
}

// AddOnStarted adds a handler for the app starting, run after the one
// SetOnStarted holds.
func (l *Lifecycle) AddOnStarted(f func()) func() {
	return l.add(&l.addedStarted, f)
}

// AddOnStopped adds a handler for the app stopping, run after the one
// SetOnStopped holds and before Bellui's own clean-up.
func (l *Lifecycle) AddOnStopped(f func()) func() {
	return l.add(&l.addedStopped, f)
}

func (l *Lifecycle) add(list *[]*lifecycleHandler, f func()) func() {
	if f == nil {
		return func() {}
	}
	h := &lifecycleHandler{fn: f}
	l.mu.Lock()
	*list = append(*list, h)
	l.mu.Unlock()

	// The entry is found by identity, so a second call finds nothing to remove.
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		for i, e := range *list {
			if e == h {
				// A new slice, so that a snapshot taken by a getter and
				// still being run is not changed under it.
				*list = append((*list)[:i:i], (*list)[i+1:]...)
				return
			}
		}
	}
}

// withAdded returns slot followed by the handlers added to list, as one func,
// or nil when there is nothing to run. The added handlers are the ones present
// now: one added or removed while the result runs takes effect next time.
func (l *Lifecycle) withAdded(slot func(), list *[]*lifecycleHandler) func() {
	l.mu.Lock()
	added := *list
	l.mu.Unlock()
	if len(added) == 0 {
		return slot
	}
	return func() {
		if slot != nil {
			slot()
		}
		for _, h := range added {
			h.fn()
		}
	}
}

// OnEnteredForeground returns the focus gained hooks, or nil when none is
// registered.
func (l *Lifecycle) OnEnteredForeground() func() {
	return l.withAdded(l.onForeground, &l.addedForeground)
}

// OnExitedForeground returns the focus lost hooks, or nil when none is
// registered.
func (l *Lifecycle) OnExitedForeground() func() {
	return l.withAdded(l.onBackground, &l.addedBackground)
}

// OnStarted returns the started hooks, or nil when none is registered.
func (l *Lifecycle) OnStarted() func() {
	return l.withAdded(l.onStarted, &l.addedStarted)
}

// OnStopped returns the stopped hooks, followed by Bellui's own clean-up, or
// nil when there is none of either.
func (l *Lifecycle) OnStopped() func() {
	stopped := l.withAdded(l.onStopped, &l.addedStopped)
	stopHook := l.onStoppedHookExecuted
	if stopped == nil && stopHook == nil {
		return nil
	}

	if stopHook == nil {
		return stopped
	}

	if stopped == nil {
		return stopHook
	}

	// we have a stopped handle and the onStoppedHook
	return func() {
		stopped()
		stopHook()
	}
}

// DestroyEventQueue destroys the event queue. A no-op when the queue was
// never initialized — driver initialization can fail before the queue exists,
// and shutdown must not panic on top of the real error (pre-rebrand tracker #470).
func (l *Lifecycle) DestroyEventQueue() {
	if l.eventQueue == nil {
		return
	}
	l.eventQueue.Close()
}

// InitEventQueue initializes the event queue.
func (l *Lifecycle) InitEventQueue() {
	// This channel should be closed when the window is closed.
	l.eventQueue = async.NewUnboundedChan[func()]()
}

// QueueEvent uses this method to queue up a callback that handles an event. This ensures
// user interaction events for a given window are processed in order.
func (l *Lifecycle) QueueEvent(fn func()) {
	l.eventQueue.In() <- fn
}

// RunEventQueue runs the event queue. This should called inside a go routine.
// This function blocks.
func (l *Lifecycle) RunEventQueue(run func(func(), bool)) {
	for fn := range l.eventQueue.Out() {
		run(fn, true)
	}
}

// WaitForEvents wait for all the events. A no-op when the queue was never
// initialized: there is nothing to drain, and an init-failed driver's
// shutdown path must exit cleanly instead of dereferencing a nil queue (pre-rebrand tracker #470).
func (l *Lifecycle) WaitForEvents() {
	if l.eventQueue == nil {
		return
	}
	done := make(chan struct{})

	l.eventQueue.In() <- func() { done <- struct{}{} }
	<-done
}
