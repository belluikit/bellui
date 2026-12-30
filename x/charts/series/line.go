package series

import (
	"image/color"
	"math"
	"slices"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/barlayout"
	"github.com/belluikit/bellui/x/charts/v2/internal/mathutil"
	"github.com/belluikit/bellui/x/charts/v2/internal/polyfill"
	"github.com/belluikit/bellui/x/charts/v2/internal/pool"
)

// LineSeries configures a line chart series.
// Use math.NaN() in Data to represent null/missing values. Against a category Y
// axis the line runs along it and the values are on the X axis, as a BarSeries'
// are.
type LineSeries struct {
	SeriesName string
	Data       []float64

	XAxisIndex int
	YAxisIndex int

	Symbol     SymbolType
	SymbolSize float32
	Smooth     bool // a curve through the points instead of straight lines; not with Step
	Step       StepType
	Stack      string // stack group name

	// ConnectNulls draws dashed lines across null gaps instead of breaking the line.
	ConnectNulls bool

	LineStyle LineStyle
	AreaStyle *AreaStyle // nil = no area fill
}

// SeriesType returns TypeLine.
func (s *LineSeries) SeriesType() Type { return TypeLine }

// Name returns the series display name.
func (s *LineSeries) Name() string { return s.SeriesName }

func (s *LineSeries) sealed() {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *LineSeries) SeriesColor() color.Color { return s.LineStyle.Color }

// GetYAxisIndex returns the Y axis index for this series.
func (s *LineSeries) GetYAxisIndex() int { return s.YAxisIndex }

// StackGroup returns the stack group name.
func (s *LineSeries) StackGroup() string { return s.Stack }

// StackData returns the data used for stack offset calculations.
func (s *LineSeries) StackData() []float64 { return s.Data }

// RegisterHitAreas registers point-based hit areas for the line series.
func (s *LineSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	size := ResolveFloat32(s.SymbolSize, DefaultLineSymbolSize)
	reach := func(i int, v float64) float32 {
		if s.Symbol == SymbolNone {
			return hitSlack
		}
		return barlayout.SizeOf(coordSys, float64(i), v, size) / 2
	}
	place := placementOf(coordSys)
	points := make([]HitPoint, 0, len(s.Data))
	for i, v := range s.Data {
		if math.IsNaN(v) {
			continue
		}
		base := barlayout.BaseOf(coordSys, i)
		pos := place.at(i, v+base)
		if !inView(pos, reach(i, v), plotRect) {
			continue
		}
		points = append(points, HitPoint{
			DataIndex: i,
			PixelPos:  pos,
			Value:     HitValue{X: float64(i), Y: v, StackBase: base},
		})
	}
	collector.AddHitPoints(seriesIndex, s.SeriesName, TypeLine, points)
}

// AppendValues appends data points to the line series.
func (s *LineSeries) AppendValues(values ...float64) {
	s.Data = append(s.Data, values...)
}

// DataRange returns the data extent for axis scaling.
func (s *LineSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	if len(s.Data) == 0 {
		return 0, 0, 0, 0
	}
	xMin, xMax = 0, float64(len(s.Data)-1)
	yMin, yMax = math.Inf(1), math.Inf(-1)
	for _, v := range s.Data {
		if math.IsNaN(v) {
			continue
		}
		if v < yMin {
			yMin = v
		}
		if v > yMax {
			yMax = v
		}
	}
	return
}

// lineRenderer renders a LineSeries as canvas objects.
type lineRenderer struct{}

func (r *lineRenderer) Render(ctx RenderContext) []core.CanvasObject {
	ls, ok := ctx.Series.(*LineSeries)
	if !ok || len(ls.Data) == 0 {
		return nil
	}

	var objects []core.CanvasObject
	lineColor := ResolveColor(ls.LineStyle.Color, ctx.Color)
	lineWidth := ResolveFloat32(ls.LineStyle.Width, DefaultLineWidth)
	dashLen, gapLen := resolveDash(ls.LineStyle.Dash)
	dashed := dashLen > 0

	symbolSize := ResolveFloat32(ls.SymbolSize, DefaultLineSymbolSize)

	place := placementOf(ctx.Coord)

	// Auto-downsample via LTTB if data exceeds the pixels it runs along
	data := ls.Data
	dataIndices := make([]int, len(data))
	for i := range dataIndices {
		dataIndices[i] = i
	}
	threshold := int(place.across(geo.NewPos(ctx.Viewport.W, ctx.Viewport.H)))
	if threshold < 10 {
		threshold = 10
	}
	if len(data) > threshold {
		data, dataIndices = mathutil.DownsampleFloat64(ls.Data, threshold)
	}

	// Apply stack offset if stacked
	var stackBase []float64
	if ls.Stack != "" && ctx.StackOffsets != nil {
		stackBase = ctx.StackOffsets[ls.Stack]
	}

	// rising is where value v at index i is drawn: on its way up from the
	// axis's zero during the entrance animation.
	rising := func(i int, v float64) geo.Position {
		pos := place.at(i, v)
		if ctx.Animate && ctx.AnimProgress < 1 {
			from := place.along(place.at(i, 0))
			pos = place.pos(place.across(pos), mathutil.LerpF32(from, place.along(pos), ctx.AnimProgress))
		}
		return pos
	}

	// Compute pixel positions for data points (NaN = null/missing)
	points := make([]geo.Position, len(data))
	isNull := make([]bool, len(data))
	for di, y := range data {
		i := dataIndices[di]
		if math.IsNaN(y) {
			isNull[di] = true
			points[di] = geo.NewPos(0, 0)
			continue
		}
		offset := 0.0
		if stackBase != nil && i < len(stackBase) {
			offset = stackBase[i]
		}
		points[di] = rising(i, y+offset)
	}

	// Clip bounds
	clipMinX := ctx.Viewport.X
	clipMinY := ctx.Viewport.Y
	clipMaxX := ctx.Viewport.X + ctx.Viewport.W
	clipMaxY := ctx.Viewport.Y + ctx.Viewport.H

	// The edge is drawn run by run: a null ends one.
	type run struct{ from, to int } // indices into points, to excluded
	var runs []run
	for i := 0; i < len(points); i++ {
		if isNull[i] {
			continue
		}
		from := i
		for i < len(points) && !isNull[i] {
			i++
		}
		runs = append(runs, run{from, i})
	}
	edge := func(pts []geo.Position) []geo.Position {
		if ls.Step != StepNone {
			return place.flip(stepLine(place.flip(pts), ls.Step))
		}
		if ls.Smooth {
			return place.flip(smoothLine(place.flip(pts)))
		}
		return pts
	}

	// Area fill: from the edge down to what is under it, which is the rest of
	// its stack, or the axis's zero.
	if ls.AreaStyle != nil {
		fill := areaColor(ls.AreaStyle, lineColor)
		under := func(di int) geo.Position {
			base := 0.0
			if i := dataIndices[di]; i < len(stackBase) {
				base = stackBase[i]
			}
			return rising(dataIndices[di], base) // with the edge
		}
		for _, r := range runs {
			bottom := make([]geo.Position, 0, r.to-r.from)
			for di := r.from; di < r.to; di++ {
				bottom = append(bottom, under(di))
			}
			if stackBase != nil {
				bottom = edge(bottom)
			}
			shape := slices.Clone(edge(points[r.from:r.to]))
			slices.Reverse(bottom)
			if path := polyfill.Fill(append(shape, bottom...), fill, ctx.Viewport); path != nil {
				objects = append(objects, path)
			}
		}
	}

	// Line segments, clipped to the viewport
	for ri, r := range runs {
		line := edge(points[r.from:r.to])
		switch {
		case dashed:
			objects = append(objects, dashedPolyline(line, lineColor, lineWidth, dashLen, gapLen, ctx.Viewport)...)
		case ls.Smooth && ls.Step == StepNone:
			objects = append(objects, strokedPolylines(line, lineColor, lineWidth, ctx.Viewport)...)
		default:
			for i := 1; i < len(line); i++ {
				if seg := newPooledClippedLine(ctx.Pool, line[i-1], line[i], lineColor, lineWidth, clipMinX, clipMinY, clipMaxX, clipMaxY); seg != nil {
					objects = append(objects, seg)
				}
			}
		}
		// Across a gap, a dashed line to the next run
		if ls.ConnectNulls && ri+1 < len(runs) {
			objects = append(objects, renderDashedLineClipped(points[r.to-1], points[runs[ri+1].from],
				lineColor, lineWidth, 6, 4, clipMinX, clipMinY, clipMaxX, clipMaxY)...)
		}
	}

	// Draw symbols at data points (skip nulls, skip if too dense, clip to viewport)
	if ls.Symbol != SymbolNone && len(points) <= 200 {
		for di, pos := range points {
			if isNull[di] {
				continue
			}
			x, y := float64(dataIndices[di]), data[di]
			size := ctx.Items.Size(x, y, symbolSize)
			half := size / 2
			if pos.X+half < clipMinX || pos.X-half > clipMaxX ||
				pos.Y+half < clipMinY || pos.Y-half > clipMaxY {
				continue
			}
			sym := CreatePooledSymbol(ctx.Pool, ls.Symbol, size, pos, ctx.Items.Color(x, y, lineColor))
			if sym != nil {
				objects = append(objects, sym)
			}
		}
	}

	return objects
}

// areaColor is the colour an area is filled with: its own, or the line's, at
// its opacity.
func areaColor(style *AreaStyle, line color.Color) color.Color {
	c := style.Color
	if c == nil {
		c = line
	}
	r, g, b, _ := c.RGBA()
	opacity := ResolveFloat32(style.Opacity, DefaultAreaOpacity)
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(opacity * 255)}
}

// dashedPolyline draws a dashed line along pts, the dashes running on through
// its corners.
func dashedPolyline(pts []geo.Position, c color.Color, width, dashLen, gapLen float32, vp coord.Rect) []core.CanvasObject {
	var objects []core.CanvasObject
	const tiny = 1e-3 // too short to draw, and to move on by in a float32
	if dashLen < 2*tiny {
		dashLen, gapLen = 1, 1 // no dash to see; a dotted line
	}
	period := dashLen + gapLen
	var along float32 // into the period
	for i := 1; i < len(pts); i++ {
		p, q := pts[i-1], pts[i]
		length := float32(math.Hypot(float64(q.X-p.X), float64(q.Y-p.Y)))
		for pos := float32(0); length-pos > tiny; {
			rest := length - pos
			if along < dashLen-tiny {
				n := min(rest, dashLen-along)
				a, b := pos/length, (pos+n)/length
				if seg := newClippedLine(
					geo.NewPos(p.X+(q.X-p.X)*a, p.Y+(q.Y-p.Y)*a),
					geo.NewPos(p.X+(q.X-p.X)*b, p.Y+(q.Y-p.Y)*b),
					c, width, vp.X, vp.Y, vp.X+vp.W, vp.Y+vp.H); seg != nil {
					objects = append(objects, seg)
				}
				pos, along = pos+n, along+n
				continue
			}
			along = max(along, dashLen)
			if period-along <= tiny {
				along = 0
				continue
			}
			n := min(rest, period-along)
			pos, along = pos+n, along+n
		}
	}
	return objects
}

func newClippedLine(p1, p2 geo.Position, c color.Color, width, clipMinX, clipMinY, clipMaxX, clipMaxY float32) *canvas.Line {
	cx1, cy1, cx2, cy2, visible := mathutil.ClipLineToRect(
		p1.X, p1.Y, p2.X, p2.Y,
		clipMinX, clipMinY, clipMaxX, clipMaxY,
	)
	if !visible {
		return nil
	}
	return bellui.With(canvas.NewLine(c), func(l *canvas.Line) {
		l.SetPosition1(geo.NewPos(cx1, cy1))
		l.SetPosition2(geo.NewPos(cx2, cy2))
		l.SetStrokeWidth(width)
	})
}

// newPooledClippedLine is like newClippedLine but uses the pool when available.
func newPooledClippedLine(p *pool.ObjectPool, p1, p2 geo.Position, c color.Color, width, clipMinX, clipMinY, clipMaxX, clipMaxY float32) *canvas.Line {
	cx1, cy1, cx2, cy2, visible := mathutil.ClipLineToRect(
		p1.X, p1.Y, p2.X, p2.Y,
		clipMinX, clipMinY, clipMaxX, clipMaxY,
	)
	if !visible {
		return nil
	}
	if p != nil {
		return p.Line(geo.NewPos(cx1, cy1), geo.NewPos(cx2, cy2), c, width)
	}
	return bellui.With(canvas.NewLine(c), func(l *canvas.Line) {
		l.SetPosition1(geo.NewPos(cx1, cy1))
		l.SetPosition2(geo.NewPos(cx2, cy2))
		l.SetStrokeWidth(width)
	})
}

// resolveDash returns the dash and gap lengths from a Dash pattern.
// Returns (0, 0) for a solid line (nil or empty pattern).
func resolveDash(dash []float32) (dashLen, gapLen float32) {
	if len(dash) == 0 {
		return 0, 0
	}
	dashLen = dash[0]
	if dashLen <= 0 {
		return 0, 0
	}
	if len(dash) >= 2 {
		gapLen = dash[1]
	} else {
		gapLen = dashLen
	}
	return dashLen, gapLen
}

// renderDashedLineClipped draws a dashed line clipped to a rectangle.
func renderDashedLineClipped(p1, p2 geo.Position, c color.Color, width, dashLen, gapLen, clipMinX, clipMinY, clipMaxX, clipMaxY float32) []core.CanvasObject {
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	length := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if length == 0 {
		return nil
	}
	ux := dx / length
	uy := dy / length

	var objects []core.CanvasObject
	pos := float32(0)
	for pos < length {
		end := pos + dashLen
		if end > length {
			end = length
		}
		sp := geo.NewPos(p1.X+ux*pos, p1.Y+uy*pos)
		ep := geo.NewPos(p1.X+ux*end, p1.Y+uy*end)
		if seg := newClippedLine(sp, ep, c, width, clipMinX, clipMinY, clipMaxX, clipMaxY); seg != nil {
			objects = append(objects, seg)
		}
		pos = end + gapLen
	}
	return objects
}
