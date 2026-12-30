package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// renderBars renders opt in a 400×300 chart and returns the rectangles drawn
// in barRed outside the legend, the bars, and the plot.
func renderBars(t *testing.T, opt Option) (*Chart, *chartRenderer, []coord.Rect, coord.Rect) {
	t.Helper()
	test.NewTempApp(t)
	c := New(opt)
	c.Resize(geo.NewSize(400, 300))
	r := c.CreateRenderer().(*chartRenderer)
	r.fullRebuild(geo.NewSize(400, 300))
	return c, r, redRects(c, r), c.renderSnap.plotRect
}

// redRects returns the rectangles drawn in barRed, but for the legend's
// swatch. Unlike drawnBars it keeps those that reach below the plot.
func redRects(c *Chart, r *chartRenderer) (bars []coord.Rect) {
	legend := c.renderSnap.legendLayout
	for _, o := range r.objects {
		rect, ok := o.(*canvas.Rectangle)
		if !ok || rect.FillColor() != barRed || rect.Size().Width <= 0 || rect.Size().Height <= 0 {
			continue
		}
		mid := rect.Position().Add(geo.NewPos(rect.Size().Width/2, rect.Size().Height/2))
		if legend != nil && legend.HitTest(c.renderSnap.chromePos(mid)) >= 0 {
			continue
		}
		bars = append(bars, coord.Rect{X: rect.Position().X, Y: rect.Position().Y, W: rect.Size().Width, H: rect.Size().Height})
	}
	return bars
}

// assertInPlot checks every bar lies inside the plot.
func assertInPlot(t *testing.T, bars []coord.Rect, plot coord.Rect) {
	t.Helper()
	const slack = 0.5
	for i, b := range bars {
		if b.X < plot.X-slack || b.Y < plot.Y-slack || b.X+b.W > plot.X+plot.W+slack || b.Y+b.H > plot.Y+plot.H+slack {
			t.Errorf("bar %d at %+v reaches outside the plot %+v", i, b, plot)
		}
	}
}

func ptr(v float64) *float64 { return &v }

// On a value axis that starts above zero, a bar starts at the bottom of the
// plot rather than at zero, below it, over the category labels; a value
// below the axis's minimum draws nothing (#1932).
func TestBarSeries_BaselineBelowTheAxis(t *testing.T) {
	c, _, bars, plot := renderBars(t, Option{
		XAxis:  []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}},
		YAxis:  []axis.Config{{Type: axis.TypeValue, Min: ptr(100), Max: ptr(300)}},
		Series: []series.Series{&series.BarSeries{SeriesName: "s", Data: []float64{50, 200, 250}, Color: barRed}},
	})
	assertInPlot(t, bars, plot)
	if len(bars) != 2 {
		t.Fatalf("drew %d bars, want 2: the value below the axis's minimum draws none", len(bars))
	}
	bottom := plot.Y + plot.H
	for i, b := range bars {
		if !barNear(b.Y+b.H, bottom) {
			t.Errorf("bar %d ends at %.1f, want the plot's bottom %.1f", i, b.Y+b.H, bottom)
		}
	}
	top := c.renderSnap.coordSystems[0].DataToPixel(1, 200).Y
	if !barNear(bars[0].Y, top) {
		t.Errorf("the bar of 200 starts at %.1f, want %.1f", bars[0].Y, top)
	}

	// A click below the plot, on the category labels, hits no bar.
	below := geo.NewPos(bars[0].X+bars[0].W/2, bottom+15)
	if h := c.renderSnap.hitTester.FindNearest(below, 10); h != nil {
		t.Errorf("a click under the plot hits %+v", h)
	}
}

// Lying bars do the same on their value axis, the X axis (#1932).
func TestBarSeries_LyingBaselineBelowTheAxis(t *testing.T) {
	_, _, bars, plot := renderBars(t, Option{
		XAxis:  []axis.Config{{Type: axis.TypeValue, Min: ptr(100), Max: ptr(300)}},
		YAxis:  []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}},
		Series: []series.Series{&series.BarSeries{SeriesName: "s", Data: []float64{50, 200, 250}, Color: barRed}},
	})
	assertInPlot(t, bars, plot)
	if len(bars) != 2 {
		t.Fatalf("drew %d bars, want 2", len(bars))
	}
	for i, b := range bars {
		if !barNear(b.X, plot.X) {
			t.Errorf("lying bar %d starts at x %.1f, want the plot's left %.1f", i, b.X, plot.X)
		}
	}
}

// The toolbox's bar button turns lines into bars, whose axis then takes in
// zero, as a bar series' range always does: it kept the lines' range, and
// the bars ran down over the category labels and the legend (#1932). The
// series are those of x/charts' demo "Line + Overlays".
func TestMagicTypeSwitch_BarsTakeTheirRange(t *testing.T) {
	c, r, _, plot := renderBars(t, Option{
		XAxis: []axis.Config{{Type: axis.TypeCategory, Data: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}}},
		YAxis: []axis.Config{{Type: axis.TypeValue, SplitCount: 5}, {Type: axis.TypeValue, SplitCount: 5}},
		Series: []series.Series{
			&series.LineSeries{SeriesName: "Revenue", Data: []float64{150, 230, 224, 218, 135, 147, 260}},
			&series.LineSeries{SeriesName: "Growth %", Data: []float64{12, 53, -2, -3, -38, 9, 77}, YAxisIndex: 1},
		},
	})
	if zero := c.renderSnap.coordSystems[0].DataToPixel(0, 0).Y; zero <= plot.Y+plot.H {
		t.Fatalf("the lines' axis already holds zero (at y %.1f): the test shows nothing", zero)
	}

	c.MagicTypeSwitch("bar")
	for _, s := range c.option.Series {
		if bs, ok := s.(*series.BarSeries); ok && bs.SeriesName == "Revenue" {
			bs.Color = barRed
		}
	}
	r.fullRebuild(geo.NewSize(400, 300))
	bars, plot := redRects(c, r), c.renderSnap.plotRect
	if len(bars) != 7 {
		t.Fatalf("drew %d bars after the switch, want 7", len(bars))
	}
	assertInPlot(t, bars, plot)
	zero := c.renderSnap.coordSystems[0].DataToPixel(0, 0).Y
	for i, b := range bars {
		if !barNear(b.Y+b.H, zero) {
			t.Errorf("bar %d ends at %.1f, want zero's %.1f: the axis kept the lines' range", i, b.Y+b.H, zero)
		}
	}
}

// A pictorial bar stacks its symbols from the baseline too, and keeps them
// inside the plot in the same way (#1932).
func TestPictorialSeries_BaselineBelowTheAxis(t *testing.T) {
	_, _, symbols, plot := renderBars(t, Option{
		XAxis:  []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}},
		YAxis:  []axis.Config{{Type: axis.TypeValue, Min: ptr(100), Max: ptr(300)}},
		Series: []series.Series{&series.PictorialSeries{SeriesName: "s", Data: []float64{50, 200, 250}, Color: barRed}},
	})
	if len(symbols) == 0 {
		t.Fatal("drew no symbols")
	}
	assertInPlot(t, symbols, plot)
}
