package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

var bottomRoomTimes = []string{"9:30", "9:35", "9:40", "9:45", "9:50"}

// bottomRoomChart is a line chart with time labels on its X axis and a
// grid with only bottom px below the plot, as the gallery's
// "Price (Multi-Pane)" chart has 10 (#1765).
func bottomRoomChart(t *testing.T, bottom float32, legend bool, x axis.Config) *Chart {
	t.Helper()
	x.Type, x.Data = axis.TypeCategory, bottomRoomTimes
	opt := Option{
		Grid:  &Grid{Left: 50, Right: 20, Top: 50, Bottom: bottom},
		XAxis: []axis.Config{x},
		YAxis: []axis.Config{{Type: axis.TypeValue, SplitCount: 4}},
		Series: []series.Series{
			&series.LineSeries{SeriesName: "AAPL", Data: []float64{52, 58, 55, 62, 68}},
		},
	}
	if legend {
		opt.Legend = &component.LegendConfig{}
	}
	c := New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(600, 300))
	test.WidgetRenderer(c).Refresh()
	return c
}

// lowestXText is the bottom edge of the lowest X axis text drawn: a time
// label or the axis name.
func lowestXText(t *testing.T, c *Chart, name string) float32 {
	t.Helper()
	low, found := float32(0), 0
	for _, o := range test.WidgetRenderer(c).Objects() {
		txt, ok := o.(*canvas.Text)
		if !ok || !txt.Visible() {
			continue
		}
		for _, s := range append([]string{name}, bottomRoomTimes...) {
			if s != "" && txt.Text() == s {
				low = max(low, txt.Position().Y+txt.Size().Height)
				found++
			}
		}
	}
	if found == 0 {
		t.Fatal("no X axis text drawn")
	}
	return low
}

// The X axis's labels stay clear of the legend below them, and inside the
// chart, however little room the grid leaves under the plot. With a grid
// Bottom of 10 the legend was drawn over the first label (#1765).
func TestXAxisLabelsClearTheLegend(t *testing.T) {
	test.NewTempApp(t)
	for _, tc := range []struct {
		name   string
		bottom float32
		x      axis.Config
	}{
		{"small grid", 10, axis.Config{}},
		{"no grid", 0, axis.Config{}},
		{"small grid, named axis", 10, axis.Config{Name: "Time"}},
		{"default grid", DefaultGrid().Bottom, axis.Config{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := bottomRoomChart(t, tc.bottom, true, tc.x)
			labels := lowestXText(t, c, tc.x.Name)
			c.mu.RLock()
			legend := c.renderSnap.legendLayout
			c.mu.RUnlock()
			if legend == nil || len(legend.Items) == 0 {
				t.Fatal("no legend laid out")
			}
			if top := legend.Items[0].Rect.Y; labels > top {
				t.Errorf("the X axis text reaches y=%.1f, below the legend's top at y=%.1f", labels, top)
			}
		})
	}
}

// Without a legend, the labels stay inside the chart.
func TestXAxisLabelsStayInsideTheChart(t *testing.T) {
	test.NewTempApp(t)
	for _, bottom := range []float32{0, 10} {
		c := bottomRoomChart(t, bottom, false, axis.Config{})
		if low, h := lowestXText(t, c, ""), c.Size().Height; low > h {
			t.Errorf("grid Bottom %.0f: the X axis labels reach y=%.1f, past the chart's bottom at %.1f", bottom, low, h)
		}
	}
}

// Room is made only for text that is drawn: an axis with its labels hidden
// and no name takes none, and under a default grid, which has always had
// room for the labels, the plot keeps its height.
func TestXAxisRoomOnlyForDrawnText(t *testing.T) {
	test.NewTempApp(t)
	plotH := func(bottom float32, x axis.Config) float32 {
		c := bottomRoomChart(t, bottom, true, x)
		c.mu.RLock()
		defer c.mu.RUnlock()
		return c.renderSnap.plotRect.H
	}
	hidden := axis.Config{Hide: axis.Parts{Labels: true}}
	if shown, none := plotH(10, axis.Config{}), plotH(10, hidden); shown >= none {
		t.Errorf("grid Bottom 10: plot height %.1f with labels, not less than %.1f with them hidden", shown, none)
	}
	def := DefaultGrid().Bottom
	if shown, none := plotH(def, axis.Config{}), plotH(def, hidden); shown != none {
		t.Errorf("default grid: plot height %.1f with labels, %.1f with them hidden", shown, none)
	}
}
