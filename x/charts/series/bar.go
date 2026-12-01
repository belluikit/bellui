package series

import (
	"image/color"

	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/axis"
	"github.com/belluikit/bellui/x/charts/coord"
	"github.com/belluikit/bellui/x/charts/internal/barlayout"
	"github.com/belluikit/bellui/x/charts/internal/decal"
	"github.com/belluikit/bellui/x/charts/internal/mathutil"
)

// BarSeries configures a bar chart series. Its bars stand on the X axis, one
// per category of it. Against a category Y axis and an X axis of any other type
// they lie along the X axis instead, one per category of the Y axis (since 1.8).
type BarSeries struct {
	SeriesName string
	Data       []float64

	XAxisIndex int
	YAxisIndex int

	// BarWidth as a fraction of category spacing (0-1). 0 = auto: the bar
	// series side by side in a category share 0.6 of it. Series too wide for
	// the category together are narrowed to fit it.
	BarWidth float32
	// BarGap is the space between bars side by side in a category, as a
	// fraction of the bar width. 0 = no gap. A negative gap overlaps them: -1
	// draws them on top of each other, each centred on the category, as every
	// bar series was before 1.8. The last bar series that sets a gap sets it
	// for the chart.
	BarGap float32
	// Stack group name. Bars with the same Stack value are stacked, and the
	// others stand side by side.
	Stack string

	// BarStyle
	Color        color.Color
	BorderColor  color.Color
	BorderWidth  float32
	CornerRadius float32
}

// SeriesType returns TypeBar.
func (s *BarSeries) SeriesType() Type { return TypeBar }

// Name returns the series display name.
func (s *BarSeries) Name() string { return s.SeriesName }

func (s *BarSeries) sealed() {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *BarSeries) SeriesColor() color.Color { return s.Color }

// GetYAxisIndex returns the Y axis index for this series.
func (s *BarSeries) GetYAxisIndex() int { return s.YAxisIndex }

// StackGroup returns the stack group name.
func (s *BarSeries) StackGroup() string { return s.Stack }

// StackData returns the data used for stack offset calculations.
func (s *BarSeries) StackData() []float64 { return s.Data }

// RegisterHitAreas registers rectangle-based hit areas for the bar series.
func (s *BarSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	n := len(s.Data)
	if n == 0 {
		return
	}
	shape := newBarShape(coordSys, s.BarWidth, n)

	bars := make([]HitBar, 0, n)
	for i, v := range s.Data {
		base := barlayout.BaseOf(coordSys, i)
		rect, _, end := shape.bar(i, base, v)
		bar := HitBar{
			DataIndex: i,
			Rect:      [4]float32{rect.X, rect.Y, rect.W, rect.H},
			// The category's middle, not the bar's: the axis tooltip finds
			// every series of a category by it, side by side or not.
			PixelPos: end,
			// The category and the value, whichever axes they are on.
			Value: HitValue{X: float64(i), Y: v, StackBase: base},
		}
		if barInView(&bar, plotRect) {
			bars = append(bars, bar)
		}
	}
	collector.AddHitBars(seriesIndex, s.SeriesName, TypeBar, bars)
}

// AppendValues appends data points to the bar series.
func (s *BarSeries) AppendValues(values ...float64) {
	s.Data = append(s.Data, values...)
}

// DataRange returns the data extent for axis scaling. Includes 0 in Y range.
// A chart exchanges the two axes' ranges for horizontal bars.
func (s *BarSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	if len(s.Data) == 0 {
		return 0, 0, 0, 0
	}
	xMin, xMax = 0, float64(len(s.Data)-1)
	yMin, yMax = 0, 0 // bars always include baseline
	for _, v := range s.Data {
		if v < yMin {
			yMin = v
		}
		if v > yMax {
			yMax = v
		}
	}
	return
}

// barShape is where a bar series' bars are.
type barShape struct {
	cs         coord.System
	slot       barlayout.Slot
	category   float32 // a category's size, across the bars
	horizontal bool
}

func newBarShape(cs coord.System, width float32, n int) barShape {
	b := barShape{
		cs:         cs,
		slot:       barlayout.SlotOf(cs, ResolveFloat32(width, DefaultBarWidth)),
		horizontal: barlayout.Horizontal(cs.XScale(), cs.YScale()),
	}
	if b.horizontal {
		b.category = cs.Bounds().H * float32(cs.YScale().(*axis.CategoryScale).BandWidth())
	} else {
		b.category = categoryWidthOf(cs, n)
	}
	return b
}

// at is the pixel of value v in category i.
func (b barShape) at(i int, v float64) geo.Position {
	if b.horizontal {
		return b.cs.DataToPixel(v, float64(i))
	}
	return b.cs.DataToPixel(float64(i), v)
}

// bar is the bar of value v in category i, on top of base, and where in the
// middle of the category it starts and ends.
func (b barShape) bar(i int, base, v float64) (rect coord.Rect, start, end geo.Position) {
	start, end = b.at(i, base), b.at(i, base+v)
	across := b.slot.Offset*b.category - b.category*b.slot.Width/2
	size := b.category * b.slot.Width
	if b.horizontal {
		rect = coord.Rect{X: min(start.X, end.X), Y: end.Y + across, W: max(start.X, end.X) - min(start.X, end.X), H: size}
	} else {
		rect = coord.Rect{X: end.X + across, Y: min(start.Y, end.Y), W: size, H: max(start.Y, end.Y) - min(start.Y, end.Y)}
	}
	return rect, start, end
}

// grown is rect, a bar from start to end, part of the way through the entrance
// animation: it grows from the baseline, where the value is 0, towards its end.
func (b barShape) grown(rect coord.Rect, start, end geo.Position, progress float32) coord.Rect {
	baseline := b.at(0, 0)
	if b.horizontal {
		rect.W = mathutil.LerpF32(0, rect.W, progress)
		rect.X = baseline.X
		if end.X < start.X { // a negative value, or an Inverse X axis
			rect.X -= rect.W
		}
		return rect
	}
	rect.H = mathutil.LerpF32(0, rect.H, progress)
	rect.Y = baseline.Y
	if end.Y <= start.Y { // not a negative value, nor an Inverse Y axis
		rect.Y -= rect.H
	}
	return rect
}

func init() {
	RegisterRenderer(TypeBar, func() Renderer { return &barRenderer{} })
}

type barRenderer struct{}

func (r *barRenderer) Render(ctx RenderContext) []core.CanvasObject {
	bs, ok := ctx.Series.(*BarSeries)
	if !ok || len(bs.Data) == 0 {
		return nil
	}

	n := len(bs.Data)

	shape := newBarShape(ctx.Coord, bs.BarWidth, n)
	fillColor := ResolveColor(bs.Color, ctx.Color)

	// Stack offsets: if this series has a Stack group, read the cumulative offset
	var stackBase []float64
	if bs.Stack != "" && ctx.StackOffsets != nil {
		stackBase = ctx.StackOffsets[bs.Stack]
	}

	objects := make([]core.CanvasObject, 0, n)
	for i, v := range bs.Data {
		// Apply stack offset
		offset := 0.0
		if stackBase != nil && i < len(stackBase) {
			offset = stackBase[i]
		}
		bar, start, end := shape.bar(i, offset, v)
		if ctx.Animate && ctx.AnimProgress < 1 {
			bar = shape.grown(bar, start, end, ctx.AnimProgress)
		}

		fill := ctx.Items.Color(float64(i), v, fillColor)
		var rect *canvas.Rectangle
		if ctx.Pool != nil {
			rect = ctx.Pool.Rect(geo.NewPos(bar.X, bar.Y), geo.NewSize(bar.W, bar.H), fill)
		} else {
			rect = canvas.NewRectangle(fill)
			rect.Move(geo.NewPos(bar.X, bar.Y))
			rect.Resize(geo.NewSize(bar.W, bar.H))
		}
		rect.CornerRadius = bs.CornerRadius
		if bs.BorderColor != nil {
			rect.StrokeColor = bs.BorderColor
			rect.StrokeWidth = bs.BorderWidth
		}
		objects = append(objects, rect)
	}

	return withDecals(ctx, clipX(objects, ctx.Viewport)) // #1396
}

// withDecals is bars with the series' pattern over each.
func withDecals(ctx RenderContext, bars []core.CanvasObject) []core.CanvasObject {
	pattern := ctx.Items.Decal(ctx.SeriesIndex)
	if pattern == decal.None {
		return bars
	}
	out := make([]core.CanvasObject, 0, 2*len(bars))
	for _, o := range bars {
		out = append(out, o)
		rect := o.(*canvas.Rectangle)
		if over := decal.Rect(pattern, rect.Position(), rect.Size(), rect.CornerRadius, decal.Over(rect.FillColor)); over != nil {
			out = append(out, over)
		}
	}
	return out
}
