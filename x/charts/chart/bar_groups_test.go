package chart

import (
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

var (
	barRed   = color.NRGBA{R: 200, A: 255}
	barGreen = color.NRGBA{G: 200, A: 255}
)

// barChart renders a chart of three categories and returns its renderer.
func barChart(t *testing.T, opt Option) (*Chart, *chartRenderer) {
	t.Helper()
	test.NewTempApp(t)
	opt.XAxis = []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}}
	if opt.YAxis == nil {
		opt.YAxis = []axis.Config{axis.DefaultConfig(axis.TypeValue)}
	}
	c := New(opt)
	c.Resize(geo.NewSize(400, 300))
	r := c.CreateRenderer().(*chartRenderer)
	r.fullRebuild(geo.NewSize(400, 300))
	return c, r
}

// drawnBars returns the bars drawn in col, left to right: the legend's swatch
// of the same colour lies outside the plot.
func drawnBars(c *Chart, objs []core.CanvasObject, col color.Color) (bars []coord.Rect) {
	plot := c.renderSnap.plotRect
	for _, o := range objs {
		rect, ok := o.(*canvas.Rectangle)
		if ok && rect.FillColor() == col && rect.Position().Y+rect.Size().Height <= plot.Y+plot.H+0.5 {
			bars = append(bars, coord.Rect{X: rect.Position().X, Y: rect.Position().Y, W: rect.Size().Width, H: rect.Size().Height})
		}
	}
	return bars
}

// hitAt is what hovering the middle of a drawn bar or point hits.
func hitAt(t *testing.T, c *Chart, x, y float32) (seriesIdx, dataIdx int) {
	t.Helper()
	h := c.renderSnap.hitTester.FindNearest(geo.NewPos(x, y), 10)
	if h == nil {
		t.Fatalf("nothing hit at (%.1f, %.1f)", x, y)
	}
	return h.SeriesIndex, h.DataIndex
}

// Bar series without a shared stack stand side by side, drawn and hit areas
// alike. They were drawn on top of each other (#343).
func TestBarSeries_SideBySide(t *testing.T) {
	a := &series.BarSeries{SeriesName: "a", Data: []float64{10, 20, 30}, Color: barRed}
	b := &series.BarSeries{SeriesName: "b", Data: []float64{30, 20, 10}, Color: barGreen}
	c, r := barChart(t, Option{
		Tooltip: &component.TooltipConfig{Trigger: component.TooltipTriggerAxis},
		Series:  []series.Series{a, b},
	})
	red, green := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen)
	if len(red) != 3 || len(green) != 3 {
		t.Fatalf("drew %d red and %d green bars, want 3 of each", len(red), len(green))
	}
	for i := range red {
		if !barNear(red[i].X+red[i].W, green[i].X) {
			t.Errorf("category %d: the red bar ends at %.2f and the green one starts at %.2f, want them to touch", i, red[i].X+red[i].W, green[i].X)
		}
		mid := c.renderSnap.coordSystems[0].DataToPixel(float64(i), 0).X
		if !barNear(red[i].X+red[i].W, mid) {
			t.Errorf("category %d: the bars meet at %.2f, want its middle %.2f", i, red[i].X+red[i].W, mid)
		}
		for idx, bar := range []coord.Rect{red[i], green[i]} {
			if s, d := hitAt(t, c, bar.X+bar.W/2, bar.Y+bar.H/2); s != idx || d != i {
				t.Errorf("hovering bar %d of series %d hit series %d, bar %d", i, idx, s, d)
			}
			// The axis tooltip lists the whole category from either bar.
			if !c.resolveHover(geo.NewPos(bar.X+bar.W/2, bar.Y+bar.H/2)) || len(c.tooltipState.Hits) != 2 {
				t.Errorf("the axis tooltip over bar %d of series %d lists %d series, want 2", i, idx, len(c.tooltipState.Hits))
			}
		}
	}

	c.legendToggles = map[string]bool{"b": true} // as a tap on its legend item hides it
	c.rangeDirty = true
	r.fullRebuild(geo.NewSize(400, 300))
	alone := drawnBars(c, r.objects, barRed)
	if len(alone) != 3 || !barNear(alone[0].W, 2*red[0].W) {
		t.Errorf("with the other series hidden the bars are %v, want them twice as wide as %v", alone, red)
	}
}

// BarGap -1 draws bars on top of each other, and the one on top is hit.
func TestBarSeries_NegativeGapOverlaps(t *testing.T) {
	c, r := barChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "target", Data: []float64{30, 30, 30}, Color: barRed, BarWidth: 0.6, BarGap: -1},
		&series.BarSeries{SeriesName: "actual", Data: []float64{20, 20, 20}, Color: barGreen, BarWidth: 0.3},
	}})
	red, green := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen)
	if len(red) != 3 || len(green) != 3 {
		t.Fatalf("drew %d red and %d green bars, want 3 of each", len(red), len(green))
	}
	if !barNear(red[1].X+red[1].W/2, green[1].X+green[1].W/2) || !barNear(red[1].W, 2*green[1].W) {
		t.Errorf("target %+v and actual %+v, want the thin bar in the middle of the wide one", red[1], green[1])
	}
	if s, _ := hitAt(t, c, green[1].X+green[1].W/2, green[1].Y+green[1].H/2); s != 1 {
		t.Errorf("hovering the bar on top hit series %d, want 1", s)
	}
	if s, _ := hitAt(t, c, red[1].X+1, red[1].Y+red[1].H/2); s != 0 {
		t.Errorf("hovering the wide bar's edge hit series %d, want 0", s)
	}
}

// Two stacks stand side by side, each bar of a stack on the one before it.
func TestBarSeries_StacksSideBySide(t *testing.T) {
	blue := color.NRGBA{B: 200, A: 255}
	c, r := barChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "a1", Stack: "a", Data: []float64{10, 10, 10}, Color: barRed},
		&series.BarSeries{SeriesName: "b1", Stack: "b", Data: []float64{10, 10, 10}, Color: barGreen},
		&series.BarSeries{SeriesName: "a2", Stack: "a", Data: []float64{20, 20, 20}, Color: blue},
	}})
	a1, b1, a2 := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen), drawnBars(c, r.objects, blue)
	if len(a1) != 3 || len(b1) != 3 || len(a2) != 3 {
		t.Fatalf("drew %d, %d and %d bars, want 3 of each", len(a1), len(b1), len(a2))
	}
	if !barNear(a1[0].X, a2[0].X) || !barNear(a2[0].Y+a2[0].H, a1[0].Y) {
		t.Errorf("a2 %+v is not on a1 %+v", a2[0], a1[0])
	}
	if !barNear(a1[0].X+a1[0].W, b1[0].X) {
		t.Errorf("stack b %+v is not beside stack a %+v", b1[0], a1[0])
	}
}

// A stacked series is hit where it is drawn, its tooltip shows its own value,
// and the pointer tag names the axis there. It was hit where it would be
// unstacked (#343).
func TestStackedSeries_HitWhereDrawn(t *testing.T) {
	y := valueY()
	for name, mk := range map[string]func(string) series.Series{
		"line": func(n string) series.Series {
			return &series.LineSeries{SeriesName: n, Stack: "s", Data: []float64{40, 40, 40}, Symbol: series.SymbolCircle}
		},
		"bar": func(n string) series.Series {
			return &series.BarSeries{SeriesName: n, Stack: "s", Data: []float64{40, 40, 40}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, r := barChart(t, Option{
				YAxis:   []axis.Config{y},
				Tooltip: pointerTags,
				Series:  []series.Series{mk("a"), mk("b")},
			})
			cs := c.renderSnap.coordSystems[0]
			at := cs.DataToPixel(1, 79)
			h := c.renderSnap.hitTester.FindNearest(at, 10)
			if h == nil || h.SeriesIndex != 1 || h.DataIndex != 1 {
				t.Fatalf("hovering series b's point at 80 hit %+v", h)
			}
			if h.Value.Y != 40 || h.Value.StackBase != 40 {
				t.Errorf("the hit's value is %+v, want 40 on a base of 40", h.Value)
			}
			if !barNear(h.PixelPos.Y, cs.DataToPixel(1, 80).Y) {
				t.Errorf("the hit is at y=%.1f, want %.1f, where the point is drawn", h.PixelPos.Y, cs.DataToPixel(1, 80).Y)
			}
			if s, _ := hitAt(t, c, at.X, cs.DataToPixel(1, 39).Y); s != 0 {
				t.Errorf("hovering series a's point at 40 hit series %d", s)
			}
			full, partial := hoverPoint(t, c, r, 1, 0, 1, 79)
			for path, objs := range map[string][]core.CanvasObject{"full": full, "partial": partial} {
				if findText(objs, "80.00") == nil {
					t.Errorf("%s: no pointer tag 80.00", path)
				}
			}
		})
	}
}

// A stack's totals reach to its longest series, skip missing values, and scale
// the Y axis the stack is on.
func TestStack_TotalsAndAxis(t *testing.T) {
	y2 := axis.DefaultConfig(axis.TypeValue)
	c, _ := barChart(t, Option{
		YAxis: []axis.Config{axis.DefaultConfig(axis.TypeValue), y2},
		Series: []series.Series{
			&series.LineSeries{SeriesName: "left", Data: []float64{0.5, 0.5, 1}},
			&series.LineSeries{SeriesName: "a", Stack: "s", YAxisIndex: 1, Data: []float64{50, math.NaN()}},
			&series.LineSeries{SeriesName: "b", Stack: "s", YAxisIndex: 1, Data: []float64{50, 50, 50}},
			&series.LineSeries{SeriesName: "c", Stack: "s", YAxisIndex: 1, Data: []float64{50, 50, 50}},
		},
	})
	left, right := c.renderSnap.coordSystems[0], c.renderSnap.coordSystems[1]
	if p := right.DataToPixel(0, 150); p.Y < c.renderSnap.plotRect.Y-0.5 {
		t.Errorf("the stack's top, 150, is above the plot on its own axis (y=%.1f)", p.Y)
	}
	if p := left.DataToPixel(0, 1); p.Y > c.renderSnap.plotRect.Y+c.renderSnap.plotRect.H/2 {
		t.Errorf("the other axis was scaled to the stack: its value 1 is at y=%.1f", p.Y)
	}
	for i, want := range []float64{100, 50, 50} { // under series c
		h := c.renderSnap.hitTester.FindNearest(right.DataToPixel(float64(i), want+50), 5)
		if h == nil || h.SeriesIndex != 3 || h.Value.StackBase != want {
			t.Errorf("point %d of series c: hit %+v, want it on a base of %v", i, h, want)
		}
	}
}

func barNear(a, b float32) bool { return math.Abs(float64(a-b)) < 0.1 }
