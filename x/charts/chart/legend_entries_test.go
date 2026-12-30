package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// tapLegend taps the legend item named name.
func tapLegend(t *testing.T, c *Chart, r *chartRenderer, name string) {
	t.Helper()
	txt := findText(r.objects, name)
	if txt == nil {
		t.Fatalf("no legend item %q", name)
	}
	c.Tapped(&event.PointEvent{Position: txt.Position().AddXY(4, 4)})
	r.fullRebuild(geo.NewSize(400, 300))
}

func legendChart(t *testing.T, ss ...series.Series) (*Chart, *chartRenderer) {
	t.Helper()
	test.NewTempApp(t)
	c := New(Option{Series: ss})
	c.Resize(geo.NewSize(400, 300))
	r := c.CreateRenderer().(*chartRenderer)
	r.fullRebuild(geo.NewSize(400, 300))
	return c, r
}

func lines(objs []core.CanvasObject) (n int) {
	for _, o := range objs {
		if _, ok := o.(*canvas.Line); ok {
			n++
		}
	}
	return n
}

// A radar's DataNames are its legend, each hiding its own row; they were never
// read (#343).
func TestLegend_RadarDataNames(t *testing.T) {
	rs := &series.RadarSeries{
		SeriesName: "Skills",
		Indicators: []series.RadarIndicator{{Name: "a", Max: 100}, {Name: "b", Max: 100}, {Name: "c", Max: 100}},
		Data:       [][]float64{{80, 60, 70}, {20, 30, 40}},
		DataNames:  []string{"Warrior", "Mage", "no data"},
	}
	c, r := legendChart(t, rs)
	if findText(r.objects, "Skills") != nil || findText(r.objects, "no data") != nil {
		t.Error("the legend lists the series, or a name without data, beside its rows")
	}
	var events []interact.LegendToggleEvent
	c.events.On(interact.EventLegendToggle, func(e any) { events = append(events, e.(interact.LegendToggleEvent)) })

	before := lines(r.objects)
	tapLegend(t, c, r, "Mage")
	if got := before - lines(r.objects); got != 3 {
		t.Errorf("hiding one row took %d lines away, want its 3 sides", got)
	}
	if len(rs.Data[1]) != 3 {
		t.Error("hiding a row changed the app's data")
	}
	if len(events) != 1 || events[0].SeriesIndex != 0 || events[0].SeriesName != "Mage" || events[0].Visible {
		t.Errorf("events %+v, want Mage of series 0 hidden", events)
	}
	tapLegend(t, c, r, "Mage")
	if lines(r.objects) != before {
		t.Error("showing the row again did not bring it back")
	}
}

// A legend item toggles the series it names: one without a name has no item,
// and shifted the ones after it (#343).
func TestLegend_ItemAfterAnUnnamedSeries(t *testing.T) {
	c, r := legendChart(t,
		&series.LineSeries{Data: []float64{1, 2}},
		&series.LineSeries{SeriesName: "named", Data: []float64{2, 1}})
	tapLegend(t, c, r, "named")
	if c.IsSeriesVisible("named") || !c.IsSeriesVisible("") {
		t.Errorf("after tapping named: named visible=%v, unnamed visible=%v", c.IsSeriesVisible("named"), c.IsSeriesVisible(""))
	}
}

// The legend hides a series that lays itself out, a gauge here. It only dimmed
// its own item.
func TestLegend_HidesSelfLayoutSeries(t *testing.T) {
	c, r := legendChart(t,
		&series.GaugeSeries{SeriesName: "speed", Min: 0, Max: 100, Value: 73},
		&series.GaugeSeries{SeriesName: "rpm", Min: 0, Max: 100, Value: 41})
	before := len(r.objects)
	tapLegend(t, c, r, "rpm")
	if len(r.objects) >= before {
		t.Errorf("hiding a gauge left %d of %d objects", len(r.objects), before)
	}
}

// A hidden pie is not hit either.
func TestLegend_HiddenPieIsNotHit(t *testing.T) {
	c, r := legendChart(t,
		&series.PieSeries{SeriesName: "pie", Data: []series.PieDataItem{{Name: "a", Value: 1}, {Name: "b", Value: 2}}},
		&series.LineSeries{SeriesName: "line", Data: []float64{1, 2}})
	p := c.renderSnap.plotRect
	// Off the pie's middle, clear of the line's points.
	at := geo.NewPos(p.X+p.W/2+20, p.Y+p.H/2+10)
	if h := c.renderSnap.hitTester.FindNearest(at, 1); h == nil || h.SeriesName != "pie" {
		t.Fatalf("hovering the pie hit %+v", h)
	}
	tapLegend(t, c, r, "pie")
	if h := c.renderSnap.hitTester.FindNearest(at, 1); h != nil {
		t.Errorf("hovering where the hidden pie was hit %+v", h)
	}
}
