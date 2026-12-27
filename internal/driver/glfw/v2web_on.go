//go:build wasm && v2web

package glfw

import (
	"syscall/js"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/internal/painter/webgpu"

	"github.com/belluikit/glfw-js"
)

// v2web prototype (#2129): a window for each <canvas> the page gives us.
const (
	v2web           = true
	v2InputTabIndex = -1 // the canvas is the page's Tab stop, not the hidden input
)

// V2Frames counts the frames painted per canvas element id.
var V2Frames = map[string]int{}

var v2Dirty bool

// CreateWindowFor makes a window that draws on el and takes its size.
func (d *gLDriver) CreateWindowFor(el js.Value, title string) bellui.Window {
	w := d.createWindow(title, true).(*window)
	w.host = el
	return w
}

// V2Options picks what the measurements compare.
func (d *gLDriver) V2Options(oneFrame, oneDevice bool) {
	glfw.OneFrame, webgpu.ShareGPU = oneFrame, oneDevice
}

// V2DropFrames: see glfw.DropFrames.
func (d *gLDriver) V2DropFrames() { glfw.DropFrames = true }

// V2Counts returns GPU devices made and waits for an animation frame.
func (d *gLDriver) V2Counts() (devices, waits int) { return webgpu.Devices, glfw.Swaps }

func (w *window) v2BeforeCreate() {
	glfw.Host = w.host
	glfw.SharedInput = func(el js.Value) bool {
		for _, e := range []js.Value{dummyEntry, spareEntry, passwordEntry} {
			if e.Truthy() && e.Equal(el) {
				return true
			}
		}
		return false
	}
}

func (w *window) v2Created() {
	if !w.host.Truthy() {
		return
	}
	w.viewport.Outside = func() { runOnMainAsync(w.v2PressedOutside) }
	// Runs inside the browser's key event: leaving can't be decided later.
	w.viewport.TabLeaves = func(back bool) bool {
		f := w.canvas.Focused()
		if t, ok := f.(event.Tabbable); ok && t.AcceptsTab() || w.canvas.Overlays().Top() != nil {
			return false
		}
		chain := w.canvas.FocusChain()
		if len(chain) == 0 {
			return true
		}
		if back {
			return f == chain[0].Focusable
		}
		return f == chain[len(chain)-1].Focusable
	}
}

// v2Focused puts the focus on the first or last widget when Tab brought it
// here, and points the hidden input at the one that has it otherwise.
func (w *window) v2Focused(focused bool) {
	if !w.host.Truthy() || !focused {
		return
	}
	switch glfw.LastTab {
	case 1:
		w.canvas.Unfocus()
		w.canvas.FocusNext()
	case -1:
		w.canvas.Unfocus()
		w.canvas.FocusPrevious()
	default:
		if f := w.canvas.Focused(); f != nil {
			handleKeyboard(f)
		}
	}
}

func (w *window) v2Cursor(name string) bool {
	if !w.host.Truthy() {
		return false
	}
	w.host.Get("style").Set("cursor", name)
	return true
}

func (w *window) v2Origin() (x, y float64) {
	if !w.host.Truthy() {
		return 0, 0
	}
	r := w.host.Call("getBoundingClientRect")
	return r.Get("left").Float(), r.Get("top").Float()
}

func v2Drew(w *window) {
	if w.host.Truthy() {
		V2Frames[w.host.Get("id").String()]++
		v2Dirty = true
	}
}

func v2FrameEnd() {
	if v2Dirty && glfw.OneFrame {
		glfw.NextFrame()
	}
	v2Dirty = false
}

// v2OwnsKeyboard reports whether obj is on the canvas that has the keyboard.
func v2OwnsKeyboard(obj event.Focusable) bool {
	co, ok := obj.(core.CanvasObject)
	if glfw.Active == nil || !ok {
		return true
	}
	c, _ := bellui.CurrentApp().Driver().CanvasForObject(co).(*glCanvas)
	return c == nil || c.context.(*window).viewport == glfw.Active
}

// v2HideKeyboard gives the keyboard back to the canvas: blurring the hidden
// input would leave the page with nothing focused.
func v2HideKeyboard() bool {
	if glfw.Active == nil {
		return false
	}
	if glfw.SharedInput(js.Global().Get("document").Get("activeElement")) {
		glfw.Active.GetCanvas().Call("focus", map[string]any{"preventScroll": true})
	}
	return true
}
