package glfw

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/scale"
	"github.com/belluikit/bellui/v2/internal/tree"
)

type funcData struct {
	f    func()
	done chan struct{} // Zero allocation signalling channel
}

// mainQueue is a queue of work for the main thread, with the state a post and
// the shutdown share. The driver has one, funcQueue; a test owns its own, so
// closing it cannot close the queue a live loop reads (#1063).
type mainQueue struct {
	*async.UnboundedChan[funcData]

	// ended is set once the loop has ended, before what is left in the queue
	// runs.
	ended atomic.Bool

	// drained is set once close has run: work posted from then on goes to late,
	// which runs it where it is posted, one call at a time.
	drained atomic.Bool
	late    own.Late

	// pending counts work posted to the queue and not yet run. It goes up
	// before the work is queued and the loop is woken, and down once the work
	// has run, so the loop can tell work is on its way even before it reaches
	// Out(). A goroutine moves it there from In(), and when that goroutine
	// runs late, the loop used to wake, find nothing, and sleep a whole idle
	// tick with the work queued (#981, player#287).
	pending atomic.Int64

	// postMu makes a post's check of drained and its send to the queue one
	// step against close setting drained and closing the queue (#1021).
	postMu sync.RWMutex
}

func newMainQueue() *mainQueue {
	return &mainQueue{UnboundedChan: async.NewUnboundedChan[funcData]()}
}

// channel for queuing functions on the main thread
var (
	funcQueue = newMainQueue()
	running   atomic.Bool
)

// Arrange that main.main runs on main thread.
func init() {
	runtime.LockOSThread()
	async.SetMainGoroutine()
}

// force a function f to run on the main thread
func runOnMain(f func()) {
	runOnMainWithWait(f, true)
}

// force a function f to run on the main thread and specify if we should wait for it to return
func runOnMainWithWait(f func(), wait bool) {
	funcQueue.post(f, wait)
}

// post runs f on the thread reading q, waiting for it to return when wait is
// set.
func (q *mainQueue) post(f func(), wait bool) {
	// If we are on main before app run just execute - otherwise add it to the main queue and wait.
	// Once the queue is closed nothing takes work from it, so late runs it.
	// The check and the send are one step against close, which closes the
	// queue: a send after that panics (#1021).
	q.postMu.RLock()
	if q.drained.Load() {
		q.postMu.RUnlock()
		q.late.Do(f, wait)
		return
	}
	if !running.Load() && async.IsMainGoroutine() {
		q.postMu.RUnlock()
		f()
		return
	}

	if wait {
		done := common.DonePool.Get()
		defer common.DonePool.Put(done)

		q.pending.Add(1)
		q.In() <- funcData{f: f, done: done}
		q.postMu.RUnlock()
		wakeMainLoop()
		<-done
	} else {
		q.pending.Add(1)
		q.In() <- funcData{f: f}
		q.postMu.RUnlock()
		wakeMainLoop()
	}
}

// nextFrameAfter returns when the frame after one due at due should run, the
// due frame having run at now. Frames stay on the 1/60 s grid when the wake-up
// comes late, as a ticker's would. Scheduling from the wake-up time instead put
// frames 1/60 s plus each wake-up's lateness apart: 57.6 fps on macOS (#427).
// After a stall of a frame or more, the grid restarts from now, so missed
// frames are not run back to back.
func nextFrameAfter(due, now time.Time, frame time.Duration) time.Time {
	if next := due.Add(frame); next.After(now) {
		return next
	}
	return now.Add(frame)
}

func (d *gLDriver) drawSingleFrame() {
	now := time.Now()
	// What changed since the last frame is brought up to date first: it marks
	// its canvas dirty as it refreshes. Later, that would ask for a second
	// frame (#1699).
	tree.Settle()
	for _, win := range d.windowList() {
		w := win.(*window)
		if w.closing {
			continue
		}

		// CheckDirtyAndClear must be checked after visibility,
		// because when a window becomes visible, it could be
		// showing old content without a dirty flag set to true.
		// Do the clear if and only if the window is visible.
		// A window waiting to retry a frame that could not begin keeps its
		// dirty flag until the retry is due.
		if !w.visible || w.waitingToRetryPaint(now) || !w.canvas.CheckDirtyAndClear() {
			continue // hidden, or nothing new to draw
		}

		w.RunWithContext(func() {
			w.driver.repaintWindow(w)
		})
		w.updateAccessibility()
	}
	cache.Clean()
}

func (d *gLDriver) runGL() {
	if !running.CompareAndSwap(false, true) {
		return // Run was called twice.
	}

	d.init()
	if d.trayStart != nil {
		d.trayStart()
	}

	bellui.CurrentApp().Settings().AddListener(func(set bellui.Settings) {
		painter.ClearFontCache()
		cache.ResetThemeCaches()
		app.ApplySettingsWithCallback(set, bellui.CurrentApp(), func(w bellui.Window) {
			c, ok := w.Canvas().(*glCanvas)
			if !ok {
				return
			}
			c.applyThemeOutOfTreeObjects()
			// Cached RepaintBoundary FBOs hold pixels rendered with the old
			// theme; invalidate explicitly — reloadScale also does this but
			// skips windows that are not currently visible.
			if bp, ok := c.Painter().(gpu.BoundaryPainter); ok {
				bp.InvalidateAllBoundaries()
			}
			c.reloadScale()
		})
	})

	if f := bellui.CurrentApp().Lifecycle().(*app.Lifecycle).OnStarted(); f != nil {
		f()
	}

	d.runEventLoop()
}

// shutdownLoop tears the driver down when d.done closes: run the stopped
// callback and what is left in funcQueue, while GLFW still answers, and
// terminate it. Work posted meanwhile waits until that is over.
func (d *gLDriver) shutdownLoop() {
	profiler.Flush()
	verifier.Flush()
	l := bellui.CurrentApp().Lifecycle().(*app.Lifecycle)
	if f := l.OnStopped(); f != nil {
		l.QueueEvent(f)
	}

	release := funcQueue.finish(l.WaitForEvents)
	d.Terminate()
	release()
}

// finish runs what is left in q on the main goroutine, which calls it once the
// loop has ended, and closes q as soon as settled returns. Dropping what was left
// lost it, though a DoAndWait returned as if it had run (#2265). Reading only what
// had reached Out() missed work still on its way, whose waiters then never
// returned, and a post after the close panicked (#1021).
//
// Work posted once q is closed waits for release, and then runs where it is
// posted, one call at a time.
func (q *mainQueue) finish(settled func()) (release func()) {
	q.ended.Store(true)
	q.late.Hold()
	go func() {
		settled()
		q.postMu.Lock()
		q.drained.Store(true)
		q.postMu.Unlock()
		q.Close()
	}()
	for f := range q.Out() {
		f.f()
		q.pending.Add(-1)
		if f.done != nil {
			f.done <- struct{}{}
		}
	}
	return q.late.Release
}

// processEventTick runs one frame's worth of work: window lifecycle,
// animations and the draw pass. Native events must have been pumped by the
// caller (pollEvents / the event wait).
func (d *gLDriver) processEventTick() {
	for i := 0; i < len(d.windows); i++ {
		w := d.windows[i].(*window)
		if w.viewport == nil {
			continue
		}

		if w.viewport.ShouldClose() {
			d.destroyWindow(w, i)
			i-- // Trailing windows are moved forward one step.
			continue
		}

		expand := w.shouldExpand
		fullScreen := w.fullScreen

		if expand && !fullScreen {
			w.fitContent()
			shouldExpand := w.shouldExpand
			w.shouldExpand = false
			view := w.viewport

			if shouldExpand && runtime.GOOS != "js" {
				view.SetSize(w.shouldWidth, w.shouldHeight)
			}
		}
	}

	d.animation.TickAnimations()
	d.drawSingleFrame()
}

func (d *gLDriver) destroyWindow(w *window, index int) {
	w.visible = false
	w.releaseModal() // re-enable a natively-blocked parent before teardown (pre-rebrand tracker #498)
	w.cleanupAccessibilityForWindow()
	releaseCanvasPainter(w) // before the native window its surface presents to (#1621)
	w.viewport.Destroy()
	w.destroy(d)
	inPage := w.inPage()

	if index < len(d.windows)-1 {
		copy(d.windows[index:], d.windows[index+1:])
	}
	d.windows[len(d.windows)-1] = nil
	d.windows = d.windows[:len(d.windows)-1]

	if len(d.windows) == 0 && !inPage { // a page may mount another widget later
		d.Quit()
	}
}

func (d *gLDriver) repaintWindow(w *window) bool {
	canvas := w.canvas
	counter, counts := canvas.Painter().(interface{ FramesBegun() uint64 })
	var before uint64
	if counts {
		before = counter.FramesBegun()
	}
	defer w.useOwnTheme()()
	if w.inPage() {
		if !w.shownByPage() {
			w.dropPopUpCanvas()
			return false // painted once the page shows it (pageChanged)
		}
		prepareFrame(w) // its height is asked of content that is up to date
		w.fitPage()
	}
	freed := prepareFrame(w)

	updateGLContext(w)

	var frameStart, paintEnd time.Time
	if profiler.enabled {
		frameStart = time.Now()
	}
	canvas.paint(canvas.Size())
	if profiler.enabled {
		paintEnd = time.Now()
	}

	view := w.viewport
	visible := w.visible

	if view != nil && visible {
		presentWindow(w) // GL SwapBuffers, or WebGPU surface present
		w.paintPopUps()
		w.presented()
	}
	if profiler.enabled {
		now := time.Now()
		var gpu time.Duration
		if g, ok := canvas.Painter().(interface{ GPUFrameNanos() (uint64, bool) }); ok {
			if ns, has := g.GPUFrameNanos(); has {
				gpu = time.Duration(ns)
			}
		}
		profiler.record(paintEnd.Sub(frameStart), now.Sub(frameStart), gpu)
	}

	began := !counts || counter.FramesBegun() != before
	w.noteFrameBegan(began, time.Now())
	if began {
		verifier.afterFrame(w)
	}
	return freed
}

// paintRetry is how long a window whose frame could not begin waits before it
// tries again. Painting is cheap to attempt but not free, and a window can stay
// unpaintable for hours, so the retry does not run at the frame rate. It is
// also how long a window that becomes paintable again can show old content.
const paintRetry = 100 * time.Millisecond

// noteFrameBegan records whether the paint that just ran reached the screen.
// The painter cannot begin a frame while it has no surface to draw on, as for
// a window macOS reports occluded (#631), and the paint then shows nothing.
// The walk has taken the canvas' dirty flag all the same, so without another
// change the window would keep its old content once it can paint again (#864).
// So the canvas is marked dirty again, to be painted after paintRetry. The
// painters already make that next frame a full one (#564, #595).
func (w *window) noteFrameBegan(began bool, now time.Time) {
	if began {
		w.paintRetryAt = time.Time{}
		return
	}
	w.canvas.SetDirty()
	w.paintRetryAt = now.Add(paintRetry)
}

// waitingToRetryPaint reports whether the window's last frame could not begin
// and its retry is not due yet.
func (w *window) waitingToRetryPaint(now time.Time) bool {
	return !w.paintRetryAt.IsZero() && now.Before(w.paintRetryAt)
}

// prepareFrame does what a paint needs done first: the min-size pass, and
// taking the refreshed objects off the queue, which frees their textures and
// marks their RepaintBoundaries and partial-repaint nodes dirty. It reports
// whether any texture was freed.
func prepareFrame(w *window) bool {
	if w.canvas.EnsureMinSize() {
		w.shouldExpand = true
	}
	return w.canvas.FreeDirtyTextures() > 0
}

// refreshWindow requests that the specified window be redrawn
func refreshWindow(w *window) {
	w.canvas.SetDirty()
}

func updateGLContext(w *window) {
	canvas := w.canvas
	size := canvas.Size()

	// w.width and w.height are not correct if we are maximised, so figure from canvas
	winWidth := float32(scale.ToScreenCoordinate(canvas, size.Width)) * canvas.texScale
	winHeight := float32(scale.ToScreenCoordinate(canvas, size.Height)) * canvas.texScale

	canvas.Painter().SetFrameBufferScale(canvas.texScale)
	canvas.Painter().SetOutputSize(int(winWidth), int(winHeight))
}
