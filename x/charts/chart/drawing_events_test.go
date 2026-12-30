package chart

import (
	"fmt"
	"testing"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/interact"
)

// plotChart is drawingChart in a window, so that taps map to data.
func plotChart(t *testing.T) *Chart {
	t.Helper()
	c := drawingChart(t)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 600))
	test.TempWidgetRenderer(t, c).Refresh()
	return c
}

// eventLog records the chart's drawing and tool events, in order. Its handler
// calls the chart, as an app's may.
func eventLog(c *Chart) *[]string {
	var log []string
	names := map[interact.EventType]string{
		interact.EventDrawingCreated: "created", interact.EventDrawingSelected: "selected",
		interact.EventDrawingMoved: "moved", interact.EventDrawingDeleted: "deleted",
	}
	for et, name := range names {
		c.Events.On(et, func(evt any) {
			e := evt.(interact.DrawingEvent)
			entry := fmt.Sprintf("%s %s", name, e.DrawingID)
			if e.Drawing != nil {
				entry += fmt.Sprintf(" %v", e.Drawing.DataPoints())
			}
			_ = c.Drawings()
			log = append(log, entry)
		})
	}
	c.Events.On(interact.EventDrawingToolChanged, func(evt any) {
		e := evt.(interact.DrawingToolEvent)
		log = append(log, fmt.Sprintf("tool %s -> %s, now %s", e.Previous, e.Tool, c.DrawingTool()))
	})
	return &log
}

func wantLog(t *testing.T, log *[]string, want ...string) {
	t.Helper()
	if fmt.Sprint(*log) != fmt.Sprint(want) {
		t.Errorf("events\n got %q\nwant %q", *log, want)
	}
	*log = nil
}

// A tool draws one drawing, then the chart is back at Select. The tool's event
// comes first, so that a handler of the created event can pick another tool.
func TestDrawingTool_BackToSelectAfterEachDrawing(t *testing.T) {
	taps := map[interact.DrawingToolMode]int{
		interact.DrawingToolHLine: 1, interact.DrawingToolVLine: 1,
		interact.DrawingToolTrendLine: 2, interact.DrawingToolRay: 2,
		interact.DrawingToolRectangle: 2, interact.DrawingToolChannel: 3,
		interact.DrawingToolFibRetracement: 2, interact.DrawingToolTextLabel: 2,
	}
	for _, tool := range interact.DefaultDrawingTools() {
		n, draws := taps[tool]
		if !draws {
			continue // Select, and Measure, which draws nothing that stays
		}
		for _, keep := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s keep=%v", tool, keep), func(t *testing.T) {
				c := plotChart(t)
				c.option.KeepDrawingTool = keep
				c.SetDrawingTool(tool)
				log := eventLog(c)
				for i := range n {
					if got := c.DrawingTool(); got != tool {
						t.Fatalf("after %d taps the tool is %s", i, got)
					}
					tapAt(c, float32(200+150*i), float32(200+60*i))
					c.TypedRune('x') // only the Text tool takes it
				}
				if got := len(c.Drawings()); got != 1 {
					t.Fatalf("%d drawings, want 1", got)
				}
				d := c.Drawings()[0]
				created := fmt.Sprintf("created %s %v", d.ID(), d.DataPoints())
				if keep {
					wantLog(t, log, created)
					if got := c.DrawingTool(); got != tool {
						t.Errorf("KeepDrawingTool left the tool at %s", got)
					}
					return
				}
				wantLog(t, log, fmt.Sprintf("tool %s -> Select, now Select", tool), created)
				if got := c.DrawingTool(); got != interact.DrawingToolNone {
					t.Errorf("the tool is still %s", got)
				}
			})
		}
	}
}

// Return finishes a label as a second tap does; with nothing typed there is no
// drawing, and the Text tool stays for another try.
func TestDrawingTool_TextLabelByReturn(t *testing.T) {
	c := plotChart(t)
	c.SetDrawingTool(interact.DrawingToolTextLabel)
	log := eventLog(c)

	tapAt(c, 300, 300)
	c.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	wantLog(t, log)
	if got := c.DrawingTool(); got != interact.DrawingToolTextLabel {
		t.Fatalf("an empty label left the tool at %s", got)
	}

	tapAt(c, 300, 300)
	c.TypedRune('x')
	c.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	d := c.Drawings()[0]
	wantLog(t, log, "tool Text -> Select, now Select", fmt.Sprintf("created %s %v", d.ID(), d.DataPoints()))
}

// Switching tools finishes the label being typed, and the chart goes straight
// to the new tool.
func TestDrawingTool_SwitchingFinishesTheLabel(t *testing.T) {
	c := plotChart(t)
	c.SetDrawingTool(interact.DrawingToolTextLabel)
	tapAt(c, 300, 300)
	c.TypedRune('x')
	log := eventLog(c)
	c.SetDrawingTool(interact.DrawingToolRay)
	d := c.Drawings()[0]
	wantLog(t, log, "tool Text -> Ray, now Ray", fmt.Sprintf("created %s %v", d.ID(), d.DataPoints()))
	if got := c.DrawingTool(); got != interact.DrawingToolRay {
		t.Errorf("the tool is %s, want Ray", got)
	}
}

// A handler of the created event can keep its own tool going.
func TestDrawingTool_CreatedHandlerPicksTheTool(t *testing.T) {
	c := plotChart(t)
	c.Events.On(interact.EventDrawingCreated, func(any) { c.SetDrawingTool(interact.DrawingToolHLine) })
	c.SetDrawingTool(interact.DrawingToolHLine)
	changes := toolChanges(c)
	tapAt(c, 300, 300)
	if got := c.DrawingTool(); got != interact.DrawingToolHLine {
		t.Fatalf("the tool is %s, want H-Line", got)
	}
	if n := len(*changes); n != 2 || (*changes)[n-1].Tool != interact.DrawingToolHLine {
		t.Errorf("tool changes %+v, want the last to be H-Line", *changes)
	}
}

// AddDrawing announces the drawing like one the user made, but leaves the tool
// and the selection alone.
func TestAddDrawing_EmitsCreated(t *testing.T) {
	c := plotChart(t)
	c.SetDrawingTool(interact.DrawingToolRay)
	log := eventLog(c)
	c.AddDrawing(&interact.HLineDrawing{DrawingBase: interact.DrawingBase{ID_: "mine"}, Y: 2})
	wantLog(t, log, "created mine [{0 2}]")
	if c.DrawingTool() != interact.DrawingToolRay || c.SelectedDrawing() != "" {
		t.Errorf("AddDrawing left tool %s, selection %q", c.DrawingTool(), c.SelectedDrawing())
	}
}

// Dragging a drawing to another place announces it once, when the drag ends,
// with where it is now. A drag that brings it back announces nothing.
func TestDrawing_MovedOncePerDrag(t *testing.T) {
	c := plotChart(t)
	c.AddDrawing(&interact.HLineDrawing{DrawingBase: interact.DrawingBase{ID_: "level"}, Y: 2})
	c.SelectDrawing("level")
	log := eventLog(c)
	cs := c.renderSnap.coordSystems[0]
	at := func(y float64) *event.DragEvent {
		return &event.DragEvent{PointEvent: event.PointEvent{Position: cs.DataToPixel(1, y)}}
	}

	for _, y := range []float64{2, 2.5, 3} {
		c.Dragged(at(y))
	}
	wantLog(t, log) // not while it is dragged
	c.DragEnd()
	d := c.Drawings()[0].(*interact.HLineDrawing)
	if d.Y < 2.9 || d.Y > 3.1 {
		t.Fatalf("the line was dragged to %v, want about 3", d.Y)
	}
	wantLog(t, log, fmt.Sprintf("moved level %v", d.DataPoints()))

	y := d.Y
	c.Dragged(at(y))
	c.Dragged(at(y + 0.5))
	if d.Y == y {
		t.Fatal("the line was not dragged away")
	}
	c.Dragged(at(y))
	c.DragEnd()
	if d.Y != y {
		t.Fatalf("the line did not come back to %v: %v", y, d.Y)
	}
	wantLog(t, log)

	c.DragEnd() // nothing was dragged
	wantLog(t, log)
}

// A tap that selects a drawing announces it, with the chart free to be called.
func TestDrawing_SelectedByTap(t *testing.T) {
	c := plotChart(t)
	c.AddDrawing(&interact.HLineDrawing{DrawingBase: interact.DrawingBase{ID_: "level"}, Y: 2})
	log := eventLog(c)
	pos := c.renderSnap.coordSystems[0].DataToPixel(1.5, 2)
	tapAt(c, pos.X, pos.Y)
	wantLog(t, log, "selected level")
}
