package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The grid keeps the order its columns were moved to when they re-resolve
// (#1738). It used to rebuild the order from ColumnDefs every time.

func orderRow() []map[string]any {
	return []map[string]any{{"a": 1, "b": 2, "c": 3, "d": 4, "x": 0, "y": 0}}
}

// A moved column keeps its place across ResolveColumns, whether the app
// re-resolves the same defs or hands the grid new ones in the same order, as
// Player does each time a bound column list changes.
func TestColumnOrder_SurvivesResolveColumns(t *testing.T) {
	g := newTestGrid(t, orderRow(), fourCols())
	g.MoveColumn(0, 2)
	require.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))

	g.ResolveColumns()
	assert.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))

	g.SetColumnDefs(fourCols())
	g.ResolveColumns()
	assert.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))
}

// An order SetGridState restored keeps too.
func TestColumnOrder_RestoredOrderSurvivesResolveColumns(t *testing.T) {
	g := newTestGrid(t, orderRow(), fourCols())
	g.MoveColumn(0, 2)
	state := roundTrip(t, g)

	restored := newTestGrid(t, orderRow(), fourCols())
	restored.API().SetGridState(state)
	require.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(restored))

	restored.ResolveColumns()
	assert.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(restored))
}

func groupedCols() []*ColumnDef {
	return []*ColumnDef{
		{ColID: "g1", Children: []*ColumnDef{{Field: "a"}, {Field: "b"}}},
		{Field: "c"},
		{Field: "d"},
	}
}

// A column-group toggle changes no def, so it keeps the order, and a collapsed
// group's columns come back where they were.
func TestColumnOrder_SurvivesGroupToggle(t *testing.T) {
	g := newTestGrid(t, orderRow(), groupedCols())
	g.MoveColumn(2, 0)
	require.Equal(t, []string{"c", "a", "b", "d"}, columnIDs(g))

	g.ToggleColumnGroup("g1")
	require.Equal(t, []string{"c", "d"}, columnIDs(g))
	g.ToggleColumnGroup("g1")
	assert.Equal(t, []string{"c", "a", "b", "d"}, columnIDs(g))

	g.CollapseAllGroups()
	g.ExpandAllGroups()
	assert.Equal(t, []string{"c", "a", "b", "d"}, columnIDs(g))
}

// A move made while a group is collapsed leaves the group's columns in the
// places they had among the others.
func TestColumnOrder_MoveWhileGroupCollapsed(t *testing.T) {
	g := newTestGrid(t, orderRow(), groupedCols())
	g.MoveColumn(0, 3)
	require.Equal(t, []string{"b", "c", "d", "a"}, columnIDs(g))

	g.ToggleColumnGroup("g1")
	require.Equal(t, []string{"c", "d"}, columnIDs(g))
	g.MoveColumn(1, 0)
	require.Equal(t, []string{"d", "c"}, columnIDs(g))

	g.ToggleColumnGroup("g1")
	assert.Equal(t, []string{"b", "d", "c", "a"}, columnIDs(g))
}

// When the app reorders the columns in ColumnDefs, its order replaces the
// grid's: the latest move wins, whoever made it (owner's pick on #1738).
func TestColumnOrder_AppReorderWins(t *testing.T) {
	g := newTestGrid(t, orderRow(), fourCols())
	g.MoveColumn(0, 2)
	require.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))

	g.SetColumnDefs([]*ColumnDef{{Field: "d"}, {Field: "a"}, {Field: "b"}, {Field: "c"}})
	g.ResolveColumns()
	assert.Equal(t, []string{"d", "a", "b", "c"}, columnIDs(g))

	// And a move after that is kept again.
	g.MoveColumn(0, 3)
	g.ResolveColumns()
	assert.Equal(t, []string{"a", "b", "c", "d"}, columnIDs(g))
}

// A column the grid hasn't had goes right after the column before it in
// ColumnDefs, wherever that one was moved, or first when no column comes
// before it (owner's pick on #1738). A column taken out of the defs leaves
// the others in their order.
func TestColumnOrder_NewColumnFollowsItsDefNeighbour(t *testing.T) {
	g := newTestGrid(t, orderRow(), fourCols())
	g.MoveColumn(0, 2)
	require.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))

	g.SetColumnDefs([]*ColumnDef{{Field: "a"}, {Field: "x"}, {Field: "b"}, {Field: "c"}, {Field: "d"}})
	g.ResolveColumns()
	assert.Equal(t, []string{"b", "c", "a", "x", "d"}, columnIDs(g))

	g.SetColumnDefs([]*ColumnDef{{Field: "y"}, {Field: "a"}, {Field: "x"}, {Field: "b"}, {Field: "c"}, {Field: "d"}})
	g.ResolveColumns()
	assert.Equal(t, []string{"y", "b", "c", "a", "x", "d"}, columnIDs(g))

	g.SetColumnDefs([]*ColumnDef{{Field: "y"}, {Field: "a"}, {Field: "x"}, {Field: "c"}, {Field: "d"}})
	g.ResolveColumns()
	assert.Equal(t, []string{"y", "c", "a", "x", "d"}, columnIDs(g))
}

// A new column inside a collapsed group takes its place too, and shows there
// once the group opens.
func TestColumnOrder_NewColumnInCollapsedGroup(t *testing.T) {
	g := newTestGrid(t, orderRow(), groupedCols())
	g.MoveColumn(1, 3)
	require.Equal(t, []string{"a", "c", "d", "b"}, columnIDs(g))
	g.ToggleColumnGroup("g1")

	g.SetColumnDefs([]*ColumnDef{
		{ColID: "g1", Children: []*ColumnDef{{Field: "a"}, {Field: "b"}, {Field: "x"}}},
		{Field: "c"},
		{Field: "d"},
	})
	g.ResolveColumns()
	require.Equal(t, []string{"c", "d"}, columnIDs(g))

	g.ToggleColumnGroup("g1")
	assert.Equal(t, []string{"a", "c", "d", "b", "x"}, columnIDs(g))
}
