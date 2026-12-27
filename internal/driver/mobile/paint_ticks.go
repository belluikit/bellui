//go:build !wasm

package mobile

import (
	"time"

	"github.com/belluikit/bellui/v2/internal/paintgen"
)

// frameTick is how far apart paint ticks are while the current window needs a
// frame.
const frameTick = time.Second / 60

// idleTick is how far apart paint ticks are while it needs none (#1713). Such
// a tick paints nothing: it keeps the housekeeping in handlePaint running
// (cache.Clean expires renderers and textures tens of seconds out), and it
// bounds how late a change the loop did not see gets its frame, one made off
// the main goroutine against the rules. The desktop loop ticks this far apart
// when idle too (#473).
const idleTick = time.Second

// needsFrame reports whether the next paint tick would do more than
// housekeeping for w: draw, or get w ready to draw. It mirrors handlePaint, so
// a reason to paint added there belongs here as well.
func (d *driver) needsFrame(w *window) bool {
	if w == nil {
		return false
	}
	// A window opened over another learns the shared native window from a
	// tick, as it gets no hardware paint event of its own (pre-rebrand
	// tracker #753). Android only: elsewhere nativeWindow stays 0.
	if w.handle == 0 && d.nativeWindow != 0 {
		return true
	}
	// Nothing paints until the surface is there to paint on, and its coming
	// back reaches the loop as an event (a lifecycle crossing, or a paint
	// event carrying the native window), whose round looks again. So a hidden
	// app idles, whatever it changes meanwhile.
	if !d.renderReady(w) {
		return false
	}
	if w.surfaceStale || !w.canvas.initialized {
		return true // a surface to rebuild, or a painter still to set up
	}
	return d.animation.Active() || w.canvas.IsDirty() || paintgen.Epoch() != w.shownEpoch
}

// nextTickDue returns when the next paint tick is due: a frame after the last
// one while a frame is wanted, and idleTick after it otherwise. Leaving idle,
// a frame already past is due at once.
func nextTickDue(last time.Time, frameWanted bool) time.Time {
	if frameWanted {
		return last.Add(frameTick)
	}
	return last.Add(idleTick)
}

// paintTicker is the run loop's paint tick, armed each round for when the
// next one is due.
type paintTicker struct {
	timer *time.Timer
	last  time.Time // when the last tick fired
	due   time.Time // when the timer is set to fire
}

// newPaintTicker returns a ticker whose first tick is a frame after now, as
// the fixed ticker it replaces had.
func newPaintTicker(now time.Time) *paintTicker {
	return &paintTicker{timer: time.NewTimer(frameTick), last: now, due: now.Add(frameTick)}
}

// arm sets the timer for the next tick, if that moved since it was set.
// Resetting a timer that has fired but not been received drops that tick, as
// the timer's channel is unbuffered since Go 1.23.
func (t *paintTicker) arm(frameWanted bool) {
	due := nextTickDue(t.last, frameWanted)
	if due.Equal(t.due) {
		return
	}
	t.due = due
	t.timer.Reset(time.Until(due))
}

// c is the channel a tick arrives on.
func (t *paintTicker) c() <-chan time.Time { return t.timer.C }

// fired records a tick taken from c at now.
func (t *paintTicker) fired(now time.Time) {
	t.last = now
	t.due = time.Time{} // spent: the next arm sets it again
}

func (t *paintTicker) stop() { t.timer.Stop() }

// wakeLoop makes the run loop take another round, so a frame asked for from
// another goroutine is not left until the next idle tick. One pending wake
// covers any number of askers. Before the driver is built, and in tests that
// build a driver by hand, wake is nil and this does nothing.
func (d *driver) wakeLoop() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}
