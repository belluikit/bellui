package component

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/style"
)

func makeDrawingCoord() coord.System {
	xScale := axis.NewLinearScale(5, nil, nil)
	yScale := axis.NewLinearScale(5, nil, nil)
	xScale.SetRange(0, 10)
	yScale.SetRange(0, 100)
	c := coord.NewCartesian2D(xScale, yScale)
	c.SetBounds(coord.Rect{X: 50, Y: 10, W: 500, H: 300})
	return c
}

var testPlotRect = coord.Rect{X: 50, Y: 10, W: 500, H: 300}

func base(id string) interact.DrawingBase {
	return interact.DrawingBase{ID_: interact.DrawingID(id), Color_: color.NRGBA{R: 255, G: 100, B: 100, A: 220}}
}

func TestRenderDrawings_HLine(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.HLineDrawing{DrawingBase: base("h1"), Y: 50},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	if len(objs) == 0 {
		t.Error("expected objects for HLine")
	}
}

func TestRenderDrawings_VLine(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.VLineDrawing{DrawingBase: base("v1"), X: 5},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	if len(objs) == 0 {
		t.Error("expected objects for VLine")
	}
}

func TestRenderDrawings_TrendLine(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.TrendLineDrawing{DrawingBase: base("t1"), Start: interact.DataPoint{X: 1, Y: 20}, End: interact.DataPoint{X: 8, Y: 80}},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	if len(objs) == 0 {
		t.Error("expected objects for TrendLine")
	}
}

func TestRenderDrawings_Rectangle(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.RectangleDrawing{DrawingBase: base("r1"), Corner1: interact.DataPoint{X: 2, Y: 30}, Corner2: interact.DataPoint{X: 7, Y: 70}},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	if len(objs) < 2 {
		t.Errorf("expected at least 2 objects (fill+border) for Rectangle, got %d", len(objs))
	}
}

func TestRenderDrawings_FibRetracement(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.FibRetracementDrawing{DrawingBase: base("f1"), HighY: 80, LowY: 20, X: 5},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	// 7 fib levels × (dashed line segments + label) = many objects
	if len(objs) < 7 {
		t.Errorf("expected at least 7 objects for Fib, got %d", len(objs))
	}
}

func TestRenderDrawings_TextLabel(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.TextLabelDrawing{DrawingBase: base("tl1"), Pos: interact.DataPoint{X: 5, Y: 50}, Text: "Hello"},
	}
	objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, nil)
	if len(objs) < 2 {
		t.Errorf("expected at least 2 objects (bg+text) for TextLabel, got %d", len(objs))
	}
}

func TestRenderDrawings_Selected(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.HLineDrawing{DrawingBase: base("h1"), Y: 50},
	}
	objs := RenderDrawings(drawings, "h1", []coord.System{cs}, testPlotRect, nil)
	// Selected: line + handle
	if len(objs) < 2 {
		t.Errorf("expected line + handle for selected HLine, got %d", len(objs))
	}
}

func TestRenderDrawings_EmptyCoord(t *testing.T) {
	objs := RenderDrawings(nil, "", nil, testPlotRect, nil)
	if objs != nil {
		t.Error("expected nil for empty coordSystems")
	}
}

func TestRenderMeasureOverlay(t *testing.T) {
	cs := makeDrawingCoord()
	objs := RenderMeasureOverlay(
		geo.NewPos(100, 100), geo.NewPos(300, 200),
		[]coord.System{cs},
	)
	if len(objs) == 0 {
		t.Error("expected objects for measure overlay")
	}
}

func TestRenderDrawingPreview_TrendLine(t *testing.T) {
	cs := makeDrawingCoord()
	gesture := &interact.DrawingGestureState{
		Active: true,
		Tool:   interact.DrawingToolTrendLine,
		Step:   1,
		Points: [3]interact.DataPoint{{X: 2, Y: 30}},
		Color:  color.NRGBA{R: 100, G: 200, B: 100, A: 180},
	}
	objs := RenderDrawingPreview(gesture, geo.NewPos(400, 200), []coord.System{cs}, testPlotRect, nil)
	if len(objs) == 0 {
		t.Error("expected preview line for in-progress trend line")
	}
}

// A text drawing's chip is the theme's annotation background, so it reads on a
// light theme too; it was a fixed dark grey (#343).
func TestRenderDrawings_TextLabelChipFollowsTheTheme(t *testing.T) {
	cs := makeDrawingCoord()
	drawings := []interact.Drawing{
		&interact.TextLabelDrawing{DrawingBase: base("tl1"), Pos: interact.DataPoint{X: 5, Y: 50}, Text: "Hello"},
	}
	for _, v := range []bellui.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		resolver := style.NewResolver(theme.DefaultTheme(), v)
		objs := RenderDrawings(drawings, "", []coord.System{cs}, testPlotRect, resolver)
		bg, ok := objs[0].(*canvas.Rectangle)
		if !ok {
			t.Fatalf("the first object is a %T, want the chip", objs[0])
		}
		if want := theme.DefaultTheme().Color(theme.ColorNameOverlayBackground, v); bg.FillColor() != want {
			t.Errorf("variant %d: the chip is %v, want the theme's overlay background %v", v, bg.FillColor(), want)
		}
	}
}

// A channel's fill is one path, the parallelogram between its lines, cut to
// the plot (#1711). It used to be a 2-pixel rectangle for each step across.
func TestRenderDrawings_ChannelFillIsOneClippedPath(t *testing.T) {
	cs := makeDrawingCoord()
	for _, tc := range []struct {
		name   string
		ch     *interact.ChannelDrawing
		corner []geo.Position // the fill's corners, in the order drawn
	}{
		{
			name: "inside the plot",
			// x 2→8 is 150→450; y 20→60 is 250→130, 30 higher is 160→40.
			ch: &interact.ChannelDrawing{
				DrawingBase: base("c1"), Line1Start: interact.DataPoint{X: 2, Y: 20},
				Line1End: interact.DataPoint{X: 8, Y: 60}, OffsetY: 30,
			},
			corner: []geo.Position{{X: 150, Y: 250}, {X: 450, Y: 130}, {X: 450, Y: 40}, {X: 150, Y: 160}},
		},
		{
			name: "past the top of the plot",
			// The upper line runs from y 90 (40) to y 120 (-50), above the
			// plot's top at 10, which it crosses at x 4 (250).
			ch: &interact.ChannelDrawing{
				DrawingBase: base("c2"), Line1Start: interact.DataPoint{X: 2, Y: 20},
				Line1End: interact.DataPoint{X: 8, Y: 50}, OffsetY: 70,
			},
			corner: []geo.Position{{X: 150, Y: 250}, {X: 450, Y: 160}, {X: 450, Y: 10}, {X: 250, Y: 10}, {X: 150, Y: 40}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			objs := RenderDrawings([]interact.Drawing{tc.ch}, "", []coord.System{cs}, testPlotRect, nil)
			var fills []*canvas.Path
			for _, o := range objs {
				switch v := o.(type) {
				case *canvas.Path:
					fills = append(fills, v)
				case *canvas.Rectangle:
					t.Errorf("a rectangle at %v: the fill is a path, not strips", v.Position())
				}
			}
			if len(fills) != 1 {
				t.Fatalf("%d filled paths, want 1", len(fills))
			}
			if c, ok := fills[0].FillColor().(color.NRGBA); !ok || c.A != 20 {
				t.Errorf("fill colour %v, want the drawing's colour at alpha 20", fills[0].FillColor())
			}
			var got []geo.Position
			for _, e := range fills[0].Elements() {
				if e.Cmd() == canvas.PathMoveTo || e.Cmd() == canvas.PathLineTo {
					got = append(got, fills[0].Position().Add(e.Point(0)))
				}
			}
			if !sameRing(got, tc.corner) {
				t.Errorf("fill corners %v, want %v", got, tc.corner)
			}
		})
	}
}

// sameRing reports whether a and b are the same closed polygon, to within
// half a pixel, whichever corner each starts at.
func sameRing(a, b []geo.Position) bool {
	if len(a) != len(b) {
		return false
	}
	near := func(p, q geo.Position) bool {
		dx, dy := p.X-q.X, p.Y-q.Y
		return dx*dx+dy*dy < 0.25
	}
next:
	for s := range a {
		for i := range b {
			if !near(a[(s+i)%len(a)], b[i]) {
				continue next
			}
		}
		return true
	}
	return false
}
