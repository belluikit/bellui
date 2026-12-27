package widget

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// swipeLiftBench is a 100x100 card at the top of a 100x200 window, with
// below it what the window lays out after the card: a blue square and, over
// it, a button. Animations are off, so a released card is back at once.
type swipeLiftBench struct {
	area   *SwipeArea
	win    bellui.Window
	tapped int
	swiped []SwipeDirection
	red    color.NRGBA
	blue   color.NRGBA
}

func newSwipeLiftBench(t *testing.T) *swipeLiftBench {
	t.Helper()
	a := test.NewTempApp(t)
	bellui.SetCurrentApp(&carouselAnimApp{App: a, drv: &carouselAnimDriver{Driver: a.Driver()}, noAnim: true})
	t.Cleanup(func() { bellui.SetCurrentApp(a) })

	b := &swipeLiftBench{red: color.NRGBA{R: 0xff, A: 0xff}, blue: color.NRGBA{B: 0xff, A: 0xff}}
	b.area = NewSwipeArea(canvas.NewRectangle(b.red), func(d SwipeDirection) { b.swiped = append(b.swiped, d) })
	b.area.Follow = true
	b.area.Directions = map[SwipeDirection]SwipeCardMode{SwipeDown: SwipeStay}
	below := canvas.NewRectangle(b.blue)
	button := NewButton("", func() { b.tapped++ })
	button.Hide() // tappable, drawn by the blue square: shown only for the tap test
	b.win = test.NewTempWindow(t, bellui.NewContainer(nil, b.area, below, button))
	b.win.SetPadded(false)
	b.win.Resize(geo.NewSize(100, 200))
	for _, o := range []core.CanvasObject{b.area, below, button} {
		o.Resize(geo.NewSize(100, 100))
	}
	below.Move(geo.NewPos(0, 100))
	button.Move(geo.NewPos(0, 100))
	return b
}

// colourAt is the window's colour at x, y.
func (b *swipeLiftBench) colourAt(x, y float32) color.NRGBA {
	img := b.win.Canvas().Capture()
	scale := float32(img.Bounds().Dx()) / 100
	return color.NRGBAModel.Convert(img.At(int(x*scale), int(y*scale))).(color.NRGBA)
}

// inArea reports whether the card is drawn in the area, as at rest.
func (b *swipeLiftBench) inArea() bool {
	objs := cache.Renderer(b.area).Objects()
	return len(objs) == 1 && objs[0] == b.area.card
}

// A card dragged off rest is drawn over what the window lays out after its
// area, as a card picked up is, not under it (#1705).
func TestSwipeArea_MovingCardIsDrawnAboveWhatFollows(t *testing.T) {
	b := newSwipeLiftBench(t)
	require.Equal(t, b.blue, b.colourAt(50, 130), "at rest the square below shows")
	require.True(t, b.inArea())

	b.area.Dragged(dragBy(0, 60)) // the card now covers 60 to 160

	assert.Equal(t, b.red, b.colourAt(50, 130), "the card is drawn over the square below")
	assert.Equal(t, b.blue, b.colourAt(50, 180), "and the square shows below the card")
	assert.False(t, b.inArea(), "the card is drawn on its lift, not twice")
	overlays := b.win.Canvas().Overlays().List()
	require.Len(t, overlays, 1)
	pt, ok := overlays[0].(interface{ PassesInputThrough() bool })
	assert.True(t, ok && pt.PassesInputThrough(), "the lift takes no input")
}

// Released, the card is back in its area and the lift is gone, whether it
// springs back, stays (a stay direction) or is thrown.
func TestSwipeArea_CardBackAtRestLeavesNoLift(t *testing.T) {
	for name, d := range map[string]geo.Delta{
		"spring back": {DX: 0, DY: 10},
		"stay":        {DX: 0, DY: 60},
		"throw":       {DX: 80, DY: 0},
	} {
		t.Run(name, func(t *testing.T) {
			b := newSwipeLiftBench(t)
			b.area.Dragged(dragBy(d.DX, d.DY))
			require.Len(t, b.win.Canvas().Overlays().List(), 1, "lifted while dragged")
			b.area.DragEnd()

			assert.Empty(t, b.win.Canvas().Overlays().List())
			assert.True(t, b.inArea())
			assert.Equal(t, geo.Position{}, b.area.card.Position())
			assert.Equal(t, b.blue, b.colourAt(50, 130))
		})
	}
}

// While the card is lifted, a tap where it is drawn reaches the widget under
// it, which is what the window has there.
func TestSwipeArea_TapsPassUnderALiftedCard(t *testing.T) {
	b := newSwipeLiftBench(t)
	objs := b.win.Content().(*bellui.Container).Objects()
	objs[2].Show()
	b.area.Dragged(dragBy(0, 60))
	require.Len(t, b.win.Canvas().Overlays().List(), 1)

	test.TapCanvas(b.win.Canvas(), geo.NewPos(50, 130))
	assert.Equal(t, 1, b.tapped)
}

// Hidden while away from rest, the card goes back into its area, so it is not
// left drawn above the window; a card already thrown reports its swipe.
func TestSwipeArea_HiddenCardLeavesNoLift(t *testing.T) {
	b := newSwipeLiftBench(t)
	b.area.Dragged(dragBy(0, 60))
	require.Len(t, b.win.Canvas().Overlays().List(), 1)

	b.area.Hide()

	assert.Empty(t, b.win.Canvas().Overlays().List())
	assert.True(t, b.inArea())
	assert.Equal(t, geo.Position{}, b.area.card.Position())
	assert.Empty(t, b.swiped, "a drag cut short by Hide is no swipe")
}

// What OnSwiped opens over the window as a thrown card lands, such as a
// dialog, stays open when the card comes down from its lift.
func TestSwipeArea_LandingKeepsWhatOnSwipedOpened(t *testing.T) {
	b := newSwipeLiftBench(t)
	opened := canvas.NewRectangle(color.NRGBA{G: 0xff, A: 0xff})
	b.area.OnSwiped = func(SwipeDirection) { b.win.Canvas().Overlays().Add(opened) }
	b.area.Dragged(dragBy(80, 0))
	b.area.DragEnd()

	assert.Equal(t, []core.CanvasObject{opened}, b.win.Canvas().Overlays().List())
	assert.True(t, b.inArea())
}

// The card is under the area in the object tree at rest, and under its lift
// while it is off rest, at once and not a frame later.
func TestSwipeArea_CardsPlaceInTheTree(t *testing.T) {
	b := newSwipeLiftBench(t)
	require.Same(t, b.area, tree.Parent(b.area.card))

	b.area.Dragged(dragBy(0, 60))
	assert.Same(t, b.area.lift, tree.Parent(b.area.card), "on its lift")

	b.area.DragEnd()
	require.True(t, b.inArea())
	assert.Same(t, b.area, tree.Parent(b.area.card), "back")
}
