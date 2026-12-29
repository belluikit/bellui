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
	Position1 geo.Position // The current top-left position of the Circle
	Position2 geo.Position // The current bottomright position of the Circle
	hidden    bool         // Is this circle currently hidden

	FillColor   color.Color // The circle fill color
	StrokeColor color.Color // The circle stroke color
	StrokeWidth float32     // The stroke width of the circle

	transform geo.Matrix
}

// NewCircle returns a new Circle instance
func NewCircle(color color.Color) *Circle {
	return &Circle{FillColor: color}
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
	if c.Position1 == pos {
		return
	}

	size := c.size()
	c.Position1 = pos
	c.Position2 = c.Position1.Add(size)

	repaint(c)
}

// Position gets the current top-left position of this circle object, relative to its parent / canvas
func (c *Circle) Position() geo.Position {
	own.Check()
	return c.Position1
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

	c.Position2 = c.Position1.Add(size)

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
		float32(math.Abs(float64(c.Position2.X)-float64(c.Position1.X))),
		float32(math.Abs(float64(c.Position2.Y)-float64(c.Position1.Y))),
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
