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
	position1 geo.Position // where it starts
	position2 geo.Position // where it ends
	hidden    bool         // Is this Line currently hidden

	strokeColor color.Color
	strokeWidth float32

	transform geo.Matrix
}

// Size returns the current size of bounding box for this line object
func (l *Line) Size() geo.Size {
	own.Check()
	return l.size()
}

func (l *Line) size() geo.Size {
	return geo.NewSize(
		float32(math.Abs(float64(l.position2.X)-float64(l.position1.X))),
		float32(math.Abs(float64(l.position2.Y)-float64(l.position1.Y))),
	)
}

// Resize sets a new bottom-right position for the line object, then it will then be refreshed.
func (l *Line) Resize(size geo.Size) {
	own.Check()
	if size == l.size() {
		return
	}

	if l.position1.X <= l.position2.X {
		l.position2.X = l.position1.X + size.Width
	} else {
		l.position1.X = l.position2.X + size.Width
	}
	if l.position1.Y <= l.position2.Y {
		l.position2.Y = l.position1.Y + size.Height
	} else {
		l.position1.Y = l.position2.Y + size.Height
	}
	redraw(l)
}

// Position gets the current top-left position of this line object, relative to its parent / canvas
func (l *Line) Position() geo.Position {
	own.Check()
	return l.topLeft()
}

func (l *Line) topLeft() geo.Position {
	return geo.NewPos(geo.Min(l.position1.X, l.position2.X), geo.Min(l.position1.Y, l.position2.Y))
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

	l.position1 = l.position1.AddXY(deltaX, deltaY)
	l.position2 = l.position2.AddXY(deltaX, deltaY)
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
		strokeColor: color,
		strokeWidth: 1,
	}
}

// TreeNode is the object's place in the object tree, for Bellui's own use.
func (l *Line) TreeNode() *tree.Node { return &l.node }

func (l *Line) noteDrawn(core.CanvasObject) { l.node.Drawn(l) }

// StrokeColor is the colour of the line.
//
// Since: 2.0
func (l *Line) StrokeColor() color.Color {
	own.Check()
	return l.strokeColor
}

// SetStrokeColor changes [Line.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (l *Line) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := l.strokeColor
	l.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&l.node, l)
	}
}

// StrokeWidth is how wide the line is drawn.
//
// Since: 2.0
func (l *Line) StrokeWidth() float32 {
	own.Check()
	return l.strokeWidth
}

// SetStrokeWidth changes [Line.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (l *Line) SetStrokeWidth(strokeWidth float32) {
	own.Check()
	if l.strokeWidth == strokeWidth {
		return
	}
	l.strokeWidth = strokeWidth
	changed(&l.node, l)
}

// Position1 is where the line starts.
//
// Since: 2.0
func (l *Line) Position1() geo.Position {
	own.Check()
	return l.position1
}

// SetPosition1 changes [Line.Position1] and draws the shape again.
//
// Since: 2.0
func (l *Line) SetPosition1(pos geo.Position) {
	own.Check()
	if l.position1 == pos {
		return
	}
	l.position1 = pos
	changed(&l.node, l)
}

// Position2 is where the line ends.
//
// Since: 2.0
func (l *Line) Position2() geo.Position {
	own.Check()
	return l.position2
}

// SetPosition2 changes [Line.Position2] and draws the shape again.
//
// Since: 2.0
func (l *Line) SetPosition2(pos geo.Position) {
	own.Check()
	if l.position2 == pos {
		return
	}
	l.position2 = pos
	changed(&l.node, l)
}
