package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func priceRows(prices ...int) []map[string]any {
	rows := make([]map[string]any, len(prices))
	for i, p := range prices {
		rows[i] = map[string]any{"n": string(rune('a' + i)), "v": p}
	}
	return rows
}

func priceGrid(rows []map[string]any) *DataGrid {
	cols := []*ColumnDef{{Field: "n", Width: 80}, {Field: "v", Type: ColumnNumber, Width: 80}}
	return NewDataGrid(cols, func() int { return len(rows) }, func(i int) any { return rows[i] })
}

// The refreshed grid looks as one made with the new data, sorted, filtered and
// grouped by it.
func TestRefreshRow_ShowsTheNewData(t *testing.T) {
	for name, set := range map[string]func(*DataGrid){
		"plain":       func(*DataGrid) {},
		"sorted":      func(g *DataGrid) { g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending}) },
		"filtered":    func(g *DataGrid) { g.API().SetColumnFilter("v", func(v any) bool { return v.(int) < 50 }) },
		"filtered in": func(g *DataGrid) { g.API().SetColumnFilter("v", func(v any) bool { return v.(int) > 20 }) },
		"grouped":     func(g *DataGrid) { g.API().SetRowGroupColumn("n") },
		"status bar": func(g *DataGrid) {
			setOptions(g, func(o *GridOptions) { o.ShowStatusBar = true })
			g.API().SetColumnFilter("v", func(v any) bool { return v.(int) < 50 })
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g, want := priceGrid(rows), priceGrid(priceRows(99, 20, 30))
			set(g)
			set(want)
			c, wantC := onScreen(t, g), onScreen(t, want)
			require.False(t, samePicture(t, wantC.Capture(), c.Capture()))

			rows[0]["v"] = 99
			g.API().RefreshRow(0)
			drawFrame(g, c)
			assert.True(t, samePicture(t, wantC.Capture(), c.Capture()))
		})
	}
}

func TestRefreshRow_KeepsTheDetailOfOtherRows(t *testing.T) {
	test.NewTempApp(t)
	made := map[int]int{}
	g := priceGrid(priceRows(10, 20, 30))
	g.SetMasterDetail(MasterDetailConfig{Enabled: true, DetailHeight: 40, DetailRenderer: func(src int) core.CanvasObject {
		made[src]++
		return widget.NewLabel("detail")
	}})
	c := onScreen(t, g)
	g.ExpandAllDetails()
	drawFrame(g, c)
	require.Equal(t, map[int]int{0: 1, 1: 1, 2: 1}, made)
	other := g.detailContent[1]

	g.API().RefreshRow(0)
	drawFrame(g, c)
	assert.Equal(t, map[int]int{0: 2, 1: 1, 2: 1}, made, "only its own is made anew")
	assert.Same(t, other, g.detailContent[1])

	for _, row := range []int{-1, 3} {
		g.API().RefreshRow(row)
	}
	drawFrame(g, c)
	assert.Equal(t, map[int]int{0: 2, 1: 1, 2: 1}, made)
}

// The cursor stays on its row, and a selection made with Shift can go on from
// where it began while prices come in.
func TestRefreshRow_KeepsTheCursorOnItsRow(t *testing.T) {
	for name, refresh := range map[string]func(*DataGrid){
		"RefreshRow":  func(g *DataGrid) { g.API().RefreshRow(0) },
		"RefreshData": (*DataGrid).RefreshData,
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(rows)
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
			c := onScreen(t, g)
			g.selectCell(CellID{Row: 0, Col: 0})
			g.anchorRow, g.anchorCol = 2, 1

			rows[0]["v"] = 11
			refresh(g)
			assert.Equal(t, 2, g.anchorRow, "no row moved")
			assert.Equal(t, CellID{}, *g.selectedCell)

			rows[0]["v"] = 99
			refresh(g)
			drawFrame(g, c)
			assert.Equal(t, CellID{Row: 2}, *g.selectedCell)
			test.NewTempApp(t).Clipboard().SetContent("pasted")
			g.pasteToSelection()
			assert.Equal(t, "pasted", rows[0]["n"])
			assert.Equal(t, "b", rows[1]["n"])
		})
	}
}

// What is typed goes to the row the editor was opened on, wherever it is by
// then.
func TestEditing_StaysOnItsRow(t *testing.T) {
	for name, refresh := range map[string]func(*DataGrid, []map[string]any){
		"RefreshRow":  func(g *DataGrid, _ []map[string]any) { g.API().RefreshRow(0) },
		"RefreshData": func(g *DataGrid, _ []map[string]any) { g.RefreshData() },
		"SetSort": func(g *DataGrid, _ []map[string]any) {
			g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
		},
		"SetRowData": func(g *DataGrid, rows []map[string]any) { g.SetRowData(func(i int) any { return rows[i] }) },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20, 30)
			g := priceGrid(rows)
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
			c := onScreen(t, g)
			g.StartEditing(CellID{Row: 0, Col: 0})
			drawFrame(g, c)
			top := g.editWidget.Position().Y
			var changed CellID
			g.SetOnCellValueChanged(func(id CellID, _, _ any) { changed = id })

			rows[0]["v"] = 99
			refresh(g, rows)
			drawFrame(g, c)
			if name != "SetRowData" { // which leaves the rows to the next use
				assert.Equal(t, CellID{Row: 2}, *g.EditingCell())
				assert.Greater(t, g.editWidget.Position().Y, top, "the editor is over its row")
			}
			g.commitEdit("typed")
			assert.Equal(t, "typed", rows[0]["n"])
			assert.Equal(t, "b", rows[1]["n"])
			assert.Equal(t, CellID{Row: 2}, changed)
		})
	}
}

// An edit whose row is filtered out ends, and writes nothing.
func TestEditing_EndsWhenItsRowGoes(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	g := priceGrid(rows)
	g.API().SetColumnFilter("v", func(v any) bool { return v.(int) < 50 })
	onScreen(t, g)
	g.SetOnCellValueChanged(func(CellID, any, any) { t.Error("a value was written") })
	g.StartEditing(CellID{Row: 0, Col: 0})
	rows[0]["v"] = 99
	g.API().RefreshRow(0)
	assert.False(t, g.IsEditing())
	assert.Equal(t, "b", rows[1]["n"])
}

// The status bar counts the rows as they are after a filter and after new data.
func TestStatusBar_FollowsTheRowCount(t *testing.T) {
	for name, change := range map[string]func(*DataGrid, []map[string]any){
		"RefreshData":    func(g *DataGrid, rows []map[string]any) { rows[0]["n"] = "z"; g.RefreshData() },
		"SetQuickFilter": func(g *DataGrid, _ []map[string]any) { g.API().SetQuickFilter("b") },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			rows := priceRows(10, 20)
			g := priceGrid(rows)
			setOptions(g, func(o *GridOptions) { o.ShowStatusBar = true })
			g.API().SetColumnFilter("n", func(v any) bool { return v != "z" })
			c := onScreen(t, g)
			before := test.RenderObjectToMarkup(g.statusBar)
			change(g, rows)
			drawFrame(g, c)
			assert.NotEqual(t, before, test.RenderObjectToMarkup(g.statusBar))
		})
	}
}

// Rows are told apart by their place in the data, not by where they are shown.
func TestRefreshRow_WhenSortedAnotherWay(t *testing.T) {
	test.NewTempApp(t)
	rows := priceRows(10, 20, 30)
	g := priceGrid(rows)
	g.API().SetSort(SortItem{ColID: "v", Direction: SortDescending})
	onScreen(t, g)
	g.StartEditing(CellID{Row: 0, Col: 0}) // "c"
	g.selectionMode = SelectionNone        // a keyboard cursor and no selected cell
	g.selectCell(CellID{Row: 0, Col: 0})
	require.Nil(t, g.selectedCell)

	rows[2]["v"] = 1
	for _, none := range []int{-1, 3} {
		g.API().RefreshRow(none)
		assert.Equal(t, 2, g.sourceRow(0), "RefreshRow(%d) read the data again", none)
	}
	g.API().RefreshRow(2)
	assert.Equal(t, 2, g.currentFocus.Row, "the keyboard cursor went along")
	g.commitEdit("typed")
	assert.Equal(t, "typed", rows[2]["n"])
}
