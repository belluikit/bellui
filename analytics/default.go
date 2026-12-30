package analytics

import (
	"sync"

	"github.com/belluikit/bellui/v2"
)

var (
	defaultMu sync.RWMutex
	// defaultTracker starts as a no-op so the package functions are always safe
	// to call, and consent-preserving until an app installs a real tracker.
	defaultTracker Tracker = nopTracker{}
)

// SetDefault installs the package-level default [Tracker] used by the package
// functions [Track], [Identify], [Flush] and [SetEnabled]. Passing nil restores
// the safe no-op default.
func SetDefault(t Tracker) {
	defaultMu.Lock()
	if t == nil {
		t = nopTracker{}
	}
	defaultTracker = t
	defaultMu.Unlock()
}

// Default returns the package-level default [Tracker].
func Default() Tracker {
	defaultMu.RLock()
	defer defaultMu.RUnlock()
	return defaultTracker
}

// Track calls Track on the default tracker.
func Track(event string, props map[string]any) { Default().Track(event, props) }

// Identify calls Identify on the default tracker.
func Identify(id string, traits map[string]any) { Default().Identify(id, traits) }

// Flush calls Flush on the default tracker.
func Flush() error { return Default().Flush() }

// SetEnabled calls SetEnabled on the default tracker.
func SetEnabled(enabled bool) { Default().SetEnabled(enabled) }

// Attach wires a tracker's session lifecycle (session_start / session_end and
// the background-edge flush) to a [bellui.Lifecycle], obtained from
// bellui.App.Lifecycle(). It is the only toolkit integration point. Trackers that
// were not created by [New] are ignored.
//
// The tracker's handlers are added beside the app's through
// [bellui.ObservableLifecycle], so the app keeps the handlers its SetOn…
// setters hold, whether it sets them before or after Attach. Attaching again
// moves the tracker to the new lifecycle, and Close removes its handlers. A
// lifecycle without that capability gets the tracker's handlers through its
// setters instead, which replaces the app's; Attach logs when that happens.
func Attach(t Tracker, lc bellui.Lifecycle) {
	if a, ok := t.(interface{ attach(bellui.Lifecycle) }); ok {
		a.attach(lc)
	}
}

// Close stops a tracker's background worker (see [New]) and returns once the
// queued events are in the disk spool. It does not flush;
// Flush first if a final delivery is wanted. Trackers not created by [New] are
// ignored.
func Close(t Tracker) error {
	if c, ok := t.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}

// SetProps sets the app's own properties, such as its version and OS, which the
// tracker then adds to every event it records: the ones passed to
// [Tracker.Track], those of [EnableAutoCapture], and its own session_start and
// session_end. A property the event already has keeps the event's value.
// [Tracker.Identify] carries traits, not properties, and is left alone.
//
// Each call replaces the properties set before; nil removes them. They apply to
// events recorded from then on, so set them before [Attach] for the first
// session_start to have them. An event keeps the properties it was recorded
// with, also when it is sent by a later version of the app. SetProps queues and
// sends nothing, and works while disabled. Do not put an identifier of the user
// or device in them: use Identify, which [Reset] undoes. Trackers not created
// by [New] are ignored.
//
// Since: 1.19
func SetProps(t Tracker, props map[string]any) {
	if s, ok := t.(interface{ setProps(map[string]any) }); ok {
		s.setProps(props)
	}
}

// Reset forgets the identity an app gave [Tracker.Identify] and starts a new
// ephemeral session id, so the events that follow are anonymous and not linked
// to the ones before: the sign-out counterpart of Identify (PostHog's reset).
// It queues and sends nothing, and works while disabled. Events already queued
// keep the identity they were recorded under, and the properties given to
// [SetProps] stay. Trackers not created by [New] are ignored (#1076).
func Reset(t Tracker) {
	if r, ok := t.(interface{ reset() }); ok {
		r.reset()
	}
}

// nopTracker is the safe no-op default. Every method drops its input.
type nopTracker struct{}

func (nopTracker) Track(string, map[string]any)    {}
func (nopTracker) Identify(string, map[string]any) {}
func (nopTracker) Flush() error                    { return nil }
func (nopTracker) SetEnabled(bool)                 {}
