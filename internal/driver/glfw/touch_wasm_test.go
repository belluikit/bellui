//go:build wasm

package glfw

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Safari on iOS follows a tap with mouse events unless its touchend is
// cancelled, and they take the focus from the field just tapped (#1970). A pen
// needs them.
func TestCancelFingerMouseEvents(t *testing.T) {
	doc := js.Global().Get("document")
	canvas := doc.Call("createElement", "canvas")
	doc.Get("body").Call("append", canvas)
	defer canvas.Call("remove")
	(&window{}).cancelFingerMouseEvents(canvas)

	cancelled := func(pointer string, cancelable bool) bool {
		canvas.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointerdown", map[string]any{"pointerType": pointer}))
		end := js.Global().Get("Event").New("touchend", map[string]any{"cancelable": cancelable})
		canvas.Call("dispatchEvent", end)
		return end.Get("defaultPrevented").Bool()
	}
	assert.True(t, cancelled("touch", true))
	assert.False(t, cancelled("pen", true))
	assert.True(t, cancelled("touch", true), "a finger after a pen")
	assert.False(t, cancelled("touch", false))
}
