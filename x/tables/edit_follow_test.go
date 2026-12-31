package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/test"
)

// What is typed goes to the cell the editor was opened on, wherever that is
// shown by then, and the editor is over it (#2282).
func TestEditing_StaysOnItsCell(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*DataGrid, []map[string]any)
		at     CellID
	}{
		"new data": {func(g *DataGrid, rows []map[string]any) {
			rows[0]["v"] = 99
			g.RefreshData()
		}, CellID{Row: 2}},
		"sort": {func(g *DataGrid, _ []map[string]any) {
			g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
		}, CellID{Row: 2}},
		"column move": {func(g *DataGrid, _ []map[string]any) { g.API().MoveColumn(0, 1) }, CellID{Col: 1}},
		"pinned column": {func(g *DataGrid, _ []map[string]any) {
			g.API().SetColumnPinned("v", PinLeft)
		}, CellID{Col: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(&rows)
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
			onScreen(t, g)
			g.StartEditing(CellID{})
			start, startSize, _ := g.editingCellRect(CellID{}, g.Size())
			require.NotZero(t, startSize)
			var told CellID
			g.OnCellValueChanged = func(id CellID, _, _ any) { told = id }

			tc.change(g, rows)
			assert.Equal(t, tc.at, *g.EditingCell())
			want, _, _ := g.editingCellRect(tc.at, g.Size())
			assert.NotEqual(t, start, want)
			assert.Equal(t, want, g.editClip.Position().Add(g.editWidget.Position()))
			g.commitEdit("typed")
			assert.Equal(t, "typed", rows[0]["n"])
			assert.Equal(t, "b", rows[1]["n"])
			assert.Equal(t, "c", rows[2]["n"])
			assert.Equal(t, tc.at, told)
		})
	}
}

// An editor whose cell is no longer shown closes, and nothing is written.
func TestEditing_EndsWhenItsCellGoes(t *testing.T) {
	for name, hide := range map[string]func(*DataGrid, []map[string]any){
		"filtered out": func(g *DataGrid, rows []map[string]any) { rows[0]["v"] = 99; g.RefreshData() },
		"hidden":       func(g *DataGrid, _ []map[string]any) { g.API().SetColumnVisible("n", false) },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(&rows)
			g.API().SetColumnFilter("v", func(v any) bool { return v.(int) < 50 })
			onScreen(t, g)
			g.OnCellValueChanged = func(CellID, any, any) { t.Error("a value was written") }
			g.StartEditing(CellID{})
			hide(g, rows)
			assert.False(t, g.IsEditing())
			g.commitEdit("typed")
			assert.Equal(t, "a", rows[0]["n"])
			assert.Equal(t, "b", rows[1]["n"])
		})
	}
}

// The app may hide a column in its definition, which the grid sees when it
// needs the columns next.
func TestEditing_LooksForItsCellWhenItCommits(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20)
	g := priceGrid(&rows)
	onScreen(t, g)
	g.StartEditing(CellID{Col: 1})
	g.ColumnDefs[0].Hidden = true
	g.commitEdit("7")
	assert.Equal(t, map[string]any{"n": "a", "v": "7"}, rows[0])
}

// A row the user moves takes its editor along.
func TestEditing_GoesWithAMovedRow(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	edited := rows[0]
	g := priceGrid(&rows)
	g.OnRowMoved = func(_, _ int) { rows = []map[string]any{rows[1], rows[2], rows[0]} }
	onScreen(t, g)
	g.StartEditing(CellID{})
	g.MoveRow(0, 2)
	assert.Equal(t, CellID{Row: 2}, *g.EditingCell())
	g.commitEdit("typed")
	assert.Equal(t, "typed", edited["n"])
}

// Of two columns with one ID, the editor stays in the one it was opened in.
func TestEditing_InTheSecondOfTwoColumnsWithOneID(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20)
	g := NewDataGrid([]*ColumnDef{{Field: "n"}, {Field: "n"}}, func() int { return 2 }, func(i int) any { return rows[i] })
	onScreen(t, g)
	g.StartEditing(CellID{Col: 1})
	g.RefreshData()
	assert.Equal(t, CellID{Col: 1}, *g.EditingCell())
}

// The cursor stays on its row when new data moves that, so a paste goes there.
// While no row moves, a selection made with Shift can go on from where it began.
func TestRefreshData_KeepsTheCursorOnItsRow(t *testing.T) {
	for name, cells := range map[string]bool{"selected cell": true, "keyboard cursor alone": false} {
		t.Run(name, func(t *testing.T) {
			a := test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(&rows)
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
			onScreen(t, g)
			if !cells {
				g.SelectionMode = SelectionNone
			}
			g.selectCell(CellID{})
			require.Equal(t, cells, g.selectedCell != nil)
			g.anchorRow, g.anchorCol = 2, 1

			rows[0]["v"] = 11
			g.RefreshData()
			assert.Equal(t, 2, g.anchorRow, "no row moved")
			assert.Equal(t, 0, g.currentFocus.Row)

			rows[0]["v"] = 99
			g.RefreshData()
			assert.Equal(t, 2, g.currentFocus.Row)
			if cells {
				assert.Equal(t, CellID{Row: 2}, *g.selectedCell)
				a.Clipboard().SetContent("pasted")
				g.pasteToSelection()
				assert.Equal(t, "pasted", rows[0]["n"])
				assert.Equal(t, "b", rows[1]["n"])
			}
		})
	}
}

// The selected cell goes with its row even when the keyboard cursor is on
// another one, which stays.
func TestRefreshData_KeepsASelectedCellAwayFromTheCursor(t *testing.T) {
	a := test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	g := priceGrid(&rows)
	g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
	onScreen(t, g)
	g.selectCell(CellID{})
	g.SelectionMode = SelectionNone
	g.selectCell(CellID{Row: 2})

	rows[0]["v"] = 25 // between b and c
	g.RefreshData()
	assert.Equal(t, 2, g.currentFocus.Row)
	a.Clipboard().SetContent("pasted")
	g.pasteToSelection()
	assert.Equal(t, "pasted", rows[0]["n"])
	assert.Equal(t, "b", rows[1]["n"])
}

// Closing and opening the column groups moves the other columns, and hides
// those in the groups.
func TestEditing_StaysOnItsCellWhenAGroupCloses(t *testing.T) {
	for name, tc := range map[string]struct{ shut, open func(*DataGrid) }{
		"one group":  {func(g *DataGrid) { g.ToggleColumnGroup("g") }, func(g *DataGrid) { g.ToggleColumnGroup("g") }},
		"all groups": {(*DataGrid).CollapseAllGroups, (*DataGrid).ExpandAllGroups},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			row := map[string]any{"n": "a", "v": 10}
			cols := []*ColumnDef{{ColID: "g", Children: []*ColumnDef{{Field: "v", Width: 80}}}, {Field: "n", Width: 80}}
			g := NewDataGrid(cols, func() int { return 1 }, func(int) any { return row })
			onScreen(t, g)
			g.StartEditing(CellID{Col: 1})
			tc.shut(g)
			assert.Equal(t, CellID{}, *g.EditingCell())
			tc.open(g)
			assert.Equal(t, CellID{Col: 1}, *g.EditingCell())
			g.StartEditing(CellID{})
			tc.shut(g)
			assert.False(t, g.IsEditing())
		})
	}
}
