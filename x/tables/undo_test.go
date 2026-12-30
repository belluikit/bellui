package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/test"
)

// Undo and redo change the cell that was edited, wherever it is shown by then,
// and tell the app its place (#2267).
func TestUndo_GoesToTheEditedCell(t *testing.T) {
	for name, tc := range map[string]struct {
		move func(*DataGrid, *[]map[string]any)
		at   CellID
	}{
		"sort": {func(g *DataGrid, _ *[]map[string]any) {
			g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
		}, CellID{Row: 2}},
		"filter": {func(g *DataGrid, _ *[]map[string]any) {
			g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
			g.API().SetColumnFilter("v", func(v any) bool { return v != 20 })
		}, CellID{Row: 1}},
		"column move": {func(g *DataGrid, _ *[]map[string]any) { g.API().MoveColumn(0, 1) }, CellID{Col: 1}},
		"hidden column before it": {func(g *DataGrid, _ *[]map[string]any) {
			g.API().MoveColumn(0, 1)
			g.API().SetColumnVisible("v", false)
		}, CellID{}},
		"row move": {func(g *DataGrid, rows *[]map[string]any) {
			g.SetOnRowMoved(func(from, to int) {
				r := *rows
				require.Equal(t, []int{0, 2}, []int{from, to})
				*rows = []map[string]any{r[1], r[2], r[0]}
			})
			g.MoveRow(0, 2)
		}, CellID{Row: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			edited := rows[0]
			g := priceGrid(rows)
			g.SetLength(func() int { return len(rows) })
			g.SetRowData(func(i int) any { return rows[i] })
			onScreen(t, g)
			g.StartEditing(CellID{})
			g.commitEdit("typed")
			var told []any
			g.SetOnCellValueChanged(func(id CellID, from, to any) { told = append(told, id, from, to) })
			tc.move(g, &rows)

			g.Undo()
			assert.Equal(t, map[string]any{"n": "a", "v": 10}, edited)
			g.Redo()
			assert.Equal(t, map[string]any{"n": "typed", "v": 10}, edited)
			assert.Equal(t, []any{tc.at, "typed", "a", tc.at, "a", "typed"}, told)
			for _, r := range rows {
				assert.Contains(t, []any{"typed", "b", "c"}, r["n"])
			}
		})
	}
}

// While the cell isn't shown nothing is changed, and the edit waits for it.
func TestUndo_WaitsWhileTheCellIsNotShown(t *testing.T) {
	for name, tc := range map[string]struct{ hide, show func(*GridAPI) }{
		"filtered out": {
			func(a *GridAPI) { a.SetColumnFilter("v", func(v any) bool { return v != 10 }) },
			func(a *GridAPI) { a.ClearFilters() },
		},
		"another page": {
			func(a *GridAPI) { a.EnablePagination(1); a.SetPage(1) },
			func(a *GridAPI) { a.SetPage(0) },
		},
		"hidden column": {
			func(a *GridAPI) { a.SetColumnVisible("n", false) },
			func(a *GridAPI) { a.SetColumnVisible("n", true) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(rows)
			onScreen(t, g)
			g.StartEditing(CellID{})
			g.commitEdit("typed")
			told := 0
			g.SetOnCellValueChanged(func(CellID, any, any) { told++ })

			tc.hide(g.API())
			g.Undo()
			assert.Equal(t, "typed", rows[0]["n"])
			assert.True(t, g.CanUndo())
			tc.show(g.API())
			g.Undo()
			assert.Equal(t, "a", rows[0]["n"])
			assert.False(t, g.CanUndo())

			tc.hide(g.API())
			g.Redo()
			assert.Equal(t, "a", rows[0]["n"])
			assert.True(t, g.CanRedo())
			tc.show(g.API())
			g.Redo()
			assert.Equal(t, "typed", rows[0]["n"])
			assert.Equal(t, 2, told)
		})
	}
}

// A paste is undone where it was made, too.
func TestUndo_OfAPasteAfterASort(t *testing.T) {
	a := test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	g := priceGrid(rows)
	onScreen(t, g)
	g.selectCell(CellID{Row: 1})
	a.Clipboard().SetContent("pasted")
	g.pasteToSelection()
	require.Equal(t, "pasted", rows[1]["n"])
	g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
	g.API().SetColumnFilter("v", func(v any) bool { return v != 30 })
	g.Undo()
	assert.Equal(t, "b", rows[1]["n"])
	assert.Equal(t, "a", rows[0]["n"])
}

// An open editor goes along when its column or its row moves, and ends when
// its column is hidden.
func TestEditing_StaysInItsColumn(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	g := priceGrid(rows)
	c := onScreen(t, g)
	g.StartEditing(CellID{})
	drawFrame(g, c)
	left := g.editWidget.Position().X
	g.API().MoveColumn(0, 1)
	assert.Equal(t, CellID{Col: 1}, *g.EditingCell())
	drawFrame(g, c)
	assert.Greater(t, g.editWidget.Position().X, left)
	g.remapMovedSource(0, 1)
	assert.Equal(t, 1, g.editKey.src)
	g.remapMovedSource(1, 0)
	g.commitEdit("typed")
	assert.Equal(t, map[string]any{"n": "typed", "v": 10}, rows[0])

	g.StartEditing(CellID{Row: 1, Col: 1})
	g.API().SetColumnVisible("n", false)
	assert.False(t, g.IsEditing())
	assert.Equal(t, "b", rows[1]["n"])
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
