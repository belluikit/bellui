package embedded

import (
	"image"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/driver/embedded"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/activity"
	intapp "github.com/belluikit/bellui/internal/app"
	"github.com/belluikit/bellui/internal/async"
	"github.com/belluikit/bellui/internal/cache"
	intdriver "github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/internal/painter"
)

var _ bellui.PositionMappingDriver = (*noosDriver)(nil)

type noosDriver struct {
	events chan embedded.Event
	queue  chan funcData
	render func(image.Image)
	run    func(func())
	size   func() geo.Size
	done   bool

	wins    []bellui.Window
	coast   common.DragCoast // a released drag coasting on; the next touch stops it (#751)
	current int
	device  noosDevice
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

func (n *noosDriver) AllWindows() []bellui.Window {
	return n.wins
}

func (n *noosDriver) RenderedTextSize(text string, fontSize float32, style bellui.TextStyle, source bellui.Resource) (size geo.Size, baseline float32) {
	return painter.RenderedTextSize(text, fontSize, style, source)
}

func (n *noosDriver) CanvasForObject(obj core.CanvasObject) core.Canvas {
	return cache.GetCanvasForObject(obj)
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

// treesFor returns the object trees to find o in: the content of the canvas
// the canvas map gives it, or of every window when the map has none. A frame's
// walk fills the map, so an object put on a canvas since its last frame is
// found only in the trees, and its position was {0 0} until a frame came
// (#1880).
func (n *noosDriver) treesFor(o core.CanvasObject) []core.CanvasObject {
	if c := n.CanvasForObject(o); c != nil {
		return []core.CanvasObject{c.Content()}
	}
	trees := make([]core.CanvasObject, 0, len(n.wins))
	for _, w := range n.wins {
		trees = append(trees, w.Canvas().Content())
	}
	return trees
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
	// any of them returned before its function ran (#1132).
	async.SetMainGoroutine()
	n.followSettings()
	for _, w := range n.wins {
		n.renderWindow(w)
	}

	for !n.done {
		select {
		case fn := <-n.queue:
			fn.f()
			if fn.done != nil {
				fn.done <- struct{}{}
			}
		case e := <-n.events:
			if e == nil {
				// closing
				n.Quit()
				continue
			}
			activity.Stamp() // every embedded event is a touch or a key (#1108)

			w := n.wins[n.current].(*noosWindow)

			switch t := e.(type) {
			case *embedded.CharacterEvent:
				w.tabEscape.Disarm()
				if w.openingSpace.Drops(t.Rune) {
					continue
				}
				if focused := w.c.Focused(); focused != nil {
					focused.TypedRune(t.Rune)
				} else if tr := w.c.OnTypedRune(); tr != nil {
					tr(t.Rune)
				}

				n.renderWindow(n.wins[n.current])
			case *embedded.KeyEvent:
				keyEvent := &event.KeyEvent{Name: t.Name, Modifier: t.Modifiers}

				if t.Direction == embedded.KeyReleased {
					w.openingSpace.Released(t.Name)
					// No desktop events so key/up down not reported
					continue // ignore key up in other core events
				}

				if w.tabEscape.MoveTabFocus(w.Canvas(), t.Name, t.Modifiers) {
					n.renderWindow(n.wins[n.current])
					continue
				}

				// Escape closes the innermost pop-up, menu or dialog unless the
				// focused widget is using it for a state of its own.
				if keyEvent.Name == event.KeyEscape {
					if intdriver.HandleEscape(w.c) {
						n.renderWindow(n.wins[n.current])
						continue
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

				n.renderWindow(n.wins[n.current])
			case *embedded.TouchDownEvent:
				n.handleTouchDown(t, n.wins[n.current].(*noosWindow))
			case *embedded.TouchMoveEvent:
				n.handleTouchMove(t, n.wins[n.current].(*noosWindow))
			case *embedded.TouchUpEvent:
				n.handleTouchUp(t, n.wins[n.current].(*noosWindow))
			}
		}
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

		// No frame follows on its own: the loop draws after input only.
		if n.current < len(n.wins) {
			n.renderWindow(n.wins[n.current])
		}
	})
}

func (n *noosDriver) handleTouchDown(ev *embedded.TouchDownEvent, w *noosWindow) {
	if n.coast.Stop() { // a new touch stops a coasting drag dead (#751)
		w.c.CatchCoast(ev.ID) // and only stops it (#792)
	}
	w.c.TapDown(ev.Position, ev.ID)
	n.renderWindow(w)
}

func (n *noosDriver) handleTouchMove(ev *embedded.TouchMoveEvent, w *noosWindow) {
	w.c.TapMove(ev.Position, ev.ID, func(wid event.Draggable, ev *event.DragEvent) {
		wid.Dragged(ev)
	})
	n.renderWindow(w)
}

func (n *noosDriver) handleTouchUp(ev *embedded.TouchUpEvent, w *noosWindow) {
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
	n.renderWindow(w)
}

func (n *noosDriver) Quit() {
	n.done = true

	go func() {
		n.queue <- funcData{f: func() {}}
	}()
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
	if wait {
		async.EnsureNotMain(func() {
			done := make(chan struct{})

			n.queue <- funcData{f: fn, done: done}
			<-done
		})
	} else {
		n.queue <- funcData{f: fn}
	}
}

// TODO add some caching to stop allocating images...
func (n *noosDriver) renderWindow(w bellui.Window) {
	img := w.Canvas().Capture()

	n.render(img)
}

func NewNoOSDriver(render func(img image.Image), run func(func()), events chan embedded.Event, size func() geo.Size) bellui.Driver {
	return &noosDriver{
		events: events, queue: make(chan funcData), size: size,
		render: render, run: run, wins: make([]bellui.Window, 0),
	}
}

type funcData struct {
	f    func()
	done chan struct{} // Zero allocation signalling channel
}
