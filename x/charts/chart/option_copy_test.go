package chart

import (
	"sync"
	"testing"

	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// Option can be read while other goroutines append, as AppendData's "safe from
// any goroutine" promises a live chart fed in the background. Option returned
// the chart's own series, so reading their data raced with the append. The
// race detector catches it (#1825).
func TestOption_ReadWhileAppending(t *testing.T) {
	test.NewTempApp(t)
	c := New(Option{
		XAxis: []axis.Config{axis.DefaultConfig(axis.TypeCategory)},
		YAxis: []axis.Config{axis.DefaultConfig(axis.TypeValue)},
		Series: []series.Series{
			&series.LineSeries{SeriesName: "line", Data: []float64{1}},
			&series.CandlestickSeries{SeriesName: "candles"},
		},
	})

	const appends = 500
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < appends; i++ {
			c.AppendData(0, float64(i))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < appends; i++ {
			c.AppendCandlestick(1, series.CandlestickData{Open: 1, Close: 2, Low: 0, High: 3})
		}
	}()

	var sum float64
	for i := 0; i < appends; i++ {
		opt := c.Option()
		for _, v := range opt.Series[0].(*series.LineSeries).Data {
			sum += v
		}
		for _, k := range opt.Series[1].(*series.CandlestickSeries).Data {
			sum += k.Close
		}
	}
	wg.Wait()
	_ = sum

	opt := c.Option()
	if n := len(opt.Series[0].(*series.LineSeries).Data); n != appends+1 {
		t.Errorf("line has %d points, want %d", n, appends+1)
	}
	if n := len(opt.Series[1].(*series.CandlestickSeries).Data); n != appends {
		t.Errorf("candlestick has %d candles, want %d", n, appends)
	}
}

// Option's series are copies: changing one changes the chart only through
// SetOption, and a series the chart never changes is the one it was given.
func TestOption_CopiesTheSeriesTheChartChanges(t *testing.T) {
	test.NewTempApp(t)
	line := &series.LineSeries{SeriesName: "line", Data: []float64{1, 2}}
	m := &series.MapSeries{SeriesName: "map", Zoom: 3}
	pie := &series.PieSeries{SeriesName: "pie"}
	c := New(Option{Series: []series.Series{line, m, pie}})

	opt := c.Option()
	got := opt.Series[0].(*series.LineSeries)
	if got == line {
		t.Fatal("Option returned the chart's own line series")
	}
	got.Data[0] = 99
	if line.Data[0] != 1 {
		t.Error("changing Option's copy changed the chart's data")
	}
	if opt.Series[1].(*series.MapSeries) == m {
		t.Error("Option returned the chart's own map series, which panning moves")
	}
	if opt.Series[2] != series.Series(pie) {
		t.Error("a series the chart never changes was copied")
	}
	if New(Option{}).Option().Series != nil {
		t.Error("a chart with no series returned a non-nil Series")
	}
}
