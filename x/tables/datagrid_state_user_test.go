package tables

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func flexCols() []*ColumnDef {
	return []*ColumnDef{{Field: "a", Width: 80}, {Field: "b", Width: 60, Flex: 1}}
}

func colNamed(t *testing.T, g *DataGrid, id string) *resolvedColumn {
	t.Helper()
	for _, col := range g.resolvedCols {
		if col.def.ID() == id {
			return col
		}
	}
	t.Fatalf("no column %q", id)
	return nil
}

// dragColumn drags the border of the column at display index col by dx.
func dragColumn(g *DataGrid, col int, dx float32) {
	g.OnResizeDragStart(col, 100)
	g.OnResizeDrag(100 + dx)
	g.OnResizeDragEnd()
}

// A state says whose width each column has. A flex column nobody sized goes on
// flexing after a restore, and one the user dragged keeps the width (#2074).
func TestGridState_FlexColumn(t *testing.T) {
	data := []map[string]any{{"a": 1, "b": 2}}
	show := func(g *DataGrid, width float32) {
		w := test.NewTempWindow(t, g)
		w.SetPadded(false)
		w.Resize(geo.NewSize(width, 300))
	}
	save := func(size func(*DataGrid)) (*GridState, float32) {
		g := newTestGrid(t, data, flexCols())
		show(g, 500)
		size(g)
		return roundTrip(t, g), colNamed(t, g, "b").width
	}
	restored := func(s *GridState) *DataGrid {
		g := newTestGrid(t, data, flexCols())
		g.API().SetGridState(s)
		show(g, 700)
		return g
	}
	fresh := newTestGrid(t, data, flexCols())
	show(fresh, 700)
	share := colNamed(t, fresh, "b").width

	t.Run("not sized", func(t *testing.T) {
		s, was := save(func(*DataGrid) {})
		assert.Equal(t, WidthSetByGrid, s.Columns[1].WidthSetBy)
		require.NotEqual(t, was, share)
		assert.Equal(t, share, colNamed(t, restored(s), "b").width, "it takes its share of the new width")
	})
	t.Run("dragged", func(t *testing.T) {
		s, was := save(func(g *DataGrid) { dragColumn(g, 1, -100) })
		assert.Equal(t, WidthSetByUser, s.Columns[1].WidthSetBy)
		g := restored(s)
		assert.Equal(t, was, colNamed(t, g, "b").width)
		g.SetColumnDefs([]*ColumnDef{{Field: "a", Width: 80}, {Field: "b", Width: 90, Flex: 1}})
		g.ResolveColumns()
		assert.Equal(t, was, colNamed(t, g, "b").width, "a later def doesn't change the user's width")
	})
	t.Run("sized by the app", func(t *testing.T) {
		s, _ := save(func(g *DataGrid) { g.API().SetColumnWidth("b", 150) })
		assert.Equal(t, WidthSetByApp, s.Columns[1].WidthSetBy)
		g := restored(s)
		assert.Equal(t, float32(150), colNamed(t, g, "b").width)
		g.SetColumnDefs([]*ColumnDef{{Field: "a", Width: 80}, {Field: "b", Width: 90}})
		g.ResolveColumns()
		assert.Equal(t, float32(90), colNamed(t, g, "b").width, "a later def replaces the app's width")
	})
	t.Run("on show", func(t *testing.T) {
		s, _ := save(func(*DataGrid) {})
		g := newTestGrid(t, data, flexCols())
		show(g, 700)
		dragColumn(g, 1, -100)
		g.API().SetGridState(s)
		assert.Equal(t, share, colNamed(t, g, "b").width, "it flexes again at once")
	})
	t.Run("saved before 1.20", func(t *testing.T) {
		var s GridState
		require.NoError(t, json.Unmarshal([]byte(`{"columns":[{"colId":"a","width":80,"index":0},{"colId":"b","width":200,"index":1}]}`), &s))
		g := restored(&s)
		assert.Equal(t, float32(200), colNamed(t, g, "b").width, "another width than the def's counts as the user's")
		assert.Equal(t, WidthSetByGrid, g.API().GetGridState().Columns[0].WidthSetBy)
	})
}

func groupRows() []map[string]any {
	day := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	data := make([]map[string]any, 9)
	for i := range data {
		data[i] = map[string]any{
			"s": string(rune('a' + i%3)), "i": int64(i % 3), "f": float64(i%3) + 0.25, "d": day.AddDate(0, 0, i%3),
		}
	}
	return data
}

// The collapsed row groups are saved and restored, whatever the type of the
// value the rows are grouped by. Grouping by an int64 or a date used to put
// every row in one group, and one keyed by a fraction never collapsed.
func TestGridState_CollapsedRowGroups(t *testing.T) {
	cols := func() []*ColumnDef {
		return []*ColumnDef{{Field: "s"}, {Field: "i"}, {Field: "f"}, {Field: "d"}}
	}
	for _, col := range []string{"s", "i", "f", "d"} {
		t.Run(col, func(t *testing.T) {
			g := newTestGrid(t, groupRows(), cols())
			assert.Nil(t, g.API().GetGridState().CollapsedRowGroups, "no grouping, no groups")
			g.API().SetRowGroupColumn(col)
			require.Equal(t, 12, g.RowCount(), "three groups of three")
			second, _, _, _ := g.GroupRowInfo(4)
			g.ToggleGroup(second)
			g.ToggleGroup("gone")
			g.ToggleGroup("gone")
			require.Equal(t, 9, g.RowCount(), "one group is collapsed")
			s := roundTrip(t, g)
			assert.Equal(t, []string{second}, s.CollapsedRowGroups)

			r := newTestGrid(t, groupRows(), cols())
			r.API().SetRowGroupColumn(col)
			first, _, _, _ := r.GroupRowInfo(0)
			r.ToggleGroup(first)
			r.API().SetGridState(s)
			_, _, open, _ := r.GroupRowInfo(0)
			assert.True(t, open, "a group the state doesn't name is expanded")
			key, _, open, _ := r.GroupRowInfo(4)
			assert.Equal(t, second, key)
			assert.False(t, open)
			assert.Equal(t, 9, r.RowCount())
		})
	}
}

// A state with no collapsed groups expands them all, one that doesn't say
// leaves them, and a grid without grouping ignores the list.
func TestGridState_CollapsedRowGroupsEmptyOrUnsaid(t *testing.T) {
	g := newTestGrid(t, groupRows(), []*ColumnDef{{Field: "s"}})
	g.API().SetGridState(&GridState{CollapsedRowGroups: []string{"a"}})
	assert.Equal(t, 9, g.RowCount())

	g.API().SetRowGroupColumn("s")
	open := roundTrip(t, g)
	g.API().CollapseAllGroups()
	require.Equal(t, 3, g.RowCount())
	g.API().SetGridState(&GridState{})
	assert.Equal(t, 3, g.RowCount())
	g.API().SetGridState(open)
	assert.Equal(t, 12, g.RowCount())
}

// popupEntry is the text field of the filter popup on show.
func popupEntry(t *testing.T, c core.Canvas) *widget.Entry {
	t.Helper()
	top := c.Overlays().Top()
	require.NotNil(t, top, "a popup shows")
	for _, o := range test.LaidOutObjects(top) {
		if e, ok := o.(*widget.Entry); ok {
			return e
		}
	}
	t.Fatal("the popup has no field")
	return nil
}

// The text typed in the filter popup or the floating filter row is saved and
// restored, telling no callback; a func the app set is neither saved nor
// cleared.
func TestGridState_TextFilters(t *testing.T) {
	data := []map[string]any{{"a": "Ann", "b": "x1", "c": 1}, {"a": "Anton", "b": "x2", "c": 2}, {"a": "Bob", "b": "x2", "c": 3}}
	cols := func() []*ColumnDef { return []*ColumnDef{{Field: "a"}, {Field: "b"}, {Field: "c"}} }
	g := newTestGrid(t, data, cols())
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(600, 400))

	g.ShowFilterPopup(0, geo.NewPos(10, 10))
	e := popupEntry(t, w.Canvas())
	test.Type(e, "AN")
	e.OnSubmitted()(e.Text())
	g.OnFloatingFilterChanged(1, "2")
	g.API().SetColumnFilter("c", func(any) bool { return true })
	s := roundTrip(t, g)
	assert.Equal(t, map[string]string{"a": "AN", "b": "2"}, s.TextFilters)
	require.Equal(t, 1, g.RowCount())

	r := newTestGrid(t, data, cols())
	r.SetOnFilterChanged(func() { t.Error("a restore tells no callback") })
	s.TextFilters["gone"] = "x" // a column since removed
	r.API().SetGridState(s)
	assert.Equal(t, 1, r.RowCount())
	assert.Equal(t, "Anton", r.DisplayRowData(0).(map[string]any)["a"])
	assert.True(t, r.IsFilterActive(0))
	assert.Equal(t, map[string]string{"a": "AN", "b": "2"}, r.API().GetGridState().TextFilters)

	r.API().SetGridState(&GridState{})
	assert.Equal(t, 1, r.RowCount(), "a state that doesn't say leaves the filters")

	r.SetOnFilterChanged(nil)
	r.API().SetColumnFilter("c", func(v any) bool { return v != 3 })
	r.API().SetGridState(roundTrip(t, newTestGrid(t, data, cols())))
	assert.False(t, r.IsFilterActive(0))
	assert.True(t, r.IsFilterActive(2), "the app's own filter stays")
	assert.Equal(t, 2, r.RowCount())
}

// The filter popup opens with the text the column is filtered by.
func TestDataGrid_FilterPopupShowsTheFilter(t *testing.T) {
	g := newTestGrid(t, []map[string]any{{"a": "x"}}, []*ColumnDef{{Field: "a"}})
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(600, 400))
	g.API().SetGridState(&GridState{TextFilters: map[string]string{"a": "x"}})
	g.ShowFilterPopup(0, geo.NewPos(10, 10))
	assert.Equal(t, "x", popupEntry(t, w.Canvas()).Text())
}

// The floating filter fields show each column's filter: one that was restored,
// typed in the popup or cleared, and after a move the field of the column it is
// on. Showing it reports nothing as typed.
func TestDataGrid_FloatingFilterShowsTheFilter(t *testing.T) {
	g := newTestGrid(t, []map[string]any{{"a": "x", "b": "y"}}, []*ColumnDef{{Field: "a"}, {Field: "b"}})
	setOptions(g, func(o *GridOptions) { o.FloatingFilters = true })
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(600, 400))
	var fields []*widget.Entry
	for _, e := range lookOf(t, g).entries {
		fields = append(fields, e.(*widget.Entry))
	}
	require.Len(t, fields, 2)

	told := 0
	g.SetOnFilterChanged(func() { told++ })
	g.API().SetGridState(&GridState{TextFilters: map[string]string{"a": "x"}})
	frame(g)
	assert.Equal(t, []string{"x", ""}, []string{fields[0].Text(), fields[1].Text()})
	assert.Zero(t, told)

	g.API().MoveColumn(0, 1)
	frame(g)
	assert.Equal(t, []string{"", "x"}, []string{fields[0].Text(), fields[1].Text()})
	assert.Zero(t, told)

	g.API().ClearFilters()
	frame(g)
	assert.Equal(t, []string{"", ""}, []string{fields[0].Text(), fields[1].Text()})

	test.Type(fields[0], "y")
	assert.Equal(t, 1, told, "typing still reports")
	assert.Equal(t, map[string]string{"b": "y"}, g.API().GetGridState().TextFilters)
	assert.Equal(t, "y", fields[0].Text())

	fields[0].TypedShortcut(&bellui.ShortcutUndo{})
	assert.Empty(t, fields[0].Text(), "what was typed can be undone")
	test.Type(fields[0], "y")

	g.API().ClearFilters()
	frame(g)
	assert.Empty(t, fields[0].Text(), "a typed filter cleared from outside leaves its field")
}
