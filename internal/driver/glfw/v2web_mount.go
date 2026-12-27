//go:build wasm && v2web

package glfw

import (
	"image/color"
	"math"
	"syscall/js"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/app"
	"github.com/belluikit/bellui/internal/cache"
	internaltheme "github.com/belluikit/bellui/internal/theme"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/theme"
)

// Mounted is a widget shown in an element of the page. The page gives the
// width, the widget the height, and the page shows behind it.
type Mounted struct {
	w     *window
	el    js.Value
	theme bellui.Theme
	own   bool // SetTheme chose it, not the page
	drop  func()
}

// pageTheme is the app's theme in the variant the page shows its widgets in.
type pageTheme struct{ variant bellui.ThemeVariant }

func (p pageTheme) app() bellui.Theme { return bellui.CurrentApp().Settings().Theme() }

func (p pageTheme) Color(n bellui.ThemeColorName, _ bellui.ThemeVariant) color.Color {
	return p.app().Color(n, p.variant)
}
func (p pageTheme) Font(s bellui.TextStyle) bellui.Resource     { return p.app().Font(s) }
func (p pageTheme) Icon(n bellui.ThemeIconName) bellui.Resource { return p.app().Icon(n) }
func (p pageTheme) Size(n bellui.ThemeSizeName) float32         { return p.app().Size(n) }

// followPage tracks color-scheme where the widget is. The browser resolves
// light-dark() from it, whatever set it: the page, a parent element, a class,
// or the reader's system. The transition is how it tells of a change.
func (m *Mounted) followPage() {
	st := m.el.Get("style")
	st.Set("caretColor", "light-dark(rgb(1, 1, 1), rgb(2, 2, 2))")
	st.Set("transition", "caret-color 1ms")
	m.takePageTheme()
	changed := js.FuncOf(func(js.Value, []js.Value) any {
		runOnMainAsync(m.takePageTheme)
		return nil
	})
	m.el.Call("addEventListener", "transitionend", changed)
	m.drop = func() {
		m.el.Call("removeEventListener", "transitionend", changed)
		changed.Release()
	}
}

func (m *Mounted) takePageTheme() {
	if m.w == nil || m.own {
		return
	}
	v := theme.VariantLight
	if js.Global().Call("getComputedStyle", m.el).Get("caretColor").String() == "rgb(2, 2, 2)" {
		v = theme.VariantDark
	}
	if th := (pageTheme{v}); m.theme != bellui.Theme(th) {
		m.use(th)
	}
}

// Mount shows content in el. Call it on the main goroutine, at any time.
func (d *gLDriver) Mount(el js.Value, content core.CanvasObject) *Mounted {
	c := js.Global().Get("document").Call("createElement", "canvas")
	c.Get("style").Set("cssText", "display:block;width:100%;height:1px")
	c.Set("id", el.Get("id").String()+"-bellui")
	el.Call("appendChild", c)
	w := d.CreateWindowFor(c, "").(*window)
	m := &Mounted{w: w, el: c}
	w.mount = m
	w.SetPadded(false)
	m.followPage()
	w.SetContent(content)
	w.Show()
	return m
}

// SetContent shows another widget in its place.
func (m *Mounted) SetContent(o core.CanvasObject) {
	if m.w != nil {
		m.w.SetContent(o)
	}
}

// SetTheme gives the widget and its pop-ups a theme of their own; nil goes back
// to the app's, light or dark as the page is.
func (m *Mounted) SetTheme(th bellui.Theme) {
	if m.w == nil {
		return
	}
	if m.own = th != nil; !m.own {
		m.takePageTheme()
		return
	}
	m.use(th)
}

func (m *Mounted) use(th bellui.Theme) {
	m.theme = th
	c := m.w.canvas
	cache.OverrideCanvasTheme(c, th)
	defer m.w.v2UseTheme()()
	app.ApplyThemeTo(c.Content(), c)
	for _, o := range c.Overlays().List() {
		app.ApplyThemeTo(o, c)
	}
	c.SetDirty()
}

// Unmount takes the widget off the page. The app goes on, and may mount again.
func (m *Mounted) Unmount() {
	if m.w == nil {
		return
	}
	m.drop()
	m.w.v2DropPopUp()
	m.w.Close()
	tree.DropCanvas(m.w.canvas)
	m.el.Call("remove")
	m.w = nil
}

// Window is what works underneath, for the probe.
func (m *Mounted) Window() bellui.Window { return m.w }

func (w *window) v2Mounted() bool { return w.mount != nil }

// v2UseTheme makes the canvas's theme the one theme.Color answers from.
func (w *window) v2UseTheme() func() {
	if w.mount == nil || w.mount.theme == nil {
		return func() {}
	}
	internaltheme.PushRenderingTheme(w.mount.theme)
	return internaltheme.PopRenderingTheme
}

// v2FitHeight makes the element as tall as its content at the width the page
// gives, in the frame that is about to be painted.
func (w *window) v2FitHeight() bool {
	c := w.canvas
	if w.mount == nil || c.Content() == nil {
		return false
	}
	changed := w.v2TakeSize() // the page may have a new width for us
	if c.size.Width <= 1 {
		return changed // not shown by the page now
	}
	h := float32(math.Ceil(float64(core.HeightAt(c.Content(), c.size.Width))))
	if h < 1 || h == c.size.Height {
		return changed
	}
	w.host.Get("style").Set("height", js.Global().Get("String").Invoke(float64(h*c.v2CSS())).String()+"px")
	w.v2TakeSize()
	return true
}

func (w *window) v2TakeSize() bool {
	if !w.viewport.Fit() {
		return false
	}
	x, y := w.viewport.GetSize()
	w.canvas.Resize(w.computeCanvasSize(x, y))
	w.width, w.height = x, y
	return true
}
