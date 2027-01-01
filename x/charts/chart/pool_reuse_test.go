package chart

import (
	"fmt"
	"image/color"
	"math/rand"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// drawnAs says what o looks like, and not which object it is.
func drawnAs(o core.CanvasObject) string {
	at := fmt.Sprintf("%T %v %v %v ", o, o.Position(), o.Size(), o.Visible())
	switch v := o.(type) {
	case *canvas.Line:
		return at + fmt.Sprint(v.Position1(), v.Position2(), v.StrokeColor(), v.StrokeWidth())
	case *canvas.Rectangle:
		return at + fmt.Sprint(v.FillColor(), v.StrokeColor(), v.StrokeWidth(), v.CornerRadius())
	case *canvas.Circle:
		return at + fmt.Sprint(v.Position1(), v.Position2(), v.FillColor(), v.StrokeColor(), v.StrokeWidth())
	case *canvas.Polygon:
		return at + fmt.Sprint(v.Sides(), v.Angle(), v.FillColor(), v.StrokeColor(), v.StrokeWidth())
	case *canvas.Text:
		return at + fmt.Sprint(v.Text(), v.Color(), v.TextSize(), v.TextStyle(), v.Alignment())
	}
	return at
}

// pooledSeries makes one of each kind of series that takes its objects from the
// pool, with n of its items, all different for each seed.
func pooledSeries(kind string, n int, seed int64) series.Series {
	rnd := rand.New(rand.NewSource(seed))
	c := color.NRGBA{R: uint8(seed * 40), G: 90, B: 200, A: 255}
	values := func(n int) []float64 {
		out := make([]float64, n)
		for i := range out {
			out[i] = 5 + 90*rnd.Float64()
		}
		return out
	}
	switch kind {
	case "candlestick":
		s := &series.CandlestickSeries{UpColor: c}
		for _, v := range values(n) {
			s.Data = append(s.Data, series.CandlestickData{Open: v, Close: v + 20*rnd.Float64() - 10, High: v + 15, Low: v - 15})
		}
		return s
	case "boxplot":
		s := &series.BoxplotSeries{Color: c}
		for _, v := range values(n) {
			s.Data = append(s.Data, series.BoxplotData{Min: v - 9, Q1: v - 4, Median: v, Q3: v + 5, Max: v + 8})
		}
		return s
	case "bar":
		return &series.BarSeries{Data: values(n), BorderColor: c, BorderWidth: 2, CornerRadius: float32(seed)}
	case "line":
		return &series.LineSeries{Data: values(n), LineStyle: series.LineStyle{Color: c}}
	case "dashed line":
		return &series.LineSeries{Data: values(n), LineStyle: series.LineStyle{Color: c, Dash: []float32{6, 4}}}
	case "pictorial":
		return &series.PictorialSeries{Data: values(n), Color: c}
	case "pictorial circles":
		return &series.PictorialSeries{Data: values(n), Color: c, Symbol: series.SymbolCircle}
	case "effect scatter":
		return &series.EffectScatterSeries{Data: values(n), Color: c}
	case "gauge":
		return &series.GaugeSeries{SeriesName: fmt.Sprint("load ", seed), Value: values(1)[0], ShowValue: true}
	case "radar":
		s := &series.RadarSeries{Data: [][]float64{values(n), values(n)}}
		for i := range n {
			s.Indicators = append(s.Indicators, series.RadarIndicator{Name: fmt.Sprint(seed, "/", i), Max: 100})
		}
		return s
	case "parallel":
		s := &series.ParallelSeries{Data: [][]float64{values(n), values(n)}}
		for i := range n {
			s.Axes = append(s.Axes, series.ParallelAxis{Name: fmt.Sprint(seed, "/", i)})
		}
		return s
	case "graph":
		s := &series.GraphSeries{}
		for i, v := range values(n) {
			s.Nodes = append(s.Nodes, series.GraphNode{Name: fmt.Sprint(seed, "/", i), Value: v, Color: c})
			s.Edges = append(s.Edges, series.GraphEdge{Source: i, Target: 0, Value: v})
		}
		return s
	case "sankey":
		s := &series.SankeySeries{Nodes: []series.SankeyNode{{Name: "from"}}}
		for i, v := range values(n) {
			s.Nodes = append(s.Nodes, series.SankeyNode{Name: fmt.Sprint(seed, "/", i), Color: c})
			s.Links = append(s.Links, series.SankeyLink{Source: 0, Target: i + 1, Value: v})
		}
		return s
	case "heatmap":
		s := &series.HeatmapSeries{Rows: 2, Cols: n, Data: values(2 * n), YLabels: []string{"a", fmt.Sprint(seed)}}
		for i := range n {
			s.XLabels = append(s.XLabels, fmt.Sprint(seed, "/", i))
		}
		return s
	case "geo lines":
		s := &series.GeoLinesSeries{Color: c, MapZoom: 2, Curved: seed%2 == 0}
		for range n {
			s.Data = append(s.Data, series.GeoLine{From: [2]float64{-50 * rnd.Float64(), 10}, To: [2]float64{40 * rnd.Float64(), 30}})
		}
		return s
	}
	panic(kind)
}

var pooledKinds = []string{
	"candlestick", "boxplot", "bar", "line", "dashed line", "pictorial", "pictorial circles", "effect scatter",
	"gauge", "radar", "parallel", "graph", "sankey", "heatmap", "geo lines",
}

func pooledOption(kind string, n int, seed int64) Option {
	cats := make([]string, n)
	for i := range cats {
		cats[i] = fmt.Sprint("c", i)
	}
	return Option{
		XAxis:    []axis.Config{{Type: axis.TypeCategory, Data: cats, Name: fmt.Sprint("x", seed)}},
		YAxis:    []axis.Config{{Type: axis.TypeValue, Name: "price"}},
		Series:   []series.Series{pooledSeries(kind, n, seed)},
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.05, MaxSpan: 1},
	}
}

func shownPooled(t *testing.T, opt Option) (c *Chart, draw func() []core.CanvasObject) {
	t.Helper()
	c = New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 400))
	return c, func() []core.CanvasObject {
		c.Refresh()
		test.Frame(w.Canvas())
		return test.WidgetRenderer(c).Objects()
	}
}

// A chart that draws other data with the objects it has looks as a new chart does:
// with more and with fewer items, and zoomed in and out again (#2234).
func TestPooledChart_LooksLikeANewOne(t *testing.T) {
	test.NewTempApp(t)
	full, part := interact.FullWindow(), interact.DataWindow{Start: 0.3, End: 0.7}
	for _, kind := range pooledKinds {
		t.Run(kind, func(t *testing.T) {
			used, draw := shownPooled(t, pooledOption(kind, 12, 1))
			draw()
			for i, step := range []struct {
				n    int
				zoom interact.DataWindow
			}{{20, full}, {20, part}, {7, part}, {7, full}, {15, full}} {
				opt := pooledOption(kind, step.n, int64(i+2))
				used.SetOption(opt)
				used.SetZoomWindow(step.zoom)
				fresh, drawFresh := shownPooled(t, pooledOption(kind, step.n, int64(i+2)))
				fresh.SetZoomWindow(step.zoom)

				got, want := draw(), drawFresh()
				if len(got) != len(want) {
					t.Fatalf("step %d: %d objects, a new chart has %d", i, len(got), len(want))
				}
				for j := range got {
					if g, w := drawnAs(got[j]), drawnAs(want[j]); g != w {
						t.Fatalf("step %d, object %d:\n got %s\nwant %s", i, j, g, w)
					}
				}
			}
		})
	}
}

// So does one that goes on to another kind of series, whose objects the last kind had.
func TestPooledChart_AnotherKindOfSeries(t *testing.T) {
	test.NewTempApp(t)
	used, draw := shownPooled(t, Option{})
	for round := range 2 {
		for i, kind := range pooledKinds {
			n := 20 - i - round
			used.SetOption(pooledOption(kind, n, 3))
			_, drawFresh := shownPooled(t, pooledOption(kind, n, 3))
			got, want := draw(), drawFresh()
			if len(got) != len(want) {
				t.Fatalf("%s: %d objects, a new chart has %d", kind, len(got), len(want))
			}
			for j := range got {
				if g, w := drawnAs(got[j]), drawnAs(want[j]); g != w {
					t.Errorf("%s, object %d:\n got %s\nwant %s", kind, j, g, w)
				}
			}
		}
	}
}

// Redrawing a live chart makes no new lines, rectangles, circles or texts for its
// data and axes (#2234). Its title, legend, buttons and tooltip are made anew: they
// are few, however much data there is, and the tooltip is drawn without the rest.
func TestPooledChart_MakesNoNewObjects(t *testing.T) {
	test.NewTempApp(t)
	for _, kind := range pooledKinds {
		t.Run(kind, func(t *testing.T) {
			c, draw := shownPooled(t, Option{})
			seen := map[core.CanvasObject]bool{}
			for i := range 40 {
				opt := pooledOption(kind, 12, int64(i%4+1)) // the same four over and over
				opt.DataZoom = nil
				c.SetOption(opt)
				for _, o := range draw() {
					switch o.(type) {
					case *canvas.Line, *canvas.Rectangle, *canvas.Circle, *canvas.Text, *canvas.Polygon:
						if i >= 4 && !seen[o] {
							t.Fatalf("redraw %d made a new one: %s", i, drawnAs(o))
						}
						seen[o] = true
					}
				}
			}
		})
	}
}
