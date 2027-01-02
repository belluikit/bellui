//go:build !no_glfw && !ci && !mobile && !wasm

// (!ci, like window_test.go: it reads back what a real window painted.)

package glfw

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/widget"
)

// silentBox is shown once on is set, and reports nothing.
type silentBox struct {
	widget.BaseWidget
	on bool
}

func (b *silentBox) Visible() bool { return b.on }

func (b *silentBox) CreateRenderer() core.WidgetRenderer {
	r := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
	r.SetMinSize(geo.NewSize(40, 30))
	return widget.NewSimpleRenderer(r)
}

// The partial-repaint check sees what a frame left out, though the next frame
// would draw it (#648), and finds nothing in a frame that is right. Named for
// the CI step that runs the real-window tests.
func TestWindowedSurfaceCapture_PartialVerifySeesAOneFrameMiss(t *testing.T) {
	if !build.PartialRepaint {
		t.Skip("partial repaint is off")
	}
	if onLoop(t, TestWindowedSurfaceCapture_PartialVerifySeesAOneFrameMiss) {
		return
	}
	w := createWindow("partial verify")
	windowOrSkip(t, w)
	defer w.Close()
	status := widget.NewLabel("waiting")
	box := &silentBox{}
	box.ExtendBaseWidget(box)
	// The content keeps its size when the box shows. On Linux the window can still be
	// at its smallest here, and one that grew would repaint in full, with no fault in it.
	room := canvas.NewRectangle(color.Transparent)
	room.SetMinSize(geo.NewSize(180, 130))
	w.SetContent(container.NewStack(room, container.NewBorder(status, nil, nil, nil, container.NewCenter(box))))
	inLoop(func() { w.window.Show() })
	w.Resize(geo.NewSize(200, 150))
	ensureCanvasSizeOrSkip(t, w, geo.NewSize(200, 150))
	repaintWindow(w)
	repaintWindow(w)
	captureOrSkip(t, w)
	repaintWindow(w)

	inLoop(func() {
		was := verifier
		verifier = &partialVerifier{enabled: true, every: 1}
		defer func() { verifier = was }()
		paint := func() {
			w.RunWithContext(func() { w.window.driver.repaintWindow(w.window) })
		}

		status.SetText("right")
		paint()
		assert.Equal(t, 1, verifier.checks, "the frame was compared")
		assert.Zero(t, verifier.failures, "and it was right")

		box.on = true
		status.SetText("wrong")
		paint()
		assert.Equal(t, 2, verifier.checks, "the frame was compared")
		assert.Equal(t, 1, verifier.failures, "the box was left out")

		status.SetText("right again")
		paint()
		assert.Equal(t, 3, verifier.checks, "the frame was compared")
		assert.Equal(t, 1, verifier.failures, "a check puts right what it found")
	})
}
