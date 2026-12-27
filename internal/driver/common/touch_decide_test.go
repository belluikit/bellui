package common

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// verticalClaimer claims only drags that start mostly up or down, the way a
// vertical Scroll does, and records the first drag it gets.
type verticalClaimer struct {
	*canvas.Rectangle
	asked, drags int
}

func (v *verticalClaimer) Dragged(*event.DragEvent) { v.drags++ }
func (v *verticalClaimer) DragEnd()                 {}
func (v *verticalClaimer) ClaimsDrag(d geo.Delta) bool {
	v.asked++
	return abs(d.DY) > abs(d.DX)
}

// firstDrag records the first drag event a target gets.
type firstDrag struct {
	sidewaysDraggable
	first *event.DragEvent
}

func (f *firstDrag) Dragged(e *event.DragEvent) {
	if f.first == nil {
		f.first = e
	}
	f.sidewaysDraggable.Dragged(e)
}

// The iPad case (#1589): a fingertip drifts up as it settles, then swipes
// sideways. Read from the first TapMoveThreshold the drag was vertical, and
// the vertical scroll under the finger took the whole swipe. The direction
// is now chosen once the finger is TapDecideDistance from where it landed,
// from the whole movement, which the first drag event carries.
func TestTouchHandler_DirectionIsDecidedFromTheWholeMovement(t *testing.T) {
	inner := &verticalClaimer{Rectangle: canvas.NewRectangle(color.Black)}
	outer := &firstDrag{sidewaysDraggable: sidewaysDraggable{Rectangle: canvas.NewRectangle(color.Black)}}
	h, scrolls, _ := newScrollTestHandler(inner, outer)

	h.TapDown(geo.NewPos(100, 100), 0)
	h.TapMove(geo.NewPos(102, 94), 0, dispatchDrag) // past the tap slop, mostly up
	assert.Zero(t, inner.asked+outer.asked, "nothing is chosen under TapDecideDistance")

	h.TapMove(geo.NewPos(112, 93), 0, dispatchDrag)
	assert.Zero(t, inner.drags, "the vertical claimer is not given a sideways swipe")
	require.Equal(t, 1, outer.drags, "the sideways claimer takes it")
	assert.Equal(t, geo.Delta{DX: 12, DY: -7}, outer.first.Dragged, "the first step carries the whole movement")
	assert.Empty(t, *scrolls)

	release(h, geo.NewPos(112, 93), 0)
	assert.Equal(t, 1, outer.drags, "a decided drag's release adds no move of its own")
}

// A touch that lifts between the tap slop and TapDecideDistance is decided
// at its release, as the tap slop alone used to decide it (#1589). Over
// something that scrolls, the release ends that scroll and taps nothing, as
// before.
func TestTouchHandler_ShortMoveOverAScrollIsAScrollAtRelease(t *testing.T) {
	target := &scrollableRect{Rectangle: canvas.NewRectangle(color.Black)}
	h, scrolls, ends := newScrollTestHandler(target)

	h.TapDown(geo.NewPos(100, 100), 0)
	h.TapMove(geo.NewPos(100, 93), 0, noopDrag)
	assert.Empty(t, *scrolls, "under TapDecideDistance nothing scrolls yet")

	taps := tapUp(h, geo.NewPos(100, 93), 0)
	require.Len(t, *scrolls, 1, "the release scrolls by the movement it made")
	assert.Equal(t, geo.Delta{DY: -7}, (*scrolls)[0].delta)
	assert.Len(t, *ends, 1, "and ends the scroll")
	assert.Zero(t, *taps, "a scroll's release is not a tap")
}

// Over something that neither drags nor scrolls, the same short move still
// taps on release, as it did when the tap slop decided.
func TestTouchHandler_ShortMoveOverAPlainTargetStillTaps(t *testing.T) {
	target := &tappableRect{Rectangle: canvas.NewRectangle(color.Black)}
	h, scrolls, _ := newScrollTestHandler(target)

	h.TapDown(geo.NewPos(100, 100), 0)
	h.TapMove(geo.NewPos(100, 93), 0, noopDrag)
	taps := tapUp(h, geo.NewPos(100, 93), 0)
	assert.Equal(t, 1, *taps)
	assert.Empty(t, *scrolls)
}

// holdRect is a LongPressable target, the kind a hold fires on.
type holdRect struct {
	*canvas.Rectangle
}

func (holdRect) LongPressed(*event.PointEvent) {}

// A finger that moves past the tap slop is no longer a hold, though which
// way it goes is not chosen until TapDecideDistance (#1589): its hold timer,
// when it fires, does nothing. Fired without the move, the same timer
// long-presses, so the check can fail.
func TestTouchHandler_ShortMoveCancelsTheHold(t *testing.T) {
	for _, moved := range []bool{false, true} {
		target := holdRect{Rectangle: canvas.NewRectangle(color.Black)}
		h, _, _ := newScrollTestHandler(target)
		var fired int
		h.LongPressCallback = func(event.LongPressable, *event.PointEvent) { fired++ }

		h.TapDown(geo.NewPos(100, 100), 0)
		seq := h.longPressGen
		if moved {
			h.TapMove(geo.NewPos(100, 94), 0, noopDrag)
		}
		h.fireLongPress(geo.NewPos(100, 100), 0, seq)
		if moved {
			assert.Zero(t, fired, "a finger past the tap slop is no hold")
		} else {
			assert.Equal(t, 1, fired, "a still finger is a hold")
		}
	}
}
