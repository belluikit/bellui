package dagwidget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

func snapshot(t *testing.T, o core.CanvasObject) core.AccessibleNode {
	t.Helper()
	n, ok := core.SnapshotAccessible(o)
	require.True(t, ok)
	return n
}

func act(o core.CanvasObject, name string) { o.(core.AccessibleActioner).PerformAccessibleAction(name) }

// The canvas and its parts had no role and no name, so a screen reader could not
// reach them (bellui#2286).
func TestAccessible_CanvasNodesAndGroups(t *testing.T) {
	c := fullCanvas(t)
	w := test.NewTempWindow(t, c)
	test.Frame(w.Canvas())
	assert.Equal(t, core.RoleList, snapshot(t, c).Role)
	c.SetAccessibilityLabel("Pipeline")
	assert.Equal(t, "Pipeline", snapshot(t, c).Label)

	a := c.nodes["a"]
	a.SetLabel("Read file")
	n := snapshot(t, a)
	assert.Equal(t, core.RoleListItem, n.Role)
	assert.Equal(t, "Read file", n.Label)
	assert.False(t, n.State.Has(core.StateSelected))
	a.SetLabel("")
	assert.Equal(t, "a", snapshot(t, a).Label)

	activated := 0
	c.SetOnNodeActivated(func(string) { activated++ })
	act(a, core.ActionSelect)
	act(a, core.ActionSelect)
	assert.True(t, snapshot(t, a).State.Has(core.StateSelected))
	assert.Zero(t, activated, "two selections are no double tap")

	g := c.groups["g1"]
	g.group().Label = "Input"
	act(g.titleBar, core.ActionSelect)
	n = snapshot(t, g.titleBar)
	assert.Equal(t, core.RoleListItem, n.Role)
	assert.Equal(t, "Input", n.Label)
	assert.True(t, n.State.Has(core.StateSelected))
	assert.False(t, snapshot(t, a).State.Has(core.StateSelected))

	n = snapshot(t, g.collapse)
	assert.Equal(t, core.RoleButton, n.Role)
	assert.Equal(t, "Collapse", n.Label)
	assert.Equal(t, "Input", n.Description)
	assert.True(t, n.State.Has(core.StateExpanded))
	act(g.collapse, core.ActionPress)
	n = snapshot(t, g.collapse)
	assert.Equal(t, "Expand", n.Label)
	assert.False(t, n.State.Has(core.StateExpanded))

	c.Disable()
	for _, o := range []core.CanvasObject{c, a, g.titleBar, g.collapse} {
		assert.True(t, snapshot(t, o).State.Has(core.StateDisabled), "%T", o)
	}
	act(a, core.ActionSelect)
	act(g.collapse, core.ActionPress)
	assert.False(t, snapshot(t, a).State.Has(core.StateSelected))
	assert.True(t, g.collapsed())
}

func TestAccessible_PaletteItem(t *testing.T) {
	c := newTestCanvas(t)
	item := testPaletteItem(t, c)
	n := snapshot(t, item)
	assert.Equal(t, core.RoleButton, n.Role)
	assert.Equal(t, item.component.Name, n.Label)
	assert.NotEmpty(t, n.Label)
	item.component.Description = "Runs a step"
	assert.Equal(t, "Runs a step", snapshot(t, item).Description)
	assert.False(t, n.State.Has(core.StateDisabled))
	act(item, core.ActionPress)
	assert.Len(t, c.graph.Nodes, 1)

	c.Disable()
	assert.False(t, snapshot(t, item).State.Has(core.StateDisabled), "the palette is left alone")
	c.capabilities.AddNodes = false
	assert.True(t, snapshot(t, item).State.Has(core.StateDisabled))
	act(item, core.ActionPress)
	assert.Len(t, c.graph.Nodes, 1)
}
