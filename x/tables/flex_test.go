package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// flexGrid is a grid of cols in a window width wide, and the window.
func flexGrid(t *testing.T, width float32, cols []*ColumnDef) (*DataGrid, bellui.Window) {
	t.Helper()
	data := []map[string]any{{"a": 1, "b": 2, "c": 3, "d": 4}}
	g := newTestGrid(t, data, cols)
	w := test.NewWindow(g)
	t.Cleanup(w.Close)
	w.Resize(geo.NewSize(width, 300))
	return g, w
}

// bandWidth is how wide the main band's content is: what the grid scrolls
// sideways when it is wider than the grid.
func bandWidth(g *DataGrid) float32 { return g.viewport.ContentSize().Width }

// A flex column takes the width the fixed columns leave, so the band fills
// the grid exactly, at any width, and again after the window is resized
// (#1659). Before, Flex was ignored and the column was drawn 100 wide.
func TestDataGrid_FlexFillsTheGrid(t *testing.T) {
	g, w := flexGrid(t, 411, []*ColumnDef{
		{Field: "a", Width: 48},
		{Field: "b", Width: 60, MinWidth: 60, Flex: 1},
		{Field: "c", Width: 78},
	})
	pad := g.cellPadding()
	checks := 0
	for _, width := range []float32{411, 320, 600, 393} {
		w.Resize(geo.NewSize(width, 300))
		gw := g.Size().Width
		require.Greater(t, gw, float32(200), "the grid has a size at %v", width)
		assert.InDelta(t, gw, bandWidth(g), 0.01, "window %v: the band fills the grid", width)
		// the rest, less the gap kept for the vertical scrollbar (#1672)
		assert.InDelta(t, gw-48-78-2*pad-g.scrollBarGap(), g.visibleCol(1).width, 0.01, "window %v: the flex column takes the rest", width)
		assert.Equal(t, []float32{48, 78}, []float32{g.visibleCol(0).width, g.visibleCol(2).width}, "the fixed columns keep their widths")
		checks++
	}
	assert.Equal(t, 4, checks)
}

// Two flex columns share the rest by their factors.
func TestDataGrid_FlexSharesByFactor(t *testing.T) {
	g, _ := flexGrid(t, 600, []*ColumnDef{
		{Field: "a", Width: 48},
		{Field: "b", Flex: 1},
		{Field: "c", Flex: 3},
	})
	b, c := g.visibleCol(1).width, g.visibleCol(2).width
	assert.InDelta(t, 3*b, c, 0.01, "c gets three times b's share")
	assert.InDelta(t, g.Size().Width, bandWidth(g), 0.01)
}

// A flex column stays within its bounds. Held at its maximum, it leaves the
// rest to the other flex column; when even the minimums don't fit, the band
// is wider than the grid, and scrolls, as fixed columns do.
func TestDataGrid_FlexBounds(t *testing.T) {
	g, w := flexGrid(t, 600, []*ColumnDef{
		{Field: "a", Width: 48},
		{Field: "b", Flex: 1, MaxWidth: 100},
		{Field: "c", Flex: 1, MinWidth: 120},
	})
	assert.Equal(t, float32(100), g.visibleCol(1).width, "b at its maximum")
	assert.InDelta(t, g.Size().Width, bandWidth(g), 0.01, "c takes what b leaves")

	w.Resize(geo.NewSize(150, 300))
	assert.Equal(t, float32(120), g.visibleCol(2).width, "c at its minimum")
	assert.Greater(t, bandWidth(g), g.Size().Width, "the band is wider than the grid, so it scrolls")
}

// A flex column the user drags, or the app sizes, keeps that width: it no
// longer flexes when the grid is resized.
func TestDataGrid_FlexStopsWhenSized(t *testing.T) {
	for name, size := range map[string]func(*DataGrid){
		"dragged":   func(g *DataGrid) { dragBorder(g, 1, -40) },
		"the app's": func(g *DataGrid) { g.API().SetColumnWidth("b", 150) },
	} {
		t.Run(name, func(t *testing.T) {
			g, w := flexGrid(t, 600, []*ColumnDef{
				{Field: "a", Width: 48},
				{Field: "b", Width: 60, MinWidth: 60, Flex: 1},
			})
			size(g)
			sized := g.visibleCol(1).width
			w.Resize(geo.NewSize(400, 300))
			assert.Equal(t, sized, g.visibleCol(1).width, "the width it was given")
			assert.NotEqual(t, g.Size().Width, bandWidth(g), "so it no longer fills the grid")
		})
	}
}

// Pinned columns don't flex: they keep their widths, and a main flex column
// fills what the pinned bands leave.
func TestDataGrid_FlexBesidePinned(t *testing.T) {
	g, _ := flexGrid(t, 600, []*ColumnDef{
		{Field: "a", Width: 80, Pinned: PinLeft, Flex: 1},
		{Field: "b", Width: 60, Flex: 1},
		{Field: "c", Width: 70, Pinned: PinRight},
	})
	layout := g.visibleLayout()
	require.Len(t, layout.main, 1)
	assert.Equal(t, float32(80), layout.pinnedLeft[0].width, "a pinned column keeps its width")
	mainX, pinnedRightX, _ := g.bandAnchors(g.Size())
	// pinned-right keeps the vertical bar's gutter at the edge (#1257, #1672)
	assert.InDelta(t, g.Size().Width-70-g.scrollBarGap(), pinnedRightX, 0.01, "the main band ends where pinned-right begins")
	assert.Greater(t, layout.main[0].width, float32(60), "b fills the middle")
	assert.InDelta(t, pinnedRightX-mainX-g.cellPadding(), bandWidth(g), 0.01)
}
