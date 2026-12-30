//go:build (ci || android || ios || mobile) && !wasm

package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

const tooLong = "a value far too long to fit in its column at all"

// tipGrid is a grid whose column a shows text too long for it and column b
// text that fits, laid out alone in a 300x300 window.
func tipGrid(t *testing.T) *DataGrid {
	t.Helper()
	g := newTestGrid(t, manyRows(30), []*ColumnDef{
		{ColID: "a", Field: "n", Width: 100, ValueFormatter: func(any) string { return tooLong }},
		{ColID: "b", Field: "n", Width: 100},
	})
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(300, 300))
	return g
}

// tipAt is the tooltip text the desktop driver would show at p in the grid:
// the deepest object there with a non-empty core.ToolTipable text, as
// updateToolTip finds it.
func tipAt(g *DataGrid, p geo.Position) string {
	c := bellui.CurrentApp().Driver().CanvasForObject(g)
	o, _, _ := driver.ObjectAtPositionMatching(c, p, func(o core.CanvasObject) bool {
		tt, ok := o.(core.ToolTipable)
		return ok && tt.ToolTip() != ""
	})
	if o == nil {
		return ""
	}
	return o.(core.ToolTipable).ToolTip()
}

// cellPoint is the middle of display row row in absolute column col.
func tipPoint(g *DataGrid, row, col int) geo.Position {
	y, h := g.viewport.RowY(row)
	x := float32(40)
	if col == 1 {
		x = 150
	}
	return geo.NewPos(x, g.bodyTop()+y-g.offset.Y+h/2)
}

// A cut-short cell offers its text as a hover tooltip to the toolkit, which
// shows it in a bubble that takes neither focus nor clicks; a cell that fits
// offers none, and hovering opens no PopUp of the grid's own (#1546). The
// grid's PopUp took the keyboard focus and the next click while it showed.
func TestDataGrid_TooltipsAreTheToolkits(t *testing.T) {
	g := tipGrid(t)
	assert.Equal(t, tooLong, tipAt(g, tipPoint(g, 2, 0)))
	assert.Empty(t, tipAt(g, tipPoint(g, 2, 1)), "text that fits has no tooltip")

	c := bellui.CurrentApp().Driver().CanvasForObject(g)
	require.NotNil(t, c)
	before := len(c.Overlays().List())
	g.HoverMoved(&event.HoverEvent{PointEvent: event.PointEvent{Position: tipPoint(g, 2, 0)}})
	assert.Equal(t, before, len(c.Overlays().List()), "hovering opened a PopUp of the grid's own")

	// An explicit TooltipGetter wins over the cut-short text.
	g.ColumnDefs[0].TooltipGetter = func(any) string { return "from the getter" }
	g.ResolveColumns()
	assert.Equal(t, "from the getter", tipAt(g, tipPoint(g, 2, 0)))

	g.Disable()
	assert.Empty(t, tipAt(g, tipPoint(g, 2, 0)), "a disabled grid offers no tooltip")
}

// A pinned cell offers its tooltip the same way.
func TestDataGrid_PinnedCellTooltip(t *testing.T) {
	g := tipGrid(t)
	g.API().SetColumnPinned("a", PinLeft)
	assert.Equal(t, tooLong, tipAt(g, tipPoint(g, 2, 0)))
}
