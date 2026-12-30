package series

import (
	"image/color"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"

	"github.com/belluikit/bellui/x/charts/v2/internal/mathutil"
)

// PictorialSeries configures a pictorial bar chart where bars are replaced
// by repeated symbols or filled shapes. Against a category Y axis they lie along
// the X axis, as a BarSeries does.
type PictorialSeries struct {
	SeriesName string
	Data       []float64
	XAxisIndex int
	YAxisIndex int
	Symbol     SymbolType // shape used for the pictorial fill
	SymbolSize float32    // size of each symbol unit (default 12)
	Color      color.Color
}

func (s *PictorialSeries) SeriesType() Type { return TypePictorial }
func (s *PictorialSeries) Name() string     { return s.SeriesName }
func (s *PictorialSeries) sealed()          {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *PictorialSeries) SeriesColor() color.Color { return s.Color }

// GetYAxisIndex returns the Y axis index for this series.
func (s *PictorialSeries) GetYAxisIndex() int { return s.YAxisIndex }

// DataRange returns the data extent for axis scaling. Includes 0 in Y range.
func (s *PictorialSeries) DataRange() (xMin, xMax, yMin, yMax float64) {
	if len(s.Data) == 0 {
		return 0, 0, 0, 0
	}
	xMin, xMax = 0, float64(len(s.Data)-1)
	yMin, yMax = 0, 0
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

func init() {
	RegisterRenderer(TypePictorial, func() Renderer { return &pictorialRenderer{} })
}

type pictorialRenderer struct{}

func (r *pictorialRenderer) Render(ctx RenderContext) []core.CanvasObject {
	ps, ok := ctx.Series.(*PictorialSeries)
	if !ok || len(ps.Data) == 0 {
		return nil
	}

	n := len(ps.Data)
	place := placementOf(ctx.Coord)
	categoryW := place.category(n)
	symSize := ResolveFloat32(ps.SymbolSize, DefaultPictorialSize)

	fillColor := ResolveColor(ps.Color, ctx.Color)

	baseline := place.along(place.at(0, 0))

	var objects []core.CanvasObject
	for i, v := range ps.Data {
		pos := place.at(i, v)
		end := place.along(pos)
		barH := baseline - end
		if barH < 0 {
			barH = -barH
		}

		if ctx.Animate && ctx.AnimProgress < 1 {
			barH = mathutil.LerpF32(0, barH, ctx.AnimProgress)
		}

		// Fill the bar area with symbols
		cx := place.across(pos)
		numSymbols := int(barH / (symSize + 2))
		if numSymbols < 1 {
			numSymbols = 1
		}

		// Stack the symbols from the baseline towards the value, to lower
		// pixels, or to higher ones: upright, for a negative value or on an
		// Inverse Y axis, and lying for any other.
		higher := end > baseline
		for j := 0; j < numSymbols; j++ {
			sy := baseline - float32(j)*(symSize+2) - symSize
			if higher {
				sy = baseline + float32(j)*(symSize+2)
			}
			half := symSize / 2

			switch ps.Symbol {
			case SymbolCircle:
				circle := canvas.NewCircle(fillColor)
				circle.SetPosition1(place.pos(cx-half, sy))
				circle.SetPosition2(place.pos(cx+half, sy+symSize))
				objects = append(objects, circle)
			default:
				rect := canvas.NewRectangle(fillColor)
				rect.SetCornerRadius(2)
				rect.Move(place.pos(cx-categoryW*0.3, sy))
				rect.Resize(place.size(categoryW*0.6, symSize))
				objects = append(objects, rect)
			}
		}
	}

	return clipBars(objects, ctx.Viewport) // #1396, #1932
}
