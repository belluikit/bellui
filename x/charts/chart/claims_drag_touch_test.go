//go:build (ci || android || ios || mobile) && !wasm

// The page Scroll is Draggable only where bellui's scroller_mobile.go is
// built, and these tests are about which Draggable a touch drag reaches.

package chart

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/test/touch"

	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// A touch drag goes to the innermost Draggable at its start that claims it
// (event.DragClaimer, #662). These drag a finger over a chart in a page
// (#1266).

// chartPage puts a 400x200 line chart with DataZoom at the top of a vertical
// page 300 high whose content is 800 high, and returns a touchscreen over it.
func chartPage(t *testing.T) (*Chart, *container.Scroll, *touch.Screen) {
	t.Helper()
	test.NewTempApp(t)
	c := New(Option{
		DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.01, MaxSpan: 1, ZoomSensitivity: 0.05},
		Series:   []series.Series{&series.LineSeries{SeriesName: "A", Data: []float64{10, 20, 30, 40, 50, 60, 70, 80}}},
	})
	rest := canvas.NewRectangle(color.Transparent)
	rest.SetMinSize(geo.NewSize(400, 600))
	page := container.NewVScroll(container.NewVBox(container.NewGridWrap(geo.NewSize(400, 200), c), rest))
	w := test.NewTempWindow(t, page)
	w.Resize(geo.NewSize(400, 300))
	page.Resize(geo.NewSize(400, 300))
	if c.Size().Height < 150 {
		t.Fatalf("the chart was laid out %v high, too small for the swipes", c.Size())
	}
	return c, page, touch.NewScreen(w.Canvas())
}

// An upward swipe that starts on a plain chart scrolls the page (#1266): the
// chart does nothing with a drag unless it is zoomed, brushing, drawing, a map
// or 3D, so it leaves the drag to the scroll around it.
func TestChart_SwipeOnPlainChartScrollsThePage(t *testing.T) {
	c, page, s := chartPage(t)
	on := geo.NewPos(200, 100)

	s.Swipe(1, on, on.SubtractXY(0, 80))
	if page.Offset().Y != 80 {
		t.Errorf("the page scrolled to %v, want 80: the chart kept the swipe", page.Offset().Y)
	}
	if c.ZoomWindow() != interact.FullWindow() {
		t.Errorf("the chart's window moved to %v", c.ZoomWindow())
	}

	// A sideways swipe on a plain chart is nobody's: the page scrolls only
	// vertically and the chart has nothing to pan.
	page.ScrollToTop()
	s.Swipe(2, on, on.AddXY(-80, 0))
	if page.Offset().Y != 0 || c.ZoomWindow() != interact.FullWindow() {
		t.Errorf("a sideways swipe moved the page to %v and the window to %v", page.Offset().Y, c.ZoomWindow())
	}
}

// A zoomed chart still pans on a sideways swipe, and leaves an upward one to
// the page, since its pan follows DX only.
func TestChart_ZoomedChartPansSidewaysAndLeavesUpwardSwipes(t *testing.T) {
	c, page, s := chartPage(t)
	c.SetZoomWindow(interact.DataWindow{Start: 0.25, End: 0.5})
	on := geo.NewPos(200, 100)

	s.Swipe(1, on, on.AddXY(-80, 0))
	if got := c.ZoomWindow(); got.Start <= 0.25 {
		t.Errorf("a sideways swipe left the window at %v: the zoomed chart did not pan", got)
	}
	if page.Offset().Y != 0 {
		t.Errorf("the sideways swipe scrolled the page to %v", page.Offset().Y)
	}

	panned := c.ZoomWindow()
	s.Swipe(2, on, on.SubtractXY(0, 80))
	if page.Offset().Y != 80 {
		t.Errorf("an upward swipe on a zoomed chart scrolled the page to %v, want 80", page.Offset().Y)
	}
	if c.ZoomWindow() != panned {
		t.Errorf("the upward swipe moved the window from %v to %v", panned, c.ZoomWindow())
	}
}

// In brush mode the chart takes a drag in any direction: an upward swipe
// draws a brush and leaves the page where it was.
func TestChart_BrushModeKeepsUpwardSwipes(t *testing.T) {
	c, page, s := chartPage(t)
	opt := c.option
	opt.Brush = &interact.BrushConfig{Enabled: true}
	c.SetOption(opt)
	var brushed int
	c.SetOnBrushSelect(func(interact.BrushSelectEvent) { brushed++ })
	on := geo.NewPos(200, 150)

	s.Swipe(1, on, on.SubtractXY(0, 80))
	if page.Offset().Y != 0 {
		t.Errorf("the swipe scrolled the page to %v; the brushing chart should keep it", page.Offset().Y)
	}
	if brushed != 1 {
		t.Errorf("the swipe brushed %d times, want 1", brushed)
	}
}
