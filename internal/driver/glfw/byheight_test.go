//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// TestPictureIsAsWideAsItsHeightAsks pins, on the driver's own loop, that a
// picture in a row has the width of its shape, follows the window's height, and
// gets another width when it is replaced, with only its own Refresh (#2161).
func TestPictureIsAsWideAsItsHeightAsks(t *testing.T) {
	if onLoop(t, TestPictureIsAsWideAsItsHeightAsks) {
		return
	}
	picture := func(w, h int) image.Image { return image.NewRGBA(image.Rect(0, 0, w, h)) }
	img := canvas.NewImageFromImage(picture(80, 40))
	img.SetFillMode(canvas.ImageFillContain)
	below := widget.NewLabel("beside it")
	w := createWindow("Picture")
	defer w.Close()
	w.SetPadded(false)
	w.SetContent(container.NewHBox(img, below))
	w.Resize(geo.NewSize(600, 150))
	inLoop(w.window.Show)

	settled := func(want geo.Size, why string) {
		t.Helper()
		over := after(2 * time.Second)
		turnLoop(func() bool { return img.Size() == want || over() })
		assert.Equal(t, want, img.Size(), why)
	}
	settled(geo.NewSize(300, 150), "twice as wide as it is high")
	w.Resize(geo.NewSize(600, 200))
	settled(geo.NewSize(400, 200), "in a higher window")
	inLoop(func() {
		img.SetImage(picture(40, 40))
		img.Refresh()
	})
	settled(geo.NewSize(200, 200), "another shape")
}
