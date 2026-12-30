package series

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
)

// BoxplotData holds the five-number summary for one box.
type BoxplotData struct {
	Min, Q1, Median, Q3, Max float64
}

// BoxplotSeries configures a box-and-whisker chart series. Against a
// category Y axis its boxes lie along the X axis, as a BarSeries' bars do.
type BoxplotSeries struct {
	SeriesName string
	Data       []BoxplotData
	XAxisIndex int
	YAxisIndex int
	BoxWidth   float32     // fraction of category width (0 = auto 0.5)
	Color      color.Color // box fill color
}

func (s *BoxplotSeries) SeriesType() Type { return TypeBoxplot }
func (s *BoxplotSeries) Name() string     { return s.SeriesName }
func (s *BoxplotSeries) sealed()          {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *BoxplotSeries) SeriesColor() color.Color { return s.Color }

// GetYAxisIndex returns the Y axis index for this series.
func (s *BoxplotSeries) GetYAxisIndex() int { return s.YAxisIndex }

// DataRange returns the data extent for axis scaling.
func (s *BoxplotSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	if len(s.Data) == 0 {
		return 0, 0, 0, 0
	}
	xMin, xMax = 0, float64(len(s.Data)-1)
	yMin, yMax = math.Inf(1), math.Inf(-1)
	for _, d := range s.Data {
		if d.Min < yMin {
			yMin = d.Min
		}
		if d.Max > yMax {
			yMax = d.Max
		}
	}
	return
}

func init() {
	RegisterRenderer(TypeBoxplot, func() Renderer { return &boxplotRenderer{} })
}

type boxplotRenderer struct{}

func (r *boxplotRenderer) Render(ctx RenderContext) []core.CanvasObject {
	bs, ok := ctx.Series.(*BoxplotSeries)
	if !ok || len(bs.Data) == 0 {
		return nil
	}

	n := len(bs.Data)

	boxWidth := ResolveFloat32(bs.BoxWidth, DefaultBoxWidth)
	place := placementOf(ctx.Coord)
	categoryW := place.category(n)
	bw := categoryW * boxWidth

	fillColor := ResolveColor(bs.Color, ctx.Color)
	borderColor := fillColor
	whiskerColor := color.NRGBA{R: 200, G: 200, B: 200, A: 255}

	var objects []core.CanvasObject
	for i, d := range bs.Data {
		cx := place.across(place.at(i, 0))

		minAt := place.along(place.at(i, d.Min))
		q1At := place.along(place.at(i, d.Q1))
		medAt := place.along(place.at(i, d.Median))
		q3At := place.along(place.at(i, d.Q3))
		maxAt := place.along(place.at(i, d.Max))

		// IQR box (Q1 to Q3)
		lo, hi := min(q1At, q3At), max(q1At, q3At)
		box := canvas.NewRectangle(fillColor)
		box.SetStrokeColor(borderColor)
		box.SetStrokeWidth(1)
		box.Move(place.pos(cx-bw/2, lo))
		box.Resize(place.size(bw, hi-lo))
		objects = append(objects, box)

		// Median line
		median := bellui.With(canvas.NewLine(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), func(l *canvas.Line) {
			l.SetPosition1(place.pos(cx-bw/2, medAt))
			l.SetPosition2(place.pos(cx+bw/2, medAt))
			l.SetStrokeWidth(2)
		})
		objects = append(objects, median)

		// Upper whisker (Q3 to Max)
		upperWhisker := bellui.With(canvas.NewLine(whiskerColor), func(l *canvas.Line) {
			l.SetPosition1(place.pos(cx, q3At))
			l.SetPosition2(place.pos(cx, maxAt))
			l.SetStrokeWidth(1)
		})
		objects = append(objects, upperWhisker)
		upperCap := bellui.With(canvas.NewLine(whiskerColor), func(l *canvas.Line) {
			l.SetPosition1(place.pos(cx-bw/4, maxAt))
			l.SetPosition2(place.pos(cx+bw/4, maxAt))
			l.SetStrokeWidth(1)
		})
		objects = append(objects, upperCap)

		// Lower whisker (Q1 to Min)
		lowerWhisker := bellui.With(canvas.NewLine(whiskerColor), func(l *canvas.Line) {
			l.SetPosition1(place.pos(cx, q1At))
			l.SetPosition2(place.pos(cx, minAt))
			l.SetStrokeWidth(1)
		})
		objects = append(objects, lowerWhisker)
		lowerCap := bellui.With(canvas.NewLine(whiskerColor), func(l *canvas.Line) {
			l.SetPosition1(place.pos(cx-bw/4, minAt))
			l.SetPosition2(place.pos(cx+bw/4, minAt))
			l.SetStrokeWidth(1)
		})
		objects = append(objects, lowerCap)
	}

	return clipX(objects, ctx.Viewport) // #1396
}
