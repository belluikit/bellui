//go:build wasm && v2web

package glfw

import (
	"math"
	"syscall/js"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/app"
	"github.com/belluikit/bellui/internal/cache"
	internaltheme "github.com/belluikit/bellui/internal/theme"
	"github.com/belluikit/bellui/internal/tree"
)

// Mounted is a widget shown in an element of the page. The page gives the
// width, the widget the height, and the page shows behind it.
type Mounted struct {
	w     *window
	el    js.Value
	theme bellui.Theme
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

// SetTheme gives the widget and its pop-ups a theme of their own, nil the app's.
func (m *Mounted) SetTheme(th bellui.Theme) {
	if m.w == nil {
		return
	}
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
