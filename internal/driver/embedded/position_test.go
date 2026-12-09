package embedded_test

import (
	"image"
	"testing"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/driver/embedded"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	intNoos "github.com/belluikit/bellui/internal/driver/embedded"
	"github.com/belluikit/bellui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A widget put in a window's content is found where it is laid out before a
// frame has walked it: the canvas map does not know it yet, and the driver
// looks in the windows' content (#1880).
func TestNoOSDriver_PositionBeforeFirstFrame(t *testing.T) {
	size := func() geo.Size { return geo.NewSize(300, 200) }
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, make(chan embedded.Event), size)
	// Another window, made first: the driver looks in every window's content.
	d.CreateWindow("Other").SetContent(widget.NewLabel("other"))
	w := d.CreateWindow("Test")
	w.Resize(size())

	play := widget.NewButton("play", nil)
	content := container.NewBorder(nil, play, nil, nil, widget.NewLabel("song"))
	w.SetContent(content)
	require.Nil(t, cache.GetCanvasForObject(play), "the canvas map knew the button before a frame: this test no longer reaches the case")

	// Where layout put it: the content's place plus the button's own.
	want := content.Position().Add(play.Position())
	require.Greater(t, want.Y, float32(100), "the button sits at the bottom of a 200-high window")

	assert.Equal(t, want, d.AbsolutePositionForObject(play))
	pm := d.(bellui.PositionMappingDriver)
	assert.Equal(t, want.Add(geo.NewPos(1, 2)), pm.AbsolutePositionForPoint(play, geo.NewPos(1, 2)))
	back, ok := pm.PositionForAbsolutePoint(play, want.Add(geo.NewPos(3, 4)))
	assert.True(t, ok, "PositionForAbsolutePoint found the button")
	assert.Equal(t, geo.NewPos(3, 4), back)
}
