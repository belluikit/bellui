//go:build wasm

package glfw

import (
	"image/color"
	"math"
	"strconv"
	"syscall/js"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/scale"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/glfw-js"
)

// Widgets in elements of a page that is not the app's own (#2129). Each has a
// <canvas>, and with it a window, a focus and pop-ups of its own. They share
// the event loop, the frame, the GPU device and the hidden inputs text is typed
// through. docs/notes/platform.md, "Widgets in a Web Page", has the rules.

var (
	_ driver.Mounter = (*gLDriver)(nil)
	_ driver.Mounted = (*mounted)(nil)
)

// mounted is a widget shown in an element of the page. The page gives its
// width, the widget its height, and the page shows behind it.
type mounted struct {
	w      *window // nil once unmounted
	canvas js.Value

	ownTheme bool     // SetTheme chose the theme, not the page
	unlisten []func() // take the listeners off the page
	drew     bool     // since the last frame ended
	removed  bool     // the page took the canvas out: see pageHolds
	root     js.Value // the document or shadow root watched for that

	standIn   *standIn // in the canvas's place while the page has it out
	standInID int

	pop *popUp // what shows its pop-ups while they don't fit in the canvas
}

// Mount shows content at the end of element.
func (d *gLDriver) Mount(element js.Value, content core.CanvasObject) driver.Mounted {
	m := &mounted{}
	if !element.Truthy() {
		bellui.LogError("Cannot mount a widget: the page has no such element", nil)
		return m
	}
	async.EnsureMain(func() {
		pageInUse()
		doc := js.Global().Get("document")
		m.canvas = doc.Call("createElement", "canvas")
		m.canvas.Get("style").Set("cssText", "display:block;width:100%;height:1px")
		element.Call("appendChild", m.canvas)

		m.w = d.createWindow("", true).(*window)
		m.w.mount = m
		m.w.SetPadded(false)
		m.followPageTheme()
		m.w.SetContent(content)
		m.w.Show()
		d.watchRemoval(m)
	})
	return m
}

func (m *mounted) Window() bellui.Window {
	if m.w == nil {
		return nil
	}
	return m.w
}

func (m *mounted) SetContent(content core.CanvasObject) {
	if m.w != nil {
		m.w.SetContent(content)
	}
}

// SetTheme gives the widget and its pop-ups a theme of their own, or with nil
// the app's again, light or dark as the page is.
func (m *mounted) SetTheme(th bellui.Theme) {
	if m.w == nil {
		return
	}
	async.EnsureMain(func() {
		if m.ownTheme = th != nil; m.ownTheme {
			m.useTheme(th)
		} else {
			m.takePageTheme()
		}
	})
}

// Unmount takes the widget off the page. The app goes on without it.
func (m *mounted) Unmount() {
	if m.w != nil {
		m.w.Close()
	}
}

// leavePage takes a mounted widget's canvas off the page, as its window closes,
// by Unmount or by the app.
func (w *window) leavePage() {
	m := w.mount
	if m == nil {
		return
	}
	if curWindow == w {
		curWindow = nil
	}
	w.dropPopUp()
	m.w = nil
	for _, stop := range m.unlisten {
		stop()
	}
	m.unlisten = nil
	m.takeBack()
	m.canvas.Call("remove")
}

// pageTheme is the app's theme in the variant that suits the page around the
// widget.
type pageTheme struct{ variant bellui.ThemeVariant }

func (p pageTheme) app() bellui.Theme { return bellui.CurrentApp().Settings().Theme() }

func (p pageTheme) Color(n bellui.ThemeColorName, _ bellui.ThemeVariant) color.Color {
	return p.app().Color(n, p.variant)
}
func (p pageTheme) Font(s bellui.TextStyle) bellui.Resource     { return p.app().Font(s) }
func (p pageTheme) Icon(n bellui.ThemeIconName) bellui.Resource { return p.app().Icon(n) }
func (p pageTheme) Size(n bellui.ThemeSizeName) float32         { return p.app().Size(n) }

const (
	lightCaret = "rgb(1, 1, 1)"
	darkCaret  = "rgb(2, 2, 2)"
)

// followPageTheme keeps the widget light or dark as the page is where the
// widget sits. That is the CSS color-scheme in force there, whatever set it:
// the page, an element around the widget, a class, or the reader's system.
//
// The browser says so through light-dark(), in a property a canvas has no use
// for, and tells of a change by ending a transition of it. A page may turn all
// transitions off with !important, so these are !important too.
func (m *mounted) followPageTheme() {
	style := m.canvas.Get("style")
	style.Call("setProperty", "caret-color", "light-dark("+lightCaret+", "+darkCaret+")", "important")
	style.Call("setProperty", "transition", "caret-color 1ms", "important")
	m.takePageTheme()
	m.unlisten = append(m.unlisten, listenTo(m.canvas, "transitionend", func(js.Value) {
		runOnMainAsync(m.takePageTheme)
	}))
}

func (m *mounted) takePageTheme() {
	if m.w == nil || m.ownTheme {
		return
	}
	th := pageTheme{theme.VariantLight}
	if js.Global().Call("getComputedStyle", m.canvas).Get("caretColor").String() == darkCaret {
		th.variant = theme.VariantDark
	}
	if cache.CanvasTheme(m.w.canvas) != bellui.Theme(th) {
		m.useTheme(th)
	}
}

func (m *mounted) useTheme(th bellui.Theme) {
	c := m.w.canvas
	cache.OverrideCanvasTheme(c, th)
	if m.w.view() == nil {
		return // not shown yet: nothing was drawn in another theme
	}
	m.w.RunWithContext(func() {
		for _, o := range c.ObjectTrees() {
			app.ApplyThemeTo(o, c)
		}
		if bp, ok := c.Painter().(gpu.BoundaryPainter); ok {
			bp.InvalidateAllBoundaries()
		}
	})
	c.SetDirty()
}

// inPage reports whether w shows a widget in an element of the page.
func (w *window) inPage() bool { return w.mount != nil }

// useOwnTheme makes the window's theme the one theme.Color and the like answer
// from, until end is called.
func (w *window) useOwnTheme() (end func()) {
	th := cache.CanvasTheme(w.canvas)
	if th == nil {
		return func() {}
	}
	internaltheme.PushRenderingTheme(th)
	return internaltheme.PopRenderingTheme
}

// fitPage gives a mounted widget the width its element has now, and the element
// the height the widget needs at that width, in the frame that is about to be
// painted.
func (w *window) fitPage() {
	c := w.canvas
	if w.mount == nil || c.Content() == nil {
		return
	}
	w.takePageSize()
	needs := c.Content().HeightForWidth(c.contentSize(c.size).Width)
	height := float32(math.Ceil(float64(c.canvasSize(geo.NewSize(0, needs)).Height)))
	if height >= 1 && height != c.size.Height {
		setPixels(w.mount.canvas, "height", height*w.pagePixels())
		w.takePageSize()
	}
}

// shownByPage reports whether the page shows the element w is in. Without that
// there is nothing to paint, and no width to lay out for.
func (w *window) shownByPage() bool {
	if w.mount == nil {
		return true
	}
	width, height := w.viewport.GetSize()
	return width > 0 && height > 0
}

// takePageSize gives the canvas the size its element has now. The browser
// empties a canvas that is given a size, so a paint has to follow.
func (w *window) takePageSize() {
	if !w.viewport.FitCanvas() {
		return
	}
	c := w.canvas
	if s := w.calculatedScale(); s != c.scale {
		c.scale = s
		cache.DeleteTextTexturesFor(c)
		if bp, ok := c.Painter().(gpu.BoundaryPainter); ok {
			bp.InvalidateAllBoundaries()
		}
	}
	w.width, w.height = w.viewport.GetSize()
	c.Resize(w.computeCanvasSize(w.width, w.height))
}

// pagePixels is how many of the page's pixels one of the canvas's units takes.
func (w *window) pagePixels() float32 {
	return w.canvas.Scale() / float32(js.Global().Get("devicePixelRatio").Float())
}

// pageOrigin is where the page shows the canvas's corner, in the page's pixels.
func (w *window) pageOrigin() (x, y float64) {
	if w.mount == nil {
		return 0, 0
	}
	r := w.mount.canvas.Call("getBoundingClientRect")
	return r.Get("left").Float(), r.Get("top").Float()
}

func setPixels(el js.Value, property string, v float32) {
	el.Get("style").Set(property, strconv.FormatFloat(float64(v), 'f', -1, 32)+"px")
}

// listenTo calls f for the events of that name on target, until stop is called.
func listenTo(target js.Value, name string, f func(ev js.Value), options ...any) (stop func()) {
	fn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		f(args[0])
		return nil
	})
	target.Call("addEventListener", append([]any{name, fn}, options...)...)
	return func() {
		target.Call("removeEventListener", append([]any{name, fn}, options...)...)
		fn.Release()
	}
}

// listen is listenTo until the window closes.
func (w *window) listen(target js.Value, name string, f func(ev js.Value), options ...any) {
	stop := listenTo(target, name, f, options...)
	if w.mount != nil { // any other window lives as long as the page
		w.mount.unlisten = append(w.mount.unlisten, stop)
	}
}

// createViewport makes the glfw-js window: on the mounted widget's canvas, or
// on one that fills the page.
func (w *window) createViewport(width, height int) (*glfw.Window, error) {
	if w.mount == nil {
		return glfw.CreateWindow(width, height, w.title, nil, nil)
	}
	// Without these a WebGL canvas covers the page behind it. WebGPU has no use
	// for them.
	glfw.WindowHint(glfw.AlphaBits, 8)
	glfw.WindowHint(glfw.PremultipliedAlpha, glfw.True)
	v, err := glfw.CreateWindowOn(w.mount.canvas)
	glfw.WindowHint(glfw.AlphaBits, 0)
	glfw.WindowHint(glfw.PremultipliedAlpha, glfw.False)
	if err != nil {
		return nil, err
	}
	v.SetTabCallback(w.tabLeaves)
	v.SetWheelCallback(w.usesWheel)
	v.SetOutsideCallback(func() { runOnMainAsync(w.pressedOutside) })
	return v, nil
}

// pageChanged is told that the canvas's element has another size than the
// canvas. The next frame takes it, right before it paints (fitPage). An element
// that was hidden may have missed a change of theme.
func (w *window) pageChanged() {
	if w.mount.w == nil {
		return
	}
	w.mount.takePageTheme()
	w.canvas.SetDirty()
}

// tabLeaves reports whether Tab, or with back Shift+Tab, goes on to what
// follows the canvas on the page. It runs inside the browser's key event, as
// the browser moves its focus right after. The main goroutine waits for
// something meanwhile, so what is read here is not in the middle of a change.
func (w *window) tabLeaves(back bool) bool {
	c := w.canvas
	if c.blockingOverlay() != nil {
		return false // the focus stays in a pop-up
	}
	var mods event.KeyModifier
	if back {
		mods = event.KeyModifierShift
	}
	if !w.tabEscape.TabMoves(c, mods) {
		return false // the widget keeps Tab
	}
	chain := c.FocusChain()
	if len(chain) == 0 {
		return true
	}
	end := chain[len(chain)-1]
	if back {
		end = chain[0]
	}
	return c.Focused() == end
}

// shareSwipes lets a finger scroll the page over the widget, except when
// something under it uses the swipe, as the wheel does. The browser asks at the
// finger's first move, and then keeps to the answer. When it takes the swipe,
// the pointer events end with a pointercancel.
func (w *window) shareSwipes(canvas js.Value) {
	pointer := 0
	var origin geo.Position
	decided, ours := false, false
	at := func(ev js.Value) geo.Position {
		touch := ev.Get("touches").Index(0)
		left, top := w.pageOrigin()
		ratio := js.Global().Get("devicePixelRatio").Float()
		return geo.NewPos(
			scale.ToBelluiCoordinate(w.canvas, int((touch.Get("clientX").Float()-left)*ratio)),
			scale.ToBelluiCoordinate(w.canvas, int((touch.Get("clientY").Float()-top)*ratio)),
		)
	}
	w.listen(canvas, "pointerdown", func(ev js.Value) {
		if ev.Get("isPrimary").Bool() {
			pointer = ev.Get("pointerId").Int()
		}
	})
	active := map[string]any{"passive": false}
	w.listen(canvas, "touchstart", func(ev js.Value) {
		if ev.Get("touches").Length() == 1 {
			origin, decided, ours = at(ev), false, false
		}
	}, active)
	w.listen(canvas, "touchmove", func(ev js.Value) {
		if !decided {
			decided = true
			ours = ev.Get("touches").Length() > 1 || w.usesSwipe(origin, at(ev), pointer)
		}
		if ours && ev.Get("cancelable").Bool() {
			ev.Call("preventDefault")
		}
	}, active)
}

// usesSwipe reports whether a finger that went from one point to the other
// drags or scrolls something of the widget's.
func (w *window) usesSwipe(from, to geo.Position, pointer int) bool {
	// The browser waits for the answer and this is not the main goroutine, so a
	// widget redrawn here waited for the main loop, which hung the app (#2242).
	// Nothing is brought up to date: the finger is on what was drawn last.
	tree.Begin()
	defer tree.End()
	w.ensureTouchHandler() // main may not have come to the first touch yet
	delta := geo.NewDelta(to.X-from.X, to.Y-from.Y)
	return w.touch.DragUsed(from, delta, pointer) || w.scrollsAt(from, delta, event.ScrollSourceTouch)
}

// usesWheel reports whether something under the pointer scrolls with a turn of
// the wheel. Any other turn is the page's. As tabLeaves, it runs inside the
// browser's event.
func (w *window) usesWheel(x, y, xoff, yoff float64) bool {
	pos := geo.NewPos(scale.ToBelluiCoordinate(w.canvas, int(x)), scale.ToBelluiCoordinate(w.canvas, int(y)))
	return w.scrollsAt(pos, wheelDelta(xoff, yoff), event.ScrollSourceMouseWheel)
}

// scrollsAt reports whether something at pos scrolls by delta, or a pop-up is
// open, over which the page keeps still. It scrolls nothing.
func (w *window) scrollsAt(pos geo.Position, delta geo.Delta, source event.ScrollSource) bool {
	if w.canvas.blockingOverlay() != nil {
		return true
	}
	under := w.scrollablesAt(pos)
	ev := &event.ScrollEvent{Scrolled: delta, Source: source}
	ev.AbsolutePosition = pos
	for _, o := range under {
		ev.Position = o.Position
		if s, ok := o.Object.(driver.ScrollAsker); !ok || s.WouldScroll(ev) {
			return true
		}
	}
	return false
}

// pressedOutside is told of a press on the page outside the widget and its
// pop-ups. It does to an open one what a press beside it on the canvas does: a
// menu closes, a dialog stays.
func (w *window) pressedOutside() {
	if w.mount.w != nil {
		tapBeside(w.canvas.blockingOverlay())
	}
}

// tapBeside taps the overlay far from what it shows.
func tapBeside(overlay core.CanvasObject) {
	if t, ok := overlay.(event.Tappable); ok {
		far := geo.NewPos(-1e6, -1e6)
		t.Tapped(&event.PointEvent{Position: far, AbsolutePosition: far})
	}
}

// pageFocused is the keyboard coming to a mounted widget, or going. from is
// glfw.TabDirection at that moment.
func (w *window) pageFocused(focus bool, from int) {
	if w.mount.w == nil {
		return
	}
	w.processFocused(focus)
	if !focus {
		return
	}
	switch from {
	case 1:
		w.canvas.Unfocus()
		w.canvas.FocusNext()
	case -1:
		w.canvas.Unfocus()
		w.canvas.FocusPrevious()
	default:
		if f := w.canvas.Focused(); f != nil {
			handleKeyboard(f) // the hidden input served another canvas meanwhile
		}
	}
}

// page is what the mounted widgets share.
var page struct {
	inUse bool // a widget was mounted, once
}

// pageInUse prepares the page for its first mounted widget.
func pageInUse() {
	if page.inUse {
		return
	}
	page.inUse = true

	ensureTextInput()
	glfw.SetInputStandIn(isTextInput)

	// The app is in the foreground while the page is, wherever on the page the
	// focus is.
	foreground := func(in bool) {
		l := bellui.CurrentApp().Lifecycle().(*app.Lifecycle)
		f := l.OnExitedForeground()
		if in {
			f = l.OnEnteredForeground()
		}
		if f != nil {
			f()
		}
	}
	in := js.Global().Get("document").Call("hasFocus").Bool()
	if in {
		runOnMainAsync(func() { foreground(true) })
	}
	change := func(now bool) func(js.Value) {
		return func(js.Value) {
			runOnMainAsync(func() {
				if in != now {
					in = now
					foreground(now)
				}
			})
		}
	}
	listenTo(js.Global(), "focus", change(true))
	listenTo(js.Global(), "blur", change(false))
}

// ensureTextInput adds the hidden input text is typed through to a page that
// has none: a page made for a Bellui app does, others don't.
func ensureTextInput() {
	if dummyEntry.Truthy() {
		return
	}
	doc := js.Global().Get("document")
	entry := doc.Call("createElement", "input")
	entry.Set("id", "dummyEntry")
	entry.Set("type", "text")
	entry.Set("tabIndex", -1)
	entry.Set("autocomplete", "off")
	entry.Get("style").Set("cssText", "position:fixed;left:0;top:0;width:1px;height:1px;margin:0;padding:0;border:0;opacity:0;pointer-events:none")
	doc.Get("body").Call("appendChild", entry)
	useTextInput(entry)
}

// placeTextInput puts the hidden input over the canvas that is typed into:
// a phone scrolls the page to it, and an input method opens its list there.
func placeTextInput(entry js.Value) {
	if w := glfw.ActiveWindow(); page.inUse && w != nil {
		r := w.GetCanvas().Call("getBoundingClientRect")
		setPixels(entry, "left", float32(r.Get("left").Float()))
		setPixels(entry, "top", float32(r.Get("top").Float()))
	}
}

// isTextInput reports whether el is one of the hidden inputs.
func isTextInput(el js.Value) bool {
	for _, e := range []js.Value{dummyEntry, spareEntry, passwordEntry} {
		if e.Truthy() && e.Equal(el) {
			return true
		}
	}
	return false
}

// hasKeyboard reports whether obj may use the hidden input: not when it is on a
// mounted canvas while the page or another canvas has the keyboard.
func hasKeyboard(obj event.Focusable) bool {
	o, ok := obj.(core.CanvasObject)
	if !page.inUse || !ok {
		return true
	}
	c, ok := bellui.CurrentApp().Driver().CanvasForObject(o).(*glCanvas)
	if !ok {
		return true
	}
	w := c.context.(*window)
	return !w.inPage() || w.viewport == glfw.ActiveWindow()
}

// keyboardToCanvas takes the keyboard from the hidden input back to the canvas
// that is typed into, and reports whether a mounted one is. Taking it from the
// input alone would leave nothing on the page with the focus.
func keyboardToCanvas() bool {
	if !page.inUse {
		return false
	}
	w := glfw.ActiveWindow()
	if w != nil && isTextInput(js.Global().Get("document").Get("activeElement")) {
		focusElement(w.GetCanvas())
	}
	return true
}

// focusElement gives el the keyboard, and leaves the page scrolled as it is.
func focusElement(el js.Value) {
	el.Call("focus", map[string]any{"preventScroll": true})
}

// presented is told that a frame of w was handed to the browser.
func (w *window) presented() {
	if w.mount != nil {
		w.mount.drew = true
	}
}

// endFrame waits for the browser's next frame, once for all the mounted widgets
// that were painted in this one.
func (d *gLDriver) endFrame() {
	drew := false
	for _, w := range d.windows {
		if m := w.(*window).mount; m != nil && m.drew {
			drew, m.drew = true, false
		}
	}
	if drew {
		glfw.WaitFrame()
	}
}
