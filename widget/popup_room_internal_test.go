package widget

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
)

// pageCanvas is a small canvas on a page that its pop-ups may use all of, as
// the web driver's is (#2129). move puts it elsewhere on the page.
type pageCanvas struct {
	core.Canvas
	room *geo.Rectangle
}

func (c pageCanvas) PopUpRoom() geo.Rectangle                  { return *c.room }
func (c pageCanvas) InteractiveArea() (geo.Position, geo.Size) { return c.room.Pos, c.room.Size }

func (c pageCanvas) move(by geo.Position) {
	c.room.Pos = c.room.Pos.Subtract(by)
	for _, o := range c.Overlays().List() {
		o.Refresh()
	}
}

// newPageCanvas is 200 by 40 at 300,500 on a page of 1000 by 800.
func newPageCanvas(t *testing.T) pageCanvas {
	t.Helper()
	test.NewTempApp(t)
	w := test.NewTempWindow(t, canvas.NewRectangle(nil))
	w.SetPadded(false)
	w.Resize(geo.NewSize(200, 40))
	return pageCanvas{w.Canvas(), &geo.Rectangle{Pos: geo.NewPos(-300, -500), Size: geo.NewSize(1000, 800)}}
}

// onPage is where the top pop-up is drawn on the page.
func (c pageCanvas) onPage(t *testing.T) (pos geo.Position, size geo.Size) {
	t.Helper()
	p, ok := c.Overlays().Top().(*PopUp)
	require.True(t, ok)
	at := popUpDrawn(p)
	return at.Pos.Subtract(c.room.Pos), at.Size
}

// showSnackbar and showToast put away what they show when the test ends: its
// timer would close it in the middle of a later test.
func showSnackbar(t *testing.T, c core.Canvas) {
	s := NewSnackbar("Deleted", "", nil)
	s.ShowOn(c)
	t.Cleanup(s.Hide)
}

func showToast(t *testing.T, c core.Canvas) {
	t.Cleanup(ShowToast("Saved", c).Dismiss)
}

func TestPopUps_UseThePageAroundTheirCanvas(t *testing.T) {
	bottom := func(t *testing.T, pos geo.Position, size geo.Size) {
		assert.Equal(t, float32(800), pos.Y+size.Height, "against the bottom edge")
		assert.InDelta(t, 500, pos.X+size.Width/2, 4, "in the middle")
	}
	nearBottom := func(t *testing.T, pos geo.Position, size geo.Size) {
		assert.Less(t, pos.Y+size.Height, float32(800))
		assert.Greater(t, pos.Y+size.Height, float32(760))
		assert.InDelta(t, 500, pos.X+size.Width/2, 4, "in the middle")
	}
	label := func() core.CanvasObject { return NewLabel("inside") }
	for name, tt := range map[string]struct {
		open func(t *testing.T, c pageCanvas)
		is   func(t *testing.T, pos geo.Position, size geo.Size)
	}{
		"dialog": {func(_ *testing.T, c pageCanvas) { ShowModalPopUp(label(), c) }, func(t *testing.T, pos geo.Position, size geo.Size) {
			assert.InDelta(t, 500, pos.X+size.Width/2, 8)
			assert.InDelta(t, 400, pos.Y+size.Height/2, 8)
		}},
		"bottom sheet":       {func(_ *testing.T, c pageCanvas) { NewBottomSheet(label()).ShowInPlace(c) }, bottom},
		"modal bottom sheet": {func(_ *testing.T, c pageCanvas) { s := NewBottomSheet(label()); s.modal = true; s.ShowInPlace(c) }, bottom},
		"side sheet": {func(_ *testing.T, c pageCanvas) { NewSideSheet(label()).ShowInPlace(c) }, func(t *testing.T, pos geo.Position, size geo.Size) {
			assert.Equal(t, geo.NewPos(600, 0), pos)
			assert.Equal(t, geo.NewSize(400, 800), size)
		}},
		"drawer": {func(_ *testing.T, c pageCanvas) {
			d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "First"}}, nil)
			d.modal = true
			d.ShowInPlace(c)
		}, func(t *testing.T, pos geo.Position, size geo.Size) {
			assert.Equal(t, geo.Position{}, pos)
			assert.Equal(t, geo.NewSize(360, 800), size)
		}},
		"toast":    {func(t *testing.T, c pageCanvas) { showToast(t, c) }, nearBottom},
		"snackbar": {func(t *testing.T, c pageCanvas) { showSnackbar(t, c) }, nearBottom},
	} {
		t.Run(name, func(t *testing.T) {
			c := newPageCanvas(t)
			tt.open(t, c)
			pos, size := c.onPage(t)
			tt.is(t, pos, size)

			c.move(geo.NewPos(-40, -120)) // the page scrolled
			pos, size = c.onPage(t)
			tt.is(t, pos, size)

			assert.True(t, c.Overlays().Top().(*PopUp).PlacedOnCanvas(), "the driver re-places it as the page moves")
		})
	}
}

func TestPopUp_ScrimCoversThePage(t *testing.T) {
	c := newPageCanvas(t)
	p := NewModalPopUp(NewLabel("inside"), c)
	p.Show()
	under := test.WidgetRenderer(p).(*modalPopUpRenderer).underlay
	assert.Equal(t, *c.room, geo.Rectangle{Pos: under.Position(), Size: under.Size()})

	d := NewNavigationDrawer([]*NavigationDrawerItem{{Label: "First"}}, nil)
	d.modal, d.top = true, 60
	d.ShowInPlace(c)
	assert.True(t, d.popUp.PassesInputThroughAt(geo.NewPos(0, -500+59)), "above the drawer's top")
	assert.False(t, d.popUp.PassesInputThroughAt(geo.NewPos(0, -500+61)))
	assert.False(t, p.PassesInputThroughAt(geo.NewPos(0, -400)), "a dialog covers all of the page")
}

func TestPopUp_MenuIsNotPlacedOnItsCanvas(t *testing.T) {
	c := newPageCanvas(t)
	assert.False(t, NewPopUp(NewLabel("inside"), c).PlacedOnCanvas())
}

// oneColorTheme draws everything in one colour.
type oneColorTheme struct {
	bellui.Theme
	c color.Color
}

func (o oneColorTheme) Color(bellui.ThemeColorName, bellui.ThemeVariant) color.Color { return o.c }

// A web page can be light while the app is dark, so a canvas has a theme of its
// own, and what opens on it takes that one.
func TestPopUps_TakeTheThemeOfTheirCanvas(t *testing.T) {
	red := color.NRGBA{R: 200, A: 255}
	for name, open := range map[string]func(t *testing.T, c core.Canvas){
		"bottom sheet": func(_ *testing.T, c core.Canvas) { NewBottomSheet(NewLabel("inside")).ShowInPlace(c) },
		"side sheet":   func(_ *testing.T, c core.Canvas) { NewSideSheet(NewLabel("inside")).ShowInPlace(c) },
		"drawer": func(_ *testing.T, c core.Canvas) {
			NewNavigationDrawer([]*NavigationDrawerItem{{Label: "First"}}, nil).ShowInPlace(c)
		},
		"snackbar":    showSnackbar,
		"date picker": func(_ *testing.T, c core.Canvas) { showPickerPopUp(NewLabel("inside"), bellui.DirectionAuto, c) },
	} {
		t.Run(name, func(t *testing.T) {
			c := newPageCanvas(t).Canvas
			cache.OverrideCanvasTheme(c, oneColorTheme{test.Theme(), red})
			t.Cleanup(func() { cache.OverrideCanvasTheme(c, nil) })
			open(t, c)
			found := 0
			for _, o := range test.LaidOutObjects(c.Overlays().Top()) {
				if r, ok := o.(*canvas.Rectangle); ok && r.Visible() && r.FillColor() != nil && r.FillColor() != color.Transparent {
					if _, _, _, a := r.FillColor().RGBA(); a == 0xffff {
						assert.Equal(t, color.Color(red), r.FillColor())
						found++
					}
				}
			}
			assert.NotZero(t, found, "a background")
		})
	}
}
