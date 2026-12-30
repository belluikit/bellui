package chart

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/internal/decal"
	"github.com/belluikit/bellui/x/charts/v2/internal/itemstyle"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// itemStyles is what the option's VisualMap and Decal make of the items of the
// series at idx, or nil when they make nothing of them.
func (r *chartRenderer) itemStyles(idx int) *itemstyle.Items {
	var items itemstyle.Items
	for i := range r.visualMap {
		vm := &r.visualMap[i]
		if vm.SeriesIndex != -1 && vm.SeriesIndex != idx {
			continue
		}
		var value func(x, y float64) float64
		switch vm.Dimension {
		case 0:
			value = func(_, y float64) float64 { return y }
		case 1:
			value = func(x, _ float64) float64 { return x }
		default:
			continue
		}
		if len(vm.InRange.Colors) > 0 {
			items.MapColor = func(x, y float64) color.Color { return vm.MapColor(value(x, y)) }
		}
		if vm.InRange.SymbolSizeMin != 0 || vm.InRange.SymbolSizeMax != 0 {
			items.MapSize = func(x, y float64) (float32, bool) {
				v := value(x, y)
				return vm.MapSize(v), !math.IsNaN(v)
			}
		}
	}
	if d := r.decal; d != nil {
		items.DecalAt = func(i int) decal.Pattern { return decal.Pattern(d.PatternForSeries(i)) }
	}
	if items.MapColor == nil && items.MapSize == nil && items.DecalAt == nil {
		return nil
	}
	return &items
}

// hitColors is the colours of the tooltip's markers: for each series with a hit,
// the colour its value is drawn in. A tooltip has one hit of a series at most.
// palette is every series' colour in the palette.
func (r *chartRenderer) hitColors(hits []interact.HitResult, palette map[int]color.Color) map[int]color.Color {
	colors := make(map[int]color.Color, len(hits))
	r.chart.mu.RLock()
	list := r.chart.option.Series
	r.chart.mu.RUnlock()
	for _, h := range hits {
		c := palette[h.SeriesIndex]
		if h.SeriesIndex >= 0 && h.SeriesIndex < len(list) {
			c = itemstyle.DrawnColor(list[h.SeriesIndex], h.DataIndex, h.Value.X, h.Value.Y, c, r.itemStyles(h.SeriesIndex))
		}
		colors[h.SeriesIndex] = c
	}
	return colors
}

// legendDecal is the pattern over e's swatch: the one a bar series is drawn
// with. Each slice of a pie has its own, and the other series have none.
func legendDecal(opt Option, e legendEntry) component.DecalPattern {
	if _, ok := opt.Series[e.series].(*series.BarSeries); !ok {
		return component.DecalNone
	}
	return opt.Decal.PatternForSeries(e.series) // nil-safe
}
