package canvas

import (
	"image/color"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Arc)(nil)

// Arc represents a filled arc or annular sector primitive that can be drawn on a Bellui canvas.
// It allows for the creation of circular, ring-shaped or pie-shaped segment, with configurable cutout ratio
// as well as customizable start and end angles to define the arc's length as the absolute difference between the two angles. The arc is always centered on its position.
// The arc is drawn from StartAngle to EndAngle (in degrees, positive is clockwise, negative is counter-clockwise).
// 0°/360 is top, 90° is right, 180° is bottom, 270° is left
// 0°/-360 is top, -90° is left, -180° is bottom, -270° is right
//
// Since: 1.0
type Arc struct {
	baseObject

	fillColor    color.Color
	startAngle   float32
	endAngle     float32
	cornerRadius float32
	strokeColor  color.Color
	strokeWidth  float32
	cutoutRatio  float32
}

// Hide will set this arc to not be visible.
func (a *Arc) Hide() {
	a.baseObject.Hide()

	repaint(a)
}

// Move the arc to a new position, relative to its parent / canvas.
// The position specifies the **center** of the arc.
func (a *Arc) Move(pos geo.Position) {
	if a.Position() == pos {
		return
	}
	a.baseObject.Move(pos)

	repaint(a)
}

// Refresh causes this arc to be redrawn with its configured state.
func (a *Arc) Refresh() {
	Refresh(a)
}

// Resize updates the logical size of the arc.
// The arc is always drawn centered on its Position().
func (a *Arc) Resize(s geo.Size) {
	if s == a.Size() {
		return
	}

	a.baseObject.Resize(s)

	repaint(a)
}

// NewArc returns a new Arc instance with the specified start and end angles (in degrees), fill color and cutout ratio.
func NewArc(startAngle, endAngle, cutoutRatio float32, color color.Color) *Arc {
	return &Arc{
		startAngle:  startAngle,
		endAngle:    endAngle,
		fillColor:   color,
		cutoutRatio: cutoutRatio,
	}
}

// NewPieArc returns a new pie-shaped Arc instance with the specified start and end angles (in degrees), fill color and cutout ratio set to 0.
func NewPieArc(startAngle, endAngle float32, color color.Color) *Arc {
	return &Arc{
		startAngle:  startAngle,
		endAngle:    endAngle,
		fillColor:   color,
		cutoutRatio: 0.0,
	}
}

// NewDoughnutArc returns a new doughnut-shaped Arc instance with the specified start and end angles (in degrees), fill color and cutout ratio set to 0.5.
func NewDoughnutArc(startAngle, endAngle float32, color color.Color) *Arc {
	return &Arc{
		startAngle:  startAngle,
		endAngle:    endAngle,
		fillColor:   color,
		cutoutRatio: 0.5,
	}
}

// FillColor is the colour inside the arc. Nil fills nothing.
//
// Since: 2.0
func (a *Arc) FillColor() color.Color {
	own.Check()
	return a.fillColor
}

// SetFillColor changes [Arc.FillColor] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetFillColor(fillColor color.Color) {
	own.Check()
	was := a.fillColor
	a.fillColor = fillColor
	if !sameColor(was, fillColor) {
		changed(&a.node, a)
	}
}

// StartAngle is where the arc starts, in degrees. 0 is the top and 90 the right.
//
// Since: 2.0
func (a *Arc) StartAngle() float32 {
	own.Check()
	return a.startAngle
}

// SetStartAngle changes [Arc.StartAngle] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetStartAngle(angle float32) {
	own.Check()
	if a.startAngle == angle {
		return
	}
	a.startAngle = angle
	changed(&a.node, a)
}

// EndAngle is where the arc ends, in degrees. See [Arc.StartAngle].
//
// Since: 2.0
func (a *Arc) EndAngle() float32 {
	own.Check()
	return a.endAngle
}

// SetEndAngle changes [Arc.EndAngle] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetEndAngle(angle float32) {
	own.Check()
	if a.endAngle == angle {
		return
	}
	a.endAngle = angle
	changed(&a.node, a)
}

// CornerRadius is the radius of the corners.
//
// Since: 2.0
func (a *Arc) CornerRadius() float32 {
	own.Check()
	return a.cornerRadius
}

// SetCornerRadius changes [Arc.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetCornerRadius(radius float32) {
	own.Check()
	if a.cornerRadius == radius {
		return
	}
	a.cornerRadius = radius
	changed(&a.node, a)
}

// StrokeColor is the colour of the line around the arc.
//
// Since: 2.0
func (a *Arc) StrokeColor() color.Color {
	own.Check()
	return a.strokeColor
}

// SetStrokeColor changes [Arc.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := a.strokeColor
	a.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&a.node, a)
	}
}

// StrokeWidth is how wide the line around the arc is.
//
// Since: 2.0
func (a *Arc) StrokeWidth() float32 {
	own.Check()
	return a.strokeWidth
}

// SetStrokeWidth changes [Arc.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetStrokeWidth(strokeWidth float32) {
	own.Check()
	if a.strokeWidth == strokeWidth {
		return
	}
	a.strokeWidth = strokeWidth
	changed(&a.node, a)
}

// CutoutRatio is how much of the middle is cut out. With 0 the arc is a slice of
// a pie, and with 1 only its edge is left.
//
// Since: 2.0
func (a *Arc) CutoutRatio() float32 {
	own.Check()
	return a.cutoutRatio
}

// SetCutoutRatio changes [Arc.CutoutRatio] and draws the shape again.
//
// Since: 2.0
func (a *Arc) SetCutoutRatio(ratio float32) {
	own.Check()
	if a.cutoutRatio == ratio {
		return
	}
	a.cutoutRatio = ratio
	changed(&a.node, a)
}
