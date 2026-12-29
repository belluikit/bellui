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
var _ core.CanvasObject = (*Line)(nil)

// Line describes a colored line primitive in a Bellui canvas.
// Lines are special as they can have a negative width or height to indicate
// an inverse slope (i.e. slope up vs down).
type Line struct {
	node      tree.Node
	Position1 geo.Position // The current top-left position of the Line
	Position2 geo.Position // The current bottom-right position of the Line
	hidden    bool         // Is this Line currently hidden

	StrokeColor color.Color // The line stroke color
	StrokeWidth float32     // The stroke width of the line

	transform geo.Matrix
}

// Size returns the current size of bounding box for this line object
func (l *Line) Size() geo.Size {
	own.Check()
	return l.size()
}

func (l *Line) size() geo.Size {
	return geo.NewSize(
		float32(math.Abs(float64(l.Position2.X)-float64(l.Position1.X))),
		float32(math.Abs(float64(l.Position2.Y)-float64(l.Position1.Y))),
	)
}

// Resize sets a new bottom-right position for the line object, then it will then be refreshed.
func (l *Line) Resize(size geo.Size) {
	own.Check()
	if size == l.size() {
		return
	}

	if l.Position1.X <= l.Position2.X {
		l.Position2.X = l.Position1.X + size.Width
	} else {
		l.Position1.X = l.Position2.X + size.Width
	}
	if l.Position1.Y <= l.Position2.Y {
		l.Position2.Y = l.Position1.Y + size.Height
	} else {
		l.Position1.Y = l.Position2.Y + size.Height
	}
	redraw(l)
}

// Position gets the current top-left position of this line object, relative to its parent / canvas
func (l *Line) Position() geo.Position {
	own.Check()
	return l.topLeft()
}

func (l *Line) topLeft() geo.Position {
	return geo.NewPos(geo.Min(l.Position1.X, l.Position2.X), geo.Min(l.Position1.Y, l.Position2.Y))
}

// Move the line object to a new position, relative to its parent / canvas
func (l *Line) Move(pos geo.Position) {
	own.Check()
	oldPos := l.topLeft()
	if oldPos == pos {
		return
	}

	deltaX := pos.X - oldPos.X
	deltaY := pos.Y - oldPos.Y

	l.Position1 = l.Position1.AddXY(deltaX, deltaY)
	l.Position2 = l.Position2.AddXY(deltaX, deltaY)
	repaint(l)
}

// MinSize for a Line simply returns Size{1, 1} as there is no
// explicit content
func (l *Line) MinSize() geo.Size {
	return geo.NewSize(1, 1)
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (l *Line) HeightForWidth(float32) float32 { return l.MinSize().Height }

// Transform returns the local affine transform of this line.
// If no transform has been set, it returns the identity matrix.
func (l *Line) Transform() geo.Matrix {
	own.Check()
	if l.transform == (geo.Matrix{}) {
		return geo.Identity()
	}
	return l.transform
}

// SetTransform sets the local affine transform for this line.
// Use [geo.Identity] to clear the transform.
func (l *Line) SetTransform(m geo.Matrix) {
	own.Check()
	changed := !sameTransform(l.transform, m)
	l.transform = m
	if changed {
		paintgen.Changed()
		l.node.WantFrame()
	}
}

// Visible returns true if this line is visible, false otherwise
func (l *Line) Visible() bool {
	own.Check()
	return !l.hidden
}

// Show will set this line to be visible
func (l *Line) Show() {
	own.Check()
	changed := l.hidden
	l.hidden = false
	if changed {
		paintgen.Changed()
		l.node.Changed()
	}

	l.Refresh()
}

// Hide will set this line to not be visible
func (l *Line) Hide() {
	own.Check()
	changed := !l.hidden
	l.hidden = true
	if changed {
		l.node.Changed()
	}

	repaint(l)
}

// Refresh causes this line to be redrawn with its configured state.
func (l *Line) Refresh() {
	Refresh(l)
}

// NewLine returns a new Line instance
func NewLine(color color.Color) *Line {
	return &Line{
		StrokeColor: color,
		StrokeWidth: 1,
	}
}

// TreeNode is the object's place in the object tree, for Bellui's own use.
func (l *Line) TreeNode() *tree.Node { return &l.node }

func (l *Line) noteDrawn(core.CanvasObject) { l.node.Drawn(l) }
