package series

import (
	"image/color"
	"strconv"

	"github.com/belluikit/bellui/v2/core"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// GeoScatterSeries renders data points at geographic (lon, lat) coordinates.
// Designed to overlay on a MapSeries.
type GeoScatterSeries struct {
	SeriesName string
	Data       []float64 // [lon0, lat0, lon1, lat1, ...]
	Symbol     SymbolType
	SymbolSize float32
	Color      color.Color

	// MapCenter and MapZoom must match the MapSeries for correct overlay positioning.
	MapCenter [2]float64
	MapZoom   float32
}

func (s *GeoScatterSeries) SeriesType() Type { return TypeGeoScatter }
func (s *GeoScatterSeries) Name() string     { return s.SeriesName }
func (s *GeoScatterSeries) sealed()          {}

// SeriesColor returns the colour set for the series, or nil for the palette
// colour (see ColoredSeries).
//
// Since: 1.3
func (s *GeoScatterSeries) SeriesColor() color.Color { return s.Color }

func (s *GeoScatterSeries) PointCount() int { return len(s.Data) / 2 }
func (s *GeoScatterSeries) Point(i int) (float64, float64) {
	idx := i * 2
	if idx+1 >= len(s.Data) {
		return 0, 0
	}
	return s.Data[idx], s.Data[idx+1]
}

// RegisterHitAreas registers a hit point per point of the series, labelled
// "Point" and its index. The point's value is its longitude as X and its
// latitude as Y.
//
// Since: 1.8
func (s *GeoScatterSeries) RegisterHitAreas(collector HitAreaCollector, seriesIndex int, coordSys coord.System, plotRect coord.Rect) {
	n := s.PointCount()
	if n == 0 {
		return
	}
	gc := s.geoCoord(coordSys, plotRect)
	points := make([]HitPoint, 0, n)
	for i := range n {
		lon, lat := s.Point(i)
		pos := gc.DataToPixel(lon, lat)
		if !inView(pos, s.symbolSize()/2, plotRect) {
			continue
		}
		points = append(points, HitPoint{
			DataIndex: i,
			PixelPos:  pos,
			Value:     HitValue{X: lon, Y: lat, Label: "Point " + strconv.Itoa(i)},
		})
	}
	collector.AddHitPoints(seriesIndex, s.SeriesName, TypeGeoScatter, points)
}

func (s *GeoScatterSeries) symbolSize() float32 {
	if s.SymbolSize <= 0 {
		return 6
	}
	return s.SymbolSize
}

// geoCoord is the projection the points are placed by: shared, which a map
// series lays out, or the series' own in rect when no map shares one.
func (s *GeoScatterSeries) geoCoord(shared coord.System, rect coord.Rect) *coord.GeoCoord {
	if gc, ok := shared.(*coord.GeoCoord); ok {
		return gc
	}
	gc := coord.NewGeoCoord(s.MapCenter[0], s.MapCenter[1], s.MapZoom)
	gc.SetBounds(rect)
	return gc
}

func init() {
	RegisterRenderer(TypeGeoScatter, func() Renderer { return &geoScatterRenderer{} })
}

type geoScatterRenderer struct{}

func (r *geoScatterRenderer) Render(ctx RenderContext) []core.CanvasObject {
	gs, ok := ctx.Series.(*GeoScatterSeries)
	if !ok || gs.PointCount() == 0 {
		return nil
	}

	gc := gs.geoCoord(ctx.Coord, ctx.Viewport)

	size := gs.symbolSize()
	half := size / 2

	c := ResolveColor(gs.Color, ctx.Color)
	// Symbol was never read: every point drew a circle (#343). No symbol
	// means a circle, as for ScatterSeries.
	sym := gs.Symbol
	if sym == SymbolNone {
		sym = SymbolCircle
	}

	var objects []core.CanvasObject
	for i := 0; i < gs.PointCount(); i++ {
		lon, lat := gs.Point(i)
		pos := gc.DataToPixel(lon, lat)

		// Strictly clip to viewport
		if pos.X+half < ctx.Viewport.X || pos.X-half > ctx.Viewport.X+ctx.Viewport.W ||
			pos.Y+half < ctx.Viewport.Y || pos.Y-half > ctx.Viewport.Y+ctx.Viewport.H {
			continue
		}

		if obj := CreatePooledSymbol(ctx.Pool, sym, size, pos, c); obj != nil {
			objects = append(objects, obj)
		}
	}

	return objects
}
