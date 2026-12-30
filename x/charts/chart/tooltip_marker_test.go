package chart

import (
	"fmt"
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
	"github.com/belluikit/bellui/x/charts/v2/internal/itemstyle"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// markers hovers pos and returns the colours of the tooltip's markers.
func markers(t *testing.T, c *Chart, pos geo.Position) []color.Color {
	t.Helper()
	c.handleHover(pos)
	if len(c.tooltipState.Hits) == 0 {
		t.Fatalf("nothing hit at %v", pos)
	}
	r := test.WidgetRenderer(c).(*chartRenderer)
	var got []color.Color
	for _, o := range r.objects[len(r.cachedBaseObjs):] {
		if m, ok := o.(*canvas.Circle); ok {
			got = append(got, m.FillColor())
		}
	}
	return got
}

func markerChart(t *testing.T, opt Option) *Chart {
	t.Helper()
	test.NewTempApp(t)
	opt.Tooltip = &component.TooltipConfig{Trigger: component.TooltipTriggerItem}
	c := New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 600))
	test.WidgetRenderer(c).Refresh()
	return c
}

// The marker beside a value has the colour the value is drawn in: it was the
// palette's for the series (#1647).
func TestTooltip_MarkerIsTheDrawnColor(t *testing.T) {
	up, down := color.NRGBA{G: 9, A: 255}, color.NRGBA{R: 9, A: 255}
	data := []float64{1, 10}
	candles := []series.CandlestickData{{Open: 1, Close: 2, Low: 1, High: 3}, {Open: 9, Close: 8, Low: 7, High: 10}}
	value := []axis.Config{{Type: axis.TypeValue}}
	for _, tc := range []struct {
		name   string
		s      series.Series
		mapped bool
		x      []axis.Config
		want   color.Color // at index 1, value 10; nil = the palette's
	}{
		{"bar", &series.BarSeries{SeriesName: "s", Data: data, Color: own}, false, nil, own},
		{"palette bar", &series.BarSeries{SeriesName: "s", Data: data}, false, nil, nil},
		{"mapped bar", &series.BarSeries{SeriesName: "s", Data: data, Color: own}, true, nil, hot},
		{"line", &series.LineSeries{SeriesName: "s", Data: data, LineStyle: series.LineStyle{Color: own}}, false, nil, own},
		{"mapped line keeps the line's", &series.LineSeries{SeriesName: "s", Data: data, Symbol: series.SymbolCircle, LineStyle: series.LineStyle{Color: own}}, true, nil, own},
		{"palette line", &series.LineSeries{SeriesName: "s", Data: data}, true, nil, nil},
		{"scatter", &series.ScatterSeries{SeriesName: "s", Data: []float64{0, 1, 1, 10}, Color: own}, false, value, own},
		{"mapped scatter", &series.ScatterSeries{SeriesName: "s", Data: []float64{0, 1, 1, 10}, Color: own}, true, value, hot},
		{"falling candle", &series.CandlestickSeries{SeriesName: "s", Data: candles, UpColor: up, DownColor: down}, true, nil, down},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opt := Option{Series: []series.Series{tc.s}, XAxis: tc.x}
			if tc.mapped {
				opt.VisualMap = []component.VisualMapConfig{coldToHot(-1)}
			}
			c := markerChart(t, opt)
			want := tc.want
			if want == nil {
				want = c.renderSnap.seriesColors[0]
			}
			y := 10.0
			if tc.s.SeriesType() == series.TypeCandlestick {
				y = 8.5
			}
			pos := c.renderSnap.coordSystems[0].DataToPixel(1, y)
			if got := markers(t, c, pos); len(got) != 1 || got[0] != want {
				t.Errorf("the marker is %v, want %v", got, want)
			}
			c.renderer.fullRebuild(c.Size())
			var got color.Color
			for _, o := range c.renderer.objects[len(c.renderer.cachedBaseObjs):] {
				if m, ok := o.(*canvas.Circle); ok {
					got = m.FillColor()
				}
			}
			if got != want {
				t.Errorf("after a full redraw the marker is %v, want %v", got, want)
			}
		})
	}
}

// A rising candle has the rising colour, the default ones when none are set.
func TestTooltip_MarkerOfCandles(t *testing.T) {
	c := markerChart(t, Option{Series: []series.Series{&series.CandlestickSeries{SeriesName: "s", Data: []series.CandlestickData{
		{Open: 1, Close: 5, Low: 0, High: 6}, {Open: 5, Close: 1, Low: 0, High: 6},
	}}}})
	cs := c.renderSnap.coordSystems[0]
	for i, want := range []color.Color{color.NRGBA{R: 38, G: 186, B: 121, A: 255}, color.NRGBA{R: 239, G: 83, B: 80, A: 255}} {
		if got := markers(t, c, cs.DataToPixel(float64(i), 3)); len(got) != 1 || got[0] != want {
			t.Errorf("candle %d: %v, want %v", i, got, want)
		}
	}
}

// A slice's marker is the slice's colour, its own or the palette's for it.
func TestTooltip_MarkerOfSlices(t *testing.T) {
	ps := &series.PieSeries{SeriesName: "p", Data: []series.PieDataItem{{Name: "a", Value: 1, Color: own}, {Name: "b", Value: 1}}}
	c := markerChart(t, Option{Series: []series.Series{ps}})
	l := ps.ComputePieLayout(c.renderSnap.plotRect)
	for _, tc := range []struct {
		dx   float32
		want color.Color
	}{{20, own}, {-20, series.DefaultPalette[1]}} {
		if got := markers(t, c, geo.NewPos(l.CenterX+tc.dx, l.CenterY)); len(got) != 1 || got[0] != tc.want {
			t.Errorf("at %v: %v, want %v", tc.dx, got, tc.want)
		}
	}
}

// A heatmap cell's marker is the cell's colour, from its stops or the
// VisualMap. A missing cell has none, so the palette's.
func TestTooltip_MarkerOfCells(t *testing.T) {
	stop := func(p float64, c color.Color) series.HeatmapColorStop {
		return series.HeatmapColorStop{Position: p, Color: c}
	}
	hs := &series.HeatmapSeries{SeriesName: "h", Rows: 1, Cols: 3, Data: []float64{0, 10, math.NaN()}}
	at := func(c *Chart, col int) geo.Position {
		pr := c.renderSnap.plotRect
		return geo.NewPos(pr.X+pr.W*(float32(col)+0.5)/3, pr.Y+pr.H/2)
	}
	hs.ColorStops = []series.HeatmapColorStop{stop(0, up1647), stop(1, own)}
	c := markerChart(t, Option{Series: []series.Series{hs}, VisualMap: []component.VisualMapConfig{coldToHot(-1)}})
	for col, want := range []color.Color{up1647, own} {
		if got := markers(t, c, at(c, col)); len(got) != 1 || got[0] != want {
			t.Errorf("cell %d: %v, want %v", col, got, want)
		}
	}

	hs.ColorStops = nil
	c = markerChart(t, Option{Series: []series.Series{hs}, VisualMap: []component.VisualMapConfig{coldToHot(-1)}})
	for col, want := range []color.Color{cold, hot, c.renderSnap.seriesColors[0]} {
		if got := markers(t, c, at(c, col)); len(got) != 1 || got[0] != want {
			t.Errorf("mapped cell %d: %v, want %v", col, got, want)
		}
	}
}

var up1647 = color.NRGBA{R: 1, G: 2, B: 3, A: 255}

// A region's marker is the region's colour, and a geo point's the series'.
func TestTooltip_MarkerOnMaps(t *testing.T) {
	cs := &series.ChoroplethSeries{
		SeriesName: "c", GeoJSON: []byte(twoRegions), MapZoom: 1,
		RegionData: map[string]float64{"Atlantis": 3, "Lemuria": 7, "A missing one": 5},
		ColorStops: []series.HeatmapColorStop{{Position: 0, Color: cold}, {Position: 1, Color: hot}},
	}
	c := markerChart(t, Option{Series: []series.Series{cs}})
	gc := coord.NewGeoCoord(0, 0, 1)
	gc.SetBounds(c.renderSnap.plotRect)
	for _, tc := range []struct {
		lon, lat float64
		want     color.Color
	}{{10, 10, cold}, {-20, -15, hot}} {
		if got := markers(t, c, gc.DataToPixel(tc.lon, tc.lat)); len(got) != 1 || got[0] != tc.want {
			t.Errorf("at %v,%v: %v, want %v", tc.lon, tc.lat, got, tc.want)
		}
	}

	cs.Max = 10 // 7 is now in between
	if got := markers(t, c, gc.DataToPixel(-20, -15))[0]; got == cold || got == hot {
		t.Errorf("a region in the middle of the range: %v", got)
	}

	// No map behind it here: it would fetch its tiles.
	gs := &series.GeoScatterSeries{SeriesName: "g", Data: []float64{0, 0}, Color: own}
	if got := itemstyle.DrawnColor(gs, 0, 0, 0, hot, nil); got != own {
		t.Errorf("geo point: %v, want %v", got, own)
	}
}

// Every series of an axis tooltip has its own marker, and one whose data went
// since the hover has the palette's.
func TestTooltip_MarkersOfSeveralSeries(t *testing.T) {
	ps := &series.CandlestickSeries{SeriesName: "c", Data: []series.CandlestickData{{Open: 1, Close: 2, Low: 1, High: 3}}}
	c := markerChart(t, Option{Series: []series.Series{
		&series.BarSeries{SeriesName: "a", Data: []float64{10}, Color: own},
		&series.BarSeries{SeriesName: "b", Data: []float64{10}, Color: up1647},
		ps,
	}})
	c.option.Tooltip.Trigger = component.TooltipTriggerAxis
	got := markers(t, c, c.renderSnap.coordSystems[0].DataToPixel(0, 5))
	if want := []color.Color{own, up1647, ps.UpColor}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("markers %v, want %v first", got, want[:2])
	}

	palette := map[int]color.Color{2: hot, 7: cold}
	hits := []interact.HitResult{{SeriesIndex: 2, DataIndex: 5}, {SeriesIndex: 7}}
	if got := c.renderer.hitColors(hits, palette); fmt.Sprint(got) != fmt.Sprint(palette) {
		t.Errorf("stale hits: %v, want %v", got, palette)
	}
}
