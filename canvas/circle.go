package canvas

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Circle)(nil)

// Circle describes a colored circle primitive in a Bellui canvas
type Circle struct {
	node      tree.Node
	position1 geo.Position // top left
	position2 geo.Position // bottom right
	hidden    bool         // Is this circle currently hidden

	fillColor   color.Color
	strokeColor color.Color
	strokeWidth float32

	transform geo.Matrix
}

// NewCircle returns a new Circle instance
func NewCircle(color color.Color) *Circle {
	return &Circle{fillColor: color}
}

// Hide will set this circle to not be visible
func (c *Circle) Hide() {
	own.Check()
	changed := !c.hidden
	c.hidden = true
	if changed {
		c.node.Changed()
	}

	repaint(c)
}

// MinSize for a Circle simply returns Size{1, 1} as there is no
// explicit content
func (c *Circle) MinSize() geo.Size {
	return geo.NewSize(1, 1)
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (c *Circle) HeightForWidth(float32) float32 { return c.MinSize().Height }

// Move the circle object to a new position, relative to its parent / canvas
func (c *Circle) Move(pos geo.Position) {
	own.Check()
	if c.position1 == pos {
		return
	}

	size := c.size()
	c.position1 = pos
	c.position2 = c.position1.Add(size)

	repaint(c)
}

// Position gets the current top-left position of this circle object, relative to its parent / canvas
func (c *Circle) Position() geo.Position {
	own.Check()
	return c.position1
}

// Refresh causes this object to be redrawn with its configured state.
func (c *Circle) Refresh() {
	Refresh(c)
}

// Resize sets a new bottom-right position for the circle object
// A change of size also refreshes it, so a caller need not call Refresh after it.
func (c *Circle) Resize(size geo.Size) {
	own.Check()
	if size == c.size() {
		return
	}

	c.position2 = c.position1.Add(size)

	redraw(c)
}

// Show will set this circle to be visible
func (c *Circle) Show() {
	own.Check()
	changed := c.hidden
	c.hidden = false
	if changed {
		paintgen.Changed()
		c.node.Changed()
	}

	c.Refresh()
}

// Size returns the current size of bounding box for this circle object
func (c *Circle) Size() geo.Size {
	own.Check()
	return c.size()
}

func (c *Circle) size() geo.Size {
	return geo.NewSize(
		float32(math.Abs(float64(c.position2.X)-float64(c.position1.X))),
		float32(math.Abs(float64(c.position2.Y)-float64(c.position1.Y))),
	)
}

// Transform returns the local affine transform of this circle.
// If no transform has been set, it returns the identity matrix.
func (c *Circle) Transform() geo.Matrix {
	own.Check()
	if c.transform == (geo.Matrix{}) {
		return geo.Identity()
	}
	return c.transform
}

// SetTransform sets the local affine transform for this circle.
// Use [geo.Identity] to clear the transform.
func (c *Circle) SetTransform(m geo.Matrix) {
	own.Check()
	changed := !sameTransform(c.transform, m)
	c.transform = m
	if changed {
		paintgen.Changed()
		c.node.WantFrame()
	}
}

// Visible returns true if this circle is visible, false otherwise
func (c *Circle) Visible() bool {
	own.Check()
	return !c.hidden
}

// TreeNode is the object's place in the object tree, for Bellui's own use.
func (c *Circle) TreeNode() *tree.Node { return &c.node }

func (c *Circle) noteDrawn(core.CanvasObject) { c.node.Drawn(c) }

// FillColor is the colour inside the circle. Nil fills nothing.
//
// Since: 2.0
func (c *Circle) FillColor() color.Color {
	own.Check()
	return c.fillColor
}

// SetFillColor changes [Circle.FillColor] and draws the shape again.
//
// Since: 2.0
func (c *Circle) SetFillColor(fillColor color.Color) {
	own.Check()
	was := c.fillColor
	c.fillColor = fillColor
	if !sameColor(was, fillColor) {
		changed(&c.node, c)
	}
}

// StrokeColor is the colour of the line around the circle.
//
// Since: 2.0
func (c *Circle) StrokeColor() color.Color {
	own.Check()
	return c.strokeColor
}

// SetStrokeColor changes [Circle.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (c *Circle) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := c.strokeColor
	c.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&c.node, c)
	}
}

// StrokeWidth is how wide the line around the circle is.
//
// Since: 2.0
func (c *Circle) StrokeWidth() float32 {
	own.Check()
	return c.strokeWidth
}

// SetStrokeWidth changes [Circle.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (c *Circle) SetStrokeWidth(strokeWidth float32) {
	own.Check()
	if c.strokeWidth == strokeWidth {
		return
	}
	c.strokeWidth = strokeWidth
	changed(&c.node, c)
}

// Position1 is the top left of the box the circle is in.
//
// Since: 2.0
func (c *Circle) Position1() geo.Position {
	own.Check()
	return c.position1
}

// SetPosition1 changes [Circle.Position1] and draws the shape again.
//
// Since: 2.0
func (c *Circle) SetPosition1(pos geo.Position) {
	own.Check()
	if c.position1 == pos {
		return
	}
	c.position1 = pos
	changed(&c.node, c)
}

// Position2 is the bottom right of the box the circle is in.
//
// Since: 2.0
func (c *Circle) Position2() geo.Position {
	own.Check()
	return c.position2
}

// SetPosition2 changes [Circle.Position2] and draws the shape again.
//
// Since: 2.0
func (c *Circle) SetPosition2(pos geo.Position) {
	own.Check()
	if c.position2 == pos {
		return
	}
	c.position2 = pos
	changed(&c.node, c)
}
