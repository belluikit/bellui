package chart

import (
	"math"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// rangesInView is what ZoomConfig.RescaleY scales each Y axis to: the values
// that the visible series draw between xLo and xHi, the plot's left and right
// edges. An axis with nothing to show there keeps full, its range over all the
// data. A series that lies along the X axis keeps all
// its categories in view.
func (r *chartRenderer) rangesInView(seriesList []series.Series, full []yRange, xScale axis.Scale, yScales []axis.Scale) []yRange {
	xLo, xHi := xScale.NormalizedToData(0), xScale.NormalizedToData(1)
	view := make([]yRange, len(full))
	for i := range view {
		view[i] = yRange{math.Inf(1), math.Inf(-1)}
	}
	stacks := make(map[string][]float64) // what each stack has so far
	for _, s := range seriesList {
		if !r.chart.IsSeriesVisible(s.Name()) {
			continue
		}
		yIdx := seriesYAxisIndex(s)
		if yIdx >= len(full) {
			yIdx = 0
		}
		if lies(s, xScale, yScales) {
			updateRange(&view[yIdx].min, &view[yIdx].max, full[yIdx].min)
			updateRange(&view[yIdx].min, &view[yIdx].max, full[yIdx].max)
			continue
		}
		var base []float64
		if st, ok := s.(series.Stackable); ok && st.StackGroup() != "" {
			base = stacks[st.StackGroup()]
			stacks[st.StackGroup()] = addToStack(append([]float64(nil), base...), st.StackData())
		}
		drawnInView(s, base, xLo, xHi, func(y float64) {
			updateRange(&view[yIdx].min, &view[yIdx].max, y) // a missing value, NaN, is neither
		})
	}
	for i := range view {
		if math.IsInf(view[i].min, 1) {
			view[i] = full[i]
		}
	}
	return view
}

// drawnInView calls add with the Y values that s draws between xLo and xHi, on
// top of base when it is stacked.
func drawnInView(s series.Series, base []float64, xLo, xHi float64, add func(y float64)) {
	baseAt := func(i int) float64 {
		if i < len(base) {
			return base[i]
		}
		return 0
	}
	// each calls f with the index of every shape at least partly in view. A
	// shape is at its index, and up to half a category wide to either side.
	each := func(n int, f func(i int)) {
		for i := max(0, int(math.Floor(xLo-0.5))+1); i < n && float64(i)-0.5 < xHi; i++ {
			f(i)
		}
	}
	switch s := s.(type) {
	case *series.LineSeries:
		lineInView(s, baseAt, xLo, xHi, add)
	case *series.BarSeries:
		each(len(s.Data), func(i int) {
			add(baseAt(i)) // where the bar starts: 0 when not stacked
			add(baseAt(i) + s.Data[i])
		})
	case *series.PictorialSeries:
		each(len(s.Data), func(i int) {
			add(0)
			add(s.Data[i])
		})
	case *series.CandlestickSeries:
		each(len(s.Data), func(i int) {
			add(s.Data[i].Low)
			add(s.Data[i].High)
		})
	case *series.BoxplotSeries:
		each(len(s.Data), func(i int) {
			add(s.Data[i].Min)
			add(s.Data[i].Max)
		})
	case *series.ScatterSeries:
		pointsInView(s.PointCount(), s.Point, xLo, xHi, add)
	case *series.EffectScatterSeries:
		pointsInView(s.PointCount(), s.Point, xLo, xHi, add)
	case series.DataRanger:
		if x0, x1, y0, y1 := s.DataRange(); x0 <= xHi && x1 >= xLo {
			add(y0)
			add(y1)
		}
	}
}

func pointsInView(n int, point func(int) (float64, float64), xLo, xHi float64, add func(float64)) {
	for i := range n {
		if x, y := point(i); x >= xLo && x <= xHi {
			add(y)
		}
	}
}

// lineInView adds a line's points in view, and where the line crosses the
// edges of the view on its way to the next point outside.
func lineInView(s *series.LineSeries, baseAt func(int) float64, xLo, xHi float64, add func(float64)) {
	n := len(s.Data)
	at := func(i int) float64 { return s.Data[i] + baseAt(i) }
	for i := max(0, int(math.Ceil(xLo))); i < n && float64(i) <= xHi; i++ {
		add(at(i))
	}
	for _, x := range [2]float64{xLo, xHi} {
		i := int(math.Floor(x))
		if i < 0 || i+1 >= n {
			continue
		}
		a, b, t := at(i), at(i+1), x-float64(i)
		switch {
		case t == 0: // on a point
		case s.Step == series.StepStart, s.Step == series.StepMiddle && t >= 0.5:
			add(b)
		case s.Step == series.StepEnd, s.Step == series.StepMiddle:
			add(a)
		default:
			add(a + (b-a)*t)
		}
	}
}

// withinBounds is view, unless a bound the axis sets for itself would then have
// no data on its side of the axis: the axis would be upside down, so it keeps
// that side of full.
func withinBounds(view, full yRange, cfg axis.Config) yRange {
	if cfg.Min != nil && view.max <= *cfg.Min {
		view.max = full.max
	}
	if cfg.Max != nil && view.min >= *cfg.Max {
		view.min = full.min
	}
	return view
}
