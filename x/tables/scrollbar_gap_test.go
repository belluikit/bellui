package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// The vertical scrollbar is never drawn over the last column (#1672): the
// main band keeps a gap the bar's width after its last column, and a flex
// column fills only up to it. The gap is there whether or not the rows
// overflow, so the columns don't move sideways when a list grows past one
// screen; nothing scrolls sideways either.
func TestDataGrid_LastColumnClearsTheScrollBar(t *testing.T) {
	ends := map[int]float32{}
	for _, rows := range []int{1, 60} { // without and with the vertical bar
		data := make([]map[string]any, rows)
		for i := range data {
			data[i] = map[string]any{"a": "▶", "b": "song", "c": i}
		}
		g := newTestGrid(t, data, []*ColumnDef{
			{Field: "a", Width: 48},
			{Field: "b", Width: 60, MinWidth: 60, Flex: 1},
			{Field: "c", Width: 78, Type: ColumnNumber},
		})
		w := test.NewWindow(g)
		t.Cleanup(w.Close)
		w.Resize(geo.NewSize(411, 400))
		barW := g.scrollBarGap()
		require.Positive(t, barW, "the theme has a scrollbar width")

		x, cw := drawnCell(t, g, 0, 2)
		ends[rows] = x + cw
		assert.InDelta(t, g.Size().Width-barW, x+cw, 0.01, "%d rows: the last column ends a bar's width short of the edge", rows)
		assert.InDelta(t, g.Size().Width, bandWidth(g), 0.01, "%d rows: the band, gap included, fills the grid, so nothing scrolls sideways", rows)
	}
	assert.Equal(t, ends[1], ends[60], "the last column ends in the same place with and without the bar")
	t.Logf("scrollbar gap: the last column ends at %v either way", ends[60])
}

// Right to left the vertical bar is on the grid's left (#1496) and the grid
// is mirrored (#779), so the gap after the last column is on the left too,
// under the bar: the last column ends a bar's width from the grid's trailing
// edge in either direction, and the first column starts at its leading edge.
func TestDataGrid_LastColumnClearsTheScrollBarRTL(t *testing.T) {
	checked := 0
	gridDirectionsRows(t, 60, geo.NewSize(411, 400), func(g *DataGrid) {
		g.SetColumnDefs([]*ColumnDef{
			{Field: "a", Width: 48},
			{Field: "b", Width: 60, MinWidth: 60, Flex: 1},
			{Field: "c", Width: 78},
		})
		g.ResolveColumns()
	}, func(t *testing.T, rtl bool, g *DataGrid, _ bellui.Window) {
		width, barW := g.Size().Width, g.scrollBarGap()
		first, last := drawnCellRect(t, g, 0, 0), drawnCellRect(t, g, 0, 2)
		// the trailing edge's distance: from the right left to right, from the left right to left
		trailing := width - last.x - last.w
		if rtl {
			trailing = last.x
		}
		assert.InDelta(t, barW, trailing, 0.01, "rtl %v: the last column ends a bar's width from the trailing edge", rtl)
		assert.InDelta(t, 0, first.leading(rtl, width), 0.01, "rtl %v: the first column starts at the leading edge", rtl)
		checked++
	})
	assert.Equal(t, 3, checked, "ltr, rtl and an rtl scope")
}
