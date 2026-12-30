// Package decal draws the patterns that tell series and slices apart without
// their colours (component.DecalConfig), over shapes drawn in those colours.
package decal

import (
	"image"
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/x/charts/v2/internal/contrast"
)

// Pattern is a component.DecalPattern, value for value.
type Pattern int

// The patterns.
const (
	None Pattern = iota
	Stripe
	Dot
	Cross
	Diagonal
)

const alpha = 60 // of the pattern, over the shape's colour

// Over is the colour of a pattern over fill: black or white, whichever is seen.
func Over(fill color.Color) color.Color { return contrast.On(fill) }

// on reports whether the pattern covers the point x, y of a shape.
func (p Pattern) on(x, y float64) bool {
	mod := func(v, m float64) float64 { return v - m*math.Floor(v/m) }
	switch p {
	case Stripe:
		return mod(x+y, 6) < 4
	case Dot:
		const spacing, r = 8.0, 2.0
		dx, dy := mod(x, spacing)-spacing/2, mod(y, spacing)-spacing/2
		return dx*dx+dy*dy <= r*r
	case Cross:
		return mod(x+y, 8) < 2 || mod(x-y, 8) < 2
	case Diagonal:
		return mod(x+y, 10) < 6
	}
	return false
}

// raster draws, in a shape's box, whatever colour at gives the points in it, and
// nothing where it gives none. The points are in canvas units, so a pattern is
// as large on every screen.
func raster(pos geo.Position, size geo.Size, at func(x, y float64) (color.NRGBA, bool)) *canvas.Raster {
	r := canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		sx, sy := float64(size.Width)/float64(w), float64(size.Height)/float64(h)
		for py := range h {
			row := img.Pix[py*img.Stride:]
			y := (float64(py) + 0.5) * sy
			for px := range w {
				if c, ok := at((float64(px)+0.5)*sx, y); ok {
					row[px*4], row[px*4+1], row[px*4+2], row[px*4+3] = c.R, c.G, c.B, c.A
				}
			}
		}
		return img
	})
	r.Move(pos)
	r.Resize(size)
	r.SetScaleMode(canvas.ImageScalePixels)
	return r
}

func ink(c color.Color) color.NRGBA {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = alpha
	return n
}

// Rect is p in colour c over a rectangle with rounded corners, or nil when there
// is nothing to draw.
func Rect(p Pattern, pos geo.Position, size geo.Size, radius float32, c color.Color) *canvas.Raster {
	if p == None || size.Width <= 0 || size.Height <= 0 {
		return nil
	}
	col := ink(c)
	w, h := float64(size.Width), float64(size.Height)
	rad := math.Max(0, math.Min(float64(radius), math.Min(w, h)/2))
	return raster(pos, size, func(x, y float64) (color.NRGBA, bool) {
		// How far into the corner's square, towards the corner.
		dx := math.Max(rad-x, x-(w-rad))
		dy := math.Max(rad-y, y-(h-rad))
		if dx > 0 && dy > 0 && dx*dx+dy*dy > rad*rad {
			return col, false
		}
		return col, p.on(x, y)
	})
}

// Sector is a slice of a pie and the pattern over it: the angles are in degrees,
// 0 at the top, clockwise.
type Sector struct {
	Start, End float32
	Pattern    Pattern
	Color      color.Color
}

// Pie is the patterns of a pie's sectors, or nil when no sector has one. inner
// is the radius of the hole.
func Pie(sectors []Sector, center geo.Position, outer, inner float32) *canvas.Raster {
	inks := make([]color.NRGBA, len(sectors))
	drawn := false
	for i, s := range sectors {
		if s.Pattern != None && s.End > s.Start {
			inks[i], drawn = ink(s.Color), true
		}
	}
	if !drawn || outer <= 0 {
		return nil
	}
	r := float64(outer)
	min2, max2 := float64(inner)*float64(inner), r*r
	return raster(geo.NewPos(center.X-outer, center.Y-outer), geo.NewSize(2*outer, 2*outer),
		func(x, y float64) (color.NRGBA, bool) {
			dx, dy := x-r, y-r
			if d := dx*dx + dy*dy; d < min2 || d > max2 {
				return color.NRGBA{}, false
			}
			angle := math.Atan2(dx, -dy) * 180 / math.Pi
			for i, s := range sectors {
				// turn the angle into the turn that starts at s.Start
				a := angle - float64(s.Start)
				a -= 360 * math.Floor(a/360)
				if a < float64(s.End-s.Start) {
					return inks[i], s.Pattern.on(x, y)
				}
			}
			return color.NRGBA{}, false
		})
}
