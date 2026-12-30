package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/charts/v2/series"
)

// A VBox gives a chart the height SetMinSize set, where a Resize before
// layout is overwritten by the 200×150 default (#1796, player#988).
func TestChartSetMinSizeHoldsInAVBox(t *testing.T) {
	test.NewTempApp(t)
	c := makeTestChart("price", []float64{1, 2, 3})
	below := widget.NewLabel("below")
	box := container.NewVBox(c, below)

	c.Resize(geo.NewSize(400, 300))
	box.Resize(geo.NewSize(700, 900))
	if h := c.Size().Height; h != 150 {
		t.Fatalf("without SetMinSize the chart is %v tall in a VBox, want the default 150 (the case this fixes)", h)
	}

	c.SetMinSize(geo.NewSize(0, 300))
	box.Resize(geo.NewSize(700, 901)) // a new size, so the box lays out again
	if h := c.Size().Height; h != 300 {
		t.Errorf("after SetMinSize(0, 300) the chart is %v tall in a VBox, want 300", h)
	}
	if got := c.MinSize(); got != geo.NewSize(200, 300) {
		t.Errorf("MinSize = %v, want width kept at the default 200 and height 300", got)
	}
	if y := below.Position().Y; y < 300 {
		t.Errorf("the label below starts at %v, inside the chart's 300", y)
	}
	if got := test.TempWidgetRenderer(t, c).MinSize(); got != c.MinSize() {
		t.Errorf("renderer MinSize = %v, widget MinSize = %v: they must agree", got, c.MinSize())
	}
}

// An axis set below the default shrinks the chart (a sparkline); setting 0
// again restores the default.
func TestChartSetMinSizeSmallerAndReset(t *testing.T) {
	test.NewTempApp(t)
	c := makeTestChart("price", []float64{1, 2, 3})
	c.SetMinSize(geo.NewSize(80, 40))
	if got := c.MinSize(); got != geo.NewSize(80, 40) {
		t.Errorf("MinSize = %v, want 80×40", got)
	}
	c.SetMinSize(geo.Size{})
	if got := c.MinSize(); got != geo.NewSize(200, 150) {
		t.Errorf("after SetMinSize(0, 0) MinSize = %v, want the default 200×150", got)
	}
}

// A ChartGroup's minimum adds up its panes' set minimums.
func TestChartGroupUsesPaneMinSize(t *testing.T) {
	test.NewTempApp(t)
	a := makeTestChart("a", []float64{1, 2})
	b := makeTestChart("b", []float64{1, 2})
	before := NewChartGroup(Pane{Chart: a, Height: 1}, Pane{Chart: b, Height: 1}).MinSize()
	a.SetMinSize(geo.NewSize(0, 400))
	after := NewChartGroup(Pane{Chart: a, Height: 1}, Pane{Chart: b, Height: 1}).MinSize()
	if after.Height-before.Height != 250 {
		t.Errorf("group min height went %v → %v, want +250 for a pane raised from 150 to 400", before.Height, after.Height)
	}
}

// A new minimum changes no shape, so the chart isn't drawn again for it. A new
// size from its layout does that.
func TestChartSetMinSizeRedrawsNothing(t *testing.T) {
	c := rescaleChart(t, 21, 0, 5, nil, &series.BarSeries{SeriesName: "b", Data: spike()})
	drawFrame(c)
	before := c.renderer.objects
	c.SetMinSize(geo.NewSize(0, 300))
	drawFrame(c)
	if &before[0] != &c.renderer.objects[0] {
		t.Error("SetMinSize rebuilt the chart")
	}
}
