package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

// realizedCell returns the accessible host of the cell drawn at display row
// and absolute column.
func realizedCell(t *testing.T, g *DataGrid, row, col int) core.AccessibleActioner {
	t.Helper()
	g.scrollToCell(CellID{Row: row, Col: col})
	for _, o := range drawnBy(g.cellsWidget).Objects() {
		if gi, ok := o.(core.AccessibleGridItem); ok {
			if r, c := gi.AccessibleCellPosition(); r == row && c == col {
				return o.(core.AccessibleActioner)
			}
		}
	}
	require.FailNow(t, "no realized cell", "row %d col %d", row, col)
	return nil
}

// pressLike is the action a screen reader's activation runs: the platform
// bridges take a node's first press, toggle, select or dismiss action
// (a11yPressAction, mobileA11yPressAction).
func pressLike(acts []core.AccessibleAction) string {
	for _, a := range acts {
		switch a.Name {
		case core.ActionPress, core.ActionToggle, core.ActionSelect, core.ActionDismiss:
			return a.Name
		}
	}
	return ""
}

// A screen reader's activation of a cell is a tap: it reaches OnCellClicked
// (#1891). DaySong's lists play a song from a ▶ cell and open its details from
// the title, with no selection; under VoiceOver a double-tap ran "select",
// which such a grid ignores, so nothing happened.
func TestDataGrid_ActivatingACellClicksIt(t *testing.T) {
	for _, mode := range []SelectionMode{SelectionNone, SelectionSingleRow} {
		g := newTestGrid(t, manyRows(20), []*ColumnDef{
			{ColID: "play", Field: "n", Width: 60},
			{ColID: "title", Field: "n", Width: 120},
		})
		g.SetSelectionMode(mode)
		var clicked []CellID
		g.SetOnCellClicked(func(id CellID) { clicked = append(clicked, id) })
		w := test.NewTempWindow(t, g)
		w.Resize(g.MinSize().AddWidthHeight(200, 400))

		for _, col := range []int{0, 1} {
			cell := realizedCell(t, g, 3, col)
			acts := cell.AccessibleActions()
			require.Equal(t, core.ActionPress, pressLike(acts), "mode %v: activation presses", mode)
			cell.PerformAccessibleAction(pressLike(acts))
		}
		assert.Equal(t, []CellID{{Row: 3, Col: 0}, {Row: 3, Col: 1}}, clicked, "mode %v", mode)
		if mode == SelectionSingleRow {
			assert.True(t, g.IsSelected(3, 1), "a press selects as a tap does")
		}

		// "select" alone still only selects.
		clicked = nil
		realizedCell(t, g, 5, 1).PerformAccessibleAction(core.ActionSelect)
		assert.Empty(t, clicked, "mode %v: select is not a click", mode)
	}
}

// A grid with no OnCellClicked offers no "press", so activation keeps
// selecting as before.
func TestDataGrid_NoClickCallbackNoPress(t *testing.T) {
	g := newTestGrid(t, manyRows(5), []*ColumnDef{{ColID: "n", Field: "n", Width: 120}})
	g.SetSelectionMode(SelectionSingleRow)
	w := test.NewTempWindow(t, g)
	w.Resize(g.MinSize().AddWidthHeight(200, 300))

	cell := realizedCell(t, g, 1, 0)
	assert.Equal(t, core.ActionSelect, pressLike(cell.AccessibleActions()))
	cell.PerformAccessibleAction(core.ActionPress) // not offered: ignored
	assert.False(t, g.IsSelected(1, 0))
	cell.PerformAccessibleAction(core.ActionSelect)
	assert.True(t, g.IsSelected(1, 0))
}

// A disabled grid ignores an activation, as it ignores a tap.
func TestDataGrid_DisabledGridIgnoresPress(t *testing.T) {
	g := newTestGrid(t, manyRows(5), []*ColumnDef{{ColID: "n", Field: "n", Width: 120}})
	clicks := 0
	g.SetOnCellClicked(func(CellID) { clicks++ })
	w := test.NewTempWindow(t, g)
	w.Resize(g.MinSize().AddWidthHeight(200, 300))

	cell := realizedCell(t, g, 1, 0)
	g.Disable()
	cell.PerformAccessibleAction(core.ActionPress)
	g.ClickCell(1, 0) // called directly, as an app may
	assert.Zero(t, clicks)
	g.Enable()
	g.ClickCell(1, 0)
	assert.Equal(t, 1, clicks, "enabled again, it clicks")
}
