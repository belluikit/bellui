//go:build ci || android || ios || mobile

package widget

import (
	"math"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// DragEnd will stop scrolling on mobile has stopped
func (s *Scroll) DragEnd() {
}

// DragMomentum makes a released touch drag of the content coast, seeded from
// the finger's speed at release (event.MomentumDraggable, #751). A Scroll that
// scrolls in no direction has nothing to coast.
func (s *Scroll) DragMomentum() bool {
	return s.direction != ScrollNone && !s.refuses()
}

// Dragged will scroll on any drag - bar or otherwise - for mobile. A Scroll
// set to ScrollNone does not scroll, by a drag as by the wheel: a driver that
// asks ClaimsDrag first never sends it one, but a caller that delivers the
// drag directly (a test, a driver without the claim) did move its content.
func (s *Scroll) Dragged(e *event.DragEvent) {
	if s.direction == ScrollNone || s.refuses() {
		return
	}
	if s.updateOffset(e.Dragged.DX, e.Dragged.DY) {
		s.refreshWithoutOffsetUpdate()
	}
}

// ClaimsDrag takes a touch drag that moves the content along the axis the
// drag mostly follows (event.DragClaimer, #662). A drag along an axis this
// Scroll does not scroll, or one that pushes against the end its content
// already reached, is left to the Draggable around it: a scroll nested in a
// page hands the page a drag it cannot follow. An inert scroll claims every
// drag and then ignores it, so nothing scrolls over a disabled collection
// (#1251).
func (s *Scroll) ClaimsDrag(d geo.Delta) bool {
	if s.refuses() {
		return true
	}
	if s.content == nil || s.direction == ScrollNone {
		return false
	}
	if math.Abs(float64(d.DX)) > math.Abs(float64(d.DY)) {
		if s.direction == ScrollVerticalOnly {
			return false
		}
		d.DY = 0
	} else {
		if s.direction == ScrollHorizontalOnly {
			return false
		}
		d.DX = 0
	}
	size, min := s.Size(), s.content.MinSize()
	return computeOffset(s.offset.X, -d.DX, size.Width, min.Width) != s.offset.X ||
		computeOffset(s.offset.Y, -d.DY, size.Height, min.Height) != s.offset.Y
}
