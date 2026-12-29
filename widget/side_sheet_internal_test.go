package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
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

	sheet.ShowOn(w.Canvas())
	require.NotNil(t, sheet.slide)
	assert.NotSame(t, first, sheet.slide)
	assert.Contains(t, drv.stopped, first, "the first slide stops")

	assert.Equal(t, float32(1000), sheet.popUp.innerPos.X, "the new slide begins off the canvas")
	first.Tick(0.9)
	assert.Equal(t, float32(1000), sheet.popUp.innerPos.X, "the first slide moved the new pop-up")
	sheet.slide.Tick(1)
	assert.Equal(t, float32(600), sheet.popUp.innerPos.X)
}
