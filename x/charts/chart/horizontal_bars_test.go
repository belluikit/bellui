package chart

import (
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// horizontalChart renders a chart with its categories a, b and c on the Y axis.
func horizontalChart(t *testing.T, opt Option) (*Chart, *chartRenderer) {
	t.Helper()
	test.NewTempApp(t)
	if opt.XAxis == nil {
		opt.XAxis = []axis.Config{{Type: axis.TypeValue}}
	}
	if opt.YAxis == nil {
		opt.YAxis = []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}}
	}
	c := New(opt)
	c.Resize(geo.NewSize(400, 300))
	r := c.CreateRenderer().(*chartRenderer)
	r.fullRebuild(geo.NewSize(400, 300))
	return c, r
}

// labelMiddle is the middle of the Y axis label with the given text.
func labelMiddle(t *testing.T, r *chartRenderer, text string) float32 {
	t.Helper()
	for _, o := range r.objects {
		if l, ok := o.(*canvas.Text); ok && l.Text() == text {
			return l.Position().Y + l.TextSize()/2
		}
	}
	t.Fatalf("no label %q", text)
	return 0
}

// Bars against a category Y axis lie along the X axis, one per category,
// centred on its label, from 0 to their value (#764).
func TestHorizontalBars_OnePerCategory(t *testing.T) {
	for _, tc := range []struct {
		name       string
		xInv, yInv bool
	}{{name: "plain"}, {name: "inverse X", xInv: true}, {name: "inverse Y", yInv: true}} {
		t.Run(tc.name, func(t *testing.T) {
			data := []float64{10, -20, 30}
			c, r := horizontalChart(t, Option{
				XAxis:  []axis.Config{{Type: axis.TypeValue, Inverse: tc.xInv}},
				YAxis:  []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}, Inverse: tc.yInv}},
				Series: []series.Series{&series.BarSeries{SeriesName: "s", Data: data, Color: barRed}},
			})
			bars := drawnBars(c, r.objects, barRed)
			if len(bars) != 3 {
				t.Fatalf("drew %d bars, want 3", len(bars))
			}
			plot, cs := c.renderSnap.plotRect, c.renderSnap.coordSystems[0]
			for i, b := range bars {
				if mid := labelMiddle(t, r, []string{"a", "b", "c"}[i]); !barNear(b.Y+b.H/2, mid) {
					t.Errorf("bar %d is centred on y=%.2f, its label on %.2f", i, b.Y+b.H/2, mid)
				}
				if !barNear(b.H, 0.6*plot.H/3) {
					t.Errorf("bar %d is %.2f high, want 0.6 of a band, %.2f", i, b.H, 0.6*plot.H/3)
				}
				zero, end := cs.DataToPixel(0, 0).X, cs.DataToPixel(data[i], 0).X
				if !barNear(b.X, min(zero, end)) || !barNear(b.X+b.W, max(zero, end)) || b.W < 10 {
					t.Errorf("bar %d is from x=%.2f to %.2f, want from 0 at %.2f to %g at %.2f", i, b.X, b.X+b.W, zero, data[i], end)
				}
				if b.X < plot.X-0.5 || b.X+b.W > plot.X+plot.W+0.5 {
					t.Errorf("bar %d, %+v, leaves the plot %+v: the X axis does not cover the values", i, b, plot)
				}
				s, d := hitAt(t, c, b.X+b.W/2, b.Y+b.H/2)
				if s != 0 || d != i {
					t.Errorf("hovering bar %d hit series %d, bar %d", i, s, d)
				}
			}
			if lo, hi := cs.YScale().Range(); lo != 0 || hi != 2 {
				t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
			}
		})
	}
}

// A horizontal chart is an upright one with the axes exchanged.
func TestHorizontalBars_AreUprightOnesExchanged(t *testing.T) {
	list := func() []series.Series {
		return []series.Series{
			&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 30}, Color: barRed, Stack: "s"},
			&series.BarSeries{SeriesName: "two", Data: []float64{25, 5, 40}, Color: barGreen, Stack: "s"},
		}
	}
	up, upR := barChart(t, Option{Series: list(), YAxis: []axis.Config{{Type: axis.TypeValue}}})
	side, sideR := horizontalChart(t, Option{Series: list()})
	// part is a bar's place and size, along and across, as parts of the plot.
	part := func(c *Chart, b coord.Rect, exchanged bool) [4]float32 {
		p := c.renderSnap.plotRect
		if exchanged {
			return [4]float32{(b.X - p.X) / p.W, b.W / p.W, (p.Y + p.H - b.Y - b.H) / p.H, b.H / p.H}
		}
		return [4]float32{(p.Y + p.H - b.Y - b.H) / p.H, b.H / p.H, (b.X - p.X) / p.W, b.W / p.W}
	}
	for _, col := range []color.Color{barRed, barGreen} {
		want, got := drawnBars(up, upR.objects, col), drawnBars(side, sideR.objects, col)
		if len(want) != 3 || len(got) != 3 {
			t.Fatalf("drew %d upright and %d horizontal bars, want 3 of each", len(want), len(got))
		}
		for i := range want {
			w, g := part(up, want[i], false), part(side, got[i], true)
			for k := range w {
				if math.Abs(float64(w[k]-g[k])) > 1e-3 {
					t.Errorf("bar %d is %v of the plot, the upright one %v", i, g, w)
					break
				}
			}
		}
	}
}

// Bars side by side share the category's height, the first at the top.
func TestHorizontalBars_SideBySide(t *testing.T) {
	c, r := horizontalChart(t, Option{
		Tooltip: &component.TooltipConfig{Trigger: component.TooltipTriggerAxis},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 30}, Color: barRed},
			&series.BarSeries{SeriesName: "two", Data: []float64{30, 5}, Color: barGreen},
		},
	})
	red, green := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen)
	if len(red) != 3 || len(green) != 2 {
		t.Fatalf("drew %d red and %d green bars, want 3 and 2", len(red), len(green))
	}
	cs := c.renderSnap.coordSystems[0]
	for i := range green {
		mid := cs.DataToPixel(0, float64(i)).Y
		if !barNear(red[i].Y+red[i].H, mid) || !barNear(green[i].Y, mid) {
			t.Errorf("category %d: the red bar ends at y=%.2f and the green one starts at %.2f, want both at its middle %.2f", i, red[i].Y+red[i].H, green[i].Y, mid)
		}
		if !barNear(red[i].H, green[i].H) {
			t.Errorf("category %d: bars %.2f and %.2f high, want the same: the shorter series' too", i, red[i].H, green[i].H)
		}
		for idx, bar := range []coord.Rect{red[i], green[i]} {
			if s, d := hitAt(t, c, bar.X+bar.W/2, bar.Y+bar.H/2); s != idx || d != i {
				t.Errorf("hovering bar %d of series %d hit series %d, bar %d", i, idx, s, d)
			}
			// The axis tooltip lists the whole category, and only it.
			c.resolveHover(geo.NewPos(bar.X+1, bar.Y+bar.H/2))
			hits := c.tooltipState.Hits
			if len(hits) != 2 || hits[0].DataIndex != i || hits[1].DataIndex != i || hits[0].SeriesIndex == hits[1].SeriesIndex {
				t.Errorf("the axis tooltip over bar %d of series %d lists %+v, want category %d of both series", i, idx, hits, i)
			}
		}
	}
	if hits := hitsAt(c, red[2]); len(hits) != 1 || hits[0].DataIndex != 2 || hits[0].Value.Y != 30 {
		t.Errorf("the axis tooltip of the category one series has lists %+v", hits)
	}
}

func hitsAt(c *Chart, bar coord.Rect) []interact.HitResult {
	c.resolveHover(geo.NewPos(bar.X+bar.W/2, bar.Y+bar.H/2))
	return c.tooltipState.Hits
}

// A stack's total is in the X axis's range, and not in the Y axis's.
func TestHorizontalBars_StackSetsTheXRange(t *testing.T) {
	c, r := horizontalChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 60}, Color: barRed, Stack: "s"},
		&series.BarSeries{SeriesName: "two", Data: []float64{25, 5, 70}, Color: barGreen, Stack: "s"},
	}})
	red, green := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen)
	if len(red) != 3 || len(green) != 3 {
		t.Fatalf("drew %d red and %d green bars, want 3 of each", len(red), len(green))
	}
	for i := range red {
		if !barNear(green[i].X, red[i].X+red[i].W) || !barNear(green[i].Y, red[i].Y) {
			t.Errorf("category %d: the green bar is at %+v, want it after the red one, %+v", i, green[i], red[i])
		}
		h := c.renderSnap.hitTester.FindNearest(geo.NewPos(green[i].X+green[i].W/2, green[i].Y+1), 1)
		if h == nil || h.Value.Y != []float64{25, 5, 70}[i] || h.Value.StackBase != []float64{10, 20, 60}[i] {
			t.Errorf("category %d: hit %+v, want its own value and the red one's under it", i, h)
		}
	}
	cs := c.renderSnap.coordSystems[0]
	if _, hi := cs.XScale().Range(); hi < 130 {
		t.Errorf("the X axis ends at %g, want the stack's total, 130, on it", hi)
	}
	if lo, hi := cs.YScale().Range(); lo != 0 || hi != 2 {
		t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
	}
}

// Only a category Y axis with an X axis of another type makes bars horizontal.
func TestHorizontalBars_NotWithCategoriesOnBothAxes(t *testing.T) {
	cat := axis.Config{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}
	c, r := horizontalChart(t, Option{
		XAxis: []axis.Config{cat}, YAxis: []axis.Config{cat},
		Series: []series.Series{&series.BarSeries{SeriesName: "s", Data: []float64{1, 2, 2}, Color: barRed}},
	})
	bars := drawnBars(c, r.objects, barRed)
	if len(bars) != 3 || !barNear(bars[0].W, 0.6*c.renderSnap.plotRect.W/3) {
		t.Errorf("bars are %+v, want three upright ones", bars)
	}
}

// Zoomed in, a bar is cut at the plot's edge, and RescaleY leaves the
// categories alone.
func TestHorizontalBars_Zoomed(t *testing.T) {
	c, r := horizontalChart(t, Option{
		DataZoom: &interact.ZoomConfig{Enabled: true, RescaleY: true},
		Series:   []series.Series{&series.BarSeries{SeriesName: "s", Data: []float64{10, 20, 100}, Color: barRed}},
	})
	c.zoomState.SetWindow(0.5, 1)
	r.fullRebuild(geo.NewSize(400, 300))
	plot, cs := c.renderSnap.plotRect, c.renderSnap.coordSystems[0]
	if lo, hi := cs.YScale().Range(); lo != 0 || hi != 2 {
		t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
	}
	bars := drawnBars(c, r.objects, barRed)
	if len(bars) != 1 || !barNear(bars[0].X, plot.X) || !barNear(bars[0].X+bars[0].W, cs.DataToPixel(100, 0).X) {
		t.Fatalf("bars are %+v in the plot %+v, want the long one from the plot's edge", bars, plot)
	}
	if mid := cs.DataToPixel(0, 2).Y; !barNear(bars[0].Y+bars[0].H/2, mid) {
		t.Errorf("the bar is centred on y=%.2f, its category on %.2f", bars[0].Y+bars[0].H/2, mid)
	}
}

// RescaleY scales to values, which are not on the Y axis here, even where they
// are within the categories' numbers.
func TestHorizontalBars_RescaleYKeepsTheCategories(t *testing.T) {
	c, r := horizontalChart(t, Option{
		DataZoom: &interact.ZoomConfig{Enabled: true, RescaleY: true},
		Series:   []series.Series{&series.BarSeries{SeriesName: "s", Data: []float64{1, 2, 8}, Color: barRed}},
	})
	c.zoomState.SetWindow(0, 0.25)
	r.fullRebuild(geo.NewSize(400, 300))
	if lo, hi := c.renderSnap.coordSystems[0].YScale().Range(); lo != 0 || hi != 2 {
		t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
	}
}

// Upright and horizontal bars in one chart, on two Y axes, do not share a
// category's room, and the axis tooltip goes by the Y axis only while the
// horizontal ones show.
func TestHorizontalBars_BesideUprightOnes(t *testing.T) {
	c, r := horizontalChart(t, Option{
		Tooltip: &component.TooltipConfig{Trigger: component.TooltipTriggerAxis},
		YAxis:   []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}, {Type: axis.TypeValue}},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "lying", Data: []float64{1, 2, 2}, Color: barRed},
			&series.BarSeries{SeriesName: "upright", Data: []float64{10, 20, 10}, Color: barGreen, YAxisIndex: 1},
		},
	})
	red := drawnBars(c, r.objects, barRed)
	if len(red) != 3 || !barNear(red[0].H, 0.6*c.renderSnap.plotRect.H/3) {
		t.Errorf("the horizontal bars are %+v, want 0.6 of a band each", red)
	}
	if !c.renderSnap.lying {
		t.Error("the axis tooltip goes by the X axis with horizontal bars shown")
	}
	c.legendToggles = map[string]bool{"lying": true}
	c.rangeDirty = true
	r.fullRebuild(geo.NewSize(400, 300))
	if c.renderSnap.lying {
		t.Error("the axis tooltip goes by the Y axis with the horizontal bars hidden")
	}
}

// The entrance animation grows a bar from 0 towards its value.
func TestHorizontalBars_GrowFromTheBaseline(t *testing.T) {
	c, r := horizontalChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "s", Data: []float64{20, -20, 20}, Color: barRed},
	}})
	full := drawnBars(c, r.objects, barRed)
	c.animCtrl.Active, c.animCtrl.Progress = true, 0.25
	r.fullRebuild(geo.NewSize(400, 300))
	grown := drawnBars(c, r.objects, barRed)
	zero := c.renderSnap.coordSystems[0].DataToPixel(0, 0).X
	if len(full) != 3 || len(grown) != 3 {
		t.Fatalf("drew %d and %d bars, want 3", len(full), len(grown))
	}
	for i, b := range grown {
		if !barNear(b.W, full[i].W/4) || !barNear(b.H, full[i].H) || !barNear(b.Y, full[i].Y) {
			t.Errorf("bar %d a quarter of the way is %+v, want a quarter of %+v", i, b, full[i])
		}
		if start := map[bool]float32{true: b.X + b.W, false: b.X}[i == 1]; !barNear(start, zero) {
			t.Errorf("bar %d starts at x=%.2f, want 0, %.2f", i, start, zero)
		}
	}
}

// The pointer tags say the value at the X axis and the category at the Y axis.
func TestHorizontalBars_AxisTags(t *testing.T) {
	var gotX, gotY float64
	c, r := horizontalChart(t, Option{
		Tooltip: &component.TooltipConfig{
			ShowAxisTags: true, Crosshair: component.CrosshairBoth,
			AxisTagFormatter: func(x, y float64) (string, string) { gotX, gotY = x, y; return "X-TAG", "Y-TAG" },
		},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 30}, Color: barRed, Stack: "s"},
			&series.BarSeries{SeriesName: "two", Data: []float64{5, 5, 5}, Color: barGreen, Stack: "s"},
		},
	})
	bar := drawnBars(c, r.objects, barGreen)[1]
	for name, refresh := range map[string]func(){
		"full":    func() { r.fullRebuild(geo.NewSize(400, 300)) },
		"partial": r.refreshInteractive,
	} {
		gotX, gotY = 0, 0
		c.resolveHover(geo.NewPos(bar.X+bar.W/2, bar.Y+bar.H/2))
		refresh()
		if gotX != 25 || gotY != 1 {
			t.Errorf("%s: the tags are for x=%g, y=%g, want the stack's 25 and category 1", name, gotX, gotY)
		}
	}
}
