package chart

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

const rtlChartW, rtlChartH = 800, 500

// rtlOption is a chart with every piece of chrome and a second Y axis that
// goes negative.
func rtlOption() Option {
	return Option{
		Title: &Title{Text: "Sales", SubText: "By day"},
		XAxis: []axis.Config{{Type: axis.TypeCategory, Data: []string{"Mon", "Tue", "Wed"}}},
		YAxis: []axis.Config{axis.DefaultConfig(axis.TypeValue), {Type: axis.TypeValue, Position: axis.PositionRight}},
		Series: []series.Series{
			&series.LineSeries{SeriesName: "Revenue", Data: []float64{150, 230, 210}},
			&series.LineSeries{SeriesName: "Growth %", Data: []float64{-40, 20, 90}, YAxisIndex: 1},
		},
		Legend:    &component.LegendConfig{},
		Tooltip:   &component.TooltipConfig{},
		DataZoom:  &interact.ZoomConfig{Enabled: true, MinSpan: 0.01, MaxSpan: 1, ZoomSensitivity: 0.05},
		Toolbox:   &component.ToolboxConfig{SaveAsImage: true},
		Drilldown: &DrilldownConfig{},
	}
}

// rtlChart is rtlOption's chart in a window, laid out in dir. A scope holds
// it there, so a test can change the app's direction and keep it as a
// reference.
func rtlChart(t *testing.T, dir bellui.Direction) *Chart {
	t.Helper()
	c := New(rtlOption())
	w := test.NewTempWindow(t, container.NewDirectionScope(c, dir))
	w.Resize(geo.NewSize(rtlChartW, rtlChartH))
	c.Refresh() // in the scope's direction, as the toolkit refreshes it
	return c
}

func chartText(t *testing.T, c *Chart, s string) *canvas.Text {
	t.Helper()
	for _, o := range test.WidgetRenderer(c).Objects() {
		if txt, ok := o.(*canvas.Text); ok && txt.Text() == s && txt.Visible() {
			return txt
		}
	}
	t.Fatalf("no text %q in the chart", s)
	return nil
}

// mirroredX is where o's mirror image across c starts.
func mirroredX(c *Chart, o core.CanvasObject) float32 {
	return c.Size().Width - o.Position().X - o.Size().Width
}

// Right to left a chart mirrors its chrome and keeps its plot (#1758, decision
// B): the title, legend and buttons are their left-to-right layout mirrored,
// each label reading in its own letters' direction; the axis labels stay where
// they were, read left to right ("-50", not "50-") and keep their alignment.
func TestChart_RTLMirrorsChromeKeepsPlot(t *testing.T) {
	test.NewTempApp(t)
	ltr := rtlChart(t, bellui.DirectionLTR)
	rtl := rtlChart(t, bellui.DirectionRTL)
	checkMirroredChrome(t, ltr, rtl)

	// A rebuild reuses the pool's texts, which must not keep what the last
	// build pinned them to.
	rtl.refreshDirty(dirtyFull)
	checkMirroredChrome(t, ltr, rtl)
}

func checkMirroredChrome(t *testing.T, ltr, rtl *Chart) {
	t.Helper()
	for _, s := range []string{"Sales", "By day", "Revenue", "Growth %", "Reset", "+"} {
		l, r := chartText(t, ltr, s), chartText(t, rtl, s)
		if r.Position().X != mirroredX(ltr, l) || r.Position().Y != l.Position().Y || r.Size() != l.Size() {
			t.Errorf("chrome %q at %v %v right to left, want the mirror of %v %v", s, r.Position(), r.Size(), l.Position(), l.Size())
		}
		want := bellui.TextDirectionLTR
		if s == "+" {
			want = bellui.TextDirectionAuto // no letter: the UI's
		}
		if r.TextStyle().Direction != want {
			t.Errorf("chrome %q reads in direction %v, want %v (its letters')", s, r.TextStyle().Direction, want)
		}
	}

	for _, s := range []string{"-50", "0", "100", "Mon", "Wed"} {
		l, r := chartText(t, ltr, s), chartText(t, rtl, s)
		if r.Position() != l.Position() || r.Size() != l.Size() {
			t.Errorf("axis label %q at %v %v right to left, want %v %v as left to right", s, r.Position(), r.Size(), l.Position(), l.Size())
		}
		if r.TextStyle().Direction != bellui.TextDirectionLTR {
			t.Errorf("axis label %q reads in direction %v, want left to right", s, r.TextStyle().Direction)
		}
		// The UI swaps leading and trailing right to left; the label is
		// swapped beforehand, so it lands where it did left to right.
		swapped := map[bellui.TextAlign]bellui.TextAlign{
			bellui.TextAlignLeading: bellui.TextAlignTrailing, bellui.TextAlignTrailing: bellui.TextAlignLeading,
			bellui.TextAlignCenter: bellui.TextAlignCenter,
		}
		if r.Alignment() != swapped[l.Alignment()] {
			t.Errorf("axis label %q aligned %v right to left, want %v (left to right it is %v)", s, r.Alignment(), swapped[l.Alignment()], l.Alignment())
		}
	}

	if ltr.Size() != rtl.Size() {
		t.Fatalf("the charts are %v and %v", ltr.Size(), rtl.Size())
	}
	if title := chartText(t, rtl, "Sales"); title.Position().X+title.Size().Width < rtlChartW/2 {
		t.Errorf("the title's box ends at %v, want it on the right", title.Position().X+title.Size().Width)
	}
	if reset := chartText(t, rtl, "Reset"); reset.Position().X > rtlChartW/2 {
		t.Errorf("the zoom buttons are at %v, want them on the left", reset.Position().X)
	}
}

// A chart already drawn when the direction changes is drawn again in the new
// one (#1758): switching the app to right to left mirrored its text but left
// its chrome where it was, the title under the zoom buttons, until something
// else rebuilt it. So it did in the gallery, whose first tab is drawn before
// its RTL toggle can be pressed.
func TestChart_RTLFollowsADirectionChange(t *testing.T) {
	test.NewTempApp(t)
	ltr, rtl := rtlChart(t, bellui.DirectionLTR), rtlChart(t, bellui.DirectionRTL)

	t.Run("app", func(t *testing.T) {
		t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
		bellui.SetLayoutDirection(bellui.DirectionLTR)
		c := New(rtlOption())
		w := test.NewTempWindow(t, c)
		w.Resize(geo.NewSize(rtlChartW, rtlChartH))
		checkSameChrome(t, ltr, c)

		bellui.SetLayoutDirection(bellui.DirectionRTL)
		checkMirroredChrome(t, ltr, c)
		bellui.SetLayoutDirection(bellui.DirectionLTR)
		checkSameChrome(t, ltr, c)
	})

	t.Run("scope", func(t *testing.T) {
		c := New(rtlOption())
		scope := container.NewDirectionScope(c, bellui.DirectionLTR)
		w := test.NewTempWindow(t, scope)
		w.Resize(geo.NewSize(rtlChartW, rtlChartH))
		checkSameChrome(t, ltr, c)

		scope.SetDirection(bellui.DirectionRTL)
		checkSameChrome(t, rtl, c)
		scope.SetDirection(bellui.DirectionLTR)
		checkSameChrome(t, ltr, c)
	})
}

// checkSameChrome fails unless c's chrome and axis labels are where want's are.
func checkSameChrome(t *testing.T, want, c *Chart) {
	t.Helper()
	for _, s := range []string{"Sales", "By day", "Revenue", "Growth %", "Reset", "+", "-50", "Mon"} {
		w, g := chartText(t, want, s), chartText(t, c, s)
		if g.Position() != w.Position() || g.Size() != w.Size() || g.Alignment() != w.Alignment() || g.TextStyle().Direction != w.TextStyle().Direction {
			t.Errorf("%q at %v %v (align %v, dir %v), want %v %v (align %v, dir %v)", s,
				g.Position(), g.Size(), g.Alignment(), g.TextStyle().Direction, w.Position(), w.Size(), w.Alignment(), w.TextStyle().Direction)
		}
	}
}

// The chrome's taps follow what is drawn: right to left the zoom-in button is
// on the left, where a tap zooms, and its left-to-right place no longer does.
func TestChart_RTLControlsTapWhereDrawn(t *testing.T) {
	test.NewTempApp(t)
	c := rtlChart(t, bellui.DirectionRTL)
	in := c.renderSnap.zoomButtons.ZoomInRect
	ltrCenter := geo.NewPos(in.Pos.X+in.Size.Width/2, in.Pos.Y+in.Size.Height/2)
	span := func() float64 { return c.zoomState.Window.End - c.zoomState.Window.Start }

	before := span()
	c.Tapped(&event.PointEvent{Position: ltrCenter})
	if span() != before {
		t.Fatalf("a tap where the zoom-in button is left to right zoomed the right-to-left chart")
	}
	c.Tapped(&event.PointEvent{Position: geo.NewPos(c.Size().Width-ltrCenter.X, ltrCenter.Y)})
	if span() >= before {
		t.Errorf("a tap on the mirrored zoom-in button left the span at %v, want it smaller", span())
	}

	// A zoom tap redraws the chart in the scope's direction, not in the app's
	// left to right.
	if got, want := chartText(t, c, "Reset").Position(), chartText(t, rtlChart(t, bellui.DirectionRTL), "Reset").Position(); got != want {
		t.Errorf("after a zoom tap Reset is at %v, want %v as right to left", got, want)
	}

	// The breadcrumb's back button is mirrored too.
	c.DrillInto("Q2", Option{Series: []series.Series{&series.BarSeries{SeriesName: "child", Data: []float64{1, 2}}}})
	drawFrame(c)
	back := c.renderSnap.breadcrumbLayout.BackButton
	c.Tapped(&event.PointEvent{Position: geo.NewPos(c.Size().Width-back.Pos.X-back.Size.Width/2, back.Pos.Y+back.Size.Height/2)})
	if p := c.DrillPath(); len(p) != 0 {
		t.Errorf("after a tap on the mirrored back button the drill path is %v, want the top level", p)
	}
}

// Right to left the tooltip opens on the point's left, with each line's marker
// right of its text.
func TestChart_RTLTooltipMirrored(t *testing.T) {
	test.NewTempApp(t)
	c := rtlChart(t, bellui.DirectionRTL)
	point := geo.NewPos(400, 250)
	c.tooltipState = component.TooltipState{Visible: true, Hits: []interact.HitResult{{SeriesIndex: 0, SeriesName: "Revenue", PixelPos: point}}}
	c.refreshDirty(dirtyTooltip) // as a hover refreshes it, in the chart's direction

	var marker *canvas.Circle
	var text *canvas.Text
	for _, o := range test.WidgetRenderer(c).Objects()[len(c.renderer.cachedBaseObjs):] {
		switch o := o.(type) {
		case *canvas.Circle:
			marker = o
		case *canvas.Text:
			if text == nil {
				text = o
			}
		}
	}
	if marker == nil || text == nil {
		t.Fatal("the tooltip has no marker or no text")
	}
	if marker.Position1().X < text.Position().X+text.Size().Width {
		t.Errorf("the marker is at %v, left of the text ending at %v; want it on the right", marker.Position1().X, text.Position().X+text.Size().Width)
	}
	if marker.Position2().X > point.X {
		t.Errorf("the tooltip reaches %v, past the point at %v; want it on the point's left", marker.Position2().X, point.X)
	}
}
