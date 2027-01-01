package canvas

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*TextOnPath)(nil)

// TextOnPath describes text that follows a path, with each glyph
// positioned and rotated along the path's arc length.
//
// Since: 1.0
type TextOnPath struct {
	baseObject

	color         color.Color
	text          string
	textSize      float32
	textStyle     bellui.TextStyle
	fontSource    bellui.Resource
	offset        float32
	baselineShift float32

	elements []PathElement
	asked    bool       // to be drawn, and no frame has taken that up since
	bounds   [4]float32 // cached bounding box: minX, minY, maxX, maxY
}

// MoveTo begins a new subpath at the given point.
func (t *TextOnPath) MoveTo(x, y float32) {
	own.Check()
	t.elements = append(t.elements, PathElement{
		cmd:    PathMoveTo,
		points: [3]geo.Position{geo.NewPos(x, y)},
	})
	t.updateBoundsForPoint(x, y)
	t.built()
}

// LineTo adds a straight line segment from the current point to (x, y).
func (t *TextOnPath) LineTo(x, y float32) {
	own.Check()
	t.elements = append(t.elements, PathElement{
		cmd:    PathLineTo,
		points: [3]geo.Position{geo.NewPos(x, y)},
	})
	t.updateBoundsForPoint(x, y)
	t.built()
}

// QuadTo adds a quadratic Bezier curve from the current point,
// with control point (cx, cy) and endpoint (x, y).
func (t *TextOnPath) QuadTo(cx, cy, x, y float32) {
	own.Check()
	t.elements = append(t.elements, PathElement{
		cmd:    PathQuadTo,
		points: [3]geo.Position{geo.NewPos(cx, cy), geo.NewPos(x, y)},
	})
	t.updateBoundsForPoint(cx, cy)
	t.updateBoundsForPoint(x, y)
	t.built()
}

// CubicTo adds a cubic Bezier curve from the current point,
// with control points (cx1, cy1), (cx2, cy2) and endpoint (x, y).
func (t *TextOnPath) CubicTo(cx1, cy1, cx2, cy2, x, y float32) {
	own.Check()
	t.elements = append(t.elements, PathElement{
		cmd:    PathCubicTo,
		points: [3]geo.Position{geo.NewPos(cx1, cy1), geo.NewPos(cx2, cy2), geo.NewPos(x, y)},
	})
	t.updateBoundsForPoint(cx1, cy1)
	t.updateBoundsForPoint(cx2, cy2)
	t.updateBoundsForPoint(x, y)
	t.built()
}

// Close closes the current subpath by drawing a straight line back to the
// starting point of the subpath.
func (t *TextOnPath) Close() {
	own.Check()
	t.elements = append(t.elements, PathElement{cmd: PathClose})
	t.built()
}

// Reset clears all path commands.
func (t *TextOnPath) Reset() {
	own.Check()
	drawn := len(t.elements) != 0
	t.elements = t.elements[:0]
	t.bounds = [4]float32{math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	if drawn {
		t.built()
	}
}

// built draws the shape again after a change of its elements. It asks once for all
// that comes before the next frame, as a path can have thousands.
func (t *TextOnPath) built() {
	if !t.asked {
		t.asked = changed(&t.node, t)
	}
}

func (t *TextOnPath) taken() { t.asked = false }

// Elements returns the path elements. The returned slice must not be modified.
func (t *TextOnPath) Elements() []PathElement {
	own.Check()
	t.asked = false
	return t.elements
}

// Hide will set this text to not be visible.
func (t *TextOnPath) Hide() {
	t.baseObject.Hide()
	repaint(t)
}

// MinSize returns the minimum size based on the path bounds expanded by
// the text height (glyphs can extend beyond the path due to rotation).
func (t *TextOnPath) MinSize() geo.Size {
	t.asked = false
	if len(t.elements) == 0 || t.text == "" {
		return geo.Size{}
	}

	textSize, _ := cache.MeasureText(t, t.text, t.textSize, t.textStyle, t.fontSource)
	pad := textSize.Height // glyphs can rotate, extending beyond path bounds

	minX, minY := t.bounds[0], t.bounds[1]
	maxX, maxY := t.bounds[2], t.bounds[3]
	if minX > maxX { // no points added
		return textSize
	}

	w := maxX - minX + pad*2
	h := maxY - minY + pad*2
	return geo.NewSize(w, h)
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (t *TextOnPath) HeightForWidth(float32) float32 { return t.MinSize().Height }

// Move the text on path to a new position, relative to its parent / canvas.
func (t *TextOnPath) Move(pos geo.Position) {
	if t.Position() == pos {
		return
	}
	t.baseObject.Move(pos)
	repaint(t)
}

// Resize updates the size of this object.
func (t *TextOnPath) Resize(s geo.Size) {
	if s == t.Size() {
		return
	}
	t.baseObject.Resize(s)
	redraw(t)
}

// SetMinSize has no effect as the smallest size is based on the path and text content.
func (t *TextOnPath) SetMinSize(geo.Size) {
	// no-op
}

// Refresh causes this text on path to be redrawn with its configured state.
func (t *TextOnPath) Refresh() {
	Refresh(t)
}

func (t *TextOnPath) updateBoundsForPoint(x, y float32) {
	if x < t.bounds[0] {
		t.bounds[0] = x
	}
	if y < t.bounds[1] {
		t.bounds[1] = y
	}
	if x > t.bounds[2] {
		t.bounds[2] = x
	}
	if y > t.bounds[3] {
		t.bounds[3] = y
	}
}

// NewTextOnPath creates a new TextOnPath and calls the build function to construct the path.
//
// Since: 1.0
func NewTextOnPath(text string, color color.Color, buildPath func(*TextOnPath)) *TextOnPath {
	t := &TextOnPath{
		color:    color,
		text:     text,
		textSize: theme.TextSize(),
		bounds:   [4]float32{math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32},
	}
	if buildPath != nil {
		buildPath(t)
	}
	return t
}

// noteDrawn does not measure, as that costs more than what it may save.
func (t *TextOnPath) noteDrawn(core.CanvasObject) { t.node.Changed() }

// Text is the string that is drawn.
//
// Since: 2.0
func (t *TextOnPath) Text() string {
	own.Check()
	return t.text
}

// SetText changes [TextOnPath.Text] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetText(text string) {
	own.Check()
	if t.text == text {
		return
	}
	t.text = text
	changed(&t.node, t)
}

// Color is the colour of the text.
//
// Since: 2.0
func (t *TextOnPath) Color() color.Color {
	own.Check()
	return t.color
}

// SetColor changes [TextOnPath.Color] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetColor(clr color.Color) {
	own.Check()
	was := t.color
	t.color = clr
	if !sameColor(was, clr) {
		changed(&t.node, t)
	}
}

// TextSize is the size of the text.
//
// Since: 2.0
func (t *TextOnPath) TextSize() float32 {
	own.Check()
	return t.textSize
}

// SetTextSize changes [TextOnPath.TextSize] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetTextSize(size float32) {
	own.Check()
	if t.textSize == size {
		return
	}
	t.textSize = size
	changed(&t.node, t)
}

// TextStyle is the style of the whole text. Its Weight, LineHeightScale and
// LetterSpacing are pointers and are compared as such, so give a new pointer to
// change one.
//
// Since: 2.0
func (t *TextOnPath) TextStyle() bellui.TextStyle {
	own.Check()
	return t.textStyle
}

// SetTextStyle changes [TextOnPath.TextStyle] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetTextStyle(style bellui.TextStyle) {
	own.Check()
	if t.textStyle == style {
		return
	}
	t.textStyle = style
	changed(&t.node, t)
}

// FontSource is the font used in place of that of the theme, or nil.
//
// Since: 2.0
func (t *TextOnPath) FontSource() bellui.Resource {
	own.Check()
	return t.fontSource
}

// SetFontSource changes [TextOnPath.FontSource] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetFontSource(source bellui.Resource) {
	own.Check()
	if same.Value(t.fontSource, source) {
		return
	}
	t.fontSource = source
	changed(&t.node, t)
}

// Offset is how far along the path the text starts. 0 is the first point of the
// path.
//
// Since: 2.0
func (t *TextOnPath) Offset() float32 {
	own.Check()
	return t.offset
}

// SetOffset changes [TextOnPath.Offset] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetOffset(offset float32) {
	own.Check()
	if t.offset == offset {
		return
	}
	t.offset = offset
	changed(&t.node, t)
}

// BaselineShift is how far the text is above the path. Below 0 it is under it.
// With 0 its baseline is on the path.
//
// Since: 2.0
func (t *TextOnPath) BaselineShift() float32 {
	own.Check()
	return t.baselineShift
}

// SetBaselineShift changes [TextOnPath.BaselineShift] and draws the shape again.
//
// Since: 2.0
func (t *TextOnPath) SetBaselineShift(shift float32) {
	own.Check()
	if t.baselineShift == shift {
		return
	}
	t.baselineShift = shift
	changed(&t.node, t)
}
