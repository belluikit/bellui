// Package ripple moves the rings an effect scatter series draws around its
// points, without drawing the chart again (#343).
package ripple

import (
	"image/color"
	"time"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// Period is how long a ring takes to grow and fade.
const Period = 2400 * time.Millisecond

// Set is the rings of one drawing of a chart.
type Set struct {
	rings []ring
}

type ring struct {
	circle   *canvas.Circle
	center   geo.Position
	from, to float32 // radius
}

// Add makes circle, around center, grow from the radius from to the radius to.
func (s *Set) Add(circle *canvas.Circle, center geo.Position, from, to float32) {
	s.rings = append(s.rings, ring{circle, center, from, to})
}

// Len is how many rings there are.
func (s *Set) Len() int { return len(s.rings) }

// Place draws every ring at phase, 0 the start of its growth and 1 the end,
// where it has faded out. refresh is called with each, and may be nil.
func (s *Set) Place(phase float32, refresh func(*canvas.Circle)) {
	phase = min(1, max(0, phase))
	for _, r := range s.rings {
		radius := r.from + (r.to-r.from)*phase
		r.circle.SetPosition1(r.center.SubtractXY(radius, radius))
		r.circle.SetPosition2(r.center.AddXY(radius, radius))
		red, green, blue, _ := r.circle.StrokeColor().RGBA()
		c, ok := r.circle.StrokeColor().(color.NRGBA) // its colour survives fading to nothing
		if !ok {
			c = color.NRGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8)}
		}
		c.A = uint8(180 * (1 - phase))
		r.circle.SetStrokeColor(c)
		if refresh != nil {
			refresh(r.circle)
		}
	}
}

// Phase is how far through its period a ring started at start is now.
func Phase(start, now time.Time) float32 {
	return float32(now.Sub(start)%Period) / float32(Period)
}
