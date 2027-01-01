package embedded

import (
	"image"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/activity"
	intapp "github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/cache"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/tree"
)

var _ bellui.PositionMappingDriver = (*noosDriver)(nil)

type noosDriver struct {
	events chan embedded.Event
	// queue holds the functions posted for the loop. It is unbounded, as the
	// glfw and mobile drivers' are, so a post never waits for the loop: one
	// made before Run runs once the loop starts (#2128).
	queue *async.UnboundedChan[funcData]
	// ended is set once the loop has ended and closed queue: work posted from
	// then on goes to late, which runs it where it is posted, one call at a time.
	// Left in the queue it never ran, and a wait for it never returned (#2265).
	// endMu makes a post's check of ended and its send one step against that.
	ended  bool
	endMu  sync.RWMutex
	late   own.Late
	render func(image.Image)
	run    func(func())
	size   func() geo.Size
	done   bool

	wins    []bellui.Window
	coast   common.DragCoast // a released drag coasting on; the next touch stops it (#751)
	current int
	device  noosDevice
	// busy is the time the loop has spent on input, queued functions and
	// frames. Input that comes meanwhile waits (#2071).
	busy time.Duration
	// closed is set once a window has closed. With none left open, Run then
	// returns; an app that has yet to open its first window keeps running.
	closed bool

	// touches holds the window each finger went down on, which gets the rest
	// of its touch. It is nil once that window closed: the window behind must
	// not take the finger's release for a press of its own (#2061).
	touches map[int]*noosWindow

	// startMu makes a call run on the setup goroutine before the loop starts
	// one step against the loop starting: the call finishes first, or the loop
	// starts first and the call is queued. Without it a call could run on the
	// setup goroutine while the loop drew its first frame, when Run is called
	// from another goroutine (#2128).
	startMu sync.Mutex
	// started is set, under startMu, once the loop is the main goroutine.
	started atomic.Bool
	// inline counts the calls running on the setup goroutine before the loop
	// starts. Only that goroutine, holding startMu, reads or writes it.
	inline int
}

func (n *noosDriver) CreateWindow(_ string) bellui.Window {
	w := newWindow(n)
	n.wins = append(n.wins, w)
	n.current = len(n.wins) - 1

	if f := n.size; f != nil {
		w.Resize(f())
	}
	return w
}

// removeWindow takes w out of the window list, and reports whether it was the
// current window and whether it was open. The current window stays current.
// When it is the one removed, the window opened before it takes its place, or
// the first one left if there is none.
func (n *noosDriver) removeWindow(w *noosWindow) (wasCurrent, ok bool) {
	for i, win := range n.wins {
		if win != w {
			continue
		}
		wasCurrent = i == n.current
		// A new slice: App.Quit closes the windows while it ranges over the old one.
		n.wins = append(n.wins[:i:i], n.wins[i+1:]...)
		if i <= n.current && n.current > 0 {
			n.current--
		}
		n.closed = true
		return wasCurrent, true
	}
	return false, false
}

// cancelTouches ends the touches that began on w, and has the rest of each ignored.
func (n *noosDriver) cancelTouches(w *noosWindow) {
	for id, began := range n.touches {
		if began == w {
			n.touches[id] = nil
			w.c.TapCancel(geo.Position{}, id)
		}
	}
}

// touchWindow returns the window that gets the rest of touch id, nil for none.
func (n *noosDriver) touchWindow(id int) *noosWindow {
	if w, began := n.touches[id]; began {
		return w
	}
	return n.wins[n.current].(*noosWindow)
}

func (n *noosDriver) AllWindows() []bellui.Window {
	return n.wins
}

func (n *noosDriver) RenderedTextSize(text string, fontSize float32, style bellui.TextStyle, source bellui.Resource) (size geo.Size, baseline float32) {
	return painter.RenderedTextSize(text, fontSize, style, source)
}

func (n *noosDriver) CanvasForObject(obj core.CanvasObject) core.Canvas {
	return common.CanvasForObject(obj)
}

// IsOnScreen implements bellui.OnScreenDriver.
func (n *noosDriver) IsOnScreen(obj core.CanvasObject) bool {
	return tree.InSight(obj)
}

func (n *noosDriver) AbsolutePositionForObject(o core.CanvasObject) geo.Position {
	return intdriver.AbsolutePositionForObject(o, n.treesFor(o))
}

// AbsolutePositionForPoint implements bellui.PositionMappingDriver.
func (n *noosDriver) AbsolutePositionForPoint(co core.CanvasObject, pos geo.Position) geo.Position {
	return intdriver.AbsolutePositionForPoint(co, pos, n.treesFor(co))
}

// PositionForAbsolutePoint implements bellui.PositionMappingDriver.
func (n *noosDriver) PositionForAbsolutePoint(co core.CanvasObject, abs geo.Position) (geo.Position, bool) {
	return intdriver.PositionForAbsolutePoint(co, abs, n.treesFor(co))
}

// treesFor returns the object trees to find o in: the content and overlays of
// the canvas it is on.
func (n *noosDriver) treesFor(o core.CanvasObject) []core.CanvasObject {
	if c := n.CanvasForObject(o); c != nil {
		return objectTrees(c)
	}
	return nil
}

// objectTrees returns the content of c followed by its overlays.
func objectTrees(c core.Canvas) []core.CanvasObject {
	return append([]core.CanvasObject{c.Content()}, c.Overlays().List()...)
}

func (n *noosDriver) Device() bellui.Device {
	return &n.device
}

func (n *noosDriver) Run() {
	n.run(n.doRun)
}

func (n *noosDriver) doRun() {
	// The loop is the main goroutine, as the glfw and mobile drivers record
	// theirs: unrecorded, a wait queued from the loop itself deadlocked it,
	// and under -tags mobile every goroutine counted as main, so a wait from
	// any of them returned before its function ran (#1132). The setup
	// goroutine was main until now (NewNoOSDriver); the embedder's run decides
	// where the loop runs, so it is recorded again here.
	n.startMu.Lock()
	async.SetMainGoroutine()
	n.started.Store(true)
	n.startMu.Unlock()
	n.followSettings()
	for _, w := range n.wins {
		n.renderWindow(w)
	}

	// The last window closing ends the app, as on the desktop (#2061). It is
	// checked between handlers, so one that closes the only window and opens
	// another keeps the app running.
	for n.running() {
		var start time.Time // once there is something to do: waiting is not busy
		select {
		case fn := <-n.queue.Out():
			start = time.Now()
			n.runQueued(fn, start)
		case e := <-n.events:
			start = time.Now()
			if e == nil {
				// closing
				n.Quit()
				continue
			}
			n.handleEvent(e)
		}
		n.busy += time.Since(start)
	}
	n.finish()
}

// finish runs what is left in the queue, once the loop has ended, and closes it.
func (n *noosDriver) finish() {
	n.coast.Stop() // or it goes on, with no window to show it
	n.late.Hold()
	defer n.late.Release()
	n.endMu.Lock()
	n.ended = true
	n.endMu.Unlock()
	n.queue.Close()
	for fn := range n.queue.Out() {
		fn.f()
		if fn.done != nil {
			fn.done <- struct{}{}
		}
	}
}

// post hands f to the loop, or runs it here once the loop has ended. It does not
// wait for the loop, which sends on f.done, if there is one.
func (n *noosDriver) post(f funcData) {
	n.endMu.RLock()
	if !n.ended {
		n.queue.In() <- f
		n.endMu.RUnlock()
		return
	}
	n.endMu.RUnlock()
	n.late.Do(f.f, f.done != nil)
	if f.done != nil {
		close(f.done)
	}
}

// running reports whether the loop goes on.
func (n *noosDriver) running() bool {
	return !n.done && (len(n.wins) > 0 || !n.closed)
}

// frameTime is how long queued functions may put off the frame that shows what
// they changed.
const frameTime = time.Second / 60

// runQueued runs fn, taken from the queue at start, and the functions already
// waiting behind it, and then draws the current window if something in it
// changed (#2236). A frame is slow on a small device, so a burst of functions
// gets one between them. A steady stream of them can't put it off for longer
// than frameTime.
func (n *noosDriver) runQueued(fn funcData, start time.Time) {
	for more := true; more; {
		fn.f()
		if fn.done != nil {
			fn.done <- struct{}{}
		}
		if !n.running() {
			return
		}
		more = false
		if time.Since(start) < frameTime {
			select {
			case fn = <-n.queue.Out():
				more = true
			default:
			}
		}
	}
	if len(n.wins) > 0 && n.wins[n.current].(*noosWindow).c.dirty {
		n.renderCurrent()
	}
}

// handleEvent passes one input event to the current window, and draws.
func (n *noosDriver) handleEvent(e embedded.Event) {
	activity.Stamp() // every embedded event is a touch or a key (#1108)

	if len(n.wins) == 0 {
		return // no window opened yet: nothing takes the input
	}
	w := n.wins[n.current].(*noosWindow)

	switch t := e.(type) {
	case *embedded.CharacterEvent:
		w.tabEscape.Disarm()
		if w.openingSpace.Drops(t.Rune) {
			return
		}
		if focused := w.c.Focused(); focused != nil {
			focused.TypedRune(t.Rune)
		} else if tr := w.c.OnTypedRune(); tr != nil {
			tr(t.Rune)
		}

		n.renderCurrent()
	case *embedded.KeyEvent:
		keyEvent := &event.KeyEvent{Name: t.Name, Modifier: t.Modifiers}

		if t.Direction == embedded.KeyReleased {
			w.openingSpace.Released(t.Name)
			// No desktop events so key/up down not reported
			return // ignore key up in other core events
		}

		if w.tabEscape.MoveTabFocus(w.Canvas(), t.Name, t.Modifiers) {
			n.renderCurrent()
			return
		}

		// Escape closes the innermost pop-up, menu or dialog unless the
		// focused widget is using it for a state of its own.
		if keyEvent.Name == event.KeyEscape {
			if intdriver.HandleEscape(w.c) {
				n.renderCurrent()
				return
			}
			w.tabEscape.EscapeNotConsumed(w.c.Focused())
		}

		// No shortcut detected, pass down to TypedKey
		focused := w.c.Focused()
		if focused != nil {
			// Keyboard-activation parity with taps (pre-rebrand tracker #700).
			if act, ok := focused.(event.Activatable); ok && act.ActivatedByKey(keyEvent) {
				if co, ok := focused.(core.CanvasObject); ok {
					core.NotifyActivation(co, true)
				}
			}
			focused.TypedKey(keyEvent)
		} else if tk := w.c.OnTypedKey(); tk != nil {
			tk(keyEvent)
		}
		// A host may send no releases, so a press without one is a new press.
		w.openingSpace.Pressed(t.Name, w.c.Focused() != focused, false)

		n.renderCurrent()
	case *embedded.TouchDownEvent:
		n.handleTouchDown(t, w)
	case *embedded.TouchMoveEvent:
		n.handleTouchMove(t)
	case *embedded.TouchUpEvent:
		n.handleTouchUp(t)
	}
}

// followSettings re-themes every window when the settings change, as the glfw
// and mobile drivers do, and draws the current one. Without it a theme change
// reached no open window (#2060).
func (n *noosDriver) followSettings() {
	bellui.CurrentApp().Settings().AddListener(func(s bellui.Settings) {
		painter.ClearFontCache()
		cache.ResetThemeCaches()
		intapp.ApplySettingsWithCallback(s, bellui.CurrentApp(), func(w bellui.Window) {
			w.SetPadded(w.Padded()) // the theme sets the padding: fit the content to what it leaves
		})

		// Drawn even if no object asked for it: the background is the theme's.
		n.renderCurrent()
	})
}

func (n *noosDriver) handleTouchDown(ev *embedded.TouchDownEvent, w *noosWindow) {
	if n.coast.Stop() { // a new touch stops a coasting drag dead (#751)
		w.c.CatchCoast(ev.ID) // and only stops it (#792)
	}
	n.touches[ev.ID] = w
	w.c.TapDown(ev.Position, ev.ID)
	n.renderCurrent()
}

func (n *noosDriver) handleTouchMove(ev *embedded.TouchMoveEvent) {
	w := n.touchWindow(ev.ID)
	if w == nil {
		return
	}
	w.c.TapMove(ev.Position, ev.ID, func(wid event.Draggable, ev *event.DragEvent) {
		wid.Dragged(ev)
	})
	n.renderCurrent()
}

func (n *noosDriver) handleTouchUp(ev *embedded.TouchUpEvent) {
	w := n.touchWindow(ev.ID)
	delete(n.touches, ev.ID)
	if w == nil {
		return
	}
	w.c.TapUp(ev.Position, ev.ID, func(wid event.Tappable, ev *event.PointEvent) {
		wid.Tapped(ev)
		if co, ok := wid.(core.CanvasObject); ok {
			core.NotifyActivation(co, false)
		}
	}, func(wid event.SecondaryTappable, ev *event.PointEvent) {
		wid.TappedSecondary(ev)
	}, func(wid event.LongPressable, ev *event.PointEvent) {
		wid.LongPressed(ev)
	}, func(wid event.DoubleTappable, ev *event.PointEvent) {
		wid.DoubleTapped(ev)
	}, func(wid event.Draggable, ev *event.DragEvent) {
		n.coast.Release(wid, ev, func(f func()) { n.DoFromGoroutine(f, false) })
	})
	n.renderCurrent()
}

func (n *noosDriver) Quit() {
	n.done = true
	n.post(funcData{f: func() {}}) // wakes the loop to see done
}

func (n *noosDriver) StartAnimation(*bellui.Animation) {
	// no animations on embedded
}

func (n *noosDriver) StopAnimation(*bellui.Animation) {
	// no animations on embedded
}

func (n *noosDriver) DoubleTapDelay() time.Duration {
	return common.TapDoubleDelay
}

func (n *noosDriver) SetDisableScreenBlanking(bool) {}

func (n *noosDriver) DoFromGoroutine(fn func(), wait bool) {
	if n.runBeforeLoop(fn) {
		return
	}
	if !wait {
		n.post(funcData{f: fn})
		return
	}
	// Before the loop starts only the setup goroutine is main, and its calls
	// ran above, so a wait from any other is drained once the loop starts.
	async.EnsureNotMain(func() {
		done := make(chan struct{})
		n.post(funcData{f: fn, done: done})
		<-done
	})
}

// runBeforeLoop runs fn now, and reports true, when it comes from the setup
// goroutine before the loop starts, as the glfw and mobile drivers run such a
// call: nothing drains the queue yet, and the setup goroutine is still building
// the UI. A call from any other goroutine waits for the loop instead: run where
// it was made, it would race that build (#890, #2128).
func (n *noosDriver) runBeforeLoop(fn func()) bool {
	if n.started.Load() || !async.IsMainGoroutine() {
		return false
	}
	if n.inline > 0 { // inside such a call already, which holds startMu
		fn()
		return true
	}
	n.startMu.Lock()
	defer n.startMu.Unlock()
	if n.started.Load() {
		return false // the loop started meanwhile: queue it
	}
	n.inline++
	defer func() { n.inline-- }()
	fn()
	return true
}

// renderCurrent draws the current window, if one is open. After input it is
// drawn rather than the window that took the input, which may have closed or
// opened another.
func (n *noosDriver) renderCurrent() {
	if len(n.wins) > 0 {
		n.renderWindow(n.wins[n.current])
	}
}

// TODO add some caching to stop allocating images...
func (n *noosDriver) renderWindow(w bellui.Window) {
	c := w.(*noosWindow).c
	// What changed is brought up to date and laid out first: it asks for a frame
	// as it refreshes, and later that would be a second one.
	c.EnsureMinSize()
	c.dirty = false
	n.render(c.Capture())
}

// NewNoOSDriver returns the embedded driver. The goroutine that calls it is the
// setup goroutine, which builds the UI: until the loop starts it is the main
// goroutine, so its bellui.Do and DoAndWait calls run at once (#2128).
func NewNoOSDriver(render func(img image.Image), run func(func()), events chan embedded.Event, size func() geo.Size) bellui.Driver {
	async.SetMainGoroutine()
	return &noosDriver{
		events: events, queue: async.NewUnboundedChan[funcData](), size: size,
		render: render, run: run, wins: make([]bellui.Window, 0),
		touches: make(map[int]*noosWindow),
	}
}

type funcData struct {
	f    func()
	done chan struct{} // Zero allocation signalling channel
}
