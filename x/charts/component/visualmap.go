package component

import (
	"image/color"
	"math"
)

// VisualMapConfig maps a data dimension to visual properties (color, size). It
// colours the bars of bar series, the points of scatter and effect scatter
// series, the symbols of line series, and the cells of heatmaps that set no
// ColorStops, and sizes the points and symbols. A mapped colour wins over a
// colour the series sets, which the legend shows. When several apply to a
// series, the last one that sets a colour, or a size, wins.
type VisualMapConfig struct {
	// Min and Max define the data range. Values outside are clamped.
	Min, Max float64

	// InRange defines the visual mapping for values within [Min, Max].
	InRange VisualMapRange

	// Dimension selects which data dimension to map: 0, the default, is the
	// value, and 1 is X, which for a series without X values is the item's
	// index, and for a heatmap its column. Any other maps nothing.
	Dimension int

	// SeriesIndex restricts the mapping to the series at this index in
	// Option.Series. -1 maps all of them; 0, the zero value, only the first.
	SeriesIndex int
}

// VisualMapRange defines the visual output for mapped values.
type VisualMapRange struct {
	// Color gradient stops. If set, values are mapped to colors along this gradient.
	Colors []color.Color

	// SymbolSize range [min, max]. If set, values are mapped to symbol sizes.
	SymbolSizeMin, SymbolSizeMax float32
}

// MapColor maps a data value to a color using the VisualMap configuration. It
// returns nil when it sets no colors, or for a missing value (NaN).
func (v *VisualMapConfig) MapColor(value float64) color.Color {
	if len(v.InRange.Colors) == 0 || math.IsNaN(value) {
		return nil
	}
	norm := v.normalize(value)
	return interpolateGradient(v.InRange.Colors, norm)
}

// MapSize maps a data value to a symbol size using the VisualMap configuration.
// It returns 0 when it sets no sizes, or for a missing value (NaN).
func (v *VisualMapConfig) MapSize(value float64) float32 {
	if v.InRange.SymbolSizeMin == 0 && v.InRange.SymbolSizeMax == 0 || math.IsNaN(value) {
		return 0
	}
	norm := v.normalize(value)
	return v.InRange.SymbolSizeMin + float32(norm)*(v.InRange.SymbolSizeMax-v.InRange.SymbolSizeMin)
}

func (v *VisualMapConfig) normalize(value float64) float64 {
	if v.Max <= v.Min {
		return 0
	}
	norm := (value - v.Min) / (v.Max - v.Min)
	return math.Max(0, math.Min(1, norm))
}

func interpolateGradient(colors []color.Color, norm float64) color.Color {
	if len(colors) == 0 {
		return color.White
	}
	if len(colors) == 1 || norm <= 0 {
		return colors[0]
	}
	if norm >= 1 {
		return colors[len(colors)-1]
	}

	// Map norm to a position between two colors
	pos := norm * float64(len(colors)-1)
	idx := int(pos)
	if idx >= len(colors)-1 {
		return colors[len(colors)-1]
	}
	t := pos - float64(idx)

	a := color.NRGBAModel.Convert(colors[idx]).(color.NRGBA)
	b := color.NRGBAModel.Convert(colors[idx+1]).(color.NRGBA)
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + t*(float64(b)-float64(a))) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}
