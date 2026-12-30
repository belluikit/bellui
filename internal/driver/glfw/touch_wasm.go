//go:build wasm

package glfw

import (
	"syscall/js"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/scale"
)

// installTouchInput feeds finger contacts on the canvas into the shared touch
// gesture handler (touch.go), so drags, flick scrolling, long-press and
// double-tap work in phone and tablet browsers (#378). glfw-js has no touch
// support: until now only the mouse click a browser synthesises after a tap
// reached the app, and every drag went to the browser, which scrolled or
// zoomed the page instead.
//
// It uses Pointer Events and handles only pointerType "touch"; mouse and pen
// keep arriving through glfw-js's mouse callbacks. Cancelling pointerdown
// suppresses the browser's compatibility mouse events, so a tap is delivered
// once, by the touch handler; Safari needs cancelFingerMouseEvents as well.
// touch-action: none stops the browser panning and
// zooming the page, which also stops the address bar toggling (and resizing
// the canvas) when the user swipes inside the app. A widget mounted in a page
// shares the swipes with it instead (shareSwipes).
func installTouchInput(w *window) {
	w.listenForTouches(w.viewport.GetCanvas())
}

// listenForTouches returns what cancels the contacts on canvas, for when it goes.
func (w *window) listenForTouches(canvas js.Value) (cancel func()) {
	style := canvas.Get("style")
	if w.inPage() {
		style.Call("setProperty", "touch-action", "pan-x pan-y")
		w.shareSwipes(canvas)
	} else {
		style.Call("setProperty", "touch-action", "none")
	}
	// An inline canvas leaves a descender gap below it, which made the page a
	// few pixels taller than the viewport and therefore scrollable.
	style.Call("setProperty", "display", "block")

	w.cancelFingerMouseEvents(canvas)

	down := map[int]bool{}
	listen := func(name string, phase touchPhase) {
		w.listen(canvas, name, func(ev js.Value) {
			if ev.Get("pointerType").String() != "touch" {
				return
			}
			if ev.Get("cancelable").Bool() {
				ev.Call("preventDefault")
			}
			id := ev.Get("pointerId").Int()
			switch phase {
			case touchBegin:
				down[id] = true
				// Keep receiving this contact's moves and its end even when the
				// finger leaves the canvas.
				canvas.Call("setPointerCapture", id)
			case touchEnd, touchCancel:
				delete(down, id)
			}
			dpr := js.Global().Get("devicePixelRatio").Float()
			left, top := w.pageOrigin()
			x := (ev.Get("clientX").Float() - left) * dpr // same space as glfw-js's mouse positions
			y := (ev.Get("clientY").Float() - top) * dpr
			at := domEventTime(ev)
			runOnMainAsync(func() {
				pos := geo.NewPos(
					scale.ToBelluiCoordinate(w.canvas, int(w.scaleInput(x))),
					scale.ToBelluiCoordinate(w.canvas, int(w.scaleInput(y))),
				)
				w.ensureTouchHandler()
				w.touch.WithEventTime(at, func() { w.handleTouch(id, phase, pos) })
			})
		}, map[string]any{"passive": false})
	}
	listen("pointerdown", touchBegin)
	listen("pointermove", touchMove)
	listen("pointerup", touchEnd)
	listen("pointercancel", touchCancel)
	return func() {
		for id := range down {
			w.handleTouch(id, touchCancel, geo.Position{})
		}
	}
}

// cancelFingerMouseEvents cancels a finger's touchend. Safari on iOS sends the
// compatibility mouse events even when pointerdown was cancelled (#1970). Their
// press lands where the mouse last was, and takes the focus from the field just
// tapped. A pen's touchend is left alone: those mouse events are how its taps
// reach the app.
func (w *window) cancelFingerMouseEvents(canvas js.Value) {
	finger := false
	w.listen(canvas, "pointerdown", func(ev js.Value) {
		finger = ev.Get("pointerType").String() == "touch"
	})
	w.listen(canvas, "touchend", func(ev js.Value) {
		if finger && ev.Get("cancelable").Bool() {
			ev.Call("preventDefault")
		}
	}, map[string]any{"passive": false})
}
