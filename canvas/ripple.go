package canvas

import (
	"image/color"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Ripple is a canvas object that renders a radial ripple effect from a center
// point, clipped to a rounded rectangle shape. It is used for MD3-style touch
// feedback on interactive widgets.
type Ripple struct {
	baseObject

	center  geo.Position
	radius  float32
	color   color.Color
	opacity float32

	cornerRadius            float32
	topLeftCornerRadius     float32
	topRightCornerRadius    float32
	bottomRightCornerRadius float32
	bottomLeftCornerRadius  float32
}

// NewRipple creates a new ripple canvas object.
func NewRipple(c color.Color) *Ripple {
	return &Ripple{color: c}
}

// Refresh causes this ripple to be redrawn.
func (r *Ripple) Refresh() {
	Refresh(r)
}

// Hide will set this ripple to not be visible.
func (r *Ripple) Hide() {
	r.baseObject.Hide()

	repaint(r)
}

// Move the ripple to a new position, relative to its parent.
func (r *Ripple) Move(pos geo.Position) {
	if r.Position() == pos {
		return
	}

	r.baseObject.Move(pos)

	repaint(r)
}

// Resize sets a new size for the ripple.
func (r *Ripple) Resize(s geo.Size) {
	if s == r.Size() {
		return
	}

	r.baseObject.Resize(s)

	repaint(r)
}

// Center is where the ripple starts, from the top left of the shape it is on.
//
// Since: 2.0
func (r *Ripple) Center() geo.Position {
	own.Check()
	return r.center
}

// SetCenter changes [Ripple.Center] and draws the shape again.
//
// Since: 2.0
func (r *Ripple) SetCenter(pos geo.Position) {
	own.Check()
	if r.center == pos {
		return
	}
	r.center = pos
	changed(&r.node, r)
}

// Radius is how far the ripple has come.
//
// Since: 2.0
func (r *Ripple) Radius() float32 {
	own.Check()
	return r.radius
}

// SetRadius changes [Ripple.Radius] and draws the shape again.
//
// Since: 2.0
func (r *Ripple) SetRadius(radius float32) {
	own.Check()
	if r.radius == radius {
		return
	}
	r.radius = radius
	changed(&r.node, r)
}

// Color is the colour of the ripple, usually that of the content.
//
// Since: 2.0
func (r *Ripple) Color() color.Color {
	own.Check()
	return r.color
}

// SetColor changes [Ripple.Color] and draws the shape again.
//
// Since: 2.0
func (r *Ripple) SetColor(clr color.Color) {
	own.Check()
	was := r.color
	r.color = clr
	if !sameColor(was, clr) {
		changed(&r.node, r)
	}
}

// Opacity is how much the ripple covers what is under it, from 0 to 1.
//
// Since: 2.0
func (r *Ripple) Opacity() float32 {
	own.Check()
	return r.opacity
}

// SetOpacity changes [Ripple.Opacity] and draws the shape again.
//
// Since: 2.0
func (r *Ripple) SetOpacity(opacity float32) {
	own.Check()
	if r.opacity == opacity {
		return
	}
	r.opacity = opacity
	changed(&r.node, r)
}

// CornerRadius is the radius of the corners of the shape the ripple stays in.
//
// Since: 2.0
func (r *Ripple) CornerRadius() float32 {
	own.Check()
	return r.cornerRadius
}

// SetCornerRadius changes [Ripple.CornerRadius] and draws the shape again.
//
// Since: 2.0
func (r *Ripple) SetCornerRadius(radius float32) {
	own.Check()
	if r.cornerRadius == radius {
		return
	}
	r.cornerRadius = radius
	changed(&r.node, r)
}

// TopLeftCornerRadius is the radius of the top-left corner of the shape the
// ripple stays in. When not zero, it takes the place of [Ripple.CornerRadius]
// there, for a part that is rounded on one side only, such as the last segment of
// a segmented button.
//
// Since: 2.0
func (r *Ripple) TopLeftCornerRadius() float32 {
	own.Check()
	return r.topLeftCornerRadius
}

// SetTopLeftCornerRadius changes [Ripple.TopLeftCornerRadius] and draws the shape
// again.
//
// Since: 2.0
func (r *Ripple) SetTopLeftCornerRadius(radius float32) {
	own.Check()
	if r.topLeftCornerRadius == radius {
		return
	}
	r.topLeftCornerRadius = radius
	changed(&r.node, r)
}

// TopRightCornerRadius is the radius of the top-right corner of the shape the
// ripple stays in. When not zero, it takes the place of [Ripple.CornerRadius]
// there, for a part that is rounded on one side only, such as the last segment of
// a segmented button.
//
// Since: 2.0
func (r *Ripple) TopRightCornerRadius() float32 {
	own.Check()
	return r.topRightCornerRadius
}

// SetTopRightCornerRadius changes [Ripple.TopRightCornerRadius] and draws the
// shape again.
//
// Since: 2.0
func (r *Ripple) SetTopRightCornerRadius(radius float32) {
	own.Check()
	if r.topRightCornerRadius == radius {
		return
	}
	r.topRightCornerRadius = radius
	changed(&r.node, r)
}

// BottomRightCornerRadius is the radius of the bottom-right corner of the shape
// the ripple stays in. When not zero, it takes the place of [Ripple.CornerRadius]
// there, for a part that is rounded on one side only, such as the last segment of
// a segmented button.
//
// Since: 2.0
func (r *Ripple) BottomRightCornerRadius() float32 {
	own.Check()
	return r.bottomRightCornerRadius
}

// SetBottomRightCornerRadius changes [Ripple.BottomRightCornerRadius] and draws
// the shape again.
//
// Since: 2.0
func (r *Ripple) SetBottomRightCornerRadius(radius float32) {
	own.Check()
	if r.bottomRightCornerRadius == radius {
		return
	}
	r.bottomRightCornerRadius = radius
	changed(&r.node, r)
}

// BottomLeftCornerRadius is the radius of the bottom-left corner of the shape the
// ripple stays in. When not zero, it takes the place of [Ripple.CornerRadius]
// there, for a part that is rounded on one side only, such as the last segment of
// a segmented button.
//
// Since: 2.0
func (r *Ripple) BottomLeftCornerRadius() float32 {
	own.Check()
	return r.bottomLeftCornerRadius
}

// SetBottomLeftCornerRadius changes [Ripple.BottomLeftCornerRadius] and draws the
// shape again.
//
// Since: 2.0
func (r *Ripple) SetBottomLeftCornerRadius(radius float32) {
	own.Check()
	if r.bottomLeftCornerRadius == radius {
		return
	}
	r.bottomLeftCornerRadius = radius
	changed(&r.node, r)
}
