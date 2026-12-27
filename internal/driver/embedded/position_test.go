package embedded_test

import (
	"image"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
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

// appOn is the running app with d as its driver, for code that asks
// bellui.CurrentApp().Driver(), as widgets do.
type appOn struct {
	bellui.App
	d bellui.Driver
}

func (a appOn) Driver() bellui.Driver { return a.d }

// A pop-up shown relative to a widget put in a window's content in the same
// turn is placed against that widget, as it is once a frame has drawn it,
// not at the bare offset (#1880).
func TestNoOSDriver_PopUpRelativeBeforeFirstFrame(t *testing.T) {
	size := func() geo.Size { return geo.NewSize(300, 200) }
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, make(chan embedded.Event), size)
	prev := bellui.CurrentApp()
	bellui.SetCurrentApp(appOn{App: prev, d: d})
	t.Cleanup(func() { bellui.SetCurrentApp(prev) })
	w := d.CreateWindow("Test")
	w.Resize(size())

	play := widget.NewButton("play", nil)
	w.SetContent(container.NewBorder(nil, play, nil, nil, widget.NewLabel("song")))
	require.Nil(t, cache.GetCanvasForObject(play), "the canvas map knew the button before a frame: this test no longer reaches the case")

	rel := geo.NewPos(0, -40)
	pop := widget.NewPopUp(widget.NewLabel("menu"), w.Canvas())
	pop.ShowAtRelativePosition(rel, play)
	before := pop.Content.Position()
	pop.Hide()

	// As a frame leaves it: the map gives the button its canvas.
	cache.SetCanvasForObject(play, w.Canvas(), nil)
	pop.ShowAtRelativePosition(rel, play)
	after := pop.Content.Position()
	pop.Hide()

	require.Greater(t, after.Y, float32(100), "the pop-up sits 40 above a button at the bottom of a 200-high window")
	assert.Equal(t, after, before, "pop-up placed before the first frame")
}
