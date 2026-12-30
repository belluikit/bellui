package render

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/widget"
)

// cellHost wraps a realized cell's content object so it is an accessible
// semantic node carrying the cell's role, label, coordinates and selection
// state — mirroring fyne's widget.Table tableCellHost. The default cell
// content is a canvas.Text (not a core.Accessible), so without this wrapper a
// screen reader would see the table's cells as unlabeled, position-less blobs.
//
// It is deliberately not Tappable/Hoverable: the DataGrid's own geometry-based
// hit-testing keeps handling input. Each host owns one content object for its
// lifetime (1:1, like tableCellHost) and is recycled via its renderer's own host
// pool. Both the main renderer (CellsRenderer) and the pinned renderer
// (PinnedCellsRenderer) wrap their cells in this host, so pinned and main cells
// carry identical grid a11y semantics.
//
// Coordinates are display coordinates in current presentation order, in the
// ABSOLUTE column space (pinned-left + main + pinned-right, left to right) that
// AccessibleGridDimensions also reports — the visual/current-view frame
// documented on core.AccessibleGridItem — so they change on sort/filter. Stable
// source identity travels on a separate channel (see the AccessibleIdentified
// follow-up, fyne pre-rebrand tracker #635); it is intentionally not this position.
type cellHost struct {
	widget.BaseWidget

	grid     GridAccess
	content  core.CanvasObject
	row, col int
	// typeName is the cell type its content was made for. A host is only
	// reused, and pooled, as that type: columns can change under a visible
	// cell (hidden, moved, re-resolved), and a renderer handed another
	// type's content panics on it (#1512).
	typeName string
}

var (
	_ core.Accessible           = (*cellHost)(nil)
	_ core.AccessibleGridItem   = (*cellHost)(nil)
	_ core.AccessibleStateful   = (*cellHost)(nil)
	_ core.AccessibleIdentified = (*cellHost)(nil)
	_ core.AccessibleActioner   = (*cellHost)(nil)
)

func newCellHost(grid GridAccess, content core.CanvasObject, typeName string) *cellHost {
	h := &cellHost{grid: grid, content: content, typeName: typeName}
	h.ExtendBaseWidget(h)
	return h
}

func (h *cellHost) CreateRenderer() core.WidgetRenderer {
	h.ExtendBaseWidget(h)
	return widget.NewSimpleRenderer(h.content)
}

// AccessibleRole returns core.RoleTableCell.
func (h *cellHost) AccessibleRole() core.AccessibleRole { return core.RoleTableCell }

// AccessibleLabel returns the cell's full (untruncated) text value.
func (h *cellHost) AccessibleLabel() string {
	return h.grid.AccessibleCellText(h.row, h.col)
}

// AccessibleCellPosition returns the cell's display row and column in current
// presentation order (see core.AccessibleGridItem). The checkbox-selection
// column is rendered at the start of the main (non-pinned) area — visually just
// right of the pinned-left band — so its reported column is that visual slot,
// PinnedLeftCount, matching what a sighted user sees (not absolute 0). Columns
// right of it (main + pinned-right) shift one place right; pinned-left columns
// keep their indices. The checkbox host carries the sentinel internal column
// -1, which maps to the slot.
//
// Internal lookups (label, state, identity) keep using h.col in the unshifted
// column space, so only the coordinate assistive tech sees is adjusted.
func (h *cellHost) AccessibleCellPosition() (row, col int) {
	col = h.col
	if h.grid.ShowCheckboxColumn() {
		pinnedLeft := h.grid.PinnedLeftCount()
		switch {
		case h.col < 0: // the checkbox host itself sits in its visual slot
			col = pinnedLeft
		case h.col >= pinnedLeft: // main + pinned-right shift right of the checkbox
			col = h.col + 1
		} // pinned-left columns (h.col < pinnedLeft) keep their index
	}
	return h.row, col
}

// AccessibleState reports StateSelected when the cell is selected and
// StateFocused when it is the grid's keyboard-focus cursor cell. The focused
// cell is also designated the grid's AT-focused descendant (see
// DataGrid.AccessibleActiveDescendant / pre-rebrand tracker #688); reporting StateFocused here
// keeps the node's own UIA focus property consistent with that designation.
func (h *cellHost) AccessibleState() core.AccessibleState {
	var st core.AccessibleState
	if h.grid.IsSelected(h.row, h.col) {
		st |= core.StateSelected
	}
	if h.grid.IsFocused(h.row, h.col) {
		st |= core.StateFocused
	}
	return st
}

// AccessibleIdentity returns the cell's stable, source-keyed identity so the
// platform bridges track this record across sort/scroll/filter rather than by
// the recycled host object (core.AccessibleIdentified). Nil for synthetic rows.
func (h *cellHost) AccessibleIdentity() any {
	return h.grid.AccessibleCellIdentity(h.row, h.col)
}

// CellToolTipper is what a grid with hover tooltips adds to GridAccess
// (#1546): the tooltip text of a cell, by display row and absolute column, ""
// for none. A cell's host offers it as its core.ToolTipable text, so the
// driver shows it in its own bubble, which takes neither focus nor clicks.
type CellToolTipper interface {
	CellToolTipText(row, col int) string
}

// ToolTip is the cell's hover tooltip (core.ToolTipable), from the grid when
// it is a CellToolTipper.
func (h *cellHost) ToolTip() string {
	if t, ok := h.grid.(CellToolTipper); ok && h.row >= 0 && h.col >= 0 {
		return t.CellToolTipText(h.row, h.col)
	}
	return ""
}

// RowActioner is what a grid with actions on its rows adds to GridAccess: the
// actions a touch user reaches by swiping a row sideways (#1483), and moving
// the row up or down (#1512). Every cell
// of the row offers them, as a screen reader's custom actions, so a user who
// cannot swipe can still choose one. A cell asks for it by type assertion and
// offers only "select" without it.
type RowActioner interface {
	// AccessibleRowActions returns the actions of a display row, nil for none.
	AccessibleRowActions(row int) []core.AccessibleAction
	// PerformAccessibleRowAction runs the action of a display row that one of
	// AccessibleRowActions' entries names.
	PerformAccessibleRowAction(row int, name string)
}

// CellClicker is what a grid that reports clicks adds to GridAccess (#1891).
// A cell of such a grid offers "press", which does what a tap does, so a
// screen-reader user's activation reaches the app's click callback. Without
// it, activation ran "select", which a grid with no selection ignores.
type CellClicker interface {
	// ClicksCells reports whether the grid has a click callback.
	ClicksCells() bool
	// ClickCell does what a tap on the cell at the display row and absolute
	// column does: the tap's selection, then the click callback.
	ClickCell(row, col int)
}

// AccessibleActions returns "press" when the grid reports clicks
// (CellClicker), then the "select" action (mirroring fyne's own
// tableCellHost), then the row's actions when the grid has some
// (RowActioner). "press" comes first because the platform bridges activate a
// node with its first press-like action, and an activation is a tap.
// Declaring "select" is what makes the platform expose the cell's UIA
// SelectionItem pattern — carrying AccessibleState's StateSelected — and lets
// assistive tech select the cell; without it the bridge drops selection state
// on a RoleTableCell entirely.
func (h *cellHost) AccessibleActions() []core.AccessibleAction {
	var actions []core.AccessibleAction
	if c, ok := h.grid.(CellClicker); ok && h.col >= 0 && c.ClicksCells() {
		actions = append(actions, core.AccessibleAction{Name: core.ActionPress, Description: "Activate this cell"})
	}
	actions = append(actions, core.AccessibleAction{Name: core.ActionSelect, Description: "Select this cell"})
	if ra, ok := h.grid.(RowActioner); ok {
		actions = append(actions, ra.AccessibleRowActions(h.row)...)
	}
	return actions
}

// PerformAccessibleAction taps the cell, selects it like a pointer tap would,
// or runs one of the row's actions.
func (h *cellHost) PerformAccessibleAction(name string) {
	if gridDisabled(h.grid) {
		return
	}
	if name == core.ActionSelect {
		h.grid.SelectCell(h.row, h.col)
		return
	}
	if c, ok := h.grid.(CellClicker); ok && name == core.ActionPress && h.col >= 0 {
		c.ClickCell(h.row, h.col)
		return
	}
	if ra, ok := h.grid.(RowActioner); ok {
		ra.PerformAccessibleRowAction(h.row, name)
	}
}
