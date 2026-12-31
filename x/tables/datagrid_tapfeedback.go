package tables

import (
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2/render"
)

// Tap feedback (#1763): while OnCellClicked is set, the grid shows that its
// rows take taps, as a list does. A press on a row shows the MD3 pressed
// state across the whole row, every band, and releases on lift; on the
// desktop the row under the mouse shows the hover state layer and the cursor
// over it is the pointer. GridOptions.HideTapFeedback turns all of it off,
// for a grid where only some cells act, where a whole-row highlight would say
// the whole row does something.
//
// Both layers lie above the cell bands and the rows kept in view at an edge, so
// they cover a row's cells in every band. A group header shows neither. The
// press is the toolkit's own (widget.PressTarget, as Hyperlink and Chip), on
// one ripple the grid places over the pressed row; the grid is not a
// PressTarget itself, as it has press handlers of its own, which call it.

// showsTapFeedback reports whether the grid shows that its rows take taps.
func (g *DataGrid) showsTapFeedback() bool {
	return g.cellClicked.Heard() && !g.options.HideTapFeedback && !g.disabled
}

// tapRowAt is the display row a tap at p, in the grid's coordinates, would
// fire OnCellClicked on, or -1. It follows Tapped: not on the header, a group
// header, a disclosure chevron, a grey grip (whose tap shows a hint), the
// row's checkbox (its own tap), or while a row is open (a tap closes it).
func (g *DataGrid) tapRowAt(p geo.Position) int {
	if !g.showsTapFeedback() || g.swipe.src >= 0 {
		return -1
	}
	top := g.bodyTop()
	if p.Y < top || p.Y >= top+g.bodyHeight(g.Size().Height) {
		return -1
	}
	if g.greyGripAt(p) >= 0 {
		return -1
	}
	if g.detailToggleAt(p) >= 0 || g.treeToggleAt(p) >= 0 || g.groupRowAt(p) >= 0 || g.selectionBoxRowAt(p) >= 0 {
		return -1
	}
	id := g.cellAtPosition(p)
	if id.Row < 0 || id.Col < 0 || g.IsGroupRow(id.Row) {
		return -1
	}
	return id.Row
}

// rowBand is where display row row's cells are drawn across the grid, cut to
// the body, and false when none of it shows. It spans the grid's width, so it
// is the same right to left.
func (g *DataGrid) rowBand(row int) (geo.Position, geo.Size, bool) {
	if row < 0 || row >= g.RowCount() {
		return geo.Position{}, geo.Size{}, false
	}
	size := g.Size()
	top := g.bodyTop()
	y, h := g.drawnRowY(row)
	h -= g.DetailBandHeight(row)
	// A row under those at an edge is cut by them; they are whole themselves.
	stuck := g.stuckRows()
	for _, s := range stuck {
		if s.row == row {
			return geo.NewPos(0, top+s.y), geo.NewSize(size.Width, s.h), size.Width > 0
		}
	}
	from, to := stuckEdges(stuck, g.bodyHeight(size.Height))
	y0, y1 := top+max(y, from), top+min(y+h, to)
	if y1 <= y0 || size.Width <= 0 {
		return geo.Position{}, geo.Size{}, false
	}
	return geo.NewPos(0, y0), geo.NewSize(size.Width, y1-y0), true
}

// tapPressShape is where the pressed state shows: over the pressed row, in
// OnSurface, as a list row's (widget.rowPressShape). It is asked at each
// press, after the handler set pressRow.
func (g *DataGrid) tapPressShape() (widget.PressShape, bool) {
	if g.pressRow < 0 || !g.showsTapFeedback() {
		return widget.PressShape{}, false
	}
	pos, size, ok := g.rowBand(g.pressRow)
	if !ok {
		return widget.PressShape{}, false
	}
	return widget.PressShape{Pos: pos, Size: size, Content: theme.Color(theme.ColorNameOnSurface)}, true
}

// pressTapRow starts the pressed state on the row under p, if a tap there
// fires OnCellClicked. press is the PressTarget's handler for the event.
func (g *DataGrid) pressTapRow(p geo.Position, press func()) {
	g.pressRow = g.tapRowAt(p)
	if g.pressRow >= 0 {
		press()
	}
}

// cancelTapPress ends a row's pressed state with nothing left: the touch
// became a scroll, a drag, a hold or a swipe, the pointer left, or the grid
// was disabled.
func (g *DataGrid) cancelTapPress() {
	g.pressRow = -1
	widget.CancelPress(&g.tapPress)
}

// releaseTapPress ends a row's press with its release.
func (g *DataGrid) releaseTapPress(release func()) {
	if g.pressRow >= 0 {
		g.pressRow = -1
		release()
	}
}

// PressedRow reports the display row that shows the pressed state, between a
// press and its release or cancel, or -1.
func (g *DataGrid) PressedRow() int {
	if g.tapRipple == nil || !g.tapRipple.Visible() {
		return -1
	}
	return g.pressRow
}

// newHoverTint makes the hover state layer over the row under the mouse.
func newHoverTint() *canvas.Rectangle {
	r := canvas.NewRectangle(nil)
	r.Hide()
	return r
}

// hoverRow is the display row under the mouse that a click would fire
// OnCellClicked on, or -1.
func (g *DataGrid) hoverRow() int {
	if !g.hovering {
		return -1
	}
	return g.tapRowAt(g.lastMousePos)
}

// layoutHoverTint places the hover state layer over hoverRow, and hides it
// when there is none.
func (g *DataGrid) layoutHoverTint() {
	r := g.hoverTint
	if r == nil {
		return
	}
	pos, size, ok := g.rowBand(g.hoverRow())
	if !ok {
		r.Hide()
		return
	}
	r.SetFillColor(render.ResolveThemeColors().Hover)
	r.Move(pos)
	r.Resize(size)
	r.Show()
	r.Refresh()
}

// RowHovered reports the display row the hover state layer shows on, or -1.
func (g *DataGrid) RowHovered() int {
	if g.hoverTint == nil || !g.hoverTint.Visible() {
		return -1
	}
	return g.hoverRow()
}

// tapCursor is the pointer over a row a click fires OnCellClicked on.
func (g *DataGrid) tapCursor() (desktop.Cursor, bool) {
	if g.hoverRow() < 0 {
		return nil, false
	}
	return desktop.PointerCursor, true
}
