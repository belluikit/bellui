package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/test"
)

func priceRows(prices ...int) []map[string]any {
	rows := make([]map[string]any, len(prices))
	for i, p := range prices {
		rows[i] = map[string]any{"n": string(rune('a' + i)), "v": p}
	}
	return rows
}

// priceGrid shows the rows that *rows holds at the time.
func priceGrid(rows *[]map[string]any) *DataGrid {
	cols := []*ColumnDef{{Field: "n", Width: 80}, {Field: "v", Type: ColumnNumber, Width: 80}}
	return NewDataGrid(cols, func() int { return len(*rows) }, func(i int) any { return (*rows)[i] })
}

// onScreen shows g in a window.
func onScreen(t *testing.T, g *DataGrid) core.Canvas {
	t.Helper()
	g.Resize(geo.NewSize(420, 320))
	w := test.NewTempWindow(t, container.NewWithoutLayout(g))
	w.Resize(geo.NewSize(420, 320))
	return w.Canvas()
}

// Undo and redo change the cell that was edited, wherever it is shown by then,
// and tell the app its place (#2282).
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
			g.OnRowMoved = func(from, to int) {
				r := *rows
				require.Equal(t, []int{0, 2}, []int{from, to})
				*rows = []map[string]any{r[1], r[2], r[0]}
			}
			g.MoveRow(0, 2)
		}, CellID{Row: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			edited := rows[0]
			g := priceGrid(&rows)
			onScreen(t, g)
			g.StartEditing(CellID{})
			g.commitEdit("typed")
			var told []any
			g.OnCellValueChanged = func(id CellID, from, to any) { told = append(told, id, from, to) }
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
			g := priceGrid(&rows)
			onScreen(t, g)
			g.StartEditing(CellID{})
			g.commitEdit("typed")
			told := 0
			g.OnCellValueChanged = func(CellID, any, any) { told++ }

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
	g := priceGrid(&rows)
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
