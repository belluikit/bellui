package dagwidget

import (
	"testing"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// twoNodeCanvas returns a test canvas with nodes a and b.
func twoNodeCanvas(t *testing.T) *DAGCanvas {
	t.Helper()
	c := newTestCanvas(t)
	addTestNode(t, c, "a")
	addTestNode(t, c, "b")
	return c
}

func TestAddRemoveLinkEdgeCommandRoundtrip(t *testing.T) {
	c := twoNodeCanvas(t)
	le := &dag.LinkEdge{ID: "l1", Source: "a", Target: "b", Label: "goes to"}

	c.commands.Do(&AddLinkEdgeCommand{Canvas: c, Edge: le})
	if c.graph.LinkEdges["l1"] == nil || c.linkEdges["l1"] == nil {
		t.Fatal("link edge not added to graph and widget map")
	}
	c.commands.Undo()
	if c.graph.LinkEdges["l1"] != nil || c.linkEdges["l1"] != nil {
		t.Fatal("undo left link edge behind")
	}
	c.commands.Redo()
	if c.graph.LinkEdges["l1"] == nil || c.linkEdges["l1"] == nil {
		t.Fatal("redo did not restore link edge")
	}

	c.commands.Do(&RemoveLinkEdgeCommand{Canvas: c, Edge: le})
	if c.graph.LinkEdges["l1"] != nil || c.linkEdges["l1"] != nil {
		t.Fatal("remove left link edge behind")
	}
	c.commands.Undo()
	if c.graph.LinkEdges["l1"] == nil || c.linkEdges["l1"] == nil {
		t.Fatal("undo did not restore link edge")
	}
}

func TestRemoveLinkEdgeCommandRestoresAnnotations(t *testing.T) {
	c := twoNodeCanvas(t)
	le := &dag.LinkEdge{ID: "l1", Source: "a", Target: "b"}
	if err := c.AddLinkEdge(le); err != nil {
		t.Fatal(err)
	}
	an := &dag.Annotation{ID: "an1", Text: "note", AnchorKind: dag.AnchorLinkEdge, AnchorID: "l1"}
	if err := c.AddAnnotation(an); err != nil {
		t.Fatal(err)
	}

	c.commands.Do(&RemoveLinkEdgeCommand{Canvas: c, Edge: le})
	if c.graph.Annotations["an1"] != nil || c.annotations["an1"] != nil {
		t.Fatal("anchored annotation did not cascade")
	}
	c.commands.Undo()
	if c.graph.Annotations["an1"] == nil || c.annotations["an1"] == nil {
		t.Fatal("undo did not restore anchored annotation")
	}
	if c.graph.Annotations["an1"].AnchorID != "l1" {
		t.Fatal("restored annotation lost its anchor")
	}
}

func TestSetLinkEdgeLabelCommand(t *testing.T) {
	c := twoNodeCanvas(t)
	le := &dag.LinkEdge{ID: "l1", Source: "a", Target: "b", Label: "old"}
	if err := c.AddLinkEdge(le); err != nil {
		t.Fatal(err)
	}

	c.commands.Do(&SetLinkEdgeLabelCommand{Canvas: c, EdgeID: "l1", Old: "old", New: "new"})
	if le.Label != "new" {
		t.Fatalf("label not applied: %q", le.Label)
	}
	c.commands.Undo()
	if le.Label != "old" {
		t.Fatalf("undo did not restore label: %q", le.Label)
	}
	c.commands.Redo()
	if le.Label != "new" {
		t.Fatalf("redo did not re-apply label: %q", le.Label)
	}
}

func TestRemoveNodeCommandRestoresLinkEdges(t *testing.T) {
	c := twoNodeCanvas(t)
	addTestNode(t, c, "z")
	for _, le := range []*dag.LinkEdge{
		{ID: "l1", Source: "a", Target: "b", Label: "kept on undo"},
		{ID: "l2", Source: "b", Target: "a"},
		{ID: "l3", Source: "b", Target: "z"},
	} {
		if err := c.AddLinkEdge(le); err != nil {
			t.Fatal(err)
		}
	}
	an := &dag.Annotation{ID: "an1", Text: "note", AnchorKind: dag.AnchorLinkEdge, AnchorID: "l1"}
	if err := c.AddAnnotation(an); err != nil {
		t.Fatal(err)
	}

	n := c.graph.Nodes["a"]
	c.commands.Do(&RemoveNodeCommand{Canvas: c, Node: n})
	if c.graph.LinkEdges["l1"] != nil || c.graph.LinkEdges["l2"] != nil {
		t.Fatal("link edges touching removed node survived")
	}
	if c.linkEdges["l1"] != nil || c.linkEdges["l2"] != nil {
		t.Fatal("stale link edge widgets survived")
	}
	if c.graph.LinkEdges["l3"] == nil || c.linkEdges["l3"] == nil {
		t.Fatal("unrelated link edge removed")
	}
	if c.graph.Annotations["an1"] != nil {
		t.Fatal("annotation anchored to cascaded link edge survived")
	}

	c.commands.Undo()
	for _, id := range []string{"l1", "l2", "l3"} {
		if c.graph.LinkEdges[id] == nil || c.linkEdges[id] == nil {
			t.Fatalf("undo did not restore link edge %s", id)
		}
	}
	if c.graph.LinkEdges["l1"].Label != "kept on undo" {
		t.Fatal("restored link edge lost its label")
	}
	if c.graph.Annotations["an1"] == nil || c.annotations["an1"] == nil {
		t.Fatal("undo did not restore anchored annotation")
	}
}

func TestDeleteSelectedLinkEdge(t *testing.T) {
	c := twoNodeCanvas(t)
	le := &dag.LinkEdge{ID: "l1", Source: "a", Target: "b"}
	if err := c.AddLinkEdge(le); err != nil {
		t.Fatal(err)
	}
	c.linkEdges["l1"].selected = true

	c.DeleteSelected()
	if c.graph.LinkEdges["l1"] != nil || c.linkEdges["l1"] != nil {
		t.Fatal("DeleteSelected did not remove the selected link edge")
	}
	c.commands.Undo()
	if c.graph.LinkEdges["l1"] == nil || c.linkEdges["l1"] == nil {
		t.Fatal("undo did not restore the deleted link edge")
	}
}
