package dagwidget

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

const stacked = 8 // of each kind, so that a random order is right once in 40320

// stackedCanvas has eight elements of each kind, those of a kind in one place.
func stackedCanvas(t *testing.T) *DAGCanvas {
	t.Helper()
	test.NewTempApp(t)
	g := dag.NewGraph("g", "stacked")
	for i := range stacked {
		in := []dag.Port{{Name: "in", Direction: dag.PortInput}}
		out := []dag.Port{{Name: "out", Direction: dag.PortOutput}}
		require.NoError(t, g.AddNode(&dag.Node{ID: fmt.Sprint("from", i), Outputs: out, Position: [2]float32{0, 0}, Size: [2]float32{120, 60}}))
		require.NoError(t, g.AddNode(&dag.Node{ID: fmt.Sprint("to", i), Inputs: in, Position: [2]float32{400, 0}, Size: [2]float32{120, 60}}))
		require.NoError(t, g.AddGroup(&dag.Group{ID: fmt.Sprint("ga", i), Position: [2]float32{0, 300}, Size: [2]float32{120, 80}}))
		require.NoError(t, g.AddGroup(&dag.Group{ID: fmt.Sprint("gb", i), Position: [2]float32{400, 300}, Size: [2]float32{120, 80}}))
	}
	for i := range stacked {
		from, to := fmt.Sprint("from", i), fmt.Sprint("to", i)
		require.NoError(t, g.AddEdge(&dag.Edge{ID: fmt.Sprint("e", i), Source: dag.PortID{NodeID: from, Name: "out"}, Target: dag.PortID{NodeID: to, Name: "in"}}))
		require.NoError(t, g.AddLinkEdge(&dag.LinkEdge{ID: fmt.Sprint("l", i), Source: from, Target: to}))
		require.NoError(t, g.AddGroupEdge(&dag.GroupEdge{ID: fmt.Sprint("ge", i), Source: fmt.Sprint("ga", i), Target: fmt.Sprint("gb", i)}))
		require.NoError(t, g.AddAnnotation(&dag.Annotation{ID: fmt.Sprint("an", i), Text: "note", Position: [2]float32{0, 500}}))
	}
	c := NewDAGCanvas(g)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(1000, 800))
	test.Frame(w.Canvas())
	return c
}

// Elements of a kind that overlap stay as they are when the canvas is refreshed
// (#2244): the one with the greatest ID is in front.
func TestStacking_StaysAcrossRefreshes(t *testing.T) {
	c := stackedCanvas(t)
	// IDs and not the widgets, whose difference takes minutes to print.
	ids := func() (ids []string) {
		for _, o := range test.WidgetRenderer(c).Objects() {
			switch o := o.(type) {
			case *GroupWidget:
				ids = append(ids, o.groupID)
			case *GroupEdgeWidget:
				ids = append(ids, o.edgeID)
			case *EdgeWidget:
				ids = append(ids, o.edgeID)
			case *LinkEdgeWidget:
				ids = append(ids, o.edgeID)
			case *NodeWidget:
				ids = append(ids, o.nodeID)
			case *AnnotationWidget:
				ids = append(ids, o.annotationID)
			}
		}
		return ids
	}
	var want []string
	for _, kind := range []string{"ga", "gb", "ge", "e", "l", "from", "to", "an"} {
		for i := range stacked {
			want = append(want, fmt.Sprint(kind, i))
		}
	}
	assert.Equal(t, want, ids())
	for range 20 {
		c.Refresh()
		require.Equal(t, want, ids())
	}

	// A node that is removed and brought back is where it was.
	n := c.graph.Nodes["from3"]
	require.NoError(t, c.RemoveNode("from3"))
	require.NotContains(t, c.nodes, "from3")
	require.NoError(t, c.AddNode(n))
	nodes := slices.DeleteFunc(ids(), func(id string) bool { return c.nodes[id] == nil })
	assert.Equal(t, want[5*stacked:7*stacked], nodes)
}

// A click where several overlap selects the one in front, every time.
func TestStacking_TheFrontOneIsHit(t *testing.T) {
	c := stackedCanvas(t)
	last := fmt.Sprint(stacked - 1)
	edge, link, group := c.edges["e0"], c.linkEdges["l0"], c.groupEdges["ge0"]
	halfway := func(a, b geo.Position) geo.Position { return geo.NewPos((a.X+b.X)/2, (a.Y+b.Y)/2) }
	for range 20 {
		assert.Equal(t, "e"+last, c.edgeAtPosition(middle(edge)).edgeID)
		assert.Equal(t, "l"+last, c.linkEdgeAtPosition(halfway(link.p0, link.p1)).edgeID)
		assert.Equal(t, "ge"+last, c.groupEdgeAtPosition(halfway(group.p0, group.p1)).edgeID)
		assert.Equal(t, "from"+last, c.nodeAtScreenPos(c.graphToScreen(geo.NewPos(20, 20))).ID)
		assert.Equal(t, "ga"+last, c.groupAtScreenPos(c.graphToScreen(geo.NewPos(20, 320))).ID)
		assert.Equal(t, "ga"+last, c.groupAtGraphPos(geo.NewPos(20, 320)).ID)
	}
}
