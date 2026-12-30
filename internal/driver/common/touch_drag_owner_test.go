package common

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// A drag belongs to the finger that started it (#1529). Another finger on the
// screen neither moves it nor ends it, and the drag's own release ends it as a
// drag, never as a held press.

// holdPad is draggable, long-pressable, secondary-tappable and tappable, but
// not pinchable: the shape that had two fingers drive one drag.
type holdPad struct {
	*canvas.Rectangle
	dragged                 []geo.Delta
	ends, long, second, tap int
}

func (p *holdPad) Dragged(e *event.DragEvent)        { p.dragged = append(p.dragged, e.Dragged) }
func (p *holdPad) DragEnd()                          { p.ends++ }
func (p *holdPad) LongPressed(*event.PointEvent)     { p.long++ }
func (p *holdPad) TappedSecondary(*event.PointEvent) { p.second++ }
func (p *holdPad) Tapped(*event.PointEvent)          { p.tap++ }

func newHoldPad() *holdPad {
	p := &holdPad{Rectangle: canvas.NewRectangle(color.Black)}
	p.Resize(geo.NewSize(200, 200))
	return p
}

// release lifts contact tapID with callbacks that deliver to the widget, as
// the drivers' do.
func release(h *TouchHandler, pos geo.Position, tapID int) {
	h.TapUp(pos, tapID,
		func(w event.Tappable, e *event.PointEvent) { w.Tapped(e) },
		func(w event.SecondaryTappable, e *event.PointEvent) { w.TappedSecondary(e) },
		func(w event.LongPressable, e *event.PointEvent) { w.LongPressed(e) },
		func(event.DoubleTappable, *event.PointEvent) {},
		func(w event.Draggable, _ *event.DragEvent) { w.DragEnd() })
}

// heldFor makes contact tapID look as if it went down d ago, so its release
// is past TapSecondaryDelay without the test waiting for it.
func heldFor(h *TouchHandler, tapID int, d time.Duration) {
	h.LastTapDown[tapID] = time.Now().Add(-d)
}

// The issue's repro: two fingers spread apart over the pad, held past the
// secondary-tap delay, then lifted second finger first.
func TestTouchHandler_SecondFingerNeitherMovesNorEndsTheDrag(t *testing.T) {
	pad := newHoldPad()
	h, _, _ := newScrollTestHandler(pad) // a pan-capable driver, as every one is

	h.TapDown(geo.NewPos(90, 100), 0)
	h.TapDown(geo.NewPos(110, 100), 1)
	for i := 1; i <= 20; i++ {
		h.TapMove(geo.NewPos(90-float32(i*3), 100), 0, dispatchDrag)
		h.TapMove(geo.NewPos(110+float32(i*3), 100), 1, dispatchDrag)
	}
	require.NotEmpty(t, pad.dragged, "precondition: the spread dissolves the two-finger gesture and one finger drags")
	for i, d := range pad.dragged {
		assert.Less(t, d.DX, float32(0), "drag step %d moved with the second finger, which goes right", i)
	}

	heldFor(h, 0, time.Second)
	heldFor(h, 1, time.Second)
	release(h, geo.NewPos(170, 100), 1)
	assert.Zero(t, pad.ends, "the second finger's release ends a drag it does not own")

	release(h, geo.NewPos(30, 100), 0)
	assert.Equal(t, 1, pad.ends, "the dragging finger's release ends its drag")
	assert.Zero(t, pad.long, "a drag's release is no held press")
	assert.Zero(t, pad.second, "a drag's release is no secondary tap")
	assert.Zero(t, pad.tap, "a drag's release is no tap")
}

// The second finger lands after the first already drags. The drag carries on
// with the first finger, unbroken, and the second finger tapping beside it
// still taps.
func TestTouchHandler_SecondFingerDownKeepsTheDrag(t *testing.T) {
	pad := newHoldPad()
	button := &tapRect{Rectangle: canvas.NewRectangle(color.Black)}
	button.Move(geo.NewPos(300, 0))
	button.Resize(geo.NewSize(100, 100))
	h := &TouchHandler{}
	h.InitTouchHandler(&placedFinder{objects: []core.CanvasObject{pad, button}})
	h.ScrollCallback = func(geo.Position, geo.Delta) {}

	h.TapDown(geo.NewPos(50, 50), 0)
	h.TapMove(geo.NewPos(60, 50), 0, dispatchDrag)
	require.Len(t, pad.dragged, 1, "precondition: the first finger drags")

	h.TapDown(geo.NewPos(350, 50), 1)
	h.TapMove(geo.NewPos(62, 50), 0, dispatchDrag) // under the slop: only a latched drag follows it
	require.Len(t, pad.dragged, 2, "the second finger's down cut the first finger's drag off")
	assert.Equal(t, geo.Delta{DX: 2}, pad.dragged[1])

	release(h, geo.NewPos(350, 50), 1)
	assert.Equal(t, 1, button.taps, "the second finger taps beside the drag")
	assert.Zero(t, pad.ends, "the tap ends a drag it does not own")

	h.TapMove(geo.NewPos(70, 50), 0, dispatchDrag)
	assert.Len(t, pad.dragged, 3)
	heldFor(h, 0, time.Second)
	release(h, geo.NewPos(70, 50), 0)
	assert.Equal(t, 1, pad.ends)
	assert.Zero(t, pad.long+pad.second+pad.tap, "the drag's release is only a drag end")
}

// A second finger that moves while the first drags is spent: it starts
// nothing, and its release taps and presses nothing.
func TestTouchHandler_MovingSecondFingerIsSpent(t *testing.T) {
	pad := newHoldPad()
	button := &tapRect{Rectangle: canvas.NewRectangle(color.Black)}
	button.Move(geo.NewPos(300, 0))
	button.Resize(geo.NewSize(100, 100))
	h := &TouchHandler{}
	h.InitTouchHandler(&placedFinder{objects: []core.CanvasObject{pad, button}})
	h.ScrollCallback = func(geo.Position, geo.Delta) {}

	h.TapDown(geo.NewPos(50, 50), 0)
	h.TapMove(geo.NewPos(60, 50), 0, dispatchDrag)
	h.TapDown(geo.NewPos(150, 50), 1)
	h.TapMove(geo.NewPos(150, 80), 1, dispatchDrag)
	h.TapMove(geo.NewPos(150, 90), 1, dispatchDrag)
	assert.Len(t, pad.dragged, 1, "the second finger moved the first finger's drag")

	release(h, geo.NewPos(60, 50), 0)
	assert.Equal(t, 1, pad.ends)
	h.TapMove(geo.NewPos(150, 120), 1, dispatchDrag)
	assert.Len(t, pad.dragged, 1, "a spent finger starts no drag of its own once the first one lifts")
	heldFor(h, 1, time.Second)
	release(h, geo.NewPos(350, 50), 1)
	assert.Zero(t, pad.long+pad.second+pad.tap+button.taps, "a spent finger's release taps and presses nothing")
}

// What must not change: a single finger's drag, held long, ends as a drag.
func TestTouchHandler_SingleFingerDragEndsAsADrag(t *testing.T) {
	pad := newHoldPad()
	h, _, _ := newScrollTestHandler(pad)

	h.TapDown(geo.NewPos(50, 50), 0)
	for i := 1; i <= 5; i++ { // steps of TapDecideDistance: each one is a drag event (#1589)
		h.TapMove(geo.NewPos(50+float32(i*10), 50), 0, dispatchDrag)
	}
	heldFor(h, 0, time.Second)
	release(h, geo.NewPos(100, 50), 0)
	assert.Len(t, pad.dragged, 5)
	assert.Equal(t, 1, pad.ends)
	assert.Zero(t, pad.long+pad.second+pad.tap)
}

// holdPinchPad is holdPad that pinches too.
type holdPinchPad struct {
	*holdPad
	pinches, pinchEnds int
}

func (p *holdPinchPad) Pinched(*event.PinchEvent) { p.pinches++ }
func (p *holdPinchPad) PinchEnded()               { p.pinchEnds++ }

// What must not change: two fingers spreading over a Pinchable pinch it and
// drag nothing, held or not.
func TestTouchHandler_PinchOverPinchableStillPinches(t *testing.T) {
	pad := &holdPinchPad{holdPad: newHoldPad()}
	h, _, _ := newScrollTestHandler(pad)

	h.TapDown(geo.NewPos(90, 100), 0)
	h.TapDown(geo.NewPos(110, 100), 1)
	for i := 1; i <= 20; i++ {
		h.TapMove(geo.NewPos(90-float32(i*3), 100), 0, dispatchDrag)
		h.TapMove(geo.NewPos(110+float32(i*3), 100), 1, dispatchDrag)
	}
	heldFor(h, 0, time.Second)
	heldFor(h, 1, time.Second)
	release(h, geo.NewPos(170, 100), 1)
	release(h, geo.NewPos(30, 100), 0)
	assert.NotZero(t, pad.pinches)
	assert.Equal(t, 1, pad.pinchEnds)
	assert.Empty(t, pad.dragged)
	assert.Zero(t, pad.ends+pad.long+pad.second+pad.tap)
}

// A scroll belongs to its finger like a drag does (#1529): a finger tapping
// beside it neither ends it nor starts a new scroll session, so a driver keeps
// the scrollables it took (ScrollSession).
func TestTouchHandler_TapBesideAScrollKeepsIt(t *testing.T) {
	sc := &scrollableRect{Rectangle: canvas.NewRectangle(color.Black)}
	h, moves, ends := newScrollTestHandler(sc)

	h.TapDown(geo.NewPos(50, 50), 0)
	h.TapMove(geo.NewPos(50, 30), 0, noopDrag)
	require.Len(t, *moves, 1, "precondition: the first finger scrolls")
	session := h.ScrollSession()

	h.TapDown(geo.NewPos(80, 80), 1)
	tapUp(h, geo.NewPos(80, 80), 1)
	assert.Empty(t, *ends, "the tap ended a scroll it does not own")

	h.TapMove(geo.NewPos(50, 28), 0, noopDrag) // under the slop: only a latched scroll follows it
	require.Len(t, *moves, 2, "the tap cut the first finger's scroll off")
	assert.Equal(t, geo.NewPos(50, 50), (*moves)[1].origin, "the scroll keeps its origin")
	assert.Equal(t, session, h.ScrollSession(), "the scroll goes on as the same session")

	tapUp(h, geo.NewPos(50, 28), 0)
	assert.Len(t, *ends, 1)

	h.TapDown(geo.NewPos(50, 50), 2)
	h.TapMove(geo.NewPos(50, 30), 2, noopDrag)
	assert.NotEqual(t, session, h.ScrollSession(), "a new scroll is a new session")
}

// A two-finger pan is a scroll gesture of its own: it starts a new session,
// so a driver takes its scrollables afresh.
func TestTouchHandler_PanStartsAScrollSession(t *testing.T) {
	sc := &scrollableRect{Rectangle: canvas.NewRectangle(color.Black)}
	h, moves, _ := newScrollTestHandler(sc)
	session := h.ScrollSession()

	h.TapDown(geo.NewPos(40, 100), 0)
	h.TapDown(geo.NewPos(60, 100), 1)
	for i := 1; i <= 4; i++ {
		h.TapMove(geo.NewPos(40, 100-float32(i*6)), 0, noopDrag)
		h.TapMove(geo.NewPos(60, 100-float32(i*6)), 1, noopDrag)
	}
	require.NotEmpty(t, *moves, "precondition: the fingers pan")
	assert.NotEqual(t, session, h.ScrollSession())
}

// A drag whose release never arrives must not hold the screen (#417): every
// later finger would be "a second finger beside the drag" and could never
// drag. iOS cancels the lost touch's id as the next finger lands (touchSlots
// .begin, #426), and Android gives the next finger the lost one's id, the
// lowest free one. Either way, a new contact drags, and the stale drag ends
// exactly once.
func TestTouchHandler_LostReleaseFreesTheDrag(t *testing.T) {
	for _, tc := range []struct {
		name string
		land func(h *TouchHandler, pos geo.Position) int
	}{
		{"iOS: the lost id is cancelled, the new finger is id 1", func(h *TouchHandler, pos geo.Position) int {
			h.TapCancel(geo.Position{}, 0)
			h.TapDown(pos, 1)
			return 1
		}},
		{"Android: the new finger reuses id 0", func(h *TouchHandler, pos geo.Position) int {
			h.TapDown(pos, 0)
			return 0
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pad := newHoldPad()
			h, _, _ := newScrollTestHandler(pad)

			h.TapDown(geo.NewPos(50, 50), 0)
			h.TapMove(geo.NewPos(60, 50), 0, dispatchDrag)
			h.TapMove(geo.NewPos(70, 50), 0, dispatchDrag)
			require.Len(t, pad.dragged, 2, "precondition: finger 0 drags")
			// Finger 0 lifts, and its release is lost.

			id := tc.land(h, geo.NewPos(100, 100))
			assert.Equal(t, 1, pad.ends, "the stale drag ended")
			for i := 1; i <= 4; i++ {
				h.TapMove(geo.NewPos(100, 100+float32(i*10)), id, dispatchDrag)
			}
			assert.Len(t, pad.dragged, 6, "the new finger drags")
			for _, d := range pad.dragged[2:] {
				assert.Equal(t, geo.Delta{DY: 10}, d)
			}
			release(h, geo.NewPos(100, 140), id)
			assert.Equal(t, 2, pad.ends, "its release ends its own drag")
		})
	}
}
