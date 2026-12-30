package series

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// A context with no viewport, as a caller drawing a series on its own may
// pass, clips nothing (#1396).
func TestClipXNoViewport(t *testing.T) {
	r := canvas.NewRectangle(color.White)
	r.Move(geo.NewPos(-50, 0))
	r.Resize(geo.NewSize(500, 10))
	got := clipX([]core.CanvasObject{r}, coord.Rect{})
	if len(got) != 1 || r.Position().X != -50 || r.Size().Width != 500 {
		t.Fatalf("clipped with no viewport: %d objects, x %v width %v", len(got), r.Position().X, r.Size().Width)
	}
}

// A sloping line is cut where it crosses each edge, its Y following the
// slope, whichever end it was drawn from.
func TestClipXCutsSlopingLines(t *testing.T) {
	vp := coord.Rect{X: 100, Y: 0, W: 200, H: 100}
	line := func(x1, y1, x2, y2 float32) *canvas.Line {
		l := canvas.NewLine(nil)
		l.SetPosition1(geo.NewPos(x1, y1))
		l.SetPosition2(geo.NewPos(x2, y2))
		return l
	}
	for _, l := range []*canvas.Line{line(0, 0, 400, 40), line(400, 40, 0, 0)} {
		got := clipX([]core.CanvasObject{l}, vp)
		if len(got) != 1 {
			t.Fatalf("line dropped")
		}
		lo, hi := l.Position1(), l.Position2()
		if lo.X > hi.X {
			lo, hi = hi, lo
		}
		if lo != geo.NewPos(100, 10) || hi != geo.NewPos(300, 30) {
			t.Errorf("cut to %v..%v, want (100,10)..(300,30)", lo, hi)
		}
	}
	gone := line(320, 0, 500, 9)
	if got := clipX([]core.CanvasObject{gone}, vp); len(got) != 0 {
		t.Errorf("a line wholly right of the plot was kept")
	}
}
