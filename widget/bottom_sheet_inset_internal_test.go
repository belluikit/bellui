package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
)

// sheetSurface is the sheet's own background on the canvas, which its layout
// draws inside the pop-up.
func sheetSurface(s *BottomSheet) (top, bottom float32) {
	top = bellui.CurrentApp().Driver().AbsolutePositionForObject(s.layout.bg).Y
	return top, top + s.layout.bg.Size().Height
}

// popUpBottom is the bottom of the pop-up's background, plain or modal.
func popUpBottom(t *testing.T, p *PopUp) float32 {
	t.Helper()
	switch r := cache.Renderer(p).(type) {
	case *popUpRenderer:
		return r.background.Position().Y + r.background.Size().Height
	case *modalPopUpRenderer:
		return r.background.Position().Y + r.background.Size().Height
	}
	t.Fatalf("unexpected renderer %T", cache.Renderer(p))
	return 0
}

// The sheet's surface runs to the bottom edge of the canvas, and its content
// ends above the gesture bar or home indicator there (#2016). The content
// keeps the height it has on a canvas without insets.
func TestBottomSheet_ContentKeepsClearOfTheBottomInset(t *testing.T) {
	for name, modal := range map[string]bool{"standard": false, "modal": true} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, NewLabel("content"))
			w.Resize(geo.NewSize(400, 800))
			c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 48}

			button := NewButton("Last row", nil)
			sheet := NewBottomSheet(button)
			sheet.Modal = modal
			sheet.Show(c)
			defer sheet.Hide()

			top := bellui.CurrentApp().Driver().AbsolutePositionForObject(button).Y
			assert.LessOrEqual(t, top+button.Size().Height, float32(800-48), "the content is under the gesture bar")
			assert.Equal(t, button.MinSize().Height, button.Size().Height)
			assert.Equal(t, float32(800), popUpBottom(t, sheet.popUp), "the surface runs to the edge")
			_, bottom := sheetSurface(sheet)
			assert.Greater(t, bottom, float32(800-48), "the sheet's background fills the strip behind the bar")
		})
	}
}

// An open sheet is placed again when its canvas's insets or size change: a
// keyboard lifts the content above itself, and a rotation puts the sheet on
// the new bottom edge, clear of a notch at the side.
func TestBottomSheet_FollowsTheCanvas(t *testing.T) {
	for name, modal := range map[string]bool{"standard": false, "modal": true} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, NewLabel("content"))
			w.Resize(geo.NewSize(400, 800))
			c := &insetCanvas{Canvas: w.Canvas(), top: 24, bottom: 48}
			button := NewButton("Last row", nil)
			sheet := NewBottomSheet(button)
			sheet.Modal = modal
			sheet.Show(c)
			defer sheet.Hide()
			at := func() (left, bottom float32) {
				pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(button)
				return pos.X, pos.Y + button.Size().Height
			}
			_, atRest := at()

			c.bottom = 48 + 300 // the keyboard opens
			sheet.popUp.Refresh()
			_, bottom := at()
			assert.Equal(t, atRest-300, bottom, "the content moved above the keyboard")
			assert.Equal(t, float32(800), popUpBottom(t, sheet.popUp))

			c.bottom = 48 // and closes
			sheet.popUp.Refresh()
			_, bottom = at()
			assert.Equal(t, atRest, bottom, "the content went back")

			c.top, c.bottom, c.left = 0, 20, 60 // landscape, the notch on the left
			w.Resize(geo.NewSize(600, 400))
			left, bottom := at()
			assert.LessOrEqual(t, bottom, float32(400-20))
			assert.GreaterOrEqual(t, left, float32(60), "the content is under the notch")
			assert.Equal(t, float32(400), popUpBottom(t, sheet.popUp), "the sheet rests on the new bottom edge")
		})
	}
}

// Content taller than the canvas leaves the sheet on the bottom edge, no
// taller than the canvas.
func TestBottomSheet_TallerThanTheCanvas(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 100))
	c := &insetCanvas{Canvas: w.Canvas(), bottom: 80}
	sheet := NewBottomSheet(NewButton("Row", nil))
	sheet.Show(c)
	defer sheet.Hide()
	top, bottom, _ := popUpBox(t, sheet.popUp)
	assert.Equal(t, float32(0), top)
	assert.Equal(t, float32(100), bottom)
}

// A keyboard that opens during the slide in ends the slide: the sheet goes to
// its new resting place, and no later frame pulls it back to the old one.
func TestBottomSheet_InsetChangesWhileSlidingIn(t *testing.T) {
	a := test.NewTempApp(t)
	drv := &carouselAnimDriver{Driver: a.Driver()}
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })
	w := test.NewTempWindow(t, NewLabel("content"))
	w.Resize(geo.NewSize(400, 800))
	c := &insetCanvas{Canvas: w.Canvas(), bottom: 48}

	sheet := NewBottomSheet(NewButton("Row", nil))
	sheet.Show(c)
	defer sheet.Hide()
	slide := sheet.slide
	require.NotNil(t, slide)
	slide.Tick(0.5)
	c.bottom = 348
	sheet.popUp.Refresh()
	assert.Contains(t, drv.stopped, slide, "the slide in stops")
	_, bottom, _ := popUpBox(t, sheet.popUp)
	assert.Equal(t, float32(800), bottom)
}

// A word-wrapped label reports one line until it has a width, and the sheet
// is sized before its content is laid out. Sized for one line, a sheet whose
// label then takes two pushes the rows below it under the gesture bar
// (#2055, belluikit/player#1030). The sheet lays its content out at the width
// it gets before taking its height.
func TestBottomSheet_SizedForAWrappedLabel(t *testing.T) {
	for name, modal := range map[string]bool{"standard": false, "modal": true} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, NewLabel("content"))
			w.Resize(geo.NewSize(412, 915))
			c := &insetCanvas{Canvas: w.Canvas(), bottom: 48}

			why := NewLabel("Everyone in the party hears the same song at the same moment, and anyone can skip it.")
			why.Wrapping = bellui.TextWrapWord
			oneLine := why.MinSize().Height
			last := NewButton("Play it", nil)
			sheet := NewBottomSheet(&bellui.Container{
				Layout:  layout.NewVBoxLayout(),
				Objects: []core.CanvasObject{NewLabel("Listen together?"), why, last},
			})
			sheet.Modal = modal
			sheet.Show(c)
			defer sheet.Hide()

			require.Greater(t, why.Size().Height, oneLine, "the label doesn't take two lines at the sheet's width")
			top := bellui.CurrentApp().Driver().AbsolutePositionForObject(last).Y
			assert.LessOrEqual(t, top+last.Size().Height, float32(915-48), "the last row is under the gesture bar")
			assert.Equal(t, last.MinSize().Height, last.Size().Height, "the last row is squeezed")
		})
	}
}
