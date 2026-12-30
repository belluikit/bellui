package series

import (
	"image/color"

	"github.com/belluikit/bellui/x/charts/v2/internal/itemstyle"
)

func init() { itemstyle.DrawnColor = drawnColor }

// drawnColor is itemstyle.DrawnColor, for every series type that has tooltips.
func drawnColor(s any, i int, x, y float64, palette color.Color, items *itemstyle.Items) color.Color {
	switch s := s.(type) {
	case *BarSeries:
		return items.Color(x, y, ResolveColor(s.Color, palette))
	case *ScatterSeries:
		return items.Color(x, y, ResolveColor(s.Color, palette))
	case *CandlestickSeries:
		if i < len(s.Data) {
			return s.candleColor(s.Data[i])
		}
	case *PieSeries:
		if i < len(s.Data) {
			return s.sliceColor(i)
		}
	case *HeatmapSeries:
		if c := s.cellColor(items)(int(x), y); c != color.Transparent {
			return c
		}
	case *ChoroplethSeries:
		if fc := (&choroplethRenderer{}).getGeoJSON(s, nil); fc != nil {
			if names := s.hitRegions(fc); i < len(names) {
				dMin, dMax, stops := s.colorScale()
				return regionColor(s.RegionData[names[i]], dMin, dMax, stops)
			}
		}
	case ColoredSeries: // a line too, whose symbols alone are mapped
		return ResolveColor(s.SeriesColor(), palette)
	}
	return palette
}
