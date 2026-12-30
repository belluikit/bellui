package series

import (
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// clipX keeps what a bar, candle, box, pictorial or scatter series drew
// within the plot's left and right edges, vp being the plot (#1396). A zoom
// moves the hidden points outside the plot, and these series drew them there
// anyway, over the axis labels and the next pane of a group; a candle or bar
// partly in view was drawn whole, and zoomed in far one candle is hundreds of
// pixels wide.
//
// A rectangle is cut at the edges and dropped when nothing is left. A line is
// cut where it crosses an edge, so a vertical one, a wick or whisker, is kept
// only when it lies inside. Anything else is a symbol or a label, which cannot
// be cut, and is kept when its middle is inside: one at an edge, such as an
// unzoomed point at the axis minimum, still overhangs by up to half its size.
// Nothing is clipped above or below, where the axis range keeps the shapes;
// a bar's baseline is the exception, which clipBars handles. It edits and
// returns objects in place. A context with no viewport, as a caller drawing
// a series on its own may pass, clips nothing.
func clipX(objects []core.CanvasObject, vp coord.Rect) []core.CanvasObject {
	if vp.W <= 0 {
		return objects
	}
	minX, maxX := vp.X, vp.X+vp.W
	const slack = 0.5 // a shape on the edge is not past it
	kept := objects[:0]
	for _, o := range objects {
		switch v := o.(type) {
		case *canvas.Rectangle:
			x0 := v.Position().X
			x1 := x0 + v.Size().Width
			lo, hi := max(x0, minX), min(x1, maxX)
			if hi-lo <= 0 {
				continue
			}
			if lo-x0 > slack || x1-hi > slack {
				v.Move(geo.NewPos(lo, v.Position().Y))
				v.Resize(geo.NewSize(hi-lo, v.Size().Height))
			}
		case *canvas.Line:
			if !clipLineX(v, minX, maxX, slack) {
				continue
			}
		default:
			mid := o.Position().X + o.Size().Width/2
			if mid < minX-slack || mid > maxX+slack {
				continue
			}
		}
		kept = append(kept, o)
	}
	return kept
}

// clipBars is clipX for a series that draws bars from a baseline, a bar or a
// pictorial series, and keeps them within the plot's top and bottom too. Its
// value axis need not take in the baseline: an axis from 100 to 300 put zero
// below the plot, and the bars ran down over the category labels and the
// legend (#1932). A rectangle is cut at the top and bottom, and dropped when
// nothing of it is left, which a bar of value 0 inside the plot never is;
// anything else, a symbol, is kept when its middle is inside.
func clipBars(objects []core.CanvasObject, vp coord.Rect) []core.CanvasObject {
	objects = clipX(objects, vp)
	if vp.H <= 0 {
		return objects
	}
	minY, maxY := vp.Y, vp.Y+vp.H
	const slack = 0.5 // a shape on the edge is not past it
	kept := objects[:0]
	for _, o := range objects {
		if v, ok := o.(*canvas.Rectangle); ok {
			y0 := v.Position().Y
			y1 := y0 + v.Size().Height
			lo, hi := max(y0, minY), min(y1, maxY)
			if hi < lo || hi == lo && y1 > y0 { // a bar of value 0 has no height of its own
				continue
			}
			if lo-y0 > slack || y1-hi > slack {
				v.Move(geo.NewPos(v.Position().X, lo))
				v.Resize(geo.NewSize(v.Size().Width, hi-lo))
			}
		} else if mid := o.Position().Y + o.Size().Height/2; mid < minY-slack || mid > maxY+slack {
			continue
		}
		kept = append(kept, o)
	}
	return kept
}

// clipLineX cuts l to the band minX..maxX and reports whether any of it is
// left.
func clipLineX(l *canvas.Line, minX, maxX, slack float32) bool {
	p1, p2 := l.Position1(), l.Position2()
	if p1.X > p2.X {
		p1, p2 = p2, p1
	}
	if p2.X < minX-slack || p1.X > maxX+slack {
		return false
	}
	if p1.X == p2.X {
		return true
	}
	at := func(x float32) geo.Position {
		t := (x - p1.X) / (p2.X - p1.X)
		return geo.NewPos(x, p1.Y+(p2.Y-p1.Y)*t)
	}
	if p1.X < minX-slack {
		p1 = at(minX)
	}
	if p2.X > maxX+slack {
		p2 = at(maxX)
	}
	l.SetPosition1(p1)
	l.SetPosition2(p2)
	return true
}
