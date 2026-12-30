// Package barlayout places the bars of a cartesian chart's bar series within
// their category, and carries where a series is drawn to it: its place in the
// category and what its stack piles it on. The renderer draws there and the
// hit areas are registered there, so both read it from here (#343).
package barlayout

import (
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// Bar is what the layout needs to know about a bar series.
type Bar struct {
	Stack string  // bars of one stack share a column; "" has its own
	Width float32 // a fraction of the category; 0 = auto
	Gap   float32 // a fraction of the bar width; -1 = on top of each other
}

// Slot is a bar's place in its category, in fractions of the category's width.
type Slot struct {
	Offset float32 // of the bar's centre from the category's
	Width  float32
}

// Slots places bars side by side, in order, centred on the category: one
// column per stack and per bar without one. Auto columns share autoWidth
// between them, gaps included. Columns too wide for the category together are
// narrowed to fit it; a column alone keeps the width it asks for. The last bar
// with a gap sets it for all.
func Slots(bars []Bar, autoWidth float32) []Slot {
	var gap float32
	var widths []float32 // per column; 0 = auto
	column := make([]int, len(bars))
	byStack := map[string]int{}
	for i, b := range bars {
		if b.Gap != 0 {
			gap = max(-1, b.Gap)
		}
		col, ok := byStack[b.Stack]
		if !ok || b.Stack == "" {
			col = len(widths)
			widths = append(widths, 0)
			if b.Stack != "" {
				byStack[b.Stack] = col
			}
		}
		column[i] = col
		widths[col] = max(widths[col], b.Width)
	}

	n := float32(len(widths))
	auto := autoWidth / (n + (n-1)*gap)
	for i, w := range widths {
		if w <= 0 {
			widths[i] = auto
		}
	}

	// Neighbouring columns' centres are the mean of their widths apart, and
	// the gap more: the same centre for all at -1, whatever their widths.
	centers := make([]float32, len(widths))
	var left, right float32
	for i, w := range widths {
		if i > 0 {
			centers[i] = centers[i-1] + (widths[i-1]+w)/2*(1+gap)
		}
		if i == 0 {
			left, right = -w/2, w/2
		}
		left, right = min(left, centers[i]-w/2), max(right, centers[i]+w/2)
	}
	scale := float32(1)
	if len(widths) > 1 && right-left > 1 {
		scale = 1 / (right - left)
	}
	middle := (left + right) / 2

	slots := make([]Slot, len(bars))
	for i, b := range bars {
		w := b.Width
		if w <= 0 {
			w = widths[column[i]]
		}
		slots[i] = Slot{Offset: (centers[column[i]] - middle) * scale, Width: w * scale}
	}
	return slots
}

// Coord is a series' coordinate system with where the series is drawn.
type Coord struct {
	coord.System
	Slot *Slot     // nil for a series that is no bar
	Base []float64 // per data index, the total the stack has under the series

	// Size is the size an item's symbol is drawn in, by its data and the
	// series' own size; nil for the series' own.
	Size func(x, y float64, own float32) float32
}

// Horizontal reports whether bars, and every other series with a value per
// index, against these axes lie along the X axis: the Y axis has the
// categories and the X axis the values (#764, #1676).
func Horizontal(x, y axis.Scale) bool {
	_, xCategory := x.(*axis.CategoryScale)
	_, yCategory := y.(*axis.CategoryScale)
	return yCategory && !xCategory
}

// SlotOf is the slot cs carries, or the one a bar of width alone has.
func SlotOf(cs coord.System, width float32) Slot {
	if c, ok := cs.(Coord); ok && c.Slot != nil {
		return *c.Slot
	}
	return Slot{Width: width}
}

// SizeOf is the size the symbol of the item at x, y of the series cs is for is
// drawn in, own being the series' own.
func SizeOf(cs coord.System, x, y float64, own float32) float32 {
	if c, ok := cs.(Coord); ok && c.Size != nil {
		return c.Size(x, y, own)
	}
	return own
}

// BaseOf is what the stack has under data index i of the series cs is for.
func BaseOf(cs coord.System, i int) float64 {
	if c, ok := cs.(Coord); ok && i < len(c.Base) {
		return c.Base[i]
	}
	return 0
}
