package embedded

import (
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
)

type noosWindow struct {
	c *touchCanvas
	d *noosDriver

	// tabEscape is the Escape-then-Tab way out of a widget that keeps Tab (#357).
	tabEscape intdriver.TabEscape
	// openingSpace keeps a Space out of the field it opened (#1924).
	openingSpace intdriver.OpeningSpace

	title    string
	onClosed func()
}

func (w *noosWindow) Title() string {
	return w.title
}

func (w *noosWindow) SetTitle(s string) {
	w.title = s
}

func (w *noosWindow) FullScreen() bool {
	return true
}

func (w *noosWindow) SetFullScreen(_ bool) {
}

func (w *noosWindow) Resize(s geo.Size) {
	w.c.Resize(s)
}

func (w *noosWindow) RequestFocus() {
	// Make this window the driver's current (focused) one so input and
	// rendering target it, then bring it to the front.
	for i, win := range w.d.wins {
		if win == w {
			w.d.current = i
			w.d.renderWindow(w)
			return
		}
	}
}

func (w *noosWindow) FixedSize() bool {
	return true
}

func (w *noosWindow) SetFixedSize(bool) {}

func (w *noosWindow) CenterOnScreen() {}

func (w *noosWindow) Padded() bool {
	return w.c.Padded()
}

func (w *noosWindow) SetPadded(pad bool) {
	w.c.SetPadded(pad)
}

func (w *noosWindow) SelectableMode() bellui.SelectableMode {
	return w.c.SelectableMode()
}

func (w *noosWindow) SetSelectableMode(mode bellui.SelectableMode) {
	w.c.SetSelectableMode(mode)
}

func (w *noosWindow) Icon() bellui.Resource {
	// TODO implement me
	return nil
}

func (w *noosWindow) SetIcon(bellui.Resource) {
	// TODO implement me
}

func (w *noosWindow) SetMaster() {
	// TODO implement me
}

func (w *noosWindow) MainMenu() *bellui.MainMenu {
	// TODO implement me
	return nil
}

func (w *noosWindow) SetMainMenu(menu *bellui.MainMenu) {
	// TODO implement me
}

func (w *noosWindow) SetOnClosed(f func()) {
	w.onClosed = f
}

// SetCloseIntercept does nothing: an intercept runs when the user asks to
// close a window, and an embedded window has no control for that.
func (w *noosWindow) SetCloseIntercept(func()) {}

func (w *noosWindow) SetOnDropped(func(geo.Position, []bellui.URI)) {}

func (w *noosWindow) Show() {
	w.d.renderWindow(w)
}

func (w *noosWindow) Hide() {}

func (w *noosWindow) Close() {
	wasCurrent, ok := w.d.removeWindow(w)
	if !ok {
		return // closed already
	}

	w.c.CancelPendingTap() // its timer would tap a widget of a closed window (#310)
	w.d.cancelTouches(w)
	if wasCurrent {
		w.d.coast.Stop()
	}

	if w.onClosed != nil {
		w.onClosed()
	}
	cache.CleanCanvas(w.c)
	if wasCurrent {
		w.d.renderCurrent() // nothing in it changed, so nothing else asks for it
	}
}

func (w *noosWindow) ShowAndRun() {
	w.Show()
	w.d.Run()
}

func (w *noosWindow) Content() core.CanvasObject {
	return w.c.Content()
}

func (w *noosWindow) SetContent(object core.CanvasObject) {
	w.c.SetContent(object)
}

func (w *noosWindow) Canvas() core.Canvas {
	return w.c
}

func (w *noosWindow) Clipboard() bellui.Clipboard {
	// TODO implement me
	return nil
}

func newWindow(d *noosDriver) bellui.Window {
	c := newTouchCanvas()
	c.Busy = func() time.Duration { return d.busy }
	// Not waited for: a timer may go off once the loop has ended.
	c.DoOnEvents = func(f func()) { d.DoFromGoroutine(f, false) }
	w := &noosWindow{c: c, d: d}
	c.current = func() bool { return d.current < len(d.wins) && d.wins[d.current] == w }
	return w
}
