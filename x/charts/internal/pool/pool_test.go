package pool

import (
	"image/color"
	"sync"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
)

func TestNew(t *testing.T) {
	p := New()
	if p == nil {
		t.Fatal("New() returned nil")
	}
	lines, rects, circles, polygons, texts := p.Stats()
	if lines != 0 || rects != 0 || circles != 0 || polygons != 0 || texts != 0 {
		t.Errorf("new pool Stats = (%d,%d,%d,%d,%d), want all zeros", lines, rects, circles, polygons, texts)
	}
}

func TestLine_NewAndReuse(t *testing.T) {
	p := New()
	p1 := geo.NewPos(0, 0)
	p2 := geo.NewPos(10, 10)
	c := color.White

	l1 := p.Line(p1, p2, c, 1)
	if l1 == nil {
		t.Fatal("Line() returned nil")
	}

	p.Reset()

	l2 := p.Line(p1, p2, c, 1)
	if l2 != l1 {
		t.Error("expected reused Line pointer after Reset, got a new one")
	}
}

func TestRect_NewAndReuse(t *testing.T) {
	p := New()
	pos := geo.NewPos(5, 5)
	size := geo.NewSize(20, 20)
	c := color.Black

	r1 := p.Rect(pos, size, c)
	if r1 == nil {
		t.Fatal("Rect() returned nil")
	}

	p.Reset()

	r2 := p.Rect(pos, size, c)
	if r2 != r1 {
		t.Error("expected reused Rect pointer after Reset, got a new one")
	}
}

func TestCircle_NewAndReuse(t *testing.T) {
	p := New()
	center := geo.NewPos(50, 50)
	c := color.NRGBA{R: 255, A: 255}

	c1 := p.Circle(center, 10, c)
	if c1 == nil {
		t.Fatal("Circle() returned nil")
	}

	p.Reset()

	c2 := p.Circle(center, 10, c)
	if c2 != c1 {
		t.Error("expected reused Circle pointer after Reset, got a new one")
	}
}

func TestText_NewAndReuse(t *testing.T) {
	p := New()
	c := color.White

	t1 := p.Text("hello", c, 14)
	if t1 == nil {
		t.Fatal("Text() returned nil")
	}

	p.Reset()

	t2 := p.Text("world", c, 12)
	if t2 != t1 {
		t.Error("expected reused Text pointer after Reset, got a new one")
	}
	if t2.Text() != "world" {
		t.Errorf("reused Text.Text = %q, want %q", t2.Text(), "world")
	}
	if t2.TextSize() != 12 {
		t.Errorf("reused Text.TextSize = %v, want 12", t2.TextSize())
	}
}

func TestReset(t *testing.T) {
	p := New()
	c := color.White
	pos := geo.NewPos(0, 0)

	// Create some objects
	p.Line(pos, pos, c, 1)
	p.Line(pos, pos, c, 1)
	p.Rect(pos, geo.NewSize(10, 10), c)
	p.Circle(pos, 5, c)
	p.Polygon(pos, 10, 3, c)
	p.Text("x", c, 10)

	lines, rects, circles, polygons, texts := p.Stats()
	if lines != 2 || rects != 1 || circles != 1 || polygons != 1 || texts != 1 {
		t.Fatalf("Stats before Reset = (%d,%d,%d,%d,%d), want (2,1,1,1,1)", lines, rects, circles, polygons, texts)
	}

	p.Reset()

	// Capacity should be preserved (Stats returns len of slices, not indices)
	lines2, rects2, circles2, polygons2, texts2 := p.Stats()
	if lines2 != 2 || rects2 != 1 || circles2 != 1 || polygons2 != 1 || texts2 != 1 {
		t.Errorf("Stats after Reset = (%d,%d,%d,%d,%d), want capacity preserved (2,1,1,1,1)", lines2, rects2, circles2, polygons2, texts2)
	}
}

func TestConcurrent(t *testing.T) {
	p := New()
	c := color.White
	pos := geo.NewPos(0, 0)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.Line(pos, pos, c, 1)
			p.Rect(pos, geo.NewSize(5, 5), c)
			p.Circle(pos, 3, c)
			p.Polygon(pos, 6, 4, c)
			p.Text("t", c, 10)
		}()
	}
	wg.Wait()

	lines, rects, circles, polygons, texts := p.Stats()
	if lines != 100 {
		t.Errorf("concurrent Lines = %d, want 100", lines)
	}
	if rects != 100 {
		t.Errorf("concurrent Rects = %d, want 100", rects)
	}
	if circles != 100 {
		t.Errorf("concurrent Circles = %d, want 100", circles)
	}
	if polygons != 100 {
		t.Errorf("concurrent Polygons = %d, want 100", polygons)
	}
	if texts != 100 {
		t.Errorf("concurrent Texts = %d, want 100", texts)
	}
}

// A reused polygon comes back reset: what an earlier render set on it does
// not leak into the next.
func TestPolygon_NewAndReuse(t *testing.T) {
	p := New()
	first := p.Polygon(geo.NewPos(20, 20), 10, 3, color.White)
	if first.Sides() != 3 || first.Position() != geo.NewPos(15, 15) || first.Size() != geo.NewSize(10, 10) {
		t.Fatalf("Polygon = %d sides at %v size %v, want 3 at (15,15) size 10x10", first.Sides(), first.Position(), first.Size())
	}
	first.SetStrokeColor(color.Black)
	first.SetStrokeWidth(2)
	first.SetAngle(30)
	first.Hide()

	p.Reset()
	again := p.Polygon(geo.NewPos(50, 50), 8, 4, color.Black)
	if again != first {
		t.Fatal("Polygon after Reset did not reuse the pooled object")
	}
	if again.Sides() != 4 || again.FillColor() != color.Black || again.Position() != geo.NewPos(46, 46) || again.Size() != geo.NewSize(8, 8) {
		t.Errorf("reused Polygon = %d sides, fill %v, at %v size %v", again.Sides(), again.FillColor(), again.Position(), again.Size())
	}
	if again.StrokeColor() != nil || again.StrokeWidth() != 0 || again.Angle() != 0 || !again.Visible() {
		t.Errorf("reused Polygon kept stroke %v/%v, angle %v, hidden %v", again.StrokeColor(), again.StrokeWidth(), again.Angle(), !again.Visible())
	}
}

// A reused text starts as a new one does: the chart pins its plot's texts to
// left to right with a swapped alignment (#1758) and skips a text that already
// has a direction, so a text that kept the last use's would be left unpinned.
func TestText_ReuseClearsStyle(t *testing.T) {
	p := New()
	first := p.Text("a", color.White, 10)
	first.SetAlignment(bellui.TextAlignTrailing)
	first.SetTextStyle(bellui.TextStyle{Bold: true, Direction: bellui.TextDirectionLTR})
	p.Reset()
	again := p.Text("b", color.White, 10)
	if again != first {
		t.Fatal("the pool did not reuse its text")
	}
	if again.Alignment() != bellui.TextAlignLeading || again.TextStyle() != (bellui.TextStyle{}) {
		t.Errorf("reused text kept alignment %v and style %+v", again.Alignment(), again.TextStyle())
	}
}

// What a use sets beyond the arguments is gone at the next use.
func TestPool_AReusedObjectIsAsANewOne(t *testing.T) {
	p, at, size := New(), geo.NewPos(3, 4), geo.NewSize(5, 6)
	rect, circle, text := p.Rect(at, size, color.White), p.Circle(at, 5, color.White), p.Text("a", color.White, 9)
	rect.SetStrokeColor(color.Black)
	rect.SetStrokeWidth(3)
	rect.SetCornerRadius(4)
	circle.SetStrokeColor(color.Black)
	circle.SetStrokeWidth(3)
	text.Move(at)
	text.Resize(size)
	text.SetAlignment(bellui.TextAlignCenter)
	text.SetTextStyle(bellui.TextStyle{Bold: true})
	rect.Hide()
	circle.Hide()
	text.Hide()
	p.Reset()

	r, newR := p.Rect(at, size, color.Black), (*ObjectPool)(nil).Rect(at, size, color.Black)
	if r != rect || r == newR {
		t.Fatal("the pool did not reuse its rectangle, or a nil one did")
	}
	if r.StrokeColor() != newR.StrokeColor() || r.StrokeWidth() != newR.StrokeWidth() || r.CornerRadius() != newR.CornerRadius() || !r.Visible() {
		t.Errorf("a reused rectangle has the stroke or the corners of its last use, or is hidden")
	}
	c, newC := p.Circle(at, 2, color.Black), (*ObjectPool)(nil).Circle(at, 2, color.Black)
	if c != circle || c.StrokeColor() != newC.StrokeColor() || c.StrokeWidth() != newC.StrokeWidth() || !c.Visible() {
		t.Errorf("a reused circle has the stroke of its last use, or is hidden")
	}
	x, newX := p.Text("b", color.Black, 9), (*ObjectPool)(nil).Text("b", color.Black, 9)
	if x != text || x.Position() != newX.Position() || x.Size() != newX.Size() || x.Alignment() != newX.Alignment() || x.TextStyle() != newX.TextStyle() || !x.Visible() {
		t.Errorf("a reused text has the place or the style of its last use, or is hidden")
	}
}
