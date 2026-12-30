package dagwidget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// A change to a widget is drawn with the next frame. These tests ask for the
// result before that frame, or on a widget that has been drawn already.

// canvasOnScreen is fullCanvas in a window, drawn once.
func canvasOnScreen(t *testing.T) *DAGCanvas {
	t.Helper()
	test.NewTempApp(t)
	c := fullCanvas(t)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(1000, 800))
	test.Frame(w.Canvas())
	return c
}

func middle(e *EdgeWidget) geo.Position {
	p, _ := e.dagCanvas.anchorScreenPoint(dag.AnchorEdge, e.edgeID, geo.Position{})
	return p
}

func TestSecondaryTap_FindsAnEdgeWhereItHasJustMoved(t *testing.T) {
	c := canvasOnScreen(t)
	before := middle(c.edges["e1"])

	// Both ends by the same step, so the curve moves by it too.
	for _, id := range []string{"a", "b"} {
		p := c.graph.Nodes[id].Position
		c.commands.Do(&MoveNodeCommand{Canvas: c, NodeID: id, OldPos: p, NewPos: [2]float32{p[0], p[1] + 400}})
	}
	c.TappedSecondary(&event.PointEvent{Position: before.AddXY(0, 400*c.zoom)})
	ref, ok := c.currentSelection()
	require.True(t, ok, "the tap hit nothing where the edge is now")
	assert.Equal(t, "e1", ref.id)
}

func TestTap_LeavesOutAnEdgeInsideACollapsedGroup(t *testing.T) {
	c := canvasOnScreen(t)
	at := middle(c.edges["e1"])
	require.NotNil(t, c.edgeAtPosition(at), "precondition: the edge is there")

	c.graph.Groups["g1"].Members = []string{"a", "b"}
	c.commands.Do(&ToggleGroupCollapseCommand{Canvas: c, GroupID: "g1", Collapsed: true})
	assert.Nil(t, c.edgeAtPosition(at), "a tap found an edge that isn't shown")
}

func TestContextMenuKey_AnchorsWhereTheEdgeHasJustMoved(t *testing.T) {
	c := canvasOnScreen(t)
	var got []geo.Position
	c.SetOnEdgeSecondaryTapped(func(_ string, e *event.PointEvent) { got = append(got, e.Position) })
	c.SetOnLinkEdgeSecondaryTapped(c.OnEdgeSecondaryTapped())

	for _, sel := range []func(){func() { c.SelectEdge("e1") }, func() { c.SelectLinkEdge("l1") }} {
		sel()
		test.Frame(bellui.CurrentApp().Driver().CanvasForObject(c))
		got = nil
		c.contextMenuSelection()
		for _, id := range []string{"a", "b"} {
			p := c.graph.Nodes[id].Position
			c.commands.Do(&MoveNodeCommand{Canvas: c, NodeID: id, OldPos: p, NewPos: [2]float32{p[0], p[1] + 200}})
		}
		c.contextMenuSelection()
		require.Len(t, got, 2)
		assert.Equal(t, got[0].AddXY(0, 200*c.zoom), got[1])
	}
}

// Rebuild shows what was registered since, on a palette already on screen.
func TestPalette_RebuildShowsANewComponent(t *testing.T) {
	test.NewTempApp(t)
	reg := dag.NewRegistry()
	reg.MustRegister(&dag.Component{ID: "one", Name: "One", Category: "Steps"})
	p := NewPalette(reg, nil)
	w := test.NewTempWindow(t, p)

	shown := func() (names []string) {
		test.Frame(w.Canvas())
		scroll := test.TempWidgetRenderer(t, p).Objects()[0].(*container.Scroll)
		for _, o := range scroll.Content().(*bellui.Container).Objects() {
			if item, ok := o.(*paletteItem); ok {
				names = append(names, item.component.Name)
			}
		}
		return names
	}
	require.Equal(t, []string{"One"}, shown())

	reg.MustRegister(&dag.Component{ID: "two", Name: "Two", Category: "Steps"})
	p.Rebuild()
	assert.ElementsMatch(t, []string{"One", "Two"}, shown())
}
