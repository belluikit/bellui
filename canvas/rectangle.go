package canvas

import (
	"image/color"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Rectangle)(nil)

// Rectangle describes a colored rectangle primitive in a Bellui canvas
type Rectangle struct {
	baseObject

	fillColor   color.Color
	strokeColor color.Color
	strokeWidth float32

	cornerRadius            float32
	topRightCornerRadius    float32
	topLeftCornerRadius     float32
	bottomRightCornerRadius float32
	bottomLeftCornerRadius  float32

	aspect float32
}

// Hide will set this rectangle to not be visible
func (r *Rectangle) Hide() {
	r.baseObject.Hide()

	repaint(r)
}

// Move the rectangle to a new position, relative to its parent / canvas
func (r *Rectangle) Move(pos geo.Position) {
	if r.Position() == pos {
		return
	}

	r.baseObject.Move(pos)

	repaint(r)
}

// Refresh causes this rectangle to be redrawn with its configured state.
func (r *Rectangle) Refresh() {
	Refresh(r)
}

// Resize on a rectangle updates the new size of this object.
// A change of size also refreshes it, so a caller need not call Refresh after it.
// If Aspect is non-zero it may cause the rectangle to be smaller than the requested size.
func (r *Rectangle) Resize(s geo.Size) {
	if s == r.Size() {
		return
	}

	r.baseObject.Resize(s)

	redraw(r)
}

// NewRectangle returns a new Rectangle instance
func NewRectangle(color color.Color) *Rectangle {
	return &Rectangle{
		fillColor: color,
	}
}

// FillColor is the colour inside the rectangle. Nil fills nothing.
//
// Since: 2.0
func (r *Rectangle) FillColor() color.Color {
	own.Check()
	return r.fillColor
}

// SetFillColor changes [Rectangle.FillColor] and draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetFillColor(fillColor color.Color) {
	own.Check()
	was := r.fillColor
	r.fillColor = fillColor
	if !sameColor(was, fillColor) {
		changed(&r.node, r)
	}
}

// StrokeColor is the colour of the line around the rectangle.
//
// Since: 2.0
func (r *Rectangle) StrokeColor() color.Color {
	own.Check()
	return r.strokeColor
}

// SetStrokeColor changes [Rectangle.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := r.strokeColor
	r.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&r.node, r)
	}
}

// StrokeWidth is how wide the line around the rectangle is.
//
// Since: 2.0
func (r *Rectangle) StrokeWidth() float32 {
	own.Check()
	return r.strokeWidth
}

// SetStrokeWidth changes [Rectangle.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetStrokeWidth(strokeWidth float32) {
	own.Check()
	if r.strokeWidth == strokeWidth {
		return
	}
	r.strokeWidth = strokeWidth
	changed(&r.node, r)
}

// CornerRadius is the radius of the corners.
//
// Since: 2.0
func (r *Rectangle) CornerRadius() float32 {
	own.Check()
	return r.cornerRadius
}

// SetCornerRadius changes [Rectangle.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetCornerRadius(radius float32) {
	own.Check()
	if r.cornerRadius == radius {
		return
	}
	r.cornerRadius = radius
	changed(&r.node, r)
}

// TopLeftCornerRadius is the radius of the top-left corner. When not zero, it
// takes the place of [Rectangle.CornerRadius] there.
//
// Since: 2.0
func (r *Rectangle) TopLeftCornerRadius() float32 {
	own.Check()
	return r.topLeftCornerRadius
}

// SetTopLeftCornerRadius changes [Rectangle.TopLeftCornerRadius] and draws the
// shape again.
//
// Since: 2.0
func (r *Rectangle) SetTopLeftCornerRadius(radius float32) {
	own.Check()
	if r.topLeftCornerRadius == radius {
		return
	}
	r.topLeftCornerRadius = radius
	changed(&r.node, r)
}

// TopRightCornerRadius is the radius of the top-right corner. When not zero, it
// takes the place of [Rectangle.CornerRadius] there.
//
// Since: 2.0
func (r *Rectangle) TopRightCornerRadius() float32 {
	own.Check()
	return r.topRightCornerRadius
}

// SetTopRightCornerRadius changes [Rectangle.TopRightCornerRadius] and draws the
// shape again.
//
// Since: 2.0
func (r *Rectangle) SetTopRightCornerRadius(radius float32) {
	own.Check()
	if r.topRightCornerRadius == radius {
		return
	}
	r.topRightCornerRadius = radius
	changed(&r.node, r)
}

// BottomLeftCornerRadius is the radius of the bottom-left corner. When not zero,
// it takes the place of [Rectangle.CornerRadius] there.
//
// Since: 2.0
func (r *Rectangle) BottomLeftCornerRadius() float32 {
	own.Check()
	return r.bottomLeftCornerRadius
}

// SetBottomLeftCornerRadius changes [Rectangle.BottomLeftCornerRadius] and draws
// the shape again.
//
// Since: 2.0
func (r *Rectangle) SetBottomLeftCornerRadius(radius float32) {
	own.Check()
	if r.bottomLeftCornerRadius == radius {
		return
	}
	r.bottomLeftCornerRadius = radius
	changed(&r.node, r)
}

// BottomRightCornerRadius is the radius of the bottom-right corner. When not
// zero, it takes the place of [Rectangle.CornerRadius] there.
//
// Since: 2.0
func (r *Rectangle) BottomRightCornerRadius() float32 {
	own.Check()
	return r.bottomRightCornerRadius
}

// SetBottomRightCornerRadius changes [Rectangle.BottomRightCornerRadius] and
// draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetBottomRightCornerRadius(radius float32) {
	own.Check()
	if r.bottomRightCornerRadius == radius {
		return
	}
	r.bottomRightCornerRadius = radius
	changed(&r.node, r)
}

// Aspect is the shape the rectangle keeps, as its width divided by its height. It
// is then drawn narrower or lower than its size. 0 keeps none.
//
// Since: 2.0
func (r *Rectangle) Aspect() float32 {
	own.Check()
	return r.aspect
}

// SetAspect changes [Rectangle.Aspect] and draws the shape again.
//
// Since: 2.0
func (r *Rectangle) SetAspect(aspect float32) {
	own.Check()
	if r.aspect == aspect {
		return
	}
	r.aspect = aspect
	changed(&r.node, r)
}
