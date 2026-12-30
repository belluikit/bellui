package canvas

import (
	"image/color"
	"math"
	"slices"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Path)(nil)

// LineCap defines the shape at the endpoints of an open path stroke.
type LineCap uint8

const (
	// LineCapButt ends the stroke flush at the endpoint (default).
	LineCapButt LineCap = iota
	// LineCapRound ends the stroke with a semicircle at the endpoint.
	LineCapRound
	// LineCapSquare ends the stroke with a half-square at the endpoint.
	LineCapSquare
)

// LineJoin defines the shape at the junction of two path segments.
type LineJoin uint8

const (
	// LineJoinMiter joins segments with a sharp point (default).
	LineJoinMiter LineJoin = iota
	// LineJoinRound joins segments with a circular arc.
	LineJoinRound
	// LineJoinBevel joins segments with a flat cut.
	LineJoinBevel
)

// FillRule defines how the interior of a path is determined.
type FillRule uint8

const (
	// FillRuleWinding uses the non-zero winding rule (default).
	FillRuleWinding FillRule = iota
	// FillRuleEvenOdd uses the even-odd rule.
	FillRuleEvenOdd
)

// PathCommand identifies a path drawing command.
type PathCommand uint8

const (
	// PathMoveTo begins a new subpath at the given point.
	PathMoveTo PathCommand = iota
	// PathLineTo adds a straight line from the current point.
	PathLineTo
	// PathQuadTo adds a quadratic Bezier curve from the current point.
	PathQuadTo
	// PathCubicTo adds a cubic Bezier curve from the current point.
	PathCubicTo
	// PathClose closes the current subpath with a straight line back to the start.
	PathClose
)

// PathElement stores a single path command with its control points.
type PathElement struct {
	cmd    PathCommand
	points [3]geo.Position // MoveTo/LineTo: [0], QuadTo: [0]=ctrl [1]=end, CubicTo: [0]=ctrl1 [1]=ctrl2 [2]=end
}

// Cmd returns the path command.
func (e PathElement) Cmd() PathCommand { return e.cmd }

// Point returns the i-th control point (0, 1, or 2).
func (e PathElement) Point(i int) geo.Position { return e.points[i] }

// Path describes an arbitrary 2D vector path in a Bellui canvas.
// It supports fill, stroke with configurable width/caps/joins/dashes,
// and is rendered through the GPU pipeline.
type Path struct {
	baseObject

	fillColor   color.Color
	fillRule    FillRule
	strokeColor color.Color
	strokeWidth float32
	lineCap     LineCap
	lineJoin    LineJoin
	miterLimit  float32
	dashPattern []float32
	dashOffset  float32

	elements []PathElement
	asked    bool       // to be drawn, and no frame has taken that up since
	bounds   [4]float32 // cached bounding box: minX, minY, maxX, maxY
}

// MoveTo begins a new subpath at the given point.
func (p *Path) MoveTo(x, y float32) {
	own.Check()
	p.elements = append(p.elements, PathElement{
		cmd:    PathMoveTo,
		points: [3]geo.Position{geo.NewPos(x, y)},
	})
	p.updateBoundsForPoint(x, y)
	p.built()
}

// LineTo adds a straight line segment from the current point to (x, y).
func (p *Path) LineTo(x, y float32) {
	own.Check()
	p.elements = append(p.elements, PathElement{
		cmd:    PathLineTo,
		points: [3]geo.Position{geo.NewPos(x, y)},
	})
	p.updateBoundsForPoint(x, y)
	p.built()
}

// QuadTo adds a quadratic Bezier curve from the current point,
// with control point (cx, cy) and endpoint (x, y).
func (p *Path) QuadTo(cx, cy, x, y float32) {
	own.Check()
	p.elements = append(p.elements, PathElement{
		cmd:    PathQuadTo,
		points: [3]geo.Position{geo.NewPos(cx, cy), geo.NewPos(x, y)},
	})
	p.updateBoundsForPoint(cx, cy)
	p.updateBoundsForPoint(x, y)
	p.built()
}

// CubicTo adds a cubic Bezier curve from the current point,
// with control points (cx1, cy1), (cx2, cy2) and endpoint (x, y).
func (p *Path) CubicTo(cx1, cy1, cx2, cy2, x, y float32) {
	own.Check()
	p.elements = append(p.elements, PathElement{
		cmd:    PathCubicTo,
		points: [3]geo.Position{geo.NewPos(cx1, cy1), geo.NewPos(cx2, cy2), geo.NewPos(x, y)},
	})
	p.updateBoundsForPoint(cx1, cy1)
	p.updateBoundsForPoint(cx2, cy2)
	p.updateBoundsForPoint(x, y)
	p.built()
}

// Close closes the current subpath by drawing a straight line back to the
// starting point of the subpath.
func (p *Path) Close() {
	own.Check()
	p.elements = append(p.elements, PathElement{cmd: PathClose})
	p.built()
}

// Reset clears all path commands, restoring the path to an empty state.
func (p *Path) Reset() {
	own.Check()
	drawn := len(p.elements) != 0
	p.elements = p.elements[:0]
	p.bounds = [4]float32{math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	if drawn {
		p.built()
	}
}

// built draws the shape again after a change of its elements. It asks once for all
// that comes before the next frame, as a path can have thousands.
func (p *Path) built() {
	if !p.asked {
		p.asked = changed(&p.node, p)
	}
}

func (p *Path) taken() { p.asked = false }

// Elements returns the path elements. The returned slice must not be modified.
func (p *Path) Elements() []PathElement {
	own.Check()
	p.asked = false
	return p.elements
}

// Bounds returns the axis-aligned bounding box of the path's control points
// as (minX, minY, maxX, maxY) in path-local coordinates.
func (p *Path) Bounds() (minX, minY, maxX, maxY float32) {
	if len(p.elements) == 0 {
		return 0, 0, 0, 0
	}
	return p.bounds[0], p.bounds[1], p.bounds[2], p.bounds[3]
}

// Hide will set this path to not be visible.
func (p *Path) Hide() {
	p.baseObject.Hide()
	repaint(p)
}

// Move the path to a new position, relative to its parent / canvas.
func (p *Path) Move(pos geo.Position) {
	if p.Position() == pos {
		return
	}
	p.baseObject.Move(pos)
	repaint(p)
}

// Refresh causes this path to be redrawn with its configured state.
func (p *Path) Refresh() {
	Refresh(p)
}

// Resize on a path updates the size of this object.
func (p *Path) Resize(s geo.Size) {
	if s == p.Size() {
		return
	}
	p.baseObject.Resize(s)
	redraw(p)
}

func (p *Path) updateBoundsForPoint(x, y float32) {
	if x < p.bounds[0] {
		p.bounds[0] = x
	}
	if y < p.bounds[1] {
		p.bounds[1] = y
	}
	if x > p.bounds[2] {
		p.bounds[2] = x
	}
	if y > p.bounds[3] {
		p.bounds[3] = y
	}
}

// NewPath creates a new Path and calls the build function to construct it.
func NewPath(build func(*Path)) *Path {
	p := &Path{
		bounds: [4]float32{math.MaxFloat32, math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32},
	}
	if build != nil {
		build(p)
	}
	return p
}

// FillColor is the colour inside the path. Nil fills nothing.
//
// Since: 2.0
func (p *Path) FillColor() color.Color {
	own.Check()
	return p.fillColor
}

// SetFillColor changes [Path.FillColor] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetFillColor(fillColor color.Color) {
	own.Check()
	was := p.fillColor
	p.fillColor = fillColor
	if !sameColor(was, fillColor) {
		changed(&p.node, p)
	}
}

// FillRule is which parts are inside a path that crosses itself.
//
// Since: 2.0
func (p *Path) FillRule() FillRule {
	own.Check()
	return p.fillRule
}

// SetFillRule changes [Path.FillRule] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetFillRule(rule FillRule) {
	own.Check()
	if p.fillRule == rule {
		return
	}
	p.fillRule = rule
	changed(&p.node, p)
}

// StrokeColor is the colour of the line along the path.
//
// Since: 2.0
func (p *Path) StrokeColor() color.Color {
	own.Check()
	return p.strokeColor
}

// SetStrokeColor changes [Path.StrokeColor] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetStrokeColor(strokeColor color.Color) {
	own.Check()
	was := p.strokeColor
	p.strokeColor = strokeColor
	if !sameColor(was, strokeColor) {
		changed(&p.node, p)
	}
}

// StrokeWidth is how wide the line along the path is.
//
// Since: 2.0
func (p *Path) StrokeWidth() float32 {
	own.Check()
	return p.strokeWidth
}

// SetStrokeWidth changes [Path.StrokeWidth] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetStrokeWidth(strokeWidth float32) {
	own.Check()
	if p.strokeWidth == strokeWidth {
		return
	}
	p.strokeWidth = strokeWidth
	changed(&p.node, p)
}

// LineCap is how the line ends.
//
// Since: 2.0
func (p *Path) LineCap() LineCap {
	own.Check()
	return p.lineCap
}

// SetLineCap changes [Path.LineCap] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetLineCap(end LineCap) {
	own.Check()
	if p.lineCap == end {
		return
	}
	p.lineCap = end
	changed(&p.node, p)
}

// LineJoin is how two parts of the line meet.
//
// Since: 2.0
func (p *Path) LineJoin() LineJoin {
	own.Check()
	return p.lineJoin
}

// SetLineJoin changes [Path.LineJoin] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetLineJoin(join LineJoin) {
	own.Check()
	if p.lineJoin == join {
		return
	}
	p.lineJoin = join
	changed(&p.node, p)
}

// MiterLimit is how far a [LineJoinMiter] corner may reach, in half widths of the
// line. 0 is the default, 4.
//
// Since: 2.0
func (p *Path) MiterLimit() float32 {
	own.Check()
	return p.miterLimit
}

// SetMiterLimit changes [Path.MiterLimit] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetMiterLimit(limit float32) {
	own.Check()
	if p.miterLimit == limit {
		return
	}
	p.miterLimit = limit
	changed(&p.node, p)
}

// DashPattern is how long each dash and each gap after it is. It is a copy.
// Without any the line is solid.
//
// Since: 2.0
func (p *Path) DashPattern() []float32 {
	own.Check()
	return slices.Clone(p.dashPattern)
}

// SetDashPattern changes [Path.DashPattern] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetDashPattern(pattern []float32) {
	own.Check()
	if slices.Equal(p.dashPattern, pattern) {
		return
	}
	p.dashPattern = slices.Clone(pattern)
	changed(&p.node, p)
}

// DashOffset is how far into the dash pattern the line starts.
//
// Since: 2.0
func (p *Path) DashOffset() float32 {
	own.Check()
	return p.dashOffset
}

// SetDashOffset changes [Path.DashOffset] and draws the shape again.
//
// Since: 2.0
func (p *Path) SetDashOffset(offset float32) {
	own.Check()
	if p.dashOffset == offset {
		return
	}
	p.dashOffset = offset
	changed(&p.node, p)
}
