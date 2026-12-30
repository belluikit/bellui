package chart

import (
	"image/color"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

type candle = series.CandlestickData

func candles() []candle {
	return []candle{{Open: 10, High: 15, Low: 8, Close: 12}, {Open: 12, High: 18, Low: 11, Close: 16}, {Open: 16, High: 17, Low: 9, Close: 10}}
}

func liveOption(ss ...series.Series) Option {
	zoom := interact.DefaultZoomConfig()
	xType := axis.TypeCategory
	if _, ok := ss[0].(*series.ScatterSeries); ok {
		xType = axis.TypeValue
	}
	return Option{
		XAxis:    []axis.Config{axis.DefaultConfig(xType)},
		YAxis:    []axis.Config{axis.DefaultConfig(axis.TypeValue)},
		Legend:   &component.LegendConfig{},
		Tooltip:  &component.TooltipConfig{Trigger: component.TooltipTriggerItem},
		DataZoom: &zoom,
		Series:   ss,
	}
}

// liveChart shows a chart of ss in a window; frame draws its next frame.
func liveChart(t *testing.T, ss ...series.Series) (c *Chart, frame func()) {
	t.Helper()
	c = New(liveOption(ss...))
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(500, 400))
	frame = func() { test.Frame(w.Canvas()) }
	frame()
	return c, frame
}

func picture(c *Chart) string { return test.RenderObjectToMarkup(c) }

// An updated chart looks as one made with the new values, whatever point it is.
func TestUpdate_DrawsTheNewValues(t *testing.T) {
	last := candle{Open: 16, High: 40, Low: 9, Close: 38}
	first := candle{Open: 10, High: 11, Low: 2, Close: 3}
	cs := candles()
	for name, tc := range map[string]struct {
		before, after series.Series
		update        func(*Chart) bool
	}{
		"last of a line": {
			&series.LineSeries{SeriesName: "s", Data: []float64{1, 2, 3}},
			&series.LineSeries{SeriesName: "s", Data: []float64{1, 2, 30}},
			func(c *Chart) bool { return c.UpdateData(0, 2, 30) },
		},
		"first two of a line": {
			&series.LineSeries{SeriesName: "s", Data: []float64{1, 2, 3}},
			&series.LineSeries{SeriesName: "s", Data: []float64{7, 9, 3}},
			func(c *Chart) bool { return c.UpdateData(0, 0, 7, 9) },
		},
		"middle bar": {
			&series.BarSeries{SeriesName: "s", Data: []float64{1, 2, 3}},
			&series.BarSeries{SeriesName: "s", Data: []float64{1, -8, 3}},
			func(c *Chart) bool { return c.UpdateData(0, 1, -8) },
		},
		"last point of a scatter": {
			&series.ScatterSeries{SeriesName: "s", Data: []float64{1, 2, 3, 4, 5, 6}},
			&series.ScatterSeries{SeriesName: "s", Data: []float64{1, 2, 3, 4, 9, 20}},
			func(c *Chart) bool { return c.UpdateData(0, 2, 9, 20) },
		},
		"last candle": {
			&series.CandlestickSeries{SeriesName: "s", Data: candles()},
			&series.CandlestickSeries{SeriesName: "s", Data: []candle{cs[0], cs[1], last}},
			func(c *Chart) bool { return c.UpdateCandlestick(0, 2, last) },
		},
		"earlier candle": {
			&series.CandlestickSeries{SeriesName: "s", Data: candles()},
			&series.CandlestickSeries{SeriesName: "s", Data: []candle{first, cs[1], cs[2]}},
			func(c *Chart) bool { return c.UpdateCandlestick(0, 0, first) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			c, frame := liveChart(t, tc.before)
			want, _ := liveChart(t, tc.after)
			before := picture(c)
			assert.NotEqual(t, picture(want), before)

			assert.True(t, tc.update(c))
			frame()
			assert.Equal(t, picture(want), picture(c))
		})
	}
}

// What isn't there is not updated, and the rest stays as it is.
func TestUpdate_OutsideTheData(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t,
		&series.LineSeries{SeriesName: "line", Data: []float64{1, 2, 3}},
		&series.CandlestickSeries{SeriesName: "candles", Data: candles()},
		&series.ScatterSeries{SeriesName: "scatter", Data: []float64{1, 2, 3, 4}},
		&series.PictorialSeries{SeriesName: "other", Data: []float64{1, 2}},
	)
	before, data := picture(c), c.Option().Series
	const huge = int(^uint(0) >> 1)
	for name, updated := range map[string]bool{
		"no such series":             c.UpdateData(4, 0, 9),
		"series -1":                  c.UpdateData(-1, 0, 9),
		"point -1":                   c.UpdateData(0, -1, 9),
		"one behind the last":        c.UpdateData(0, 3, 9),
		"the last and one behind it": c.UpdateData(0, 2, 9, 9),
		"more values than points":    c.UpdateData(0, 0, 9, 9, 9, 9),
		"no values":                  c.UpdateData(0, 0),
		"values for candles":         c.UpdateData(1, 0, 9),
		"a series without updates":   c.UpdateData(3, 0, 9),
		"half a scatter point":       c.UpdateData(2, 0, 9),
		"scatter point -1":           c.UpdateData(2, -1, 9, 9),
		"behind the scatter points":  c.UpdateData(2, 2, 9, 9),
		"a huge scatter index":       c.UpdateData(2, huge/2+2, 9, 9),
		"a candle for a line":        c.UpdateCandlestick(0, 0, candle{}),
		"candle -1":                  c.UpdateCandlestick(1, -1, candle{}),
		"behind the last candle":     c.UpdateCandlestick(1, 3, candle{}),
		"candles of no such series":  c.UpdateCandlestick(9, 0, candle{}),
	} {
		assert.False(t, updated, name)
	}
	frame()
	assert.Equal(t, data, c.Option().Series)
	assert.Equal(t, before, picture(c))
}

// The window the user zoomed to, the axis in it and a series they hid stay.
func TestUpdate_KeepsZoomAndLegend(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t,
		&series.LineSeries{SeriesName: "a", Data: []float64{1, 2, 3, 4, 5, 6}},
		&series.LineSeries{SeriesName: "b", Data: []float64{1, 1, 1, 1, 1, 1}},
	)
	c.mu.Lock()
	c.legendToggles["b"] = true
	c.mu.Unlock()
	window := interact.DataWindow{Start: 0.2, End: 0.6}
	c.UpdateData(0, 0, 0.5) // the axis is worked out anew, and then kept
	frame()
	c.SetZoomWindow(window)
	frame()
	axisBefore := c.rangeCache.yRanges[0]

	assert.True(t, c.UpdateData(0, 5, 500))
	frame()
	assert.Equal(t, window, c.ZoomWindow())
	assert.Equal(t, axisBefore, c.rangeCache.yRanges[0], "the axis moved under a user who has zoomed in")
	assert.False(t, c.IsSeriesVisible("b"))

	c.resetZoom()
	frame()
	assert.Equal(t, 500.0, c.rangeCache.yRanges[0].max, "after the reset the axis reaches the new value")
}

// Data that was appended while the user had zoomed in is on the axes once they
// reset the zoom, with no further append.
func TestResetZoom_ShowsWhatWasAppended(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t, &series.LineSeries{SeriesName: "a", Data: []float64{1, 2, 3, 4, 5}})
	c.SetZoomWindow(interact.DataWindow{Start: 0.2, End: 0.6})
	frame()
	c.AppendData(0, 500)
	frame()
	assert.Equal(t, 5.0, c.rangeCache.yRanges[0].max)

	c.resetZoom()
	frame()
	assert.Equal(t, 500.0, c.rangeCache.yRanges[0].max)
	assert.Equal(t, 5.0, c.rangeCache.xMax)
}

func TestUpdate_FollowsLatest(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t, &series.CandlestickSeries{SeriesName: "a", Data: slices.Concat(candles(), candles())})
	c.SetZoomWindow(interact.DataWindow{Start: 0.5, End: 1})
	c.SetFollowLatest(true)
	frame()

	assert.True(t, c.UpdateCandlestick(0, 5, candle{Open: 16, High: 90, Low: 9, Close: 80}))
	frame()
	assert.Equal(t, interact.DataWindow{Start: 0.5, End: 1}, c.ZoomWindow())
	assert.Equal(t, 90.0, c.rangeCache.yRanges[0].max, "the axis takes in a live price above it")

	c.AppendCandlestick(0, candles()...)
	assert.True(t, c.zoomState.FollowLatest, "an update turned following off")
	assert.Equal(t, 1.0, c.ZoomWindow().End)
}

// The app's own slice is not written to, nor one a renderer may be reading.
func TestUpdate_CopiesTheData(t *testing.T) {
	test.NewTempApp(t)
	mine := []float64{1, 2, 3}
	c, frame := liveChart(t, &series.LineSeries{SeriesName: "a", Data: mine})
	c.UpdateData(0, 0, 9)
	assert.Equal(t, []float64{1, 2, 3}, mine)

	frame()
	drawn := c.renderer.drawn[0].(*series.LineSeries).Data
	c.UpdateData(0, 1, 9)
	c.UpdateData(0, 2, 9)
	assert.Equal(t, []float64{9, 2, 3}, drawn)
	assert.Equal(t, []float64{9, 9, 9}, c.Option().Series[0].(*series.LineSeries).Data)

	// Between two frames only the first update copies.
	line := c.option.Series[0].(*series.LineSeries)
	own := &line.Data[0]
	c.UpdateData(0, 0, 8)
	assert.Same(t, own, &line.Data[0])

	// Data the app sets is its own again.
	line = &series.LineSeries{SeriesName: "a", Data: []float64{1, 2}}
	c.SetOption(liveOption(line))
	c.UpdateData(0, 0, 5)
	line.Data = mine
	c.SetOption(liveOption(line))
	c.UpdateData(0, 0, 5)
	assert.Equal(t, []float64{1, 2, 3}, mine)
}

func TestUpdate_SameValuesDrawNothing(t *testing.T) {
	test.NewTempApp(t)
	c, _ := liveChart(t, &series.LineSeries{SeriesName: "a", Data: []float64{1, 2}})
	assert.True(t, c.UpdateData(0, 0, 1, 2), "the values are there")
	assert.Zero(t, c.pendingDirty)
	assert.True(t, c.UpdateData(0, 0, 1, 3))
	assert.NotZero(t, c.pendingDirty)
}

// A tooltip on the candle that is still open shows its price as it changes.
func TestUpdate_TooltipShowsTheNewValue(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t, &series.CandlestickSeries{SeriesName: "a", Data: candles()})
	at, ok := c.renderSnap.hitTester.Locate(0, 2)
	assert.True(t, ok)
	c.handleHover(at.PixelPos)
	frame()
	assert.Equal(t, 10.0, c.tooltipState.Hits[0].Value.Y)
	old := c.tooltipState.Hits

	c.UpdateCandlestick(0, 2, candle{Open: 16, High: 40, Low: 9, Close: 33})
	frame()
	hit, _ := c.renderSnap.hitTester.Locate(0, 2)
	assert.Equal(t, 33.0, c.tooltipState.Hits[0].Value.Y)
	assert.Equal(t, hit.PixelPos, c.tooltipState.Hits[0].PixelPos)
	old[0].Distance = 7
	assert.Equal(t, float32(7), updatedHits(c.renderSnap.hitTester, old)[0].Distance)
	assert.False(t, c.dataUpdated)
	assert.Equal(t, 10.0, old[0].Value.Y, "hits that were handed out are left alone")
	assert.Contains(t, picture(c), "C:33")

	// Out of view it keeps what it shows.
	c.SetZoomWindow(interact.DataWindow{Start: 0, End: 0.3})
	c.UpdateCandlestick(0, 2, candle{Open: 16, High: 40, Low: 9, Close: 34})
	frame()
	assert.Equal(t, 33.0, c.tooltipState.Hits[0].Value.Y)
}

// Values may come from any goroutine while the chart is drawn. The race
// detector fails this when the renderer reads data that is being changed.
func TestLiveData_WhileDrawing(t *testing.T) {
	test.NewTempApp(t)
	c, frame := liveChart(t,
		&series.LineSeries{SeriesName: "line", Data: make([]float64, 500)},
		&series.BarSeries{SeriesName: "bars", Data: make([]float64, 500)},
		&series.ScatterSeries{SeriesName: "points", Data: make([]float64, 500)},
		&series.CandlestickSeries{SeriesName: "candles", Data: make([]candle, 500)},
	)
	done := make(chan struct{})
	const feeds, rounds = 8, 20
	for range feeds {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := range rounds {
				v := float64(i + 1)
				c.UpdateData(0, i, v)
				c.UpdateData(1, i, v)
				c.UpdateData(2, i, v, v)
				c.UpdateCandlestick(3, i, candle{High: v})
				c.AppendData(0, v)
				c.AppendCandlestick(3, candle{High: v})
				time.Sleep(time.Millisecond)
			}
		}()
	}
	for left := feeds; left > 0; {
		c.refreshDirty(dirtyFull)
		frame()
		select {
		case <-done:
			left--
		default:
		}
	}
	frame()
	assert.Len(t, c.Option().Series[0].(*series.LineSeries).Data, 500+feeds*rounds)
	assert.Equal(t, 500.0+feeds*rounds-1, c.rangeCache.xMax, "the last append is on the axis")
}

// The renderer keeps what it drew while the chart's series grow.
func TestSeriesToDraw_IsASnapshot(t *testing.T) {
	test.NewTempApp(t)
	c, _ := liveChart(t,
		&series.LineSeries{SeriesName: "line", Data: []float64{1, 2}},
		&series.BarSeries{SeriesName: "bars", Data: []float64{1, 2}},
		&series.ScatterSeries{SeriesName: "points", Data: []float64{1, 2}},
		&series.CandlestickSeries{SeriesName: "candles", Data: candles()},
	)
	drawn := c.renderer.drawn
	for i := range 3 {
		c.AppendData(i, 3, 4)
	}
	c.AppendCandlestick(3, candles()...)
	assert.Len(t, drawn[0].(*series.LineSeries).Data, 2)
	assert.Len(t, drawn[1].(*series.BarSeries).Data, 2)
	assert.Len(t, drawn[2].(*series.ScatterSeries).Data, 2)
	assert.Len(t, drawn[3].(*series.CandlestickSeries).Data, 3)
}

// themeWithHook calls hook, once, the next time a colour is asked for.
type themeWithHook struct {
	bellui.Theme
	hook func()
}

func (th *themeWithHook) Color(n bellui.ThemeColorName, v bellui.ThemeVariant) color.Color {
	if f := th.hook; f != nil {
		th.hook = nil
		f()
	}
	return th.Theme.Color(n, v)
}

// A value that comes while the chart is being drawn is on the axis in the next
// draw. The theme has another goroutine send it at that point.
func TestAppendData_DuringADraw(t *testing.T) {
	test.NewTempApp(t)
	th := &themeWithHook{Theme: test.Theme()}
	bellui.CurrentApp().Settings().SetTheme(th)
	c, frame := liveChart(t, &series.LineSeries{SeriesName: "a", Data: []float64{1, 2}})

	during := false
	c.UpdateData(0, 0, 1.5)
	th.hook = func() {
		during = c.renderer.rebuilding
		go c.AppendData(0, 70)
		// Not a wait: the redraw it asks for would then run inside this one.
		for len(c.Option().Series[0].(*series.LineSeries).Data) == 2 {
			runtime.Gosched()
		}
	}
	frame()
	assert.True(t, during, "the value did not come during a draw")
	frame()
	assert.Equal(t, 70.0, c.rangeCache.yRanges[0].max)
}
