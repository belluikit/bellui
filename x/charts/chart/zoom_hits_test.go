package chart

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

const hitItems = 20

// hitSeries are series of 20 items each, with hit areas, by name.
func hitSeries() map[string]series.Series {
	data := make([]float64, hitItems)
	var pairs []float64
	candles := make([]series.CandlestickData, hitItems)
	for i := range data {
		data[i] = float64(10 + i%7)
		pairs = append(pairs, float64(i), data[i])
		candles[i] = series.CandlestickData{Open: 10, Close: 13, Low: 8, High: 16}
	}
	return map[string]series.Series{
		"bar":             &series.BarSeries{SeriesName: "s", Data: data},
		"candlestick":     &series.CandlestickSeries{SeriesName: "s", Data: candles},
		"scatter":         &series.ScatterSeries{SeriesName: "s", Data: pairs},
		"scatter squares": &series.ScatterSeries{SeriesName: "s", Data: pairs, Symbol: series.SymbolRect, SymbolSize: 30},
		"line":            &series.LineSeries{SeriesName: "s", Data: data},
		"line symbols":    &series.LineSeries{SeriesName: "s", Data: data, Symbol: series.SymbolCircle, SymbolSize: 30},
	}
}

// hitChart is an 800x600 chart of s zoomed to start..end, its plot 200 px from
// every side.
func hitChart(t *testing.T, s series.Series, trigger component.TooltipTrigger, start, end float64) *Chart {
	t.Helper()
	cats := make([]string, hitItems)
	for i := range cats {
		cats[i] = fmt.Sprint(i)
	}
	c := New(Option{
		Grid:  &Grid{Left: 200, Right: 200, Top: 200, Bottom: 200},
		XAxis: []axis.Config{{Type: axis.TypeCategory, Data: cats}}, YAxis: []axis.Config{{Type: axis.TypeValue}},
		Series:   []series.Series{s},
		Tooltip:  &component.TooltipConfig{Trigger: trigger},
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.01, MaxSpan: 1},
		Brush:    &interact.BrushConfig{Enabled: true},
	})
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 600))
	test.WidgetRenderer(c).Refresh()
	c.SetZoomWindow(interact.DataWindow{Start: start, End: end})
	c.renderer.fullRebuild(c.Size())
	return c
}

type hitCollector struct {
	points []series.HitPoint
	bars   []series.HitBar
}

func (c *hitCollector) AddHitPoints(_ int, _ string, _ series.Type, points []series.HitPoint) {
	c.points = append(c.points, points...)
}

func (c *hitCollector) AddHitBars(_ int, _ string, _ series.Type, bars []series.HitBar) {
	c.bars = append(c.bars, bars...)
}

// Over a sweep of zoom windows, a series' hit areas are where it draws its
// shapes and nowhere else: one for each, cut at the plot's edges like it. They
// were registered for every item, in view or not (#1651).
func TestZoomedHits_AreWhatIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	for name, s := range hitSeries() {
		t.Run(name, func(t *testing.T) {
			c := hitChart(t, s, component.TooltipTriggerItem, 0, 1)
			cut, outside := 0, 0
			for start := 0.0; start < 0.95; start += 0.013 {
				for _, span := range []float64{0.06, 0.1, 0.21, 0.35, 0.5} {
					c.SetZoomWindow(interact.DataWindow{Start: start, End: min(1, start+span)})
					c.renderer.fullRebuild(c.Size())
					cs := c.renderSnap.coordSystems[0]
					plot := cs.Bounds()
					var hits hitCollector
					s.(series.HitRegistrar).RegisterHitAreas(&hits, 0, cs, plot)
					drawn := drawnShapes(s, cs, plot)
					if len(drawn) != len(hits.points)+len(hits.bars) {
						t.Fatalf("%.3f+%.2f: %d shapes drawn, %d points and %d bars to hit",
							start, span, len(drawn), len(hits.points), len(hits.bars))
					}
					for i, p := range hits.points {
						if x0, x1 := xExtent(drawn[i]); p.PixelPos.X < x0-31 || p.PixelPos.X > x1+31 {
							t.Errorf("%.3f+%.2f: point %d hit at %.1f, drawn at %.1f..%.1f", start, span, p.DataIndex, p.PixelPos.X, x0, x1)
						}
						if p.PixelPos.X < plot.X || p.PixelPos.X > plot.X+plot.W {
							outside++
						}
					}
					for i, b := range hits.bars {
						x0, x1 := xExtent(drawn[i])
						if math.Abs(float64(b.Rect[0]-x0)) > 0.51 || math.Abs(float64(b.Rect[0]+b.Rect[2]-x1)) > 0.51 {
							t.Errorf("%.3f+%.2f: bar %d hit at %.1f..%.1f, drawn at %.1f..%.1f", start, span, b.DataIndex, b.Rect[0], b.Rect[0]+b.Rect[2], x0, x1)
						}
						if b.PixelPos.X < plot.X || b.PixelPos.X > plot.X+plot.W {
							t.Errorf("%.3f+%.2f: bar %d's tooltip is at %.1f, outside the plot", start, span, b.DataIndex, b.PixelPos.X)
						}
						if x1 == plot.X+plot.W || x0 == plot.X {
							cut++
						}
					}
				}
			}
			// The sweep reached the cases that matter.
			switch name {
			case "bar", "candlestick":
				if cut == 0 {
					t.Error("no bar was cut at the plot's edge")
				}
			case "scatter squares", "line symbols":
				if outside == 0 {
					t.Error("no symbol reached in from outside the plot")
				}
			}
		})
	}
}

// drawnShapes is the shapes s draws that are its items: a bar, a candle's body,
// a symbol; for a line without symbols, its points in the plot.
func drawnShapes(s series.Series, cs coord.System, plot coord.Rect) []core.CanvasObject {
	if ls, ok := s.(*series.LineSeries); ok && ls.Symbol == series.SymbolNone {
		var dots []core.CanvasObject
		for i, v := range ls.Data {
			if p := cs.DataToPixel(float64(i), v); p.X >= plot.X-0.5 && p.X <= plot.X+plot.W+0.5 {
				dots = append(dots, bellui.With(canvas.NewCircle(nil), func(c *canvas.Circle) {
					c.SetPosition1(p)
					c.SetPosition2(p)
				}))
			}
		}
		return dots
	}
	var shapes []core.CanvasObject
	ctx := series.RenderContext{Series: s, Coord: cs, Viewport: plot, Color: color.White}
	for _, o := range series.NewRenderer(s.SeriesType()).Render(ctx) {
		if _, ok := o.(*canvas.Line); !ok {
			shapes = append(shapes, o)
		}
	}
	return shapes
}

// zoomTo zooms c in until item i is dx from the plot's left edge.
func zoomTo(t *testing.T, c *Chart, i int, dx float32) (cs coord.System, plot coord.Rect) {
	t.Helper()
	lo, hi := 0.0, 0.8
	for range 40 {
		start := (lo + hi) / 2
		c.SetZoomWindow(interact.DataWindow{Start: start, End: 0.9})
		c.renderer.fullRebuild(c.Size())
		cs = c.renderSnap.coordSystems[0]
		plot = cs.Bounds()
		if cs.DataToPixel(float64(i), 0).X-plot.X > dx {
			lo = start
		} else {
			hi = start
		}
	}
	if d := cs.DataToPixel(float64(i), 0).X - plot.X - dx; d < -0.2 || d > 0.2 {
		t.Fatalf("item %d is %.1f px from where the test wants it", i, d)
	}
	return cs, plot
}

// A symbol VisualMap draws larger is hit while it reaches into the plot, and
// one drawn smaller isn't when it no longer does.
func TestZoomedHits_MappedSymbolSize(t *testing.T) {
	test.NewTempApp(t)
	for _, name := range []string{"scatter squares", "line symbols"} {
		t.Run(name, func(t *testing.T) {
			s := hitSeries()[name]
			c := hitChart(t, s, component.TooltipTriggerItem, 0, 1)
			for _, tc := range []struct {
				size float32
				want bool
			}{{60, true}, {20, false}} {
				c.option.VisualMap = []component.VisualMapConfig{{SeriesIndex: -1, Min: 0, Max: 1, InRange: component.VisualMapRange{SymbolSizeMin: tc.size, SymbolSizeMax: tc.size}}}
				cs, _ := zoomTo(t, c, 8, -20)
				hit := c.renderSnap.hitTester.FindNearest(cs.DataToPixel(8, float64(10+8%7)), 1)
				if (hit != nil) != tc.want {
					t.Errorf("20 px out of view, drawn %v px wide: hit %+v", tc.size, hit)
				}
			}
		})
	}
}

// Hovering and clicking outside the plot find nothing, in every series with hit
// areas.
func TestZoomedHits_NothingOutsideThePlot(t *testing.T) {
	test.NewTempApp(t)
	for name, s := range hitSeries() {
		t.Run(name, func(t *testing.T) {
			c := hitChart(t, s, component.TooltipTriggerItem, 0.4, 0.6)
			nothingOutside(t, c, 48) // the threshold and half a symbol
		})
	}
	regions := `{"type":"FeatureCollection","features":[{"type":"Feature","properties":{"name":"R"},"geometry":{"type":"Polygon","coordinates":[[[-5,-5],[5,-5],[5,5],[-5,5],[-5,-5]]]}}]}`
	for name, s := range map[string]series.Series{
		"choropleth":  &series.ChoroplethSeries{SeriesName: "c", GeoJSON: []byte(regions), MapZoom: 3, MapCenter: [2]float64{0, 30}, RegionData: map[string]float64{"R": 1}},
		"geo scatter": &series.GeoScatterSeries{SeriesName: "g", Data: []float64{0, 0}, MapZoom: 3, MapCenter: [2]float64{0, 30}},
	} {
		t.Run(name, func(t *testing.T) {
			c := markerChart(t, Option{Grid: &Grid{Left: 200, Right: 200, Top: 200, Bottom: 200}, Series: []series.Series{s}})
			gc := coord.NewGeoCoord(0, 30, 3)
			gc.SetBounds(c.renderSnap.plotRect)
			at := gc.DataToPixel(0, 0)
			if p := c.renderSnap.plotRect; at.Y < p.Y+p.H+20 || at.Y > 600 {
				t.Fatalf("the data is at %v, not beside the plot %v", at, p)
			}
			if c.handleHover(at); len(c.tooltipState.Hits) != 0 {
				t.Errorf("hovering the data out of view hit %+v", c.tooltipState.Hits)
			}
			nothingOutside(t, c, 35)
		})
	}
}

// nothingOutside hovers and clicks c everywhere more than margin outside the
// plot.
func nothingOutside(t *testing.T, c *Chart, margin float32) {
	t.Helper()
	var clicks []interact.HitResult
	c.SetOnClick(func(h interact.HitResult) { clicks = append(clicks, h) })
	p := c.renderSnap.plotRect
	hovers, tried := 0, 0
	for x := float32(2); x < 800; x += 9 {
		for y := float32(2); y < 600; y += 9 {
			if x >= p.X-margin && x <= p.X+p.W+margin && y >= p.Y-margin && y <= p.Y+p.H+margin {
				continue
			}
			tried++
			c.handleHover(geo.NewPos(x, y))
			if len(c.tooltipState.Hits) > 0 {
				hovers++
			}
			if r := c.resolveTap(geo.NewPos(x, y)); r.kind == "datapoint" {
				clicks = append(clicks, *r.hit)
			}
		}
	}
	if tried < 1000 || hovers > 0 || len(clicks) > 0 {
		t.Errorf("%d of %d places outside the plot hovered, %d clicked", hovers, tried, len(clicks))
	}
}

// A drawn point at the plot's edge is still hit from just outside it, and just
// inside the edge a point that isn't drawn is not.
func TestZoomedHits_AtTheEdge(t *testing.T) {
	test.NewTempApp(t)
	for _, name := range []string{"scatter", "line"} {
		t.Run(name, func(t *testing.T) {
			c := hitChart(t, hitSeries()[name], component.TooltipTriggerItem, 0, 1)
			const item = 8
			cs, plot := zoomTo(t, c, item, 0.5)
			at := cs.DataToPixel(item, 10+item%7)
			c.handleHover(geo.NewPos(plot.X-15, at.Y))
			if h := c.tooltipState.Hits; len(h) != 1 || h[0].DataIndex != item {
				t.Errorf("15 px outside, next to the item at the edge, hit %+v", h)
			}

			cs, plot = zoomTo(t, c, item, -5)
			at = cs.DataToPixel(item, 10+item%7)
			c.handleHover(geo.NewPos(plot.X+2, at.Y))
			if h := c.tooltipState.Hits; len(h) != 0 {
				t.Errorf("next to the item just out of view, hit %+v", h)
			}
		})
	}
}

// A bar partly in view is hit on the part in view, and its axis tooltip and
// crosshair are in the plot.
func TestZoomedHits_BarPartlyInView(t *testing.T) {
	test.NewTempApp(t)
	for _, name := range []string{"bar", "candlestick"} {
		t.Run(name, func(t *testing.T) {
			s := hitSeries()[name]
			c := hitChart(t, s, component.TooltipTriggerItem, 0, 1)
			const item = 8
			cs, plot := zoomTo(t, c, item, -4) // its middle is cut away
			y := cs.DataToPixel(item, 9).Y
			c.handleHover(geo.NewPos(plot.X+3, y))
			if h := c.tooltipState.Hits; len(h) != 1 || h[0].DataIndex != item {
				t.Errorf("on the part in view, hit %+v", h)
			}
			c.handleHover(geo.NewPos(plot.X-3, y))
			if h := c.tooltipState.Hits; len(h) != 0 {
				t.Errorf("on the part out of view, hit %+v", h)
			}

			c = hitChart(t, s, component.TooltipTriggerAxis, 0, 1)
			zoomTo(t, c, item, -4)
			c.handleHover(geo.NewPos(plot.X+3, y))
			if h := c.tooltipState.Hits; len(h) != 1 || h[0].DataIndex != item || h[0].PixelPos.X != plot.X {
				t.Errorf("the axis tooltip at the edge hit %+v", h)
			}

			// A brush over everything left of the plot selects nothing.
			if got := interact.FindSelectedPoints(c.renderSnap.hitTester, geo.NewPos(0, 0), geo.NewSize(plot.X-1, 600)); len(got) != 0 {
				t.Errorf("a brush beside the plot selected %+v", got)
			}
		})
	}
}

// A choropleth region partly in view, its centre out of view, is hit on the
// part that is in view, and keeps its index whatever else is out of view.
func TestChoroplethHit_PartlyInView(t *testing.T) {
	test.NewTempApp(t)
	regions := `{"type":"FeatureCollection","features":[
	{"type":"Feature","properties":{"name":"A"},"geometry":{"type":"Polygon","coordinates":[[[-100,-30],[-90,-30],[-90,30],[-100,30],[-100,-30]]]}},
	{"type":"Feature","properties":{"name":"R"},"geometry":{"type":"Polygon","coordinates":[[[-40,-30],[40,-30],[40,30],[-40,30],[-40,-30]]]}}]}`
	s := &series.ChoroplethSeries{SeriesName: "c", GeoJSON: []byte(regions), MapZoom: 3, MapCenter: [2]float64{60, 0}, RegionData: map[string]float64{"A": 2, "R": 1}}
	c := markerChart(t, Option{Grid: &Grid{Left: 200, Right: 200, Top: 200, Bottom: 200}, Series: []series.Series{s}})
	plot := c.renderSnap.plotRect
	gc := coord.NewGeoCoord(60, 0, 3)
	gc.SetBounds(plot)
	edge := gc.DataToPixel(40, 0)
	if centre := gc.DataToPixel(0, 0); centre.X >= plot.X || edge.X <= plot.X || edge.X >= plot.X+plot.W {
		t.Fatalf("centre %v, edge %v, plot %v", centre, edge, plot)
	}
	want := geo.NewPos((plot.X+edge.X)/2, plot.Y+plot.H/2)
	c.handleHover(want)
	if h := c.tooltipState.Hits; len(h) != 1 || h[0].Value.Label != "R" || h[0].Distance > 1 ||
		h[0].DataIndex != 1 || h[0].Value.X != 1 {
		t.Errorf("hit %+v, want R, region 1, at %v", h, want)
	}
}

// Above the plot, past an axis maximum, a line draws nothing and is not hit; a
// scatter series, which is only cut left and right, draws its symbol and is.
func TestZoomedHits_PastTheAxisMaximum(t *testing.T) {
	test.NewTempApp(t)
	for name, want := range map[string]int{"line": 2, "line symbols": 2, "scatter": 3} {
		t.Run(name, func(t *testing.T) {
			s := hitSeries()[name]
			switch s := s.(type) {
			case *series.LineSeries:
				s.Data = []float64{1, 9, 1}
			case *series.ScatterSeries:
				s.Data = []float64{0, 1, 1, 9, 2, 1}
			}
			c := New(Option{
				XAxis: []axis.Config{{Type: axis.TypeValue}}, YAxis: []axis.Config{{Type: axis.TypeValue, Max: bellui.Ptr(2.0)}},
				Series: []series.Series{s},
			})
			w := test.NewTempWindow(t, c)
			w.Resize(geo.NewSize(800, 600))
			test.WidgetRenderer(c).Refresh()
			cs := c.renderSnap.coordSystems[0]
			if p := cs.DataToPixel(1, 9); p.Y > cs.Bounds().Y-50 {
				t.Fatalf("the point is at %v, not above the plot %v", p, cs.Bounds())
			}
			var hits hitCollector
			s.(series.HitRegistrar).RegisterHitAreas(&hits, 0, cs, cs.Bounds())
			if len(hits.points) != want {
				t.Errorf("%d points to hit, want %d", len(hits.points), want)
			}
		})
	}
}

// Panned over its points, a geo scatter has a hit for each it draws.
func TestGeoScatterHits_AreWhatIsDrawn(t *testing.T) {
	s := &series.GeoScatterSeries{Data: []float64{0, 0, 30, 20, -50, -30}, SymbolSize: 40, MapZoom: 3}
	plot := coord.Rect{X: 100, Y: 100, W: 400, H: 300}
	counts := map[int]int{}
	for lon := -100.0; lon <= 100; lon += 3 {
		for lat := -60.0; lat <= 60; lat += 3 {
			s.MapCenter = [2]float64{lon, lat}
			none := coord.NewNone()
			none.SetBounds(plot)
			var hits hitCollector
			s.RegisterHitAreas(&hits, 0, none, plot)
			drawn := series.NewRenderer(series.TypeGeoScatter).Render(series.RenderContext{Series: s, Coord: none, Viewport: plot, Color: color.White})
			if len(drawn) != len(hits.points) {
				t.Fatalf("centre %v: %d drawn, %d to hit", s.MapCenter, len(drawn), len(hits.points))
			}
			counts[len(drawn)]++
		}
	}
	if counts[0] == 0 || counts[1] == 0 || counts[2] == 0 {
		t.Errorf("the sweep drew %v", counts)
	}
}

// Without a plot, as a caller registering a series on its own may pass, every
// item is registered.
func TestHitAreas_WithoutAPlot(t *testing.T) {
	cs := coord.NewCartesian2D(axis.NewScale(axis.Config{Type: axis.TypeValue}), axis.NewScale(axis.Config{Type: axis.TypeValue}))
	cs.SetBounds(coord.Rect{X: 100, Y: 100, W: 10, H: 10})
	for name, s := range hitSeries() {
		var hits hitCollector
		s.(series.HitRegistrar).RegisterHitAreas(&hits, 0, cs, coord.Rect{})
		if n := len(hits.points) + len(hits.bars); n != hitItems {
			t.Errorf("%s: %d hit areas, want %d", name, n, hitItems)
		}
	}
}
