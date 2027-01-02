//go:build wasm

package glfw

import (
	"syscall/js"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/gl-js"
	"github.com/belluikit/glfw-js"
)

func (d *gLDriver) initGLFW() {
	err := glfw.Init(gl.ContextWatcher)
	if err != nil {
		bellui.LogError("failed to initialise GLFW", err)
		return
	}
	// The browser slows the ticks of a page that is not shown down.
	listenTo(js.Global().Get("document"), "visibilitychange", func(js.Value) {
		runOnMainAsync(d.checkSight)
	})
}

// onScreen reports whether the page can be seen, and shows the window.
func (w *window) onScreen() bool {
	return w.visible && w.shownByPage() && !js.Global().Get("document").Get("hidden").Truthy()
}

func (d *gLDriver) pollEvents() {
	glfw.PollEvents() // This call blocks while window is being resized, which prevents freeDirtyTextures from being called
}

// wakeMainLoop is a no-op on wasm: the event loop stays on the classic
// 60Hz ticker (glfw-js has no PostEmptyEvent/WaitEventsTimeout).
func wakeMainLoop() {}

// runEventLoop is the wasm main loop: the before pre-rebrand tracker #576 ticker+select model,
// kept as-is because the browser runtime has no native event wait to sit in.
func (d *gLDriver) runEventLoop() {
	eventTick := time.NewTicker(time.Second / 60)
	for {
		select {
		case <-d.done:
			eventTick.Stop()
			d.shutdownLoop()
			return
		case f := <-funcQueue.Out():
			f.f()
			funcQueue.pending.Add(-1)
			if f.done != nil {
				f.done <- struct{}{}
			}
		case <-eventTick.C:
			d.pollEvents()
			d.processEventTick()
			d.checkSight()
			d.endFrame()
		}
	}
}

// runOnMainAsync posts fn onto the main run loop (funcQueue) without waiting for
// it to complete. It is the wasm event-callback counterpart to runOnMain.
//
// On wasm there is no native event poll: PollEvents is a no-op and every browser
// event is delivered by glfw-js straight from a DOM event listener. Those
// listeners run off the main goroutine — and focus/blur/close run *synchronously*
// inside the JS callback. A driver callback that runs its bellui handler inline
// then takes async.EnsureMain's blocking fallback (bellui.DoAndWait) on the first
// Refresh. For the synchronous listeners that parks the single-threaded wasm JS
// thread inside the callback, so runGL can never drain funcQueue to signal
// completion → deadlock (pre-rebrand tracker #113). Posting without waiting lets the JS callback
// return immediately while the handler still runs on the main goroutine, in
// funcQueue (FIFO) order — matching desktop GLFW, which invokes callbacks
// synchronously on main inside pollEvents.
func runOnMainAsync(fn func()) {
	runOnMainWithWait(fn, false)
}

// askTree runs f, which looks something up in the object tree to answer the browser
// inside one of its events. The browser waits for the answer, so f can't be posted
// to the main goroutine, and a widget redrawn here waited for that one: the app hung
// (#2242, #2349). So nothing is brought up to date, and f finds what was drawn last,
// which is what the user pointed at. The main goroutine waits for something
// meanwhile, in the middle of nothing f reads.
func askTree(f func()) {
	tree.Begin()
	defer tree.End()
	thread.AsMain(f)
}

// inputWait is how long the browser gets to hand over waiting input when the app
// was not busy, and busyInputWait how long once it was. Chromium hands over a
// mouse release within a few milliseconds of a busy spell. A touch's took up to
// 11 ms, and up to 22 ms on a page slowed 20 times (#2251).
const (
	inputWait     = 16 * time.Millisecond
	busyInputWait = 3 * inputWait
)

// afterQueuedInput runs f on the main goroutine once the input that is already
// waiting has been handled. Once the loop has ended f is dropped.
//
// The browser hands over input only while no Go code runs, and after a busy
// spell Go runs the timers that are due before it lets the browser go on. So a
// timer's work came before a release that had been waiting all along (#2081).
// This leaves the browser some time first. The listeners post the input to the
// queue, so f, posted behind it, runs after it.
func (d *gLDriver) afterQueuedInput(f func()) {
	afterBrowserTurn(5, func() {
		runOnMainAsync(func() {
			if !funcQueue.ended.Load() {
				f()
			}
		})
	})
}

// afterBrowserTurn runs f, in a timer of the browser's, once the browser has had
// inputWait to itself. If the app was busy meanwhile, as when it repaints after
// a busy spell, it had no such time, so this waits again, for busyInputWait and up
// to tries times in all.
func afterBrowserTurn(tries int, f func()) {
	browserTurn(tries, inputWait, f)
}

func browserTurn(tries int, wait time.Duration, f func()) {
	asked := time.Now()
	var turn js.Func
	turn = js.FuncOf(func(js.Value, []js.Value) any {
		turn.Release()
		if tries > 1 && time.Since(asked) >= wait+inputWait {
			browserTurn(tries-1, busyInputWait, f)
		} else {
			f()
		}
		return nil
	})
	js.Global().Call("setTimeout", turn, wait.Milliseconds())
}

func (d *gLDriver) Terminate() {
	glfw.Terminate()
}
