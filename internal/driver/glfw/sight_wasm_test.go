//go:build wasm

package glfw

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A window in a browser tab that is not shown can't be seen (#2165).
func TestOnScreen_PageHidden(t *testing.T) {
	doc := js.Global().Get("document")
	set := func(hidden bool) {
		js.Global().Get("Object").Call("defineProperty", doc, "hidden",
			map[string]any{"value": hidden, "configurable": true})
	}
	defer js.Global().Get("Reflect").Call("deleteProperty", doc, "hidden")

	w := &window{visible: true}
	set(false)
	assert.True(t, w.onScreen())
	set(true)
	assert.False(t, w.onScreen(), "the tab is not shown")
	set(false)
	w.visible = false
	assert.False(t, w.onScreen(), "not shown itself")
}
