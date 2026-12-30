package series

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/barlayout"
)

// ScatterSeries configures a scatter chart series.
type ScatterSeries struct {
	SeriesName string
	// Data is pairs of [x, y] values, stored flat: [x0, y0, x1, y1, ...]
	Data []float64

	XAxisIndex int
	YAxisIndex int

	Symbol     SymbolType
	SymbolSize float32

	Color color.Color
}

// SeriesType returns TypeScatter.
func (s *ScatterSeries) SeriesType() Type { return TypeScatter }

// Name returns the series display name.
func (s *ScatterSeries) Name() string { return s.SeriesName }

func (s *ScatterSeries) sealed() {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *ScatterSeries) SeriesColor() color.Color { return s.Color }

// GetYAxisIndex returns the Y axis index for this series.
func (s *ScatterSeries) GetYAxisIndex() int { return s.YAxisIndex }

// RegisterHitAreas registers point-based hit areas for the scatter series.
func (s *ScatterSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	n := s.PointCount()
	if n == 0 {
		return
	}
	size := ResolveFloat32(s.SymbolSize, DefaultScatterSize)
	points := make([]HitPoint, 0, n)
	for i := 0; i < n; i++ {
		x, y := s.Point(i)
		pos := coordSys.DataToPixel(x, y)
		// clipX cuts a square, and draws any other symbol by its middle.
		reach := float32(hitSlack)
		if s.Symbol == SymbolRect {
			reach = barlayout.SizeOf(coordSys, x, y, size) / 2
		}
		if !inViewX(pos.X, reach, plotRect) {
			continue
		}
		points = append(points, HitPoint{
			DataIndex: i,
			PixelPos:  pos,
			Value:     HitValue{X: x, Y: y},
		})
	}
	collector.AddHitPoints(seriesIndex, s.SeriesName, TypeScatter, points)
}

// AppendValues appends x,y pairs to the scatter series (x0, y0, x1, y1, ...).
func (s *ScatterSeries) AppendValues(values ...float64) {
	s.Data = append(s.Data, values...)
}

// DataRange returns the data extent for axis scaling.
func (s *ScatterSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	n := s.PointCount()
	if n == 0 {
		return 0, 0, 0, 0
	}
	xMin, yMin = math.Inf(1), math.Inf(1)
	xMax, yMax = math.Inf(-1), math.Inf(-1)
	for i := 0; i < n; i++ {
		x, y := s.Point(i)
		if x < xMin {
			xMin = x
		}
		if x > xMax {
			xMax = x
		}
		if y < yMin {
			yMin = y
		}
		if y > yMax {
			yMax = y
		}
	}
	return
}

// PointCount returns the number of data points.
func (s *ScatterSeries) PointCount() int {
	return len(s.Data) / 2
}

// Point returns the x, y values at index i.
func (s *ScatterSeries) Point(i int) (float64, float64) {
	idx := i * 2
	if idx+1 >= len(s.Data) {
		return 0, 0
	}
	return s.Data[idx], s.Data[idx+1]
}

func init() {
	RegisterRenderer(TypeScatter, func() Renderer { return &scatterRenderer{} })
}

type scatterRenderer struct{}

func (r *scatterRenderer) Render(ctx RenderContext) []core.CanvasObject {
	ss, ok := ctx.Series.(*ScatterSeries)
	if !ok || ss.PointCount() == 0 {
		return nil
	}

	sym := ss.Symbol
	if sym == SymbolNone {
		sym = SymbolCircle
	}
	symbolSize := ResolveFloat32(ss.SymbolSize, DefaultScatterSize)

	fillColor := ResolveColor(ss.Color, ctx.Color)

	n := ss.PointCount()
	objects := make([]core.CanvasObject, 0, n)

	for i := 0; i < n; i++ {
		x, y := ss.Point(i)
		pos := ctx.Coord.DataToPixel(x, y)

		size := ctx.Items.Size(x, y, symbolSize)
		half := size / 2
		obj := CreatePooledSymbol(ctx.Pool, sym, size, pos, ctx.Items.Color(x, y, fillColor))
		if obj == nil {
			continue
		}

		if ctx.Animate && ctx.AnimProgress < 1 {
			// Fade in via alpha -- approximate by scaling size
			scaledHalf := half * ctx.AnimProgress
			switch o := obj.(type) {
			case *canvas.Circle:
				o.SetPosition1(geo.NewPos(pos.X-scaledHalf, pos.Y-scaledHalf))
				o.SetPosition2(geo.NewPos(pos.X+scaledHalf, pos.Y+scaledHalf))
			case *canvas.Rectangle:
				scaledSize := size * ctx.AnimProgress
				o.Move(geo.NewPos(pos.X-scaledHalf, pos.Y-scaledHalf))
				o.Resize(geo.NewSize(scaledSize, scaledSize))
			}
		}

		objects = append(objects, obj)
	}

	return clipX(objects, ctx.Viewport) // #1396
}
