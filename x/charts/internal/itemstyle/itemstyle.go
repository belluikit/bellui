// Package itemstyle carries what a chart's options make of the single items of
// a series, its bars, points or cells, to the series' renderer: the colour and
// size its VisualMap gives them, and the pattern its Decal does (#343).
package itemstyle

import (
	"image/color"

	"github.com/belluikit/bellui/x/charts/v2/internal/decal"
)

// Items styles the items of one series. Nil styles nothing.
type Items struct {
	// MapColor and MapSize map an item by its data: its X, which is its index
	// for a series without one, and its value. Either may be nil.
	MapColor func(x, y float64) color.Color // nil color: not mapped
	MapSize  func(x, y float64) (size float32, ok bool)
	// DecalAt is the pattern at an index of the Decal option. It may be nil.
	DecalAt func(i int) decal.Pattern
}

// Color is the colour of an item, or own when it is not mapped.
func (it *Items) Color(x, y float64, own color.Color) color.Color {
	if it != nil && it.MapColor != nil {
		if c := it.MapColor(x, y); c != nil {
			return c
		}
	}
	return own
}

// Size is the size of an item's symbol, or own when it is not mapped.
func (it *Items) Size(x, y float64, own float32) float32 {
	if it != nil && it.MapSize != nil {
		if s, ok := it.MapSize(x, y); ok {
			return s
		}
	}
	return own
}

// MapsColor reports whether items are mapped to colours at all.
func (it *Items) MapsColor() bool { return it != nil && it.MapColor != nil }

// Decal is the pattern at index i.
func (it *Items) Decal(i int) decal.Pattern {
	if it == nil || it.DecalAt == nil {
		return decal.None
	}
	return it.DecalAt(i)
}

// DrawnColor is the colour that item i of a series, which a tooltip shows at x, y,
// is drawn in: its own, the series', or the one items maps it to. A line's is the
// line's, whose symbols may be mapped, or not drawn at all. It is palette, the
// series' colour in the palette, when nothing else says. Set by package series.
var DrawnColor func(series any, i int, x, y float64, palette color.Color, items *Items) color.Color
