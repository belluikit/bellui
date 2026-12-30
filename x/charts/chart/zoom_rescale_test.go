package chart

import (
	"fmt"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// rescaleChart shows s on a category axis of n, zoomed to categories from..to.
func rescaleChart(t *testing.T, n, from, to int, change func(*Option), s ...series.Series) *Chart {
	t.Helper()
	test.NewTempApp(t)
	cats := make([]string, n)
	for i := range cats {
		cats[i] = fmt.Sprint(i)
	}
	opt := Option{
		XAxis:    []axis.Config{{Type: axis.TypeCategory, Data: cats}},
		YAxis:    []axis.Config{{Type: axis.TypeValue}},
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.01, MaxSpan: 1, RescaleY: true},
		Series:   s,
	}
	if change != nil {
		change(&opt)
	}
	c := New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 400))
	r := test.TempWidgetRenderer(t, c)
	c.SetZoomWindow(interact.DataWindow{Start: float64(from) / float64(n-1), End: float64(to) / float64(n-1)})
	r.Refresh()
	return c
}

// drawFrame draws the frame that brings c up to date after a change.
func drawFrame(c *Chart) {
	test.Frame(bellui.CurrentApp().Driver().CanvasForObject(c))
}

func yRangeOf(c *Chart, i int) (float64, float64) {
	drawFrame(c)
	return c.renderSnap.coordSystems[i].YScale().Range()
}

func wantY(t *testing.T, c *Chart, lo, hi float64) {
	t.Helper()
	wantYOf(t, c, 0, lo, hi)
}

func wantYOf(t *testing.T, c *Chart, i int, lo, hi float64) {
	t.Helper()
	gotLo, gotHi := yRangeOf(c, i)
	if math.Abs(gotLo-lo) > 1e-9 || math.Abs(gotHi-hi) > 1e-9 {
		t.Errorf("Y axis %d is %v to %v, want %v to %v", i, gotLo, gotHi, lo, hi)
	}
}

// spike is 10 for every index but the middle of 0..20, where it is 1000.
func spike() []float64 {
	d := make([]float64, 21)
	for i := range d {
		d[i] = 10
	}
	d[10] = 1000
	return d
}

// Off, the Y axis keeps the range of all the data however far in the zoom is.
func TestRescaleY_OffKeepsTheFullRange(t *testing.T) {
	c := rescaleChart(t, 21, 0, 5, func(o *Option) { o.DataZoom.RescaleY = false },
		&series.BarSeries{SeriesName: "b", Data: spike()})
	wantY(t, c, 0, 1000)
}

// On, it fits what each type of series draws in view, and comes back when the
// zoom is reset.
func TestRescaleY_FitsTheDataInView(t *testing.T) {
	data := spike()
	candles := make([]series.CandlestickData, len(data))
	boxes := make([]series.BoxplotData, len(data))
	var points []float64
	for i, v := range data {
		candles[i] = series.CandlestickData{Open: v, Close: v, Low: v - 5, High: v + 5}
		boxes[i] = series.BoxplotData{Min: v - 5, Q1: v, Median: v, Q3: v, Max: v + 5}
		points = append(points, float64(i), v+float64(i))
	}
	for _, tc := range []struct {
		s      series.Series
		lo, hi float64 // in view at indices 0 to 5
	}{
		{&series.BarSeries{SeriesName: "s", Data: data}, 0, 10},
		{&series.PictorialSeries{SeriesName: "s", Data: data}, 0, 10},
		{&series.CandlestickSeries{SeriesName: "s", Data: candles}, 4, 16},
		{&series.BoxplotSeries{SeriesName: "s", Data: boxes}, 4, 16},
		{&series.ScatterSeries{SeriesName: "s", Data: points}, 10, 15},
		{&series.EffectScatterSeries{SeriesName: "s", Data: points}, 10, 15},
		{&series.LineSeries{SeriesName: "s", Data: data}, 9, 11},
	} {
		t.Run(fmt.Sprintf("%T", tc.s), func(t *testing.T) {
			c := rescaleChart(t, 21, 0, 5, nil, tc.s)
			lo, hi := yRangeOf(c, 0)
			if lo > tc.lo || lo < tc.lo-5 || hi < tc.hi || hi > tc.hi+5 {
				t.Errorf("zoomed to 0-5 the Y axis is %v to %v, want just around %v to %v", lo, hi, tc.lo, tc.hi)
			}
			if _, _, _, full := tc.s.(series.DataRanger).DataRange(); hi >= full {
				t.Fatalf("the Y axis still reaches %v", hi)
			}

			c.SetZoomWindow(interact.DataWindow{Start: 5. / 20, End: 15. / 20}) // the spike
			if _, hi := yRangeOf(c, 0); hi < 1000 {
				t.Errorf("with the spike in view the Y axis ends at %v", hi)
			}
			c.resetZoom()
			if _, hi := yRangeOf(c, 0); hi < 1000 {
				t.Errorf("unzoomed the Y axis ends at %v", hi)
			}
		})
	}
}

// Panning past the spike follows it, as zooming does.
func TestRescaleY_FollowsThePan(t *testing.T) {
	c := rescaleChart(t, 21, 12, 18, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	wantY(t, c, 0, 10)
	c.applyZoom(func(z *interact.ZoomState) bool { return z.Pan(-0.2) }) // to 8-14
	c.emitZoomChange(c.zoomState.Window, nil)
	wantY(t, c, 0, 1000)
}

// A bar or candle that the plot's edge cuts is still drawn whole in height, so
// it counts; one past the edge does not.
func TestRescaleY_CountsAShapeCutByTheEdge(t *testing.T) {
	cut := rescaleChart(t, 21, 0, 5, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	for _, tc := range []struct {
		end float64 // the last category in view; the plot ends half a category on
		hi  float64
	}{{9, 10}, {9.2, 1000}, {10, 1000}} {
		cut.SetZoomWindow(interact.DataWindow{Start: 5. / 20, End: tc.end / 20})
		if _, hi := yRangeOf(cut, 0); hi != tc.hi {
			t.Errorf("zoomed to %v the Y axis ends at %v, want %v", tc.end, hi, tc.hi)
		}
	}
	cut.SetZoomWindow(interact.DataWindow{Start: 11. / 20, End: 15. / 20})
	wantY(t, cut, 0, 10)
	cut.SetZoomWindow(interact.DataWindow{Start: 10.8 / 20, End: 15. / 20})
	wantY(t, cut, 0, 1000)
}

// A line runs to the plot's edge on its way to a point outside, so its height
// there counts, in the shape the line has.
func TestRescaleY_LineToThePlotsEdge(t *testing.T) {
	data := []float64{0, 100, 0, 0, 0, 100, 0}
	for _, tc := range []struct {
		step series.StepType
		hi   float64 // 2 to 4 in view, so the plot runs from 1.5 to 4.5
	}{
		{series.StepNone, 50},
		{series.StepStart, 100}, // steps to the next point's height at once: 100 from 4
		{series.StepMiddle, 100},
		{series.StepEnd, 100}, // keeps the last point's height: 100 up to 2
	} {
		c := rescaleChart(t, 7, 2, 4, nil, &series.LineSeries{SeriesName: "l", Data: data, Step: tc.step})
		if lo, hi := yRangeOf(c, 0); lo != 0 || hi != tc.hi {
			t.Errorf("step %q: the Y axis is %v to %v, want 0 to %v", tc.step, lo, hi, tc.hi)
		}
	}
	// Which edge the step reaches it from.
	left := []float64{0, 100, 0, 0, 0, 0, 0}
	right := []float64{0, 0, 0, 0, 0, 100, 0}
	for _, tc := range []struct {
		step series.StepType
		data []float64
		hi   float64
	}{
		{series.StepStart, left, 1},
		{series.StepStart, right, 100},
		{series.StepEnd, left, 100},
		{series.StepEnd, right, 1},
	} {
		c := rescaleChart(t, 7, 2, 4, nil, &series.LineSeries{SeriesName: "l", Data: tc.data, Step: tc.step})
		if _, hi := yRangeOf(c, 0); hi != tc.hi {
			t.Errorf("step %q over %v: the Y axis ends at %v, want %v", tc.step, tc.data, hi, tc.hi)
		}
	}
}

// A middle step is half way between the points: the edge of the plot is on one
// side of it or the other.
func TestRescaleY_LineStepsInTheMiddle(t *testing.T) {
	c := rescaleChart(t, 7, 2, 4, nil,
		&series.LineSeries{SeriesName: "l", Data: []float64{0, 100, 0, 0, 0, 0, 0}, Step: series.StepMiddle})
	for _, tc := range []struct{ from, hi float64 }{{2.2, 1}, {1.8, 100}} { // the plot starts half a category before
		c.SetZoomWindow(interact.DataWindow{Start: tc.from / 6, End: 4. / 6})
		if _, hi := yRangeOf(c, 0); hi != tc.hi {
			t.Errorf("zoomed from %v the Y axis ends at %v, want %v", tc.from, hi, tc.hi)
		}
	}
}

// Points on either side of the view do not count.
func TestRescaleY_PointsBothSides(t *testing.T) {
	c := rescaleChart(t, 21, 5, 10, nil,
		&series.ScatterSeries{SeriesName: "s", Data: []float64{0, 700, 6, 0, 8, 10, 20, 900}})
	wantY(t, c, 0, 10)
}

// Stacked series are scaled to where they are drawn, on their stack. A hidden
// one takes no room.
func TestRescaleY_Stacks(t *testing.T) {
	two := func(v float64) []float64 { return []float64{v, v, v, 500, 500} }
	bars := []series.Series{
		&series.BarSeries{SeriesName: "a", Data: two(40), Stack: "s"},
		&series.BarSeries{SeriesName: "b", Data: two(60), Stack: "s"},
	}
	c := rescaleChart(t, 5, 0, 2, nil, bars...)
	wantY(t, c, 0, 100)
	c.legendToggles["a"] = true
	c.rangeDirty = true
	c.SetZoomWindow(c.ZoomWindow())
	wantY(t, c, 0, 60)

	lines := rescaleChart(t, 5, 0, 1, nil,
		&series.LineSeries{SeriesName: "a", Data: []float64{100, 100, 100, 500, 500}, Stack: "s"},
		&series.LineSeries{SeriesName: "b", Data: []float64{50, math.NaN(), 50, 500, 500}, Stack: "s"})
	wantY(t, lines, 100, 150)
}

// Each Y axis fits its own series. One with nothing in view keeps its range.
func TestRescaleY_EachAxis(t *testing.T) {
	c := rescaleChart(t, 21, 0, 5, func(o *Option) {
		o.YAxis = append(o.YAxis, axis.Config{Type: axis.TypeValue}, axis.Config{Type: axis.TypeValue})
	},
		&series.BarSeries{SeriesName: "a", Data: spike()},
		&series.ScatterSeries{SeriesName: "b", Data: []float64{1, 2, 2, 4, 18, 900}, YAxisIndex: 1},
		&series.ScatterSeries{SeriesName: "c", Data: []float64{15, 0, 18, 100}, YAxisIndex: 2},
	)
	wantYOf(t, c, 0, 0, 10)
	wantYOf(t, c, 1, 2, 4)
	wantYOf(t, c, 2, 0, 100)
}

// An axis keeps the Min or Max it sets for itself, and stays the right way up
// when none of the data in view is on the other side of it.
func TestRescaleY_KeepsTheAxisOwnBounds(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		min, max *float64
		lo, hi   float64
	}{
		{f(-20), nil, -20, 10},
		{nil, f(50), 0, 50},
		{f(0), f(500), 0, 500},
		{f(200), nil, 200, 1000},
		{nil, f(-5), -10, -5},
	} {
		c := rescaleChart(t, 21, 0, 5, func(o *Option) {
			o.YAxis[0].Min, o.YAxis[0].Max = tc.min, tc.max
		}, &series.ScatterSeries{SeriesName: "s", Data: []float64{0, 0, 1, 10, 10, -10, 12, 1000}})
		wantY(t, c, tc.lo, tc.hi)
	}
}

// On a value X axis the plot reaches past the zoom window to a round number,
// and what shows there counts.
func TestRescaleY_ValueXAxis(t *testing.T) {
	c := rescaleChart(t, 101, 0, 43, func(o *Option) {
		o.XAxis = []axis.Config{{Type: axis.TypeValue}}
	}, &series.ScatterSeries{SeriesName: "s", Data: []float64{0, 0, 20, 10, 49, 60, 80, 900, 100, 0}})
	if _, x := c.renderSnap.coordSystems[0].XScale().Range(); x != 50 {
		t.Fatalf("the X axis ends at %v, want 50", x)
	}
	wantY(t, c, 0, 60)
}

// What is drawn over the chart stays inside the plot, whatever the zoom: a
// drawing used to go on over the axis labels and the title.
func TestZoom_DrawingsStayInThePlot(t *testing.T) {
	bar := &series.BarSeries{SeriesName: "b", Data: spike()}
	plain := func(c *Chart) int { return len(test.WidgetRenderer(c).Objects()) }
	p := func(x, y float64) interact.DataPoint { return interact.DataPoint{X: x, Y: y} }
	for _, d := range []interact.Drawing{
		&interact.TrendLineDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Start: p(0, -40), End: p(20, 40)},
		&interact.RayDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Start: p(0, -10), Direction: p(1, -9)},
		&interact.RectangleDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Corner1: p(0, -50), Corner2: p(13, 900)},
		&interact.ChannelDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Line1Start: p(0, -7), Line1End: p(20, 13), OffsetY: 3},
	} {
		t.Run(fmt.Sprintf("%T", d), func(t *testing.T) {
			c := rescaleChart(t, 21, 12, 18, nil, bar)
			before := plain(c)
			c.AddDrawing(d)
			c.SelectDrawing("d")
			objs := component.RenderDrawings(c.Drawings(), "d", c.renderSnap.coordSystems, c.renderSnap.plotRect, nil)
			if len(objs) == 0 || plain(c) <= before {
				t.Fatal("the drawing is not drawn at all")
			}
			pr := c.renderSnap.plotRect
			for _, o := range objs {
				x0, y0 := o.Position().X, o.Position().Y
				x1, y1 := x0+o.Size().Width, y0+o.Size().Height
				const slack = 0.01
				if x0 < pr.X-slack || y0 < pr.Y-slack || x1 > pr.X+pr.W+slack || y1 > pr.Y+pr.H+slack {
					t.Errorf("a %T from %v,%v to %v,%v is outside the plot %+v", o, x0, y0, x1, y1, pr)
				}
			}
		})
	}
}

// A drawing wholly outside the plot draws nothing: no part, handle or label.
func TestZoom_DrawingOutsideThePlotIsNotDrawn(t *testing.T) {
	p := func(x, y float64) interact.DataPoint { return interact.DataPoint{X: x, Y: y} }
	c := rescaleChart(t, 21, 12, 18, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	for _, d := range []interact.Drawing{
		&interact.TrendLineDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Start: p(0, 5), End: p(5, 5)},
		&interact.RayDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Start: p(20, 5), Direction: p(21, 5)},
		&interact.RayDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Start: p(5, 5), Direction: p(4, 5)},
		&interact.RectangleDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Corner1: p(0, 0), Corner2: p(5, 5)},
		&interact.ChannelDrawing{DrawingBase: interact.DrawingBase{ID_: "d", Label_: "l"}, Line1Start: p(0, 5), Line1End: p(5, 5), OffsetY: 2},
	} {
		objs := component.RenderDrawings([]interact.Drawing{d}, "d", c.renderSnap.coordSystems, c.renderSnap.plotRect, nil)
		if len(objs) != 0 {
			t.Errorf("%T outside the plot drew %d objects, the first %T", d, len(objs), objs[0])
		}
	}
}

// A rectangle cut by the plot's edge has no border along the edge.
func TestZoom_RectangleIsOpenWhereThePlotCutsIt(t *testing.T) {
	c := rescaleChart(t, 21, 12, 18, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	rect := &interact.RectangleDrawing{
		DrawingBase: interact.DrawingBase{ID_: "d"},
		Corner1:     interact.DataPoint{X: 0, Y: 2}, Corner2: interact.DataPoint{X: 15, Y: 8},
	}
	var rects, lines int
	for _, o := range component.RenderDrawings([]interact.Drawing{rect}, "", c.renderSnap.coordSystems, c.renderSnap.plotRect, nil) {
		switch o.(type) {
		case *canvas.Rectangle:
			rects++
		case *canvas.Line:
			lines++
		}
	}
	if rects != 1 || lines != 3 {
		t.Errorf("drew %d rectangles and %d lines, want the fill and its 3 sides in the plot", rects, lines)
	}
}

// A ray that starts outside the plot and runs into it is drawn where it crosses.
func TestZoom_RayIntoThePlot(t *testing.T) {
	c := rescaleChart(t, 21, 12, 18, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	ray := &interact.RayDrawing{
		DrawingBase: interact.DrawingBase{ID_: "d"},
		Start:       interact.DataPoint{X: 0, Y: 5}, Direction: interact.DataPoint{X: 1, Y: 5},
	}
	objs := component.RenderDrawings([]interact.Drawing{ray}, "", c.renderSnap.coordSystems, c.renderSnap.plotRect, nil)
	pr := c.renderSnap.plotRect
	if len(objs) != 1 || objs[0].Position().X != pr.X || objs[0].Size().Width != pr.W {
		t.Fatalf("the ray drew %d objects, want one line across the plot", len(objs))
	}
}

// A zoom replaces what the chart draws. The canvas has to hear of it: with a
// rebuild straight from the event, the object tree panicked in a checking build
// at the next look for what is under the pointer (#2127).
func TestZoom_TheCanvasHearsOfTheNewShapes(t *testing.T) {
	c := rescaleChart(t, 21, 0, 5, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	before := c.renderer.objects
	c.applyZoom(func(z *interact.ZoomState) bool { return z.Pan(0.2) })
	c.emitZoomChange(c.zoomState.Window, nil)
	drawFrame(c)
	if &before[0] == &c.renderer.objects[0] {
		t.Fatal("the zoom redrew nothing")
	}
	canvasOf := bellui.CurrentApp().Driver().CanvasForObject
	for _, o := range c.renderer.objects {
		if canvasOf(o) != canvasOf(c) {
			t.Fatalf("a %T the zoom drew is on no canvas", o)
		}
	}
}
