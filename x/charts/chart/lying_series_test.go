package chart

import (
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// The axis ranges, the axis tooltip and tags and RescaleY follow every series
// with a value per index against a category Y axis (#1676). The values are far
// from the indices, so a range over the wrong ones shows.
func TestLyingSeries_AxesAndTooltip(t *testing.T) {
	for name, tc := range map[string]struct {
		s      series.Series
		values [3]float64 // of the tag at each category; 0 for none
	}{
		"line": {&series.LineSeries{SeriesName: "s", Data: []float64{100, 150, 180}}, [3]float64{100, 150, 180}},
		"candlestick": {&series.CandlestickSeries{SeriesName: "s", Data: []series.CandlestickData{
			{Open: 110, Close: 120, Low: 100, High: 130}, {Open: 150, Close: 140, Low: 135, High: 155}, {Open: 160, Close: 170, Low: 150, High: 180},
		}}, [3]float64{120, 140, 170}},
		"boxplot": {&series.BoxplotSeries{SeriesName: "s", Data: []series.BoxplotData{
			{Min: 100, Q1: 110, Median: 115, Q3: 120, Max: 130}, {Min: 120, Q1: 130, Median: 135, Q3: 140, Max: 150}, {Min: 150, Q1: 155, Median: 160, Q3: 170, Max: 180},
		}}, [3]float64{}},
		"pictorial": {&series.PictorialSeries{SeriesName: "s", Data: []float64{100, 150, 180}}, [3]float64{}},
		"missing":   {&series.LineSeries{SeriesName: "s", Data: []float64{100, 180, math.NaN()}}, [3]float64{100, 180, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			var gotX, gotY float64
			c, r := horizontalChart(t, Option{
				Tooltip: &component.TooltipConfig{
					Trigger: component.TooltipTriggerAxis, ShowAxisTags: true, Crosshair: component.CrosshairBoth,
					AxisTagFormatter: func(x, y float64) (string, string) { gotX, gotY = x, y; return "X", "Y" },
				},
				Series: []series.Series{tc.s},
			})
			cs := c.renderSnap.coordSystems[0]
			if lo, hi := cs.YScale().Range(); lo != 0 || hi != 2 {
				t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
			}
			if lo, hi := cs.XScale().Range(); lo > 100 || hi < 180 || hi > 250 {
				t.Errorf("the X axis is from %g to %g, want it on 100 to 180", lo, hi)
			}
			for i, v := range tc.values {
				at := cs.DataToPixel(101, float64(i))
				c.resolveHover(geo.NewPos(at.X, at.Y+5))
				if hits := c.tooltipState.Hits; v == 0 {
					if len(hits) != 0 {
						t.Errorf("category %d: a tooltip for what has no hit area: %+v", i, hits)
					}
					continue
				} else if len(hits) != 1 || hits[0].DataIndex != i || hits[0].Value.X != float64(i) || hits[0].Value.Y != v {
					t.Errorf("category %d: the axis tooltip lists %+v, want value %g of it", i, hits, v)
				}
				for how, refresh := range map[string]func(){
					"full":    func() { r.fullRebuild(geo.NewSize(400, 300)) },
					"partial": r.refreshInteractive,
				} {
					gotX, gotY = 0, 0
					refresh()
					if gotX != v || gotY != float64(i) {
						t.Errorf("category %d, %s: the tags are for x=%g, y=%g, want %g and %d", i, how, gotX, gotY, v, i)
					}
				}
			}
		})
	}
}

// RescaleY scales to values, which are not on the Y axis here, even where they
// are within the categories' numbers.
func TestLyingSeries_RescaleYKeepsTheCategories(t *testing.T) {
	for _, s := range []series.Series{
		&series.LineSeries{Data: []float64{1, 1.5, 8}},
		&series.PictorialSeries{Data: []float64{1, 1.5, 8}},
		&series.CandlestickSeries{Data: []series.CandlestickData{{Low: 1, High: 1.2}, {Low: 1.2, High: 1.5}, {Low: 7, High: 8}}},
		&series.BoxplotSeries{Data: []series.BoxplotData{{Min: 1, Max: 1.2}, {Min: 1.2, Max: 1.5}, {Min: 7, Max: 8}}},
	} {
		t.Run(string(s.SeriesType()), func(t *testing.T) {
			c, r := horizontalChart(t, Option{
				DataZoom: &interact.ZoomConfig{Enabled: true, RescaleY: true},
				Series:   []series.Series{s},
			})
			c.zoomState.SetWindow(0, 0.25)
			r.fullRebuild(geo.NewSize(400, 300))
			if lo, hi := c.renderSnap.coordSystems[0].YScale().Range(); lo != 0 || hi != 2 {
				t.Errorf("the Y axis shows categories %g to %g, want 0 to 2", lo, hi)
			}
		})
	}
}

// Stacked lines stack along the X axis, beside bars against the same axes.
func TestLyingSeries_StackedLinesBesideBars(t *testing.T) {
	c, r := horizontalChart(t, Option{
		Tooltip: &component.TooltipConfig{Trigger: component.TooltipTriggerAxis},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "bar", Data: []float64{10, 0, 30}, Color: barRed},
			&series.LineSeries{SeriesName: "one", Data: []float64{10, 20, 60}, Stack: "s"},
			&series.LineSeries{SeriesName: "two", Data: []float64{25, math.NaN(), 70}, Stack: "s"},
		},
	})
	cs := c.renderSnap.coordSystems[0]
	if _, hi := cs.XScale().Range(); hi < 130 {
		t.Errorf("the X axis ends at %g, want the stack's total, 130, on it", hi)
	}
	if h := c.renderSnap.hitTester.FindNearest(cs.DataToPixel(130, 2), 2); h == nil || h.SeriesIndex != 2 || h.Value.StackBase != 60 {
		t.Errorf("hit %+v at the stack's top", h)
	}
	for _, b := range drawnBars(c, r.objects, barRed) {
		if !barNear(b.H, 0.6*c.renderSnap.plotRect.H/3) {
			t.Errorf("a bar is %g high beside lines, want 0.6 of a band", b.H)
		}
	}
	for i, want := range []int{3, 2, 3} { // the zero bar is in, the missing value is not
		c.resolveHover(cs.DataToPixel(5, float64(i)))
		if got := len(c.tooltipState.Hits); got != want {
			t.Errorf("category %d: the axis tooltip lists %d series, want %d", i, got, want)
		}
	}
}

// A scatter's points say where they are on both axes, and stay there.
func TestLyingSeries_NotScatter(t *testing.T) {
	c, _ := horizontalChart(t, Option{Series: []series.Series{
		&series.ScatterSeries{SeriesName: "s", Data: []float64{100, 0, 200, 2}},
	}})
	cs := c.renderSnap.coordSystems[0]
	if s, d := hitAt(t, c, cs.DataToPixel(200, 2).X, cs.DataToPixel(200, 2).Y); s != 0 || d != 1 {
		t.Errorf("hit series %d, point %d", s, d)
	}
	if _, hi := cs.YScale().Range(); hi != 2 {
		t.Errorf("the Y axis ends at category %g, want 2", hi)
	}
}

// Bars of a shorter series are as wide as the others', drawn and hit alike,
// on a category X axis. They shared the plot between themselves only (#1675).
func TestBarSeries_ShorterSeriesAsWide(t *testing.T) {
	c, r := barChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 30}, Color: barRed},
		&series.BarSeries{SeriesName: "two", Data: []float64{30, 5}, Color: barGreen},
	}})
	red, green := drawnBars(c, r.objects, barRed), drawnBars(c, r.objects, barGreen)
	if len(red) != 3 || len(green) != 2 {
		t.Fatalf("drew %d red and %d green bars, want 3 and 2", len(red), len(green))
	}
	room := c.renderSnap.plotRect.W / 3
	for i := range green {
		if !barNear(green[i].W, 0.3*room) || !barNear(red[i].W, 0.3*room) {
			t.Errorf("category %d: bars %.2f and %.2f wide, want 0.3 of the category, %.2f", i, red[i].W, green[i].W, 0.3*room)
		}
		if !barNear(red[i].X+red[i].W, green[i].X) {
			t.Errorf("category %d: the red bar ends at %.2f and the green one starts at %.2f", i, red[i].X+red[i].W, green[i].X)
		}
		b := green[i]
		for x, want := range map[float32]bool{b.X + 1: true, b.X + b.W - 1: true, b.X + b.W + 2: false} {
			h := c.renderSnap.hitTester.FindNearest(geo.NewPos(x, b.Y+b.H-1), 0)
			if got := h != nil && h.SeriesIndex == 1; got != want {
				t.Errorf("category %d: hovering x=%.1f of the bar %.1f to %.1f hits it: %v, want %v", i, x, b.X, b.X+b.W, got, want)
			}
		}
	}
}

// On a value X axis a shorter series keeps the width it had: the plot shared by
// its own points.
func TestBarSeries_ValueAxisKeepsWidth(t *testing.T) {
	c, r := horizontalChart(t, Option{
		YAxis: []axis.Config{{Type: axis.TypeValue}},
		Series: []series.Series{
			&series.BarSeries{SeriesName: "one", Data: []float64{10, 20, 30}, Color: barRed},
			&series.BarSeries{SeriesName: "two", Data: []float64{30, 5}, Color: barGreen},
		},
	})
	for col, n := range map[color.NRGBA]float32{barRed: 3, barGreen: 2} {
		var widest float32
		for _, b := range drawnBars(c, r.objects, col) { // one at the edge is cut
			widest = max(widest, b.W)
		}
		if want := 0.3 * c.renderSnap.plotRect.W / n; !barNear(widest, want) {
			t.Errorf("bars of %g are %.2f wide, want %.2f", n, widest, want)
		}
	}
}
