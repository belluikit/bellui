package series

import (
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// pathPoints are a path's points where it is drawn.
func pathPoints(p *canvas.Path) (pts []geo.Position) {
	for _, e := range p.Elements() {
		if e.Cmd() == canvas.PathMoveTo || e.Cmd() == canvas.PathLineTo {
			pts = append(pts, p.Position().Add(e.Point(0)))
		}
	}
	return pts
}

func pathsIn(objs []core.CanvasObject) (filled, stroked []*canvas.Path) {
	for _, o := range objs {
		if p, ok := o.(*canvas.Path); ok {
			if p.StrokeWidth() > 0 {
				stroked = append(stroked, p)
			} else {
				filled = append(filled, p)
			}
		}
	}
	return filled, stroked
}

func renderLine(ls *LineSeries, offsets map[string][]float64) []core.CanvasObject {
	return NewRenderer(TypeLine).Render(RenderContext{
		Series: ls, Coord: makeTestCoordForSeries(), Viewport: coord.Rect{W: 500, H: 300},
		Color: color.White, StackOffsets: offsets,
	})
}

func has(pts []geo.Position, x, y float32) bool {
	for _, p := range pts {
		if math.Abs(float64(p.X-x)) < 0.1 && math.Abs(float64(p.Y-y)) < 0.1 {
			return true
		}
	}
	return false
}

// An area follows the line: its top edge was a staircase of rectangles down to
// the plot's bottom, so stacked areas covered each other (#343).
func TestLineArea_FollowsTheLine(t *testing.T) {
	// x: 0..500 over 0..4; y: 300..0 over 0..100
	filled, _ := pathsIn(renderLine(&LineSeries{Data: []float64{10, 50, 90}, AreaStyle: &AreaStyle{}}, nil))
	if len(filled) != 1 {
		t.Fatalf("%d filled shapes, want 1", len(filled))
	}
	pts := pathPoints(filled[0])
	for _, want := range []geo.Position{{X: 0, Y: 270}, {X: 125, Y: 150}, {X: 250, Y: 30}, {X: 250, Y: 300}, {X: 0, Y: 300}} {
		if !has(pts, want.X, want.Y) {
			t.Errorf("the area %v misses %v", pts, want)
		}
	}

	stacked, _ := pathsIn(renderLine(&LineSeries{Data: []float64{10, 10, 10}, AreaStyle: &AreaStyle{}, Stack: "s"},
		map[string][]float64{"s": {40, 20, 60}}))
	pts = pathPoints(stacked[0])
	for i, base := range []float32{40, 20, 60} {
		x := float32(i) * 125
		if !has(pts, x, 300-3*(base+10)) || !has(pts, x, 300-3*base) {
			t.Errorf("the stacked area %v at x=%v does not reach from %v to %v", pts, x, base, base+10)
		}
	}
	if has(pts, 0, 300) {
		t.Errorf("the stacked area %v covers what is under it", pts)
	}

	// Smooth, what it lies on is as smooth as it is; animated, both rise.
	smooth, _ := pathsIn(renderLine(&LineSeries{Data: []float64{10, 10, 10}, AreaStyle: &AreaStyle{}, Stack: "s", Smooth: true},
		map[string][]float64{"s": {40, 20, 60}}))
	pts = pathPoints(smooth[0])
	for _, p := range pts[:len(pts)/2] { // the edge; it is 10 thick everywhere
		if !has(pts, p.X, p.Y+30) {
			t.Errorf("the smooth stacked area is at %v but not 10 below it", p)
		}
	}
	start, _ := pathsIn(NewRenderer(TypeLine).Render(RenderContext{
		Series: &LineSeries{Data: []float64{10, 10, 10}, AreaStyle: &AreaStyle{}, Stack: "s"},
		Coord:  makeTestCoordForSeries(), Viewport: coord.Rect{W: 500, H: 300}, Color: color.White,
		StackOffsets: map[string][]float64{"s": {40, 20, 60}}, Animate: true, AnimProgress: 0.5,
	}))
	if pts := pathPoints(start[0]); !has(pts, 0, 300-3*25) || !has(pts, 0, 300-3*20) {
		t.Errorf("halfway through the animation the area is %v, want it from 20 to 25 at x=0", pts)
	}
	// A value alone between nulls has no area.
	if alone, _ := pathsIn(renderLine(&LineSeries{Data: []float64{10, math.NaN(), 10}, AreaStyle: &AreaStyle{}}, nil)); len(alone) != 0 {
		t.Errorf("%d areas of single points, want none", len(alone))
	}

	// A null ends one area and starts the next.
	split, _ := pathsIn(renderLine(&LineSeries{Data: []float64{10, 20, math.NaN(), 30, 40}, AreaStyle: &AreaStyle{}}, nil))
	if len(split) != 2 {
		t.Errorf("%d areas around a missing value, want 2", len(split))
	}
}

// An area is filled to the axis's zero, and no further than the plot.
func TestLineArea_ReachesZeroInsideThePlot(t *testing.T) {
	cs := makeTestCoordForSeries()
	cs.YScale().SetRange(-100, 100)
	render := func() []geo.Position {
		objs := NewRenderer(TypeLine).Render(RenderContext{
			Series: &LineSeries{Data: []float64{50, -50, 50}, AreaStyle: &AreaStyle{}}, Coord: cs,
			Viewport: coord.Rect{W: 500, H: 300}, Color: color.White,
		})
		filled, _ := pathsIn(objs)
		return pathPoints(filled[0])
	}
	if pts := render(); !has(pts, 0, 150) || !has(pts, 250, 150) || has(pts, 0, 300) {
		t.Errorf("the area %v is not filled to zero, at y=150", pts)
	}
	cs.YScale().SetRange(40, 60) // zero is below the plot
	for _, p := range render() {
		if p.Y < -0.1 || p.Y > 300.1 {
			t.Errorf("the area reaches %v, outside the plot", p)
		}
	}
}

// A smooth line runs through every point, between its neighbours, and is one
// line (#343: Smooth was never read).
func TestLine_Smooth(t *testing.T) {
	data := []float64{10, 90, 85, 20, 20}
	_, stroked := pathsIn(renderLine(&LineSeries{Data: data, Smooth: true}, nil))
	if len(stroked) != 1 {
		t.Fatalf("%d lines, want 1", len(stroked))
	}
	pts := pathPoints(stroked[0])
	for i, v := range data {
		if !has(pts, float32(i)*125, 300-3*float32(v)) {
			t.Errorf("the curve misses point %d (%v)", i, v)
		}
	}
	if len(pts) < 20 {
		t.Errorf("%d points, want a curve", len(pts))
	}
	for k, p := range pts {
		i := min(int(p.X/125), len(data)-2)
		lo, hi := 300-3*float32(max(data[i], data[i+1])), 300-3*float32(min(data[i], data[i+1]))
		if p.Y < lo-0.1 || p.Y > hi+0.1 {
			t.Errorf("point %d of the curve, %v, overshoots its neighbours %v and %v", k, p, data[i], data[i+1])
		}
		if k > 0 && p.X < pts[k-1].X {
			t.Errorf("the curve turns back at %v", p)
		}
	}
	// Dashes run on along the curve: none is the whole of a short piece.
	var longest float64
	dashes := 0
	for _, o := range renderLine(&LineSeries{Data: data, Smooth: true, LineStyle: LineStyle{Dash: []float32{6, 4}}}, nil) {
		l := o.(*canvas.Line)
		longest = max(longest, math.Hypot(float64(l.Position2().X-l.Position1().X), float64(l.Position2().Y-l.Position1().Y)))
		dashes++
	}
	if dashes < 50 || longest > 6.01 {
		t.Errorf("%d dashes, the longest %.2f, want many of at most 6", dashes, longest)
	}
	// A step line has no curve to smooth.
	if _, stroked := pathsIn(renderLine(&LineSeries{Data: data, Smooth: true, Step: StepEnd}, nil)); len(stroked) != 0 {
		t.Error("a step line was smoothed")
	}
}

// A middle step goes halfway, up, and on; its second half was a slope.
func TestLine_StepMiddle(t *testing.T) {
	got := stepLine([]geo.Position{{X: 0, Y: 0}, {X: 10, Y: 20}}, StepMiddle)
	want := []geo.Position{{X: 0, Y: 0}, {X: 5, Y: 0}, {X: 5, Y: 20}, {X: 10, Y: 20}}
	if len(got) != len(want) {
		t.Fatalf("%v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%v, want %v", got, want)
		}
	}
}

func TestStrokedPolylines_Clipped(t *testing.T) {
	pts := []geo.Position{{X: 10, Y: 10}, {X: 50, Y: 10}, {X: 50, Y: 200}, {X: 60, Y: 200}, {X: 60, Y: 10}, {X: 90, Y: 10}}
	objs := strokedPolylines(pts, color.White, 2, coord.Rect{W: 100, H: 100})
	if len(objs) != 2 {
		t.Fatalf("%d lines, want the 2 stretches inside the plot", len(objs))
	}
	for _, o := range objs {
		for _, p := range pathPoints(o.(*canvas.Path)) {
			if p.Y > 100.1 {
				t.Errorf("drawn at %v, below the plot", p)
			}
		}
	}
}

// A line that leaves the plot and comes back in the next piece is two lines.
func TestStrokedPolylines_LeavesAndReturns(t *testing.T) {
	objs := strokedPolylines([]geo.Position{{X: 10, Y: 50}, {X: 50, Y: 150}, {X: 90, Y: 50}}, color.White, 2, coord.Rect{W: 100, H: 100})
	if len(objs) != 2 {
		t.Errorf("%d lines, want 2", len(objs))
	}
}

func TestDashedPolyline_Terminates(t *testing.T) {
	var pts []geo.Position
	for i := range 2000 {
		pts = append(pts, geo.NewPos(float32(i)*0.3711, float32(i%7)*0.0017))
	}
	for _, d := range [][2]float32{{6, 4}, {0.3, 0.1}, {5, 0}, {1e-5, 1e-5}, {1e-5, 5}, {3, 1e-5}} {
		dashedPolyline(nil, pts[:200], color.White, 1, d[0], d[1], coord.Rect{W: 800, H: 10})
	}
}

// The radar's area is one shape; it was a fan of lines, and looked striped.
func TestRadar_AreaIsFilled(t *testing.T) {
	objs := NewRenderer(TypeRadar).Render(RenderContext{
		Series: &RadarSeries{
			Indicators: []RadarIndicator{{Max: 100}, {Max: 100}, {Max: 100}},
			Data:       [][]float64{{80, 60, 70}, {20, 30, 40}}, ShowArea: true,
		},
		Viewport: coord.Rect{W: 400, H: 400}, Color: color.White,
	})
	filled, _ := pathsIn(objs)
	if len(filled) != 2 {
		t.Fatalf("%d filled shapes, want one for each series", len(filled))
	}
	if pts := pathPoints(filled[0]); len(pts) != 3 || !has(pts, 200, 200-160*0.8) {
		t.Errorf("the first area is %v, want its three values", pts)
	}
}
