package tables

import (
	"fmt"
	"slices"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/x/tables/v2/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// treeGrid is a grid of the nodes 1 > 2 > 3 and 4 > 5, IDs as id makes them.
func treeGrid(t *testing.T, id func(int) any) *DataGrid {
	t.Helper()
	parents := map[int]int{1: -1, 2: 1, 3: 2, 4: -1, 5: 4}
	var data []map[string]any
	for n := 1; n <= 5; n++ {
		data = append(data, map[string]any{"n": n})
	}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "n"}})
	n := func(row any) int { return row.(map[string]any)["n"].(int) }
	g.API().SetTreeData(func(row any) any { return id(n(row)) }, func(row any) int { return parents[n(row)] })
	return g
}

func shownNumbers(g *DataGrid) []int {
	var ns []int
	for row := range g.RowCount() {
		ns = append(ns, g.DisplayRowData(row).(map[string]any)["n"].(int))
	}
	return ns
}

// The expanded tree nodes come back through JSON, whatever integer type the
// IDs are, which JSON doesn't keep (#2075).
func TestGridState_ExpandedTreeNodes(t *testing.T) {
	for name, id := range map[string]func(int) any{
		"int":   func(n int) any { return n },
		"int64": func(n int) any { return int64(n) },
		"uint8": func(n int) any { return uint8(n) },
	} {
		t.Run(name, func(t *testing.T) {
			g := treeGrid(t, id)
			g.ToggleTreeNode(0)
			g.ToggleTreeNode(1)
			g.ToggleTreeNode(3) // node 4, opened and closed again
			g.ToggleTreeNode(3)
			require.Equal(t, []int{1, 2, 3, 4}, shownNumbers(g))
			s := roundTrip(t, g)
			assert.Equal(t, []string{"1", "2"}, s.ExpandedTreeNodes)

			r := treeGrid(t, id)
			r.ToggleTreeNode(1) // node 4, which the state doesn't name
			require.Equal(t, []int{1, 4, 5}, shownNumbers(r))
			r.API().SetGridState(&GridState{})
			assert.Equal(t, []int{1, 4, 5}, shownNumbers(r), "a state that doesn't say leaves the nodes")
			r.API().SetGridState(s)
			assert.Equal(t, []int{1, 2, 3, 4}, shownNumbers(r))
			r.ToggleTreeNode(0)
			assert.Equal(t, []int{1, 4}, shownNumbers(r), "a restored node still closes")

			r.ToggleTreeNode(0)
			r.API().SetGridState(roundTrip(t, treeGrid(t, id)))
			assert.Equal(t, []int{1, 4}, shownNumbers(r), "a state with none open closes them all")
		})
	}
}

// String IDs are saved and restored too, though their nodes have no children
// today: a parent ID is an int.
func TestGridState_ExpandedTreeNodesStringIDs(t *testing.T) {
	id := func(n int) any { return fmt.Sprint("node", n) }
	g := treeGrid(t, id)
	g.API().ExpandAllNodes()
	s := roundTrip(t, g)
	assert.Equal(t, []string{"node1", "node2", "node3", "node4", "node5"}, s.ExpandedTreeNodes)
	r := treeGrid(t, id)
	r.API().SetGridState(s)
	assert.Equal(t, g.treeTransform.Expanded, r.treeTransform.Expanded)
}

// A grid without tree data or details says nothing of either, and ignores both.
func TestGridState_ExpandedWithoutTreeOrDetails(t *testing.T) {
	g := newTestGrid(t, pagedRows(3), []*ColumnDef{{Field: "v"}})
	s := g.API().GetGridState()
	assert.Nil(t, s.ExpandedTreeNodes)
	assert.Nil(t, s.ExpandedDetails)
	g.API().SetGridState(&GridState{ExpandedTreeNodes: []string{"1"}, ExpandedDetails: []string{"1"}})
	assert.Equal(t, 3, g.RowCount())
	assert.Empty(t, g.expandedDetails)
}

func detailGrid(t *testing.T, ids []string, rowID bool) *DataGrid {
	t.Helper()
	data := make([]map[string]any, len(ids))
	for i, id := range ids {
		data[i] = map[string]any{"id": id}
	}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "id"}})
	g.SetMasterDetail(MasterDetailConfig{
		Enabled: true, DetailHeight: 50,
		IsRowMaster:    func(row int) bool { return ids[row] != "plain" },
		DetailRenderer: func(row int) core.CanvasObject { return canvas.NewText(ids[row], nil) },
	})
	if rowID {
		g.masterDetail.RowID = func(row int) string { return ids[row] }
	}
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(300, 600))
	return g
}

func openDetails(g *DataGrid, ids []string) []string {
	var open []string
	for row, id := range ids {
		if g.isSourceExpanded(row) {
			open = append(open, id)
		}
	}
	return open
}

// The expanded details come back by the app's row ID, on the right rows when
// the data changed in between, and one a filter hides is kept (#2075).
func TestGridState_ExpandedDetails(t *testing.T) {
	ids := []string{"a", "b", "c", "", "plain"}
	g := detailGrid(t, ids, true)
	for _, row := range []int{0, 2, 3} {
		g.ToggleDetail(row)
	}
	g.API().SetColumnFilter("id", func(v any) bool { return v != "c" })
	s := roundTrip(t, g)
	assert.Equal(t, []string{"a", "c"}, s.ExpandedDetails, "the row without an ID is left out")

	now := []string{"new", "c", "b", "", "plain"} // a is gone
	r := detailGrid(t, now, true)
	r.ToggleDetail(2)
	r.API().SetGridState(&GridState{})
	assert.Equal(t, []string{"b"}, openDetails(r, now), "a state that doesn't say leaves the details")
	s.ExpandedDetails = append(s.ExpandedDetails, "plain", "")
	r.API().SetGridState(s)
	assert.Equal(t, []string{"c"}, openDetails(r, now))
	_, open := r.viewport.RowY(1)
	_, closed := r.viewport.RowY(2)
	assert.Equal(t, float32(50), open-closed, "its band shows")
	assert.False(t, slices.Contains(keysOf(r.detailContent), 2), "a closed detail's content is dropped")

	r.API().SetGridState(roundTrip(t, detailGrid(t, ids, true)))
	assert.Empty(t, openDetails(r, now), "a state with none open closes them all")
}

func keysOf(m map[int]core.CanvasObject) []int {
	keys := []int{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Without row IDs the details are neither saved nor changed, and a row removed
// since its detail opened is asked for no ID.
func TestGridState_ExpandedDetailsWithoutIDs(t *testing.T) {
	g := detailGrid(t, []string{"a", "b"}, false)
	g.ToggleDetail(1)
	assert.Nil(t, g.API().GetGridState().ExpandedDetails)
	g.API().SetGridState(&GridState{ExpandedDetails: []string{"a"}})
	assert.Equal(t, []string{"b"}, openDetails(g, []string{"a", "b"}))

	g.masterDetail.RowID = func(row int) string { return []string{"a"}[row] }
	g.pipe = pipeline.New(pipeline.NewCallbackSource(func() int { return 1 }, g.rowData))
	assert.Empty(t, g.API().GetGridState().ExpandedDetails)
}
