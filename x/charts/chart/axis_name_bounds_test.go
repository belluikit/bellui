package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// drawnSpan is where txt's glyphs fall horizontally: its box, less the room
// its alignment leaves beside the measured text.
func drawnSpan(txt *canvas.Text) (lo, hi float32) {
	w := bellui.MeasureText(txt.Text(), txt.TextSize(), txt.TextStyle()).Width
	x, box := txt.Position().X, txt.Size().Width
	switch txt.Alignment() {
	case bellui.TextAlignTrailing:
		return x + box - w, x + box
	case bellui.TextAlignCenter:
		return x + (box-w)/2, x + (box+w)/2
	default:
		return x, x + w
	}
}

// nameText is the drawn text s, failing the test when it was not drawn.
func nameText(t *testing.T, r *chartRenderer, s string) *canvas.Text {
	t.Helper()
	txt := findText(r.objects, s)
	require.NotNil(t, txt, "%q not drawn", s)
	return txt
}

// A Y axis name wider than the room beside its axis is drawn inside the
// chart. A left one ran past the chart's left edge and was clipped there:
// Player's "Caption: Before" showed as "ption: Before" (#1836).
func TestYAxisName_StaysInsideChart(t *testing.T) {
	test.NewTempApp(t)
	const (
		leftName  = "Caption: Before the long left axis"
		rightName = "Volume and MACD signal, right axis"
		short     = "Price"
		width     = 400
	)
	build := func(left, right string) *chartRenderer {
		c := New(Option{
			XAxis: []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c"}}},
			YAxis: []axis.Config{
				{Type: axis.TypeValue, Name: left},
				{Type: axis.TypeValue, Name: right},
			},
			Series: []series.Series{
				&series.BarSeries{SeriesName: "l", Data: []float64{1, 2, 3}},
				&series.LineSeries{SeriesName: "r", Data: []float64{3, 2, 1}, YAxisIndex: 1},
			},
		})
		c.Resize(geo.NewSize(width, 300))
		return test.TempWidgetRenderer(t, c).(*chartRenderer)
	}

	r := build(leftName, rightName)
	for _, name := range []string{leftName, rightName} {
		lo, hi := drawnSpan(nameText(t, r, name))
		assert.GreaterOrEqual(t, lo, float32(0), "%q starts left of the chart", name)
		assert.LessOrEqual(t, hi, float32(width), "%q ends right of the chart", name)
	}

	// A name that fits is where it always was: ending at the left axis,
	// starting at the right one.
	r = build(short, short+" ")
	plot := r.cachedPlotArea
	_, hi := drawnSpan(nameText(t, r, short))
	assert.InDelta(t, plot.X, hi, 0.5, "a short left name ends at the axis")
	lo, _ := drawnSpan(nameText(t, r, short+" "))
	assert.InDelta(t, plot.X+plot.W, lo, 0.5, "a short right name starts at the axis")
}
