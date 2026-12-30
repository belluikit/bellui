package tables

import (
	"encoding/json"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roundTrip saves the grid's state as JSON and reads it back, as an app that
// keeps it between runs does.
func roundTrip(t *testing.T, g *DataGrid) *GridState {
	t.Helper()
	b, err := json.Marshal(g.API().GetGridState())
	require.NoError(t, err)
	var s GridState
	require.NoError(t, json.Unmarshal(b, &s))
	return &s
}

func columnIDs(g *DataGrid) []string {
	ids := make([]string, len(g.resolvedCols))
	for i, col := range g.resolvedCols {
		ids[i] = col.def.ID()
	}
	return ids
}

func fourCols() []*ColumnDef {
	return []*ColumnDef{{Field: "a"}, {Field: "b"}, {Field: "c"}, {Field: "d"}}
}

// SetGridState restores the column order a save recorded (ColumnState.Index):
// the README promises it, and the order used to be saved and never read back
// (#1732).
func TestGridState_RestoresColumnOrder(t *testing.T) {
	data := []map[string]any{{"a": 1, "b": 2, "c": 3, "d": 4}}
	g := newTestGrid(t, data, fourCols())
	g.API().MoveColumn(0, 2)
	require.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(g))
	state := roundTrip(t, g)

	restored := newTestGrid(t, data, fourCols())
	restored.API().SetGridState(state)
	assert.Equal(t, []string{"b", "c", "a", "d"}, columnIDs(restored))

	// The header draws them in that order too.
	w := test.NewWindow(restored)
	defer w.Close()
	x := headerLabelX(t, restored)
	assert.Less(t, x["b"], x["c"])
	assert.Less(t, x["c"], x["a"])
	assert.Less(t, x["a"], x["d"])
}

// A column the saved state doesn't name, one added since the save, keeps its
// place among the others, and the named ones take their saved order.
func TestGridState_UnsavedColumnKeepsItsPlace(t *testing.T) {
	data := []map[string]any{{"a": 1, "b": 2, "c": 3, "x": 0}}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "a"}, {Field: "b"}, {Field: "c"}})
	g.API().MoveColumn(2, 0)
	require.Equal(t, []string{"c", "a", "b"}, columnIDs(g))
	state := roundTrip(t, g)

	restored := newTestGrid(t, data, []*ColumnDef{{Field: "a"}, {Field: "x"}, {Field: "b"}, {Field: "c"}})
	restored.API().SetGridState(state)
	assert.Equal(t, []string{"c", "a", "x", "b"}, columnIDs(restored))
}

func pagedRows(n int) []map[string]any {
	data := make([]map[string]any, n)
	for i := range data {
		data[i] = map[string]any{"v": i}
	}
	return data
}

// SetGridState restores the page a save recorded (GridState.PageNumber), which
// used to be neither saved nor restored (#1732).
func TestGridState_RestoresPage(t *testing.T) {
	data := pagedRows(25)
	g := newTestGrid(t, data, []*ColumnDef{{Field: "v"}})
	g.API().EnablePagination(10)
	g.API().SetPage(2)
	state := roundTrip(t, g)
	assert.Equal(t, 2, state.PageNumber)

	restored := newTestGrid(t, data, []*ColumnDef{{Field: "v"}})
	restored.API().EnablePagination(10)
	restored.API().SetGridState(state)
	assert.Equal(t, 2, restored.API().GetPage())
	assert.Equal(t, 20, restored.DisplayRowData(0).(map[string]any)["v"], "page 2 starts at row 20")

	// The first page is restored too, though JSON leaves a zero page out.
	restored.API().SetGridState(&GridState{})
	assert.Equal(t, 0, restored.API().GetPage())
}

// A saved page past the last shows the last, and a grid without pagination
// ignores the page.
func TestGridState_PageOutOfRange(t *testing.T) {
	data := pagedRows(25)
	g := newTestGrid(t, data, []*ColumnDef{{Field: "v"}})
	g.API().EnablePagination(10)
	g.API().SetGridState(&GridState{PageNumber: 9})
	assert.Equal(t, 2, g.API().GetPage())

	plain := newTestGrid(t, data, []*ColumnDef{{Field: "v"}})
	plain.API().SetGridState(&GridState{PageNumber: 2})
	assert.Equal(t, 0, plain.API().GetPage())
	assert.Equal(t, 0, plain.DisplayRowData(0).(map[string]any)["v"])
}

// visibleHeaderLines counts the header's column dividers that are shown,
// looking inside the bands' clips and containers.
func visibleHeaderLines(t *testing.T, g *DataGrid) (shown int) {
	t.Helper()
	var walk func(o core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch x := o.(type) {
		case *container.Clip:
			walk(x.Content())
		case *bellui.Container:
			for _, c := range x.Objects() {
				walk(c)
			}
		case *canvas.Line:
			if x.Visible() {
				shown++
			}
		}
	}
	for _, o := range drawnBy(g.headerWidget).Objects() {
		walk(o)
	}
	return shown
}

// GridOptions.HideSeparators hides the lines the grid draws: between the
// header's columns, and under the header. It used to be read by nothing
// (#1732).
func TestDataGrid_HideSeparators(t *testing.T) {
	data := []map[string]any{{"a": 1, "b": 2, "c": 3}}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "a", Width: 80}, {Field: "b", Width: 80}, {Field: "c", Width: 80, Pinned: PinLeft}})
	w := test.NewWindow(g)
	defer w.Close()
	r := drawnBy(g).(*dataGridRenderer)

	require.Equal(t, 3, visibleHeaderLines(t, g), "one divider per column, pinned band included")
	require.True(t, r.headerSep.Visible())

	setOptions(g, func(o *GridOptions) { o.HideSeparators = true })
	g.Refresh()
	assert.Equal(t, 0, visibleHeaderLines(t, g))
	assert.False(t, r.headerSep.Visible())

	setOptions(g, func(o *GridOptions) { o.HideSeparators = false })
	g.Refresh()
	assert.Equal(t, 3, visibleHeaderLines(t, g))
	assert.True(t, r.headerSep.Visible())
}
