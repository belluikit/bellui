package chart

import (
	"math"
	"strings"
	"testing"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// A series without values, every one missing or no data at all, leaves the axes
// as the other series have them (#1685). One of NaNs alone left its axis
// without ticks, and one without data pulled it to 0.
func TestRanges_SeriesWithoutValues(t *testing.T) {
	nan := math.NaN()
	ranges := func(t *testing.T, list ...series.Series) (x, y [2]float64, ticks int) {
		t.Helper()
		c, _ := barChart(t, Option{YAxis: []axis.Config{{Type: axis.TypeValue}}, Series: list})
		cs := c.renderSnap.coordSystems[0]
		x[0], x[1] = cs.XScale().Range()
		y[0], y[1] = cs.YScale().Range()
		return x, y, len(cs.YScale().Ticks())
	}
	data := &series.LineSeries{SeriesName: "data", Data: []float64{100, 101, 102}}
	wantX, wantY, wantTicks := ranges(t, data)
	if wantY[0] < 90 || wantTicks < 2 {
		t.Fatalf("the data alone has the Y axis %v with %d ticks", wantY, wantTicks)
	}
	for name, s := range map[string]series.Series{
		"missing line":      &series.LineSeries{SeriesName: "s", Data: []float64{nan, nan}},
		"missing stack":     &series.LineSeries{SeriesName: "s", Data: []float64{nan, nan}, Stack: "s"},
		"missing candles":   &series.CandlestickSeries{SeriesName: "s", Data: []series.CandlestickData{{Open: nan, High: nan, Low: nan, Close: nan}}},
		"missing boxes":     &series.BoxplotSeries{SeriesName: "s", Data: []series.BoxplotData{{Min: nan, Max: nan}}},
		"no line":           &series.LineSeries{SeriesName: "s"},
		"no bars":           &series.BarSeries{SeriesName: "s"},
		"no pictorial bars": &series.PictorialSeries{SeriesName: "s"},
		"no candles":        &series.CandlestickSeries{SeriesName: "s"},
		"no boxes":          &series.BoxplotSeries{SeriesName: "s"},
		"no scatter":        &series.ScatterSeries{SeriesName: "s"},
		"no effect scatter": &series.EffectScatterSeries{SeriesName: "s"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, list := range [][]series.Series{{data, s}, {s, data}} {
				if x, y, n := ranges(t, list...); x != wantX || y != wantY || n != wantTicks {
					t.Errorf("the axes are %v and %v with %d ticks, want %v and %v with %d", x, y, n, wantX, wantY, wantTicks)
				}
			}
			aloneY := [2]float64{0, 1}
			if strings.HasPrefix(name, "no ") {
				aloneY[0] = -1 // the range around a lone 0, as before
			}
			if x, y, n := ranges(t, s); y != aloneY || n < 2 || withoutData(s) && x != [2]float64{} {
				t.Errorf("alone, the axes are %v and %v with %d ticks, want the Y axis %v", x, y, n, aloneY)
			}
		})
	}
}
