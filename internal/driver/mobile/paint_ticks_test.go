//go:build gl && !wasm && (!windows || !ci)

package mobile

import (
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/paint"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// loopApp is the platform app as runLoop needs it: an event channel that the
// paint requests it sends come back on, as the platform's do. It counts those
// requests, the wakeups #1713 is about, and the frames published.
type loopApp struct {
	quietApp
	events chan any
	asks   atomic.Int64
	shown  atomic.Int64 // frames published

	mu     sync.Mutex // closed and the close of events, against a send
	closed bool
}

func (a *loopApp) Events() <-chan any { return a.events }
func (a *loopApp) Filter(e any) any   { return e }

func (a *loopApp) Send(e any) {
	if _, ok := e.(paint.Event); ok {
		a.asks.Add(1)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.closed {
		a.events <- e
	}
}

func (a *loopApp) Publish() app.PublishResult {
	a.shown.Add(1)
	return app.PublishResult{}
}

// stop closes the event channel, which ends runLoop.
func (a *loopApp) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed = true
	close(a.events)
}

// newLoopDriver builds a driver with one window painted on the GL backend,
// as Test_mobileDriver_OneRefreshPaintsOneFrame does, and runs its loop until
// the test ends. on runs a function on that loop and waits for it.
func newLoopDriver(t *testing.T) (d *driver, w *window, a *loopApp, on func(func())) {
	t.Helper()
	a = &loopApp{events: make(chan any, 1024)}
	d = &driver{app: a, queuedFuncs: async.NewUnboundedChan[func()](), wake: make(chan struct{}, 1)}
	w = d.CreateWindow("main").(*window)
	w.SetContent(belluicanvas.NewRectangle(color.Black))
	w.Show()
	w.canvas.SetPainter(&clipRecordingPainter{})
	w.canvas.initialized = true
	d.handleLifecycle(lifecycle.Event{From: lifecycle.StageAlive, To: lifecycle.StageVisible, DrawContext: &clearingGL{}}, w)

	done := make(chan struct{})
	go func() {
		d.runLoop(a)
		close(done)
	}()
	t.Cleanup(func() {
		a.stop()
		<-done
	})
	on = func(f func()) {
		ran := make(chan struct{})
		d.queuedFuncs.In() <- func() {
			f()
			close(ran)
		}
		<-ran
	}
	return d, w, a, on
}

// waitFor polls cond until it holds or limit passes, and says which.
func waitFor(limit time.Duration, cond func() bool) bool {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if cond() {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return cond()
}

// afterIdleTick returns just after the loop's next paint request, so the
// one after it is an idle tick away. A frame that comes sooner than that
// came because something asked for it, not from the idle tick.
func afterIdleTick(t *testing.T, a *loopApp) {
	t.Helper()
	before := a.asks.Load()
	require.True(t, waitFor(3*idleTick, func() bool { return a.asks.Load() > before }),
		"no idle tick within %s", 3*idleTick)
}

// A still screen does not wake the app 60 times a second (#1713), and still
// gets its frame on time when something changes. Measured on a Moto g power
// 5G (2024) before the change: a paused player drew nothing, and the paint
// ticker woke its loop 59 times a second all the same.
func Test_mobileDriver_StillScreenIdles(t *testing.T) {
	d, w, a, on := newLoopDriver(t)

	require.True(t, waitFor(time.Second, func() bool { return a.shown.Load() > 0 }),
		"the new window paints (the test's own control)")
	time.Sleep(50 * time.Millisecond) // let the first frames settle

	// Still: at most the idle ticks, where a frame-rate ticker asks for 30.
	still := 500 * time.Millisecond
	asks, frames := a.asks.Load(), a.shown.Load()
	time.Sleep(still)
	assert.LessOrEqual(t, a.asks.Load()-asks, int64(1), "paint requests in %s of a still screen", still)
	assert.Equal(t, frames, a.shown.Load(), "a still screen paints no frame")

	// A change made on the loop is painted at once, not at the next idle tick.
	afterIdleTick(t, a)
	frames = a.shown.Load()
	on(w.canvas.SetDirty)
	assert.True(t, waitFor(idleTick/4, func() bool { return a.shown.Load() > frames }),
		"a dirty canvas waited for the idle tick")

	// So is an object shown (#1703).
	rect := w.canvas.Content()
	on(rect.Hide)
	time.Sleep(50 * time.Millisecond) // it is painted away
	afterIdleTick(t, a)
	frames = a.shown.Load()
	on(rect.Show)
	assert.True(t, waitFor(idleTick/4, func() bool { return a.shown.Load() > frames }),
		"a shown object waited for the idle tick")

	// An animation started from another goroutine gets its first frame at
	// once, and frames at the frame rate while it runs.
	afterIdleTick(t, a)
	var ticks atomic.Int64
	first := make(chan time.Duration, 1)
	start := time.Now()
	anim := &bellui.Animation{Duration: 300 * time.Millisecond, Tick: func(float32) {
		if ticks.Add(1) == 1 {
			first <- time.Since(start)
		}
	}}
	asks = a.asks.Load()
	d.StartAnimation(anim)
	select {
	case late := <-first:
		assert.Less(t, late, idleTick/4, "the animation's first tick")
	case <-time.After(3 * idleTick):
		t.Fatal("the animation never ticked")
	}
	time.Sleep(anim.Duration)
	assert.GreaterOrEqual(t, a.asks.Load()-asks, int64(8),
		"paint requests over a %s animation, 18 at 60 a second", anim.Duration)

	// And once it ends, the screen is still again.
	time.Sleep(50 * time.Millisecond)
	asks = a.asks.Load()
	time.Sleep(still)
	assert.LessOrEqual(t, a.asks.Load()-asks, int64(1), "paint requests in %s after the animation", still)
}

// needsFrame says yes for each reason handlePaint has to paint, or to get
// ready to, and no otherwise; it is what keeps the loop from ticking at the
// frame rate with nothing to draw (#1713).
func Test_mobileDriver_NeedsFrame(t *testing.T) {
	d := &driver{app: quietApp{}}
	w := d.CreateWindow("main").(*window)
	rect := belluicanvas.NewRectangle(color.Black)
	w.SetContent(container.NewStack(rect))
	w.Show()
	c := w.canvas
	c.initialized = true
	d.glctx = currentGL{}
	tree.Settle()

	quiet := func() {
		c.CheckDirtyAndClear()
	}
	quiet()
	assert.False(t, d.needsFrame(w), "a painted, unchanged window")
	assert.False(t, d.needsFrame(nil), "no window")

	c.SetDirty()
	assert.True(t, d.needsFrame(w), "a dirty canvas")
	d.glctx = nil
	assert.False(t, d.needsFrame(w), "a dirty canvas with nothing to paint on (hidden)")
	d.glctx = currentGL{}
	quiet()

	rect.Hide()
	quiet()
	rect.Show()
	assert.True(t, d.needsFrame(w), "an object shown since the last frame (#1703)")
	quiet()
	onMain(func() { rect.SetTransform(geo.NewRotation(1)) })
	assert.True(t, d.needsFrame(w), "an object given a transform")
	quiet()
	rect.SetTransform(geo.NewRotation(2)) // not on the main goroutine
	onMain(func() {})                     // which has asked for the frame now
	assert.True(t, d.needsFrame(w), "an object given a transform on another goroutine")
	quiet()

	w.surfaceStale = true
	assert.True(t, d.needsFrame(w), "a surface to rebuild")
	w.surfaceStale = false

	c.initialized = false
	assert.True(t, d.needsFrame(w), "a painter still to set up")
	c.initialized = true

	d.nativeWindow = 1
	assert.True(t, d.needsFrame(w), "a window still to learn the shared native window")
	w.handle = d.nativeWindow
	d.glctx = nil
	assert.False(t, d.needsFrame(w), "one that knows it, with nothing to paint on")
	d.glctx = currentGL{}
	d.nativeWindow, w.handle = 0, 0

	anim := &bellui.Animation{Duration: time.Hour, Tick: func(float32) {}}
	d.animation.Start(anim)
	assert.True(t, d.needsFrame(w), "a running animation")
	d.animation.Stop(anim)
	d.animation.TickAnimations() // the runner notices the stop on its next tick
	assert.False(t, d.needsFrame(w), "a stopped animation")
}

func Test_nextTickDue(t *testing.T) {
	last := time.Unix(1000, 0)
	assert.Equal(t, last.Add(frameTick), nextTickDue(last, true))
	assert.Equal(t, last.Add(idleTick), nextTickDue(last, false))
}
