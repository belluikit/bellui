//go:build wasm

package glfw

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A page served over plain http has no navigator.clipboard. Copy, Cut and
// Paste must not stop the app there (#1983).
func TestClipboard_NoClipboardAPI(t *testing.T) {
	nav := js.Global().Get("navigator")
	js.Global().Get("Object").Call("defineProperty", nav, "clipboard", map[string]any{"value": js.Undefined(), "configurable": true})
	t.Cleanup(func() { js.Global().Get("Reflect").Call("deleteProperty", nav, "clipboard") })
	assert.True(t, nav.Get("clipboard").IsUndefined())

	c := clipboard{}
	assert.NotPanics(t, func() { c.SetContent("hello") })
	assert.NotPanics(t, func() { assert.Empty(t, c.Content()) })
}
