package chart

import (
	"slices"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// AppendData appends float64 values to the series at the given index.
// This is more efficient than SetOption for incremental data updates because
// it modifies the series data in-place, preserves legend toggles, and avoids
// copying the entire Option. The series must implement series.DataAppender
// (LineSeries, BarSeries, ScatterSeries all do).
// Safe to call from any goroutine.
func (c *Chart) AppendData(seriesIndex int, values ...float64) {
	c.changeData(seriesIndex, func(s series.Series) (ok, redraw bool) {
		appender, ok := s.(series.DataAppender)
		if ok {
			appender.AppendValues(values...)
		}
		return ok, ok
	})
}

// AppendCandlestick appends candlestick data to the CandlestickSeries at the given index.
// Safe to call from any goroutine.
func (c *Chart) AppendCandlestick(seriesIndex int, candles ...series.CandlestickData) {
	c.changeData(seriesIndex, func(s series.Series) (ok, redraw bool) {
		cs, ok := s.(*series.CandlestickSeries)
		if ok {
			cs.AppendCandles(candles...)
		}
		return ok, ok
	})
}

// UpdateData replaces the values of a line, bar or scatter series from
// dataIndex on: the last one, which a live feed changes until the next one
// starts, or an earlier one that is corrected. Like AppendData it keeps the
// zoom, the legend toggles and FollowLatest.
//
// A line and a bar series take one value for each point. A scatter series
// takes an x and a y for each, and dataIndex counts its points.
//
// It reports whether the values were replaced. Nothing changes when the series
// is of another type, when one of the points isn't there (AppendData adds
// points), or when a scatter series gets half a point.
//
// The slice the app made the series with keeps its values: the chart changes a
// copy. Safe to call from any goroutine.
func (c *Chart) UpdateData(seriesIndex, dataIndex int, values ...float64) bool {
	return c.changeData(seriesIndex, func(s series.Series) (ok, redraw bool) {
		switch s := s.(type) {
		case *series.LineSeries:
			return replaceData(c, s, &s.Data, dataIndex, values)
		case *series.BarSeries:
			return replaceData(c, s, &s.Data, dataIndex, values)
		case *series.ScatterSeries:
			if len(values)%2 != 0 {
				return false, false
			}
			return replaceData(c, s, &s.Data, 2*dataIndex, values)
		}
		return false, false
	})
}

// UpdateCandlestick replaces the candles of a CandlestickSeries from dataIndex
// on, as UpdateData does the values of the other series: the candle that is
// still open, or an earlier one. It reports whether they were replaced; nothing
// changes when one of them isn't there. Safe to call from any goroutine.
func (c *Chart) UpdateCandlestick(seriesIndex, dataIndex int, candles ...series.CandlestickData) bool {
	return c.changeData(seriesIndex, func(s series.Series) (ok, redraw bool) {
		cs, ok := s.(*series.CandlestickSeries)
		if !ok {
			return false, false
		}
		return replaceData(c, cs, &cs.Data, dataIndex, candles)
	})
}

// changeData runs change on a series, with the lock held, and has the chart
// drawn again when change asks for it. It returns change's ok, and false when
// there is no such series.
func (c *Chart) changeData(seriesIndex int, change func(series.Series) (ok, redraw bool)) bool {
	c.mu.Lock()
	if seriesIndex < 0 || seriesIndex >= len(c.option.Series) {
		c.mu.Unlock()
		return false
	}
	ok, redraw := change(c.option.Series[seriesIndex])
	if !redraw {
		c.mu.Unlock()
		return ok
	}

	// When the user has zoomed away from the live edge (FollowLatest off),
	// preserve the current axis range so the view stays exactly where the
	// user put it. New data beyond the old range is clipped until the user
	// zooms/pans. This matches TradingView behavior.
	if c.zoomState == nil || !c.zoomState.IsZoomed() || c.zoomState.FollowLatest {
		c.rangeDirty = true
	}
	if c.zoomState != nil && c.zoomState.FollowLatest {
		c.zoomState.SnapToLatest()
	}
	c.pendingDirty |= dirtyFull
	c.mu.Unlock()
	// A widget is redrawn from the main goroutine only.
	bellui.Do(c.Refresh)
	return ok
}

// replaceData puts values into the data of s from index at on. ok is false
// when they don't all have a place there, and redraw when they are what is
// there already. The caller holds c.mu.
//
// Only a slice the chart made itself is written to. The one in data may be the
// app's, or be read by a renderer that is drawing it on another goroutine.
func replaceData[T comparable](c *Chart, s series.Series, data *[]T, at int, values []T) (ok, redraw bool) {
	if len(values) == 0 || at < 0 || at > len(*data)-len(values) {
		return false, false
	}
	if slices.Equal((*data)[at:at+len(values)], values) {
		return true, false
	}
	if !c.ownData[s] {
		*data = slices.Clone(*data)
		if c.ownData == nil {
			c.ownData = make(map[series.Series]bool)
		}
		c.ownData[s] = true
	}
	copy((*data)[at:], values)
	c.dataUpdated = true
	return true, true
}

// seriesToDraw is the series as they are now, for a renderer to read without
// the lock while AppendData and UpdateData go on: those they change are copied,
// without their data. An append writes behind what the copy sees, and the next
// update of each series makes a new slice. The caller holds c.mu for writing.
func (c *Chart) seriesToDraw() []series.Series {
	clear(c.ownData)
	list := slices.Clone(c.option.Series)
	for i, s := range list {
		switch s := s.(type) {
		case *series.LineSeries:
			cp := *s
			list[i] = &cp
		case *series.BarSeries:
			cp := *s
			list[i] = &cp
		case *series.ScatterSeries:
			cp := *s
			list[i] = &cp
		case *series.CandlestickSeries:
			cp := *s
			list[i] = &cp
		}
	}
	return list
}

// updateHits gives the tooltip's hits the values and places that ht has for
// them, and returns them.
func (c *Chart) updateHits(ht *interact.HitTester) []interact.HitResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tooltipState.Hits = updatedHits(ht, c.tooltipState.Hits)
	return c.tooltipState.Hits
}

// updatedHits is hits with the values and places that ht has for them now. One
// that is no longer in view stays as it was.
func updatedHits(ht *interact.HitTester, hits []interact.HitResult) []interact.HitResult {
	hits = slices.Clone(hits)
	for i, h := range hits {
		if now, ok := ht.Locate(h.SeriesIndex, h.DataIndex); ok {
			now.Distance = h.Distance
			hits[i] = now
		}
	}
	return hits
}
