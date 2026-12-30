package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// A click that drills into a point names the level by the point's category,
// not by its series, whichever axis has the categories (#2017).
func TestChart_DrillLabelIsTheCategory(t *testing.T) {
	quarters := axis.Config{Type: axis.TypeCategory, Data: []string{"Q1", "Q2", "Q3"}}
	value := axis.DefaultConfig(axis.TypeValue)
	data := []float64{3, 5, 4}
	bars := &series.BarSeries{SeriesName: "Revenue", Data: data}
	for name, tc := range map[string]struct {
		x, y []axis.Config
		s    series.Series
		at   [2]float64 // where to click, in data coordinates
		yIdx int
		want string
	}{
		"vertical bars":   {[]axis.Config{quarters}, []axis.Config{value}, bars, [2]float64{1, 2.5}, 0, "Q2"},
		"horizontal bars": {[]axis.Config{value}, []axis.Config{quarters}, bars, [2]float64{2.5, 1}, 0, "Q2"},
		"horizontal bars on the second Y axis": {
			[]axis.Config{value},
			[]axis.Config{value, quarters},
			&series.BarSeries{SeriesName: "Revenue", Data: data, YAxisIndex: 1},
			[2]float64{2.5, 1},
			1, "Q2",
		},
		"a line": {
			[]axis.Config{quarters},
			[]axis.Config{value},
			&series.LineSeries{SeriesName: "Revenue", Data: data},
			[2]float64{1, 5},
			0, "Q2",
		},
		"a candlestick, which has a label of its own": {
			[]axis.Config{quarters},
			[]axis.Config{value},
			&series.CandlestickSeries{SeriesName: "Price", Data: []series.CandlestickData{
				{Open: 1, High: 6, Low: 1, Close: 5}, {Open: 1, High: 6, Low: 1, Close: 5}, {Open: 1, High: 6, Low: 1, Close: 5},
			}},
			[2]float64{1, 5},
			0, "Q2",
		},
		"no names":       {[]axis.Config{{Type: axis.TypeCategory}}, []axis.Config{value}, bars, [2]float64{1, 2.5}, 0, "Revenue"},
		"too few names":  {[]axis.Config{{Type: axis.TypeCategory, Data: []string{"Q1"}}}, []axis.Config{value}, bars, [2]float64{1, 2.5}, 0, "Revenue"},
		"no axis config": {nil, nil, bars, [2]float64{1, 2.5}, 0, "Revenue"},
		"a scatter, whose points are in no category": {
			[]axis.Config{value},
			[]axis.Config{value},
			&series.ScatterSeries{SeriesName: "Points", Data: []float64{1, 1, 2, 2, 3, 3}},
			[2]float64{2, 2},
			0, "Points",
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			c := New(Option{XAxis: tc.x, YAxis: tc.y, Series: []series.Series{tc.s}, Drilldown: &DrilldownConfig{
				DataProvider: func(interact.HitResult, []string) *Option { return &Option{Series: []series.Series{bars}} },
			}})
			w := test.NewTempWindow(t, c)
			w.Resize(geo.NewSize(400, 300))
			test.TempWidgetRenderer(t, c).Refresh()

			c.Tapped(&event.PointEvent{Position: c.renderSnap.coordSystems[tc.yIdx].DataToPixel(tc.at[0], tc.at[1])})
			if path := c.DrillPath(); len(path) != 1 || path[0] != tc.want {
				t.Errorf("the breadcrumb is %q, want %q", path, tc.want)
			}
		})
	}
}
