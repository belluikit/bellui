package canvas

import (
	"image/color"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// BoxShadow is a canvas object that renders a blurred shadow behind a widget:
// its rounded rect, in its colour, blurred by a Gaussian. The GPU painters
// approximate the Gaussian with a 9-tap blur; the software painter, which
// draws headless captures and test images, computes it exactly, within a few
// levels of the GPU result (hack/shadowprobe). The GL painter draws nothing on
// a target without framebuffers (wasm), and no painter draws a shadow whose
// blur radius is 0.
type BoxShadow struct {
	baseObject

	color        color.Color
	blurRadius   float32
	offsetX      float32
	offsetY      float32
	cornerRadius float32
}

// NewBoxShadow creates a new box shadow with the given color and blur radius.
func NewBoxShadow(c color.Color, blurRadius float32) *BoxShadow {
	return &BoxShadow{color: c, blurRadius: blurRadius}
}

// Refresh causes this shadow to be redrawn.
func (s *BoxShadow) Refresh() {
	Refresh(s)
}

// Hide will set this shadow to not be visible.
func (s *BoxShadow) Hide() {
	s.baseObject.Hide()

	repaint(s)
}

// Move the shadow to a new position, relative to its parent.
func (s *BoxShadow) Move(pos geo.Position) {
	if s.Position() == pos {
		return
	}

	s.baseObject.Move(pos)

	repaint(s)
}

// Resize sets a new size for the shadow.
func (s *BoxShadow) Resize(size geo.Size) {
	if size == s.Size() {
		return
	}

	s.baseObject.Resize(size)

	repaint(s)
}

// Color is the colour of the shadow, usually black that is partly clear.
//
// Since: 2.0
func (s *BoxShadow) Color() color.Color {
	own.Check()
	return s.color
}

// SetColor changes [BoxShadow.Color] and draws the shape again.
//
// Since: 2.0
func (s *BoxShadow) SetColor(clr color.Color) {
	own.Check()
	was := s.color
	s.color = clr
	if !sameColor(was, clr) {
		changed(&s.node, s)
	}
}

// BlurRadius is how far the edge of the shadow fades, as in the CSS box-shadow.
// The blur is a Gaussian with a sigma of half of it, so the edge fades over about
// this much on either side.
//
// Since: 2.0
func (s *BoxShadow) BlurRadius() float32 {
	own.Check()
	return s.blurRadius
}

// SetBlurRadius changes [BoxShadow.BlurRadius] and draws the shape again.
//
// Since: 2.0
func (s *BoxShadow) SetBlurRadius(radius float32) {
	own.Check()
	if s.blurRadius == radius {
		return
	}
	s.blurRadius = radius
	changed(&s.node, s)
}

// OffsetX is how far the shadow is moved to the right.
//
// Since: 2.0
func (s *BoxShadow) OffsetX() float32 {
	own.Check()
	return s.offsetX
}

// SetOffsetX changes [BoxShadow.OffsetX] and draws the shape again.
//
// Since: 2.0
func (s *BoxShadow) SetOffsetX(offsetX float32) {
	own.Check()
	if s.offsetX == offsetX {
		return
	}
	s.offsetX = offsetX
	changed(&s.node, s)
}

// OffsetY is how far the shadow is moved down.
//
// Since: 2.0
func (s *BoxShadow) OffsetY() float32 {
	own.Check()
	return s.offsetY
}

// SetOffsetY changes [BoxShadow.OffsetY] and draws the shape again.
//
// Since: 2.0
func (s *BoxShadow) SetOffsetY(offsetY float32) {
	own.Check()
	if s.offsetY == offsetY {
		return
	}
	s.offsetY = offsetY
	changed(&s.node, s)
}

// CornerRadius is the radius of the corners, which is that of the shape the
// shadow is under.
//
// Since: 2.0
func (s *BoxShadow) CornerRadius() float32 {
	own.Check()
	return s.cornerRadius
}

// SetCornerRadius changes [BoxShadow.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (s *BoxShadow) SetCornerRadius(radius float32) {
	own.Check()
	if s.cornerRadius == radius {
		return
	}
	s.cornerRadius = radius
	changed(&s.node, s)
}
