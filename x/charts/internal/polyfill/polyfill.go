// Package polyfill fills polygons on a chart, cut to the part inside a
// rectangle. canvas.Polygon draws only regular polygons; this fills any.
package polyfill

import (
	"image/color"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// Fill is the part of the closed polygon pts inside clip, filled with
// c, or nil when nothing is inside. A clip without size clips nothing.
func Fill(pts []geo.Position, c color.Color, clip coord.Rect) *canvas.Path {
	if clip.W > 0 && clip.H > 0 {
		pts = Clip(pts, clip)
	}
	if len(pts) < 3 {
		return nil
	}
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts[1:] {
		minX, maxX = min(minX, p.X), max(maxX, p.X)
		minY, maxY = min(minY, p.Y), max(maxY, p.Y)
	}
	path := canvas.NewPath(func(p *canvas.Path) {
		for i, pt := range pts {
			if i == 0 {
				p.MoveTo(pt.X-minX, pt.Y-minY)
			} else {
				p.LineTo(pt.X-minX, pt.Y-minY)
			}
		}
		p.Close()
	})
	path.SetFillColor(c)
	path.Move(geo.NewPos(minX, minY))
	path.Resize(geo.NewSize(maxX-minX, maxY-minY))
	return path
}

// Clip cuts a polygon to a rectangle, edge by edge (Sutherland-Hodgman).
func Clip(pts []geo.Position, r coord.Rect) []geo.Position {
	lerp := func(a, b geo.Position, t float32) geo.Position {
		return geo.NewPos(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t)
	}
	// Each edge measures how far inside it a point is.
	for _, depth := range []func(geo.Position) float32{
		func(p geo.Position) float32 { return p.X - r.X },
		func(p geo.Position) float32 { return r.X + r.W - p.X },
		func(p geo.Position) float32 { return p.Y - r.Y },
		func(p geo.Position) float32 { return r.Y + r.H - p.Y },
	} {
		var out []geo.Position
		for i, p := range pts {
			prev := pts[(i+len(pts)-1)%len(pts)]
			d, dp := depth(p), depth(prev)
			if (d < 0) != (dp < 0) {
				out = append(out, lerp(prev, p, dp/(dp-d)))
			}
			if d >= 0 {
				out = append(out, p)
			}
		}
		pts = out
	}
	return pts
}
