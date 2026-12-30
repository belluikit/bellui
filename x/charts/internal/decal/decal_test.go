package decal

import (
	"image"
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// inked draws r at scale device pixels a unit and reports what it inks.
func inked(r *canvas.Raster, scale float32) func(x, y float32) bool {
	img := r.Generator()(int(r.Size().Width*scale), int(r.Size().Height*scale)).(*image.NRGBA)
	return func(x, y float32) bool { return img.NRGBAAt(int(x*scale), int(y*scale)).A > 0 }
}

func share(r *canvas.Raster) float64 {
	on, w, h := inked(r, 1), int(r.Size().Width), int(r.Size().Height)
	n := 0
	for y := range h {
		for x := range w {
			if on(float32(x), float32(y)) {
				n++
			}
		}
	}
	return float64(n) / float64(w*h)
}

// Each pattern inks a part of the shape, its own part.
func TestRect_Patterns(t *testing.T) {
	seen := map[float64]Pattern{}
	for p := Stripe; p <= Diagonal; p++ {
		got := share(Rect(p, geo.Position{}, geo.NewSize(240, 240), 0, color.Black))
		if got < 0.1 || got > 0.8 {
			t.Errorf("pattern %d inks %.2f of the shape", p, got)
		}
		if other, ok := seen[got]; ok {
			t.Errorf("patterns %d and %d ink the same", p, other)
		}
		seen[got] = p
	}
	if Rect(None, geo.Position{}, geo.NewSize(10, 10), 0, color.Black) != nil ||
		Rect(Stripe, geo.Position{}, geo.NewSize(0, 10), 0, color.Black) != nil ||
		Rect(Stripe, geo.Position{}, geo.NewSize(10, 0), 0, color.Black) != nil {
		t.Error("a raster for no pattern, or no shape")
	}
}

// The ink is the colour asked for, see-through.
func TestRect_Ink(t *testing.T) {
	r := Rect(Stripe, geo.NewPos(3, 4), geo.NewSize(20, 20), 0, color.NRGBA{R: 200, G: 10, B: 20, A: 255})
	if r.Position() != geo.NewPos(3, 4) || r.Size() != geo.NewSize(20, 20) {
		t.Errorf("drawn at %v, %v", r.Position(), r.Size())
	}
	if got := r.Generator()(20, 20).(*image.NRGBA).NRGBAAt(0, 0); got != (color.NRGBA{R: 200, G: 10, B: 20, A: alpha}) {
		t.Errorf("ink %v", got)
	}
	if Over(color.White) != color.Black || Over(color.Black) != color.White || Over(nil) != color.White {
		t.Error("the ink does not contrast with the shape")
	}
}

// A pattern is as large on a 3x screen as on a 1x one.
func TestRect_SameSizeOnEveryScreen(t *testing.T) {
	r := Rect(Stripe, geo.Position{}, geo.NewSize(60, 60), 0, color.Black)
	a, b := inked(r, 1), inked(r, 3)
	for y := float32(0.5); y < 60; y += 7 {
		for x := float32(0.5); x < 60; x++ {
			if a(x, y) != b(x, y) {
				t.Fatalf("at %v,%v: %v at 1x, %v at 3x", x, y, a(x, y), b(x, y))
			}
		}
	}
}

// Nothing is inked outside the rounded corners, and everything else is as
// without them.
func TestRect_RoundedCorners(t *testing.T) {
	const w, h, rad = 60, 40, 12
	round := inked(Rect(Stripe, geo.Position{}, geo.NewSize(w, h), rad, color.Black), 1)
	square := inked(Rect(Stripe, geo.Position{}, geo.NewSize(w, h), 0, color.Black), 1)
	cut := 0
	for y := range h {
		for x := range w {
			fx, fy := float32(x)+0.5, float32(y)+0.5
			cx, cy := min(max(fx, rad), w-rad), min(max(fy, rad), h-rad)
			outside := (fx-cx)*(fx-cx)+(fy-cy)*(fy-cy) > rad*rad
			if want := square(fx, fy) && !outside; round(fx, fy) != want {
				t.Fatalf("at %v,%v: inked %v, want %v", fx, fy, !want, want)
			}
			if outside && square(fx, fy) {
				cut++
			}
		}
	}
	if cut == 0 {
		t.Error("the corners cut nothing")
	}
	// A radius of more than half the shape is half the shape.
	pill := inked(Rect(Stripe, geo.Position{}, geo.NewSize(w, h), 500, color.Black), 1)
	half := inked(Rect(Stripe, geo.Position{}, geo.NewSize(w, h), h/2, color.Black), 1)
	for y := range h {
		for x := range w {
			if fx, fy := float32(x), float32(y); pill(fx, fy) != half(fx, fy) {
				t.Fatalf("at %v,%v", fx, fy)
			}
		}
	}
}

// Each sector has its own pattern and ink, between its angles, outside the hole.
func TestPie(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	r := Pie([]Sector{
		{Start: 270, End: 450, Pattern: Stripe, Color: red}, // the upper half, across the top
		{Start: 450, End: 540, Pattern: None, Color: red},   // lower right
		{Start: 540, End: 630, Pattern: Dot, Color: blue},   // lower left
	}, geo.NewPos(100, 100), 60, 20)
	if r.Position() != geo.NewPos(40, 40) || r.Size() != geo.NewSize(120, 120) {
		t.Fatalf("drawn at %v, %v", r.Position(), r.Size())
	}
	img := r.Generator()(120, 120).(*image.NRGBA)
	count := map[string]map[color.NRGBA]int{}
	for y := range 120 {
		for x := range 120 {
			c := img.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			dx, dy := float64(x)+0.5-60, float64(y)+0.5-60
			where := "upper"
			switch d := dx*dx + dy*dy; {
			case d < 20*20:
				where = "hole"
			case d > 60*60:
				where = "outside"
			case dy > 0 && dx > 0:
				where = "lower right"
			case dy > 0:
				where = "lower left"
			}
			if count[where] == nil {
				count[where] = map[color.NRGBA]int{}
			}
			count[where][c]++
		}
	}
	redInk, blueInk := color.NRGBA{R: 255, A: alpha}, color.NRGBA{B: 255, A: alpha}
	if len(count) != 2 || len(count["upper"]) != 1 || len(count["lower left"]) != 1 ||
		count["upper"][redInk] < 1000 || count["lower left"][blueInk] < 200 {
		t.Errorf("inked %v, want red stripes in the upper half and blue dots lower left", count)
	}
	if Pie([]Sector{{End: 360, Pattern: None}}, geo.Position{}, 60, 0) != nil {
		t.Error("a raster for no pattern")
	}
	if Pie([]Sector{{Start: 10, End: 10, Pattern: Stripe, Color: red}}, geo.Position{}, 60, 0) != nil {
		t.Error("a raster for an empty sector")
	}
}

func BenchmarkPie(b *testing.B) {
	r := Pie([]Sector{
		{End: 120, Pattern: Stripe, Color: color.Black},
		{Start: 120, End: 240, Pattern: Dot, Color: color.Black},
		{Start: 240, End: 360, Pattern: Cross, Color: color.Black},
	}, geo.Position{}, 150, 0)
	for b.Loop() {
		r.Generator()(600, 600)
	}
}
