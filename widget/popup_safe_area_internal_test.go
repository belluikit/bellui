package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// popUpBox is where the pop-up's background is drawn: its top, its bottom
// and its height.
func popUpBox(t *testing.T, p *PopUp) (top, bottom, height float32) {
	t.Helper()
	r := test.TempWidgetRenderer(t, p).(*popUpRenderer)
	top, height = r.background.Position().Y, r.background.Size().Height
	return top, top + height, height
}

// A pop-up that does not fit below where it was opened moves up until its
// bottom meets the interactive area's, not the window's: on a phone the
// window's bottom is under the gesture bar (#2003).
func TestPopUp_KeepsInsideTheInteractiveArea(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 800))
	c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 48}

	pop := NewPopUp(NewLabel("picker"), c)
	pop.Resize(geo.NewSize(300, 300))
	pop.ShowAtPosition(geo.NewPos(50, 600)) // its bottom would be at 900
	defer pop.Hide()
	_, bottom, _ := popUpBox(t, pop)
	assert.Equal(t, float32(800-48), bottom, "the pop-up's bottom is on the gesture bar's top")

	pop.Move(geo.NewPos(50, 10))
	top, _, _ := popUpBox(t, pop)
	assert.Equal(t, float32(24), top, "the pop-up's top is under the status bar")

	pop.Resize(geo.NewSize(300, 900))
	top, bottom, height := popUpBox(t, pop)
	assert.Equal(t, float32(800-24-48), height, "a pop-up taller than the area is cut to it")
	assert.Equal(t, float32(24), top)
	assert.Equal(t, float32(800-48), bottom)
}

// An on-screen keyboard, which a phone canvas reports as a taller bottom
// inset, moves a pop-up up and lets it back down when it closes, as it does a
// dialog (#654, #2003).
func TestPopUp_FollowsTheInteractiveArea(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 800))
	c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 48}

	pop := NewPopUp(NewLabel("completion"), c)
	pop.Resize(geo.NewSize(300, 200))
	pop.ShowAtPosition(geo.NewPos(50, 500))
	defer pop.Hide()
	top, _, _ := popUpBox(t, pop)
	assert.Equal(t, float32(500), top, "without a keyboard the pop-up is where it was put")

	c.bottom = 48 + 300 // the keyboard opens
	pop.Refresh()       // what the mobile canvas does when an inset changes
	_, bottom, _ := popUpBox(t, pop)
	assert.Equal(t, float32(800-348), bottom, "the pop-up moved above the keyboard")

	c.bottom = 48 // the keyboard closes
	pop.Refresh()
	top, _, _ = popUpBox(t, pop)
	assert.Equal(t, float32(500), top, "the pop-up went back to where it was put")
}

// A surface its host places against the canvas's edges, as a bottom sheet
// is, stays there: it is kept on the canvas, not inside the area.
func TestPopUp_EdgeToEdgeKeepsToTheCanvas(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 800))
	c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 48}

	sheet := NewBottomSheet(NewLabel("sheet"))
	sheet.ShowOn(c)
	defer sheet.Hide()
	_, bottom, _ := popUpBox(t, sheet.popUp)
	assert.Equal(t, float32(800), bottom, "the sheet rests on the canvas's bottom edge")
}

// A standard drawer and a bottom sheet slide in from beyond the edge they
// rest against. Their layout leaves the position to them, as a modal
// pop-up's does: clamped onto the canvas, an end-side drawer and a sheet sat
// at their resting place for the whole slide, and inside the interactive area
// a start-side drawer would too (#2003).
func TestPopUp_EdgeToEdgeSlidesFromBeyondTheEdge(t *testing.T) {
	a := test.NewTempApp(t)
	drv := &carouselAnimDriver{Driver: a.Driver()}
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 800))
	c := w.Canvas()

	bg := func(p *PopUp) (geo.Position, geo.Size) {
		r := test.TempWidgetRenderer(t, p).(*popUpRenderer)
		return r.background.Position(), r.background.Size()
	}
	for _, side := range []DrawerSide{DrawerSideStart, DrawerSideEnd} {
		d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "Home", Icon: theme.HomeIcon()}}, nil)
		d.side = side
		d.modal = false
		d.ShowOn(c)
		require.NotNil(t, d.slide, "side %v slides in", side)
		d.slide.Tick(0)
		pos, size := bg(d.popUp)
		rest := float32(0)
		if side == DrawerSideStart {
			assert.Equal(t, -size.Width, pos.X, "the start-side drawer starts beyond the left edge")
		} else {
			assert.Equal(t, float32(400), pos.X, "the end-side drawer starts beyond the right edge")
			rest = 400 - size.Width
		}
		d.slide.Tick(1)
		pos, _ = bg(d.popUp)
		assert.Equal(t, rest, pos.X, "side %v rests against its edge", side)
		d.hideNow()
	}

	sheet := NewBottomSheet(NewLabel("sheet"))
	sheet.ShowOn(c)
	defer sheet.Hide()
	require.NotEmpty(t, drv.started)
	slide := drv.started[len(drv.started)-1]
	slide.Tick(0)
	pos, _ := bg(sheet.popUp)
	assert.Equal(t, float32(800), pos.Y, "the sheet starts below the bottom edge")
	slide.Tick(1)
	pos, size := bg(sheet.popUp)
	assert.Equal(t, float32(800), pos.Y+size.Height, "the sheet rests on the bottom edge")
}
