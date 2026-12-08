package render

import (
	"image"
	"math"
	"sort"

	"github.com/belluikit/typesetting/font/opentype/tables"
)

// premul is a premultiplied colour, components in [0, 1].
type premul [4]float64 // r, g, b, a

// colorStop is a stop of a colour line.
type colorStop struct {
	offset float64
	color  premul
}

// colorLine is a COLR colour line: stops sorted by offset, and how the line
// extends past the first and last of them.
type colorLine struct {
	extend tables.Extend
	stops  []colorStop
}

func (p *colrPainter) colorLine(cl tables.ColorLine) colorLine {
	out := colorLine{extend: cl.Extend, stops: make([]colorStop, len(cl.ColorStops))}
	for i, s := range cl.ColorStops {
		out.stops[i] = colorStop{f214(s.StopOffset), p.premul(s.PaletteIndex, f214(s.Alpha))}
	}
	sort.SliceStable(out.stops, func(i, j int) bool { return out.stops[i].offset < out.stops[j].offset })
	return out
}

func (p *colrPainter) varColorLine(cl tables.VarColorLine) colorLine {
	out := colorLine{extend: cl.Extend, stops: make([]colorStop, len(cl.ColorStops))}
	for i, s := range cl.ColorStops {
		out.stops[i] = colorStop{f214(s.StopOffset), p.premul(s.PaletteIndex, f214(s.Alpha))}
	}
	sort.SliceStable(out.stops, func(i, j int) bool { return out.stops[i].offset < out.stops[j].offset })
	return out
}

func (p *colrPainter) premul(index uint16, alpha float64) premul {
	c := p.color(index, alpha)
	a := float64(c.A) / 0xFFFF
	return premul{float64(c.R) / 0xFFFF * a, float64(c.G) / 0xFFFF * a, float64(c.B) / 0xFFFF * a, a}
}

// at returns the colour of the line at t, extended past its stops by the
// line's extend mode.
func (cl colorLine) at(t float64) premul {
	stops := cl.stops
	first, last := stops[0].offset, stops[len(stops)-1].offset
	if width := last - first; width > 0 {
		switch cl.extend {
		case tables.ExtendRepeat:
			t = first + positiveMod(t-first, width)
		case tables.ExtendReflect:
			u := positiveMod(t-first, 2*width)
			if u > width {
				u = 2*width - u
			}
			t = first + u
		}
	}
	if t <= first {
		return stops[0].color
	}
	if t >= last {
		return stops[len(stops)-1].color
	}
	i := sort.Search(len(stops), func(i int) bool { return stops[i].offset > t })
	a, b := stops[i-1], stops[i]
	if b.offset == a.offset {
		return b.color
	}
	f := (t - a.offset) / (b.offset - a.offset)
	var out premul
	for k := range out {
		out[k] = a.color[k] + f*(b.color[k]-a.color[k])
	}
	return out
}

func positiveMod(x, m float64) float64 {
	r := math.Mod(x, m)
	if r < 0 {
		r += m
	}
	return r
}

// gradientShape maps a point of paint space to its position on the colour
// line, or false where the gradient paints nothing.
type gradientShape func(x, y float64) (float64, bool)

// gradient renders the gradient over the painter's bounds, sampling each
// pixel at its centre, mapped back to paint space by the inverse of m.
func (p *colrPainter) gradient(m affine, cl colorLine, shape gradientShape) image.Image {
	inv, ok := m.invert()
	if !ok || shape == nil || len(cl.stops) == 0 {
		return nil
	}
	img := image.NewRGBA(p.bounds)
	for y := p.bounds.Min.Y; y < p.bounds.Max.Y; y++ {
		for x := p.bounds.Min.X; x < p.bounds.Max.X; x++ {
			px, py := inv.apply(float64(x)+0.5, float64(y)+0.5)
			t, ok := shape(px, py)
			if !ok {
				continue
			}
			c := cl.at(t)
			i := img.PixOffset(x, y)
			for k := range c {
				img.Pix[i+k] = uint8(math.Round(math.Max(0, math.Min(1, c[k])) * 255))
			}
		}
	}
	return img
}

// linearGradient is the COLR linear gradient from p0 to p1, its colour
// lines perpendicular to p0p2: t is the projection of a point on p0p3,
// where p3 is p1 projected on the normal of p0p2. A gradient whose p0p1 or
// p0p2 has no length is ill-formed and paints nothing.
func linearGradient(x0, y0, x1, y1, x2, y2 float64) gradientShape {
	nx, ny := y2-y0, -(x2 - x0) // normal of p0p2
	n2 := nx*nx + ny*ny
	if n2 == 0 || (x1 == x0 && y1 == y0) {
		return nil
	}
	k := ((x1-x0)*nx + (y1-y0)*ny) / n2
	dx, dy := nx*k, ny*k // p3 - p0
	d2 := dx*dx + dy*dy
	if d2 == 0 {
		return nil
	}
	return func(x, y float64) (float64, bool) {
		return ((x-x0)*dx + (y-y0)*dy) / d2, true
	}
}

// radialGradient is the COLR two-circle gradient: t is the largest value
// for which the point is on the circle interpolated between the start and
// end circles at t, with a radius not below zero. Points on no such circle
// are not painted.
func radialGradient(x0, y0, r0, x1, y1, r1 float64) gradientShape {
	cdx, cdy, dr := x1-x0, y1-y0, r1-r0
	a := cdx*cdx + cdy*cdy - dr*dr
	if cdx == 0 && cdy == 0 && dr == 0 {
		return nil
	}
	valid := func(t float64) bool { return r0+t*dr >= 0 }
	return func(x, y float64) (float64, bool) {
		px, py := x-x0, y-y0
		b := px*cdx + py*cdy + r0*dr
		c := px*px + py*py - r0*r0
		if math.Abs(a) < 1e-9 {
			if b == 0 {
				return 0, false
			}
			t := c / (2 * b)
			return t, valid(t)
		}
		disc := b*b - a*c
		if disc < 0 {
			return 0, false
		}
		sq := math.Sqrt(disc)
		t1, t2 := (b+sq)/a, (b-sq)/a
		if t1 < t2 {
			t1, t2 = t2, t1
		}
		if valid(t1) {
			return t1, true
		}
		if valid(t2) {
			return t2, true
		}
		return 0, false
	}
}

// sweepGradient is the COLR sweep gradient around (cx, cy): t runs from 0
// at startAngle to 1 at endAngle, counter-clockwise. The angles are the
// table's values, in half turns from -1: 0.0 is 180°.
func sweepGradient(cx, cy, startAngle, endAngle float64) gradientShape {
	start, end := (startAngle+1)*180, (endAngle+1)*180
	if start == end {
		return nil
	}
	return func(x, y float64) (float64, bool) {
		angle := math.Atan2(y-cy, x-cx) * 180 / math.Pi
		if angle < 0 {
			angle += 360
		}
		return (angle - start) / (end - start), true
	}
}
