package series

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/bellui/x/charts/coord"
	"github.com/belluikit/bellui/x/charts/internal/mathutil"
)

// filledPolygon is the part of the closed polygon pts inside clip, filled with
// c, or nil when nothing is inside. A clip without size clips nothing.
func filledPolygon(pts []geo.Position, c color.Color, clip coord.Rect) *canvas.Path {
	if clip.W > 0 && clip.H > 0 {
		pts = clipPolygon(pts, clip)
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
	path.FillColor = c
	path.Move(geo.NewPos(minX, minY))
	path.Resize(geo.NewSize(maxX-minX, maxY-minY))
	return path
}

// strokedPolylines draws pts as one line for each stretch of it inside clip. A
// curve's many short pieces show their ends when each is a line of its own.
func strokedPolylines(pts []geo.Position, c color.Color, width float32, clip coord.Rect) []core.CanvasObject {
	var objects []core.CanvasObject
	var run []geo.Position
	flush := func() {
		if len(run) > 1 {
			minX, minY := run[0].X, run[0].Y
			maxX, maxY := minX, minY
			for _, p := range run[1:] {
				minX, maxX = min(minX, p.X), max(maxX, p.X)
				minY, maxY = min(minY, p.Y), max(maxY, p.Y)
			}
			path := canvas.NewPath(func(p *canvas.Path) {
				p.MoveTo(run[0].X-minX, run[0].Y-minY)
				for _, pt := range run[1:] {
					p.LineTo(pt.X-minX, pt.Y-minY)
				}
			})
			path.FillColor = color.Transparent
			path.StrokeColor, path.StrokeWidth, path.LineJoin = c, width, canvas.LineJoinRound
			path.Move(geo.NewPos(minX, minY))
			path.Resize(geo.NewSize(maxX-minX, maxY-minY))
			objects = append(objects, path)
		}
		run = nil
	}
	for i := 1; i < len(pts); i++ {
		x1, y1, x2, y2, visible := mathutil.ClipLineToRect(pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y,
			clip.X, clip.Y, clip.X+clip.W, clip.Y+clip.H)
		if !visible {
			flush()
			continue
		}
		a, b := geo.NewPos(x1, y1), geo.NewPos(x2, y2)
		if len(run) == 0 || run[len(run)-1] != a {
			flush()
			run = append(run, a)
		}
		run = append(run, b)
	}
	flush()
	return objects
}

// clipPolygon cuts a polygon to a rectangle, edge by edge (Sutherland-Hodgman).
func clipPolygon(pts []geo.Position, r coord.Rect) []geo.Position {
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

// smoothLine is pts with the straight lines between them replaced by a curve
// through every point that never rises above or falls below two neighbours
// (a monotone cubic), as short straight pieces. The points run left to right,
// or right to left on an inverse axis.
func smoothLine(pts []geo.Position) []geo.Position {
	n := len(pts)
	if n < 3 {
		return pts
	}
	// Fritsch-Carlson: the slope at a point is the harmonic mean of its
	// neighbours' slopes, and level where they turn.
	slope := make([]float32, n-1)
	for i := range slope {
		if dx := pts[i+1].X - pts[i].X; dx != 0 {
			slope[i] = (pts[i+1].Y - pts[i].Y) / dx
		}
	}
	m := make([]float32, n)
	m[0], m[n-1] = slope[0], slope[n-2]
	for i := 1; i < n-1; i++ {
		a, b := slope[i-1], slope[i]
		if a*b > 0 {
			h0, h1 := pts[i].X-pts[i-1].X, pts[i+1].X-pts[i].X
			w0, w1 := 2*h1+h0, h1+2*h0
			m[i] = (w0 + w1) / (w0/a + w1/b)
		}
	}
	out := make([]geo.Position, 0, n*8)
	out = append(out, pts[0])
	for i := 0; i < n-1; i++ {
		p, q := pts[i], pts[i+1]
		h := q.X - p.X
		length := math.Hypot(float64(h), float64(q.Y-p.Y))
		steps := min(24, max(1, int(length/4)))
		for s := 1; s < steps; s++ {
			t := float32(s) / float32(steps)
			t2, t3 := t*t, t*t*t
			out = append(out, geo.NewPos(p.X+h*t,
				(2*t3-3*t2+1)*p.Y+(t3-2*t2+t)*h*m[i]+(3*t2-2*t3)*q.Y+(t3-t2)*h*m[i+1]))
		}
		out = append(out, q)
	}
	return out
}

// stepLine is pts joined by the steps of a step line.
func stepLine(pts []geo.Position, step StepType) []geo.Position {
	if step == StepNone || len(pts) < 2 {
		return pts
	}
	out := []geo.Position{pts[0]}
	for i := 1; i < len(pts); i++ {
		p, q := pts[i-1], pts[i]
		switch step {
		case StepStart:
			out = append(out, geo.NewPos(p.X, q.Y))
		case StepEnd:
			out = append(out, geo.NewPos(q.X, p.Y))
		case StepMiddle:
			mid := (p.X + q.X) / 2
			out = append(out, geo.NewPos(mid, p.Y), geo.NewPos(mid, q.Y))
		}
		out = append(out, q)
	}
	return out
}
