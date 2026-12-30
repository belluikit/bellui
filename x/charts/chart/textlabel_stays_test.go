package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	fynecanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// drawnTexts counts the canvas texts the chart's renderer draws.
func drawnTexts(t *testing.T, c *Chart) map[string]int {
	t.Helper()
	r := test.TempWidgetRenderer(t, c)
	r.Refresh()
	out := map[string]int{}
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch v := o.(type) {
		case *fynecanvas.Text:
			out[v.Text()]++
		case *bellui.Container:
			for _, child := range v.Objects() {
				walk(child)
			}
		}
	}
	for _, o := range r.Objects() {
		walk(o)
	}
	return out
}

// The first label typed after choosing the Text tool stays, in the store and
// on screen, while later labels are added (#795). The chart is shaped like the
// gallery's Drawing Tools demo, where it was seen: a category axis, an axis
// tooltip and zoom.
func TestChart_FirstTextLabelStays(t *testing.T) {
	old := isMobile
	isMobile = func() bool { return true }
	t.Cleanup(func() { isMobile = old })
	test.NewTempApp(t)
	c := New(Option{
		KeepDrawingTool: true,

		Tooltip:  &component.TooltipConfig{Trigger: component.TooltipTriggerAxis, Crosshair: component.CrosshairBoth},
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.1, MaxSpan: 1.0, ZoomSensitivity: 0.1},
		Grid:     &Grid{Left: 50, Right: 20, Top: 50, Bottom: 40},
		XAxis:    []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}}},
		YAxis:    []axis.Config{{Type: axis.TypeValue, SplitCount: 5}},
		Series:   []series.Series{&series.LineSeries{SeriesName: "Price", Data: []float64{100, 105, 103, 108, 112, 110, 115, 118, 116, 120}}},
	})
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 300))
	drawnTexts(t, c) // lays out the plot, so taps map to data

	c.SetDrawingTool(interact.DrawingToolTextLabel)
	for i, label := range []string{"first", "second", "third"} {
		c.Tapped(&event.PointEvent{Position: geo.NewPos(float32(300+100*i), 150)})
		for _, r := range label {
			c.TypedRune(r)
		}
		c.TypedKey(&event.KeyEvent{Name: event.KeyReturn})

		if n := len(c.Drawings()); n != i+1 {
			t.Fatalf("after label %q: %d drawings in the store, want %d", label, n, i+1)
		}
		drawn := drawnTexts(t, c)
		if drawn["first"] != 1 {
			t.Errorf("after label %q: the first label is drawn %d times, want once", label, drawn["first"])
		}
		if drawn[label] != 1 {
			t.Errorf("label %q is drawn %d times, want once", label, drawn[label])
		}
	}
}

// A Text tool tap outside the plot starts no label: a label there was not
// drawn, so it showed while typed and vanished once finished. Seen on an
// iPad, tapping beside the zoom buttons above the plot (#795).
func TestChart_TextLabelTapOutsideThePlotStartsNothing(t *testing.T) {
	old := isMobile
	isMobile = func() bool { return true }
	t.Cleanup(func() { isMobile = old })
	test.NewTempApp(t)
	c := New(Option{
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.1, MaxSpan: 1.0, ZoomSensitivity: 0.1},
		Grid:     &Grid{Left: 50, Right: 20, Top: 50, Bottom: 40},
		XAxis:    []axis.Config{{Type: axis.TypeCategory, Data: []string{"a", "b", "c", "d"}}},
		YAxis:    []axis.Config{{Type: axis.TypeValue}},
		Series:   []series.Series{&series.LineSeries{SeriesName: "Price", Data: []float64{100, 105, 103, 108}}},
	})
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 300))
	drawnTexts(t, c)

	c.SetDrawingTool(interact.DrawingToolTextLabel)
	c.Tapped(&event.PointEvent{Position: geo.NewPos(400, 20)}) // above the plot, beside the zoom buttons
	for _, r := range "lost" {
		c.TypedRune(r)
	}
	c.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	if n := len(c.Drawings()); n != 0 {
		t.Errorf("a tap outside the plot made %d drawings, want none", n)
	}
	if drawn := drawnTexts(t, c); drawn["lost|"] != 0 || drawn["lost"] != 0 {
		t.Errorf("text typed after a tap outside the plot is on screen: %v", drawn)
	}

	c.Tapped(&event.PointEvent{Position: geo.NewPos(400, 150)}) // inside: still works
	for _, r := range "kept" {
		c.TypedRune(r)
	}
	c.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	if drawn := drawnTexts(t, c); drawn["kept"] != 1 {
		t.Errorf("a label inside the plot is drawn %d times, want once", drawn["kept"])
	}
}
