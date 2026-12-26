package driver_test

import (
	"testing"

	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/test"
	"image/color"
)

// Known positive: the probe must report this one.
func TestV2ProbeKnownDup(t *testing.T) {
	test.NewTempApp(t)
	r := canvas.NewRectangle(color.Black)
	w := test.NewTempWindow(t, container.NewVBox(container.NewHBox(r), container.NewHBox(r)))
	w.Canvas().Capture()
}
