package canvas

import (
	"image/color"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Polygon)(nil)

// Polygon describes a colored regular polygon primitive in a Bellui canvas.
// The rendered portion will be in the center of the available space.
//
// Since: 1.0
type Polygon struct {
	baseObject

	fillColor    color.Color
	strokeColor  color.Color
	strokeWidth  float32
	cornerRadius float32
	angle        float32
	sides        uint
}

// Hide will set this polygon to not be visible
func (r *Polygon) Hide() {
	r.baseObject.Hide()

	repaint(r)
}

// Move the polygon to a new position, relative to its parent / canvas
func (r *Polygon) Move(pos geo.Position) {
	if r.Position() == pos {
		return
	}

	r.baseObject.Move(pos)

	repaint(r)
}

// Refresh causes this polygon to be redrawn with its configured state.
func (r *Polygon) Refresh() {
	Refresh(r)
}

// Resize on a polygon updates the new size of this object.
// A change of size also refreshes it, so a caller need not call Refresh after it.
func (r *Polygon) Resize(s geo.Size) {
	if s == r.Size() {
		return
	}

	r.baseObject.Resize(s)

	redraw(r)
}

// NewPolygon returns a new Polygon instance
func NewPolygon(sides uint, color color.Color) *Polygon {
	return &Polygon{
		sides:     sides,
		fillColor: color,
	}
}

// FillColor is the colour inside the polygon. Nil fills nothing.
//
// Since: 2.0
func (r *Polygon) FillColor() color.Color {
	own.Check()
	return r.fillColor
}

// SetFillColor changes [Polygon.FillColor] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetFillColor(fillColor color.Color) {
	own.Check()
	was := r.fillColor
	r.fillColor = fillColor
	if !sameColor(was, fillColor) {
		changed(&r.node, r)
	}
}

// StrokeColor is the colour of the line around the polygon.
//
// Since: 2.0
func (r *Polygon) StrokeColor() color.Color {
	own.Check()
	return r.strokeColor
}

// SetStrokeColor changes [Polygon.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := r.strokeColor
	r.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&r.node, r)
	}
}

// StrokeWidth is how wide the line around the polygon is.
//
// Since: 2.0
func (r *Polygon) StrokeWidth() float32 {
	own.Check()
	return r.strokeWidth
}

// SetStrokeWidth changes [Polygon.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetStrokeWidth(strokeWidth float32) {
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
func (r *Polygon) CornerRadius() float32 {
	own.Check()
	return r.cornerRadius
}

// SetCornerRadius changes [Polygon.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetCornerRadius(radius float32) {
	own.Check()
	if r.cornerRadius == radius {
		return
	}
	r.cornerRadius = radius
	changed(&r.node, r)
}

// Angle is how far the polygon is turned, in degrees. Above 0 is clockwise.
//
// Since: 2.0
func (r *Polygon) Angle() float32 {
	own.Check()
	return r.angle
}

// SetAngle changes [Polygon.Angle] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetAngle(angle float32) {
	own.Check()
	if r.angle == angle {
		return
	}
	r.angle = angle
	changed(&r.node, r)
}

// Sides is how many sides the polygon has.
//
// Since: 2.0
func (r *Polygon) Sides() uint {
	own.Check()
	return r.sides
}

// SetSides changes [Polygon.Sides] and draws the shape again.
//
// Since: 2.0
func (r *Polygon) SetSides(sides uint) {
	own.Check()
	if r.sides == sides {
		return
	}
	r.sides = sides
	changed(&r.node, r)
}
