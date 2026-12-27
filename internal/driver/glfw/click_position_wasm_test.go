//go:build wasm

package glfw

import (
	"image/color"
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/glfw-js"
)

// Clicks that waited for a busy app press what was under the pointer when they
// happened, not what it is over by the time they are handled (#2105). The events
// go through glfw-js's own listeners, on a real window.
func TestBrowser_WaitingClicksKeepTheirPlace(t *testing.T) {
	require.NoError(t, glfw.Init(nil))
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	view, err := glfw.CreateWindow(200, 200, "", nil, nil)
	require.NoError(t, err)
	t.Cleanup(func() { view.GetCanvas().Call("remove") })

	left, right := &pressLog{Rectangle: canvas.NewRectangle(color.White)}, &pressLog{Rectangle: canvas.NewRectangle(color.Black)}
	w := keyWindow()
	w.driver = &gLDriver{}
	w.viewport = view
	w.canvas.SetContent(container.NewGridWithColumns(2, left, right))
	w.canvas.Resize(geo.NewSquareSize(200))
	view.SetCursorPosCallback(w.mouseMoved)
	view.SetMouseButtonCallback(w.mouseClicked)

	send := func(name string, x int) {
		js.Global().Get("document").Call("dispatchEvent", js.Global().Get("MouseEvent").New(name,
			map[string]any{"clientX": x, "clientY": 100, "bubbles": true}))
	}
	for _, x := range []int{50, 150, 50, 150, 150} {
		send("mousemove", x)
		send("mousedown", x)
		send("mouseup", x)
	}
	assert.Empty(t, left.got, "handled before the app was free")

	runQueue(t) // the app gets to them now
	runOnMain(func() {})
	assert.Equal(t, []string{"tap", "tap"}, left.got)
	assert.Equal(t, []string{"tap", "tap", "tap"}, right.got)
}
