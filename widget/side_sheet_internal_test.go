package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// slidingSideSheet shows a side sheet on a driver that only records its
// animations, so a test can run the frames of a slide itself.
func slidingSideSheet(t *testing.T) (*SideSheet, *carouselAnimDriver, bellui.Window) {
	t.Helper()
	a := test.NewTempApp(t)
	drv := &carouselAnimDriver{Driver: a.Driver()}
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(1000, 800))

	sheet := NewSideSheet(NewLabel("Details"))
	sheet.ShowOn(w.Canvas())
	require.NotNil(t, sheet.slide)
	return sheet, drv, w
}

// A sheet hidden while it slides in ends its slide. The next frame used to
// panic, as it moved a pop-up the sheet no longer had (#2088).
func TestSideSheet_HideWhileSlidingIn(t *testing.T) {
	sheet, drv, _ := slidingSideSheet(t)
	slide, p := sheet.slide, sheet.popUp
	slide.Tick(0.5)
	at := p.innerPos

	sheet.Hide()
	assert.Contains(t, drv.stopped, slide, "the slide in stops")
	assert.Nil(t, sheet.slide)
	assert.Equal(t, at, p.innerPos, "it fades out where it was")
	// A driver may have this frame under way when the slide is stopped.
	assert.NotPanics(t, func() { slide.Tick(0.6) })
}

// A sheet shown again while it slides in is moved by its new slide only.
func TestSideSheet_ShowWhileSlidingIn(t *testing.T) {
	sheet, drv, w := slidingSideSheet(t)
	first := sheet.slide
	first.Tick(0.5)

	sheet.ShowOn(&sideInsets{Canvas: w.Canvas()}) // the test canvas has an inset, which makes a sheet wider
	require.NotNil(t, sheet.slide)
	assert.NotSame(t, first, sheet.slide)
	assert.Contains(t, drv.stopped, first, "the first slide stops")

	assert.Equal(t, float32(1000), sheet.popUp.innerPos.X, "the new slide begins off the canvas")
	first.Tick(0.9)
	assert.Equal(t, float32(1000), sheet.popUp.innerPos.X, "the first slide moved the new pop-up")
	sheet.slide.Tick(1)
	assert.Equal(t, float32(600), sheet.popUp.innerPos.X)
}

// A sheet comes in from beyond the right edge, modal or not (#2224).
func TestSideSheet_SlidesInFromTheEdge(t *testing.T) {
	for name, modal := range map[string]bool{"standard": false, "modal": true} {
		t.Run(name, func(t *testing.T) {
			sheet, _, w := slidingSideSheet(t)
			sheet.SetModal(modal)
			sheet.ShowOn(&sideInsets{Canvas: w.Canvas()})
			defer sheet.Hide()
			for done, x := range map[float32]float32{0: 1000, 0.5: 800, 1: 600} {
				sheet.slide.Tick(done)
				test.Frame(w.Canvas())
				left, right := sideSheetSurface(t, sheet)
				assert.Equal(t, x, left, "%v of the slide", done)
				assert.Equal(t, x+400, right, "%v of the slide", done)
			}
		})
	}
}

// sideSheetSurface is where the sheet's background is drawn, from left to right.
func sideSheetSurface(t *testing.T, s *SideSheet) (left, right float32) {
	t.Helper()
	at := popUpDrawn(s.popUp)
	return at.Pos.X, at.Pos.X + at.Size.Width
}

// sideInsets are a phone's system insets, as a test changes them.
type sideInsets struct {
	core.Canvas
	top, bottom, right float32
}

func (c *sideInsets) InteractiveArea() (geo.Position, geo.Size) {
	return geo.NewPos(0, c.top), c.Size().SubtractWidthHeight(c.right, c.top+c.bottom)
}

// The sheet's surface runs to the edges of the canvas, and its content keeps
// clear of the status bar, the gesture bar and a notch there, also when they
// change while it is open (#2224).
func TestSideSheet_ContentKeepsClearOfTheInsets(t *testing.T) {
	for name, modal := range map[string]bool{"standard": false, "modal": true} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, NewLabel("content"))
			w.Resize(geo.NewSize(400, 800))
			c := &sideInsets{Canvas: w.Canvas()}
			content := NewButton("All of it", nil)
			sheet := NewSideSheet(content)
			sheet.SetModal(modal)
			sheet.ShowInPlace(c)
			defer sheet.Hide()

			box := func() (left, top, right, bottom float32) {
				test.Frame(w.Canvas())
				at, size := bellui.CurrentApp().Driver().AbsolutePositionForObject(content), content.Size()
				return at.X, at.Y, at.X + size.Width, at.Y + size.Height
			}
			surface := func() {
				at, cs := popUpDrawn(sheet.popUp), c.Size()
				assert.Equal(t, float32(0), at.Pos.Y, "the surface starts at the top edge")
				assert.Equal(t, cs.Height, at.Size.Height, "the surface runs to the bottom edge")
				assert.Equal(t, cs.Width, at.Pos.X+at.Size.Width, "the surface rests on the right edge")
			}
			left0, top0, right0, bottom0 := box()
			surface()

			c.top, c.bottom = 24, 48
			sheet.popUp.Refresh()
			left, top, right, bottom := box()
			assert.Equal(t, []float32{left0, top0 + 24, right0, bottom0 - 48}, []float32{left, top, right, bottom}, "the bars")
			surface()

			c.bottom = 348 // a keyboard
			sheet.popUp.Refresh()
			_, _, _, bottom = box()
			assert.Equal(t, bottom0-348, bottom, "the keyboard")
			surface()

			c.top, c.bottom, c.right = 0, 20, 30 // landscape, the notch on the right
			w.Resize(geo.NewSize(800, 400))
			sheet.popUp.Refresh()
			left, top, right, bottom = box()
			assert.Equal(t, top0, top)
			assert.Equal(t, 400-20-(800-bottom0), bottom)
			assert.Equal(t, 800-30-(400-right0), right, "the notch")
			assert.Equal(t, float32(400), popUpDrawn(sheet.popUp).Size.Width-30, "as wide as without a notch")
			assert.Greater(t, right, left)
			surface()
		})
	}
}
