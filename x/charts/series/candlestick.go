package series

import (
	"fmt"
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/mathutil"
)

// CandlestickData holds OHLC data for one candlestick.
type CandlestickData struct {
	Open, High, Low, Close float64
}

// CandlestickSeries configures a candlestick/OHLC chart series. Against a
// category Y axis its candles lie along the X axis, as a BarSeries' bars do.
type CandlestickSeries struct {
	SeriesName string
	Data       []CandlestickData

	XAxisIndex int
	YAxisIndex int

	// BarWidth as fraction of category spacing (0-1). 0 = auto.
	BarWidth float32

	// Colors for up (close >= open) and down (close < open) candles.
	UpColor   color.Color
	DownColor color.Color
}

// SeriesType returns TypeCandlestick.
func (s *CandlestickSeries) SeriesType() Type { return TypeCandlestick }

// Name returns the series display name.
func (s *CandlestickSeries) Name() string { return s.SeriesName }

func (s *CandlestickSeries) sealed() {}

// GetYAxisIndex returns the Y axis index for this series.
func (s *CandlestickSeries) GetYAxisIndex() int { return s.YAxisIndex }

// RegisterHitAreas registers rectangle-based hit areas covering the low-to-high range of each candle.
func (s *CandlestickSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	n := len(s.Data)
	if n == 0 {
		return
	}
	barWidth := ResolveFloat32(s.BarWidth, DefaultBarWidth)
	place := placementOf(coordSys)
	bw := place.category(n) * barWidth

	bars := make([]HitBar, 0, n)
	for i, d := range s.Data {
		high, low := place.at(i, d.High), place.at(i, d.Low)
		cx := place.across(high)
		lo := min(place.along(high), place.along(low))
		hi := max(place.along(high), place.along(low))
		at, size := place.pos(cx-bw/2, lo), place.size(bw, hi-lo)
		bar := HitBar{
			DataIndex: i,
			Rect:      [4]float32{at.X, at.Y, size.Width, size.Height},
			PixelPos:  place.pos(cx, (lo+hi)/2),
			Value:     HitValue{X: float64(i), Y: d.Close, Label: fmt.Sprintf("O:%.0f H:%.0f L:%.0f C:%.0f", d.Open, d.High, d.Low, d.Close)},
		}
		if barInView(&bar, plotRect) {
			bars = append(bars, bar)
		}
	}
	collector.AddHitBars(seriesIndex, s.SeriesName, TypeCandlestick, bars)
}

// AppendCandles appends candlestick data points.
func (s *CandlestickSeries) AppendCandles(candles ...CandlestickData) {
	s.Data = append(s.Data, candles...)
}

// DataRange returns the data extent for axis scaling.
func (s *CandlestickSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	if len(s.Data) == 0 {
		return 0, 0, 0, 0
	}
	xMin, xMax = 0, float64(len(s.Data)-1)
	yMin, yMax = math.Inf(1), math.Inf(-1)
	for _, d := range s.Data {
		if d.Low < yMin {
			yMin = d.Low
		}
		if d.High > yMax {
			yMax = d.High
		}
	}
	return
}

// candleColor is the colour d is drawn in.
func (s *CandlestickSeries) candleColor(d CandlestickData) color.Color {
	if d.Close >= d.Open {
		return ResolveColor(s.UpColor, color.NRGBA{R: 38, G: 186, B: 121, A: 255}) // green
	}
	return ResolveColor(s.DownColor, color.NRGBA{R: 239, G: 83, B: 80, A: 255}) // red
}

func init() {
	RegisterRenderer(TypeCandlestick, func() Renderer { return &candlestickRenderer{} })
}

type candlestickRenderer struct{}

func (r *candlestickRenderer) Render(ctx RenderContext) []core.CanvasObject {
	cs, ok := ctx.Series.(*CandlestickSeries)
	if !ok || len(cs.Data) == 0 {
		return nil
	}

	n := len(cs.Data)

	barWidth := ResolveFloat32(cs.BarWidth, DefaultBarWidth)
	place := placementOf(ctx.Coord)
	bw := place.category(n) * barWidth
	wickWidth := float32(1)

	clipMin := place.across(geo.NewPos(ctx.Viewport.X, ctx.Viewport.Y))
	clipMax := clipMin + place.across(geo.NewPos(ctx.Viewport.W, ctx.Viewport.H))

	objects := make([]core.CanvasObject, 0, n*3)
	for i, d := range cs.Data {
		cx := place.across(place.at(i, 0))

		// Skip if outside viewport
		if cx+bw/2 < clipMin || cx-bw/2 > clipMax {
			continue
		}

		openAt := place.along(place.at(i, d.Open))
		closeAt := place.along(place.at(i, d.Close))
		highAt := place.along(place.at(i, d.High))
		lowAt := place.along(place.at(i, d.Low))

		c := cs.candleColor(d)

		// Body rectangle (between open and close). Take its ends from the
		// pixels, not from the candle's direction: the higher price is the
		// lower pixel on an upright value axis and the higher one on an
		// inverse or a lying one.
		bodyLo := min(openAt, closeAt)
		bodyHi := max(openAt, closeAt)
		bodyH := bodyHi - bodyLo
		if bodyH < 1 {
			bodyH = 1
		}

		body := canvas.NewRectangle(c)
		body.Move(place.pos(cx-bw/2, bodyLo))
		body.Resize(place.size(bw, bodyH))
		objects = append(objects, body)

		// Wicks run from the high and from the low to the body edge nearest
		// each.
		// A high or low that does not reach beyond the body draws no wick.
		highEdge, lowEdge := bodyLo, bodyHi
		if highAt > lowAt {
			highEdge, lowEdge = bodyHi, bodyLo
		}
		for _, wick := range [2][2]float32{{highAt, highEdge}, {lowAt, lowEdge}} {
			if wick[0] >= bodyLo && wick[0] <= bodyHi {
				continue
			}
			objects = append(objects, bellui.With(canvas.NewLine(c), func(l *canvas.Line) {
				l.SetPosition1(place.pos(cx, wick[0]))
				l.SetPosition2(place.pos(cx, wick[1]))
				l.SetStrokeWidth(wickWidth)
			}))
		}

		// Animation
		if ctx.Animate && ctx.AnimProgress < 1 {
			mid := (openAt + closeAt) / 2
			body.Move(place.pos(cx-bw/2, mathutil.LerpF32(mid, bodyLo, ctx.AnimProgress)))
			body.Resize(place.size(bw, mathutil.LerpF32(1, bodyH, ctx.AnimProgress)))
		}
	}

	return clipX(objects, ctx.Viewport) // #1396
}
