package polyfill

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

func TestClip(t *testing.T) {
	square := []geo.Position{{X: -10, Y: -10}, {X: 10, Y: -10}, {X: 10, Y: 10}, {X: -10, Y: 10}}
	got := Clip(square, coord.Rect{W: 100, H: 100})
	want := []geo.Position{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}
	if len(got) != len(want) {
		t.Fatalf("Clip = %v, want the square's quarter inside, %v", got, want)
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("Clip = %v, missing corner %v", got, w)
		}
	}
	if out := Clip(square, coord.Rect{X: 50, Y: 50, W: 10, H: 10}); len(out) != 0 {
		t.Errorf("Clip of a square outside the rectangle = %v, want nothing", out)
	}
}

func TestFill(t *testing.T) {
	tri := []geo.Position{{X: 20, Y: 30}, {X: 60, Y: 30}, {X: 40, Y: 70}}
	p := Fill(tri, color.White, coord.Rect{})
	if p == nil {
		t.Fatal("Fill with no clip = nil, want the triangle")
	}
	if p.Position() != geo.NewPos(20, 30) || p.Size() != geo.NewSize(40, 40) {
		t.Errorf("Fill placed at %v size %v, want its bounds (20,30) 40x40", p.Position(), p.Size())
	}
	var pts []geo.Position
	for _, e := range p.Elements() {
		if e.Cmd() == canvas.PathMoveTo || e.Cmd() == canvas.PathLineTo {
			pts = append(pts, p.Position().Add(e.Point(0)))
		}
	}
	if len(pts) != 3 || pts[0] != tri[0] || pts[1] != tri[1] || pts[2] != tri[2] {
		t.Errorf("Fill points %v, want %v", pts, tri)
	}
	if Fill(tri, color.White, coord.Rect{X: 100, Y: 100, W: 10, H: 10}) != nil {
		t.Error("Fill of a triangle outside the clip is not nil")
	}
}
