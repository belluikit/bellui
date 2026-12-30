package series

import (
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// A series registers the hit areas of what it draws in the plot, and cuts
// them where its renderer cuts the shapes: a hover or a click anywhere else
// found data that is out of view, beside the plot and just inside its edge
// (#1651). A plot without size, as a caller registering a series on its own
// may pass, cuts nothing.

// hitSlack is how far past the edge a point still is on it, as for clipX.
const hitSlack = 0.5

// inViewX reports whether a shape that reaches reach to each side of x is, at
// least partly, between the plot's left and right edges.
func inViewX(x, reach float32, plot coord.Rect) bool {
	return plot.W <= 0 || x+reach >= plot.X && x-reach <= plot.X+plot.W
}

// inView is inViewX in both directions.
func inView(pos geo.Position, reach float32, plot coord.Rect) bool {
	return inViewX(pos.X, reach, plot) &&
		(plot.H <= 0 || pos.Y+reach >= plot.Y && pos.Y-reach <= plot.Y+plot.H)
}

// barInPlot is barInView at the plot's top and bottom too, as clipBars cuts
// the bar itself: a bar runs from its baseline, which the value axis need not
// show, and the part below the plot caught clicks on the category labels
// (#1932).
func barInPlot(b *HitBar, plot coord.Rect) bool {
	if !barInView(b, plot) {
		return false
	}
	if plot.H <= 0 {
		return true
	}
	lo := max(b.Rect[1], plot.Y)
	hi := min(b.Rect[1]+b.Rect[3], plot.Y+plot.H)
	if hi < lo || hi == lo && b.Rect[3] > 0 { // an upright bar of value 0 has no height of its own
		return false
	}
	b.Rect[1], b.Rect[3] = lo, hi-lo
	b.PixelPos.Y = min(max(b.PixelPos.Y, plot.Y), plot.Y+plot.H)
	return true
}

// barInView cuts b at the plot's left and right edges, as clipX does the bar
// itself, and reports whether anything is left. The tooltip of a bar whose
// middle is cut away is at the edge, where the bar is.
func barInView(b *HitBar, plot coord.Rect) bool {
	if plot.W <= 0 {
		return true
	}
	lo := max(b.Rect[0], plot.X)
	hi := min(b.Rect[0]+b.Rect[2], plot.X+plot.W)
	if hi < lo || hi == lo && b.Rect[2] > 0 { // a lying bar of value 0 has no width of its own
		return false
	}
	b.Rect[0], b.Rect[2] = lo, hi-lo
	b.PixelPos.X = min(max(b.PixelPos.X, plot.X), plot.X+plot.W)
	return true
}
