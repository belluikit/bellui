//go:build !no_glfw && !ci && !mobile && flakey && !wasm

package glfw

import (
	"testing"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
)

func TestGlCanvas_Resize(t *testing.T) {
	if onLoop(t, TestGlCanvas_Resize) {
		return
	}
	w := createWindow("Test")
	w.SetPadded(false)

	content := widget.NewLabel("Content")
	w.SetContent(content)
	ensureCanvasSize(t, w, geo.NewSize(69, 36))

	size := geo.NewSize(200, 100)
	inLoop(func() {
		assert.NotEqual(t, size, content.Size())
	})

	w.Resize(size)
	ensureCanvasSize(t, w, size)

	inLoop(func() {
		assert.Equal(t, size, content.Size())
	})
}
