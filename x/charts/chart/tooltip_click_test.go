package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// newTooltipBarChart is a bar chart with an item tooltip, shown in a window,
// and the position of its second bar. A mouse hovers a bar before it clicks
// it, and the hover opens the tooltip: every test here hovers first (#1931).
func newTooltipBarChart(t *testing.T, opt Option) (*Chart, geo.Position) {
	t.Helper()
	test.NewTempApp(t)
	opt.XAxis = []axis.Config{{Type: axis.TypeCategory, Data: []string{"Q1", "Q2", "Q3"}}}
	opt.YAxis = []axis.Config{axis.DefaultConfig(axis.TypeValue)}
	opt.Series = []series.Series{&series.BarSeries{SeriesName: "Revenue", Data: []float64{3, 5, 4}}}
	opt.Tooltip = &component.TooltipConfig{Trigger: component.TooltipTriggerItem}
	c := New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(400, 300))
	test.TempWidgetRenderer(t, c).Refresh()
	return c, c.renderSnap.coordSystems[0].DataToPixel(1, 2.5)
}

// hoverAndClick moves the mouse onto pos, checks the tooltip opened, and
// clicks.
func hoverAndClick(t *testing.T, c *Chart, pos geo.Position) {
	t.Helper()
	c.handleHover(pos)
	if !c.tooltipState.Visible || len(c.tooltipState.Hits) == 0 {
		t.Fatal("hovering the bar showed no tooltip")
	}
	c.Tapped(&event.PointEvent{Position: pos})
}

// One click on a bar of a chart with a drilldown drills into it, and the
// tooltip goes with the view it was about (#1931).
func TestChart_ClickWithTooltipDrills(t *testing.T) {
	child := Option{Series: []series.Series{&series.BarSeries{SeriesName: "child", Data: []float64{1, 2}}}}
	var asked []interact.HitResult
	c, bar := newTooltipBarChart(t, Option{Drilldown: &DrilldownConfig{
		DataProvider: func(hit interact.HitResult, _ []string) *Option {
			asked = append(asked, hit)
			return &child
		},
	}})

	hoverAndClick(t, c, bar)
	if len(asked) != 1 || asked[0].DataIndex != 1 {
		t.Fatalf("the drilldown was asked for %+v, want the second bar once", asked)
	}
	if got := len(c.DrillPath()); got != 1 {
		t.Fatalf("drill path has %d levels after one click, want 1", got)
	}
	if c.tooltipState.Visible || c.tooltipState.Pinned {
		t.Errorf("the tooltip is still up after the drill: visible=%v pinned=%v", c.tooltipState.Visible, c.tooltipState.Pinned)
	}
}

// A point with no level below it pins the tooltip, as on a chart without a
// drilldown, and a second click dismisses it.
func TestChart_ClickWithTooltipOnALeafPins(t *testing.T) {
	asked := 0
	c, bar := newTooltipBarChart(t, Option{Drilldown: &DrilldownConfig{
		DataProvider: func(interact.HitResult, []string) *Option { asked++; return nil },
	}})

	hoverAndClick(t, c, bar)
	if asked != 1 {
		t.Fatalf("the drilldown was asked %d times, want 1", asked)
	}
	if !c.tooltipState.Pinned {
		t.Fatal("a click on a leaf did not pin the tooltip")
	}
	c.Tapped(&event.PointEvent{Position: bar})
	if c.tooltipState.Pinned || c.tooltipState.Visible {
		t.Error("a second click on a leaf did not dismiss the pinned tooltip")
	}
}

// OnClick and the data point event fire on every click on a point, the one
// that pins the tooltip and the one that dismisses it (#1931).
func TestChart_ClickWithTooltipCallsOnClick(t *testing.T) {
	c, bar := newTooltipBarChart(t, Option{})
	var clicks []interact.HitResult
	c.SetOnClick(func(hit interact.HitResult) { clicks = append(clicks, hit) })
	var events []interact.DataPointEvent
	c.events.On(interact.EventClick, func(e interface{}) { events = append(events, e.(interact.DataPointEvent)) })

	hoverAndClick(t, c, bar)
	if len(clicks) != 1 || clicks[0].DataIndex != 1 {
		t.Fatalf("OnClick got %+v after the first click, want the second bar once", clicks)
	}
	if len(events) != 1 || events[0].DataIndex != 1 {
		t.Fatalf("data point events %+v after the first click, want the second bar once", events)
	}
	if !c.tooltipState.Pinned {
		t.Error("the first click did not pin the tooltip")
	}

	c.Tapped(&event.PointEvent{Position: bar})
	if len(clicks) != 2 || len(events) != 2 {
		t.Errorf("after the click that unpins: %d OnClick calls and %d events, want 2 of each", len(clicks), len(events))
	}
	if c.tooltipState.Pinned {
		t.Error("the second click did not dismiss the pinned tooltip")
	}
}

// A chart with neither a drilldown nor OnClick pins its tooltip on a click,
// as before (#1931).
func TestChart_ClickWithTooltipPins(t *testing.T) {
	c, bar := newTooltipBarChart(t, Option{})
	hoverAndClick(t, c, bar)
	if !c.tooltipState.Pinned {
		t.Error("the click did not pin the tooltip")
	}
	if got := len(c.DrillPath()); got != 0 {
		t.Errorf("drill path has %d levels, want none", got)
	}
}
