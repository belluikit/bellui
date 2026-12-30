package tables

import (
	"slices"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// The grid's events. Each has a handler, which SetOn replaces, and listeners, which
// Add adds: the handler is called first, then the listeners in the order they were
// added.

// OnSelectionChanged returns the handler of SetOnSelectionChanged.
func (g *DataGrid) OnSelectionChanged() func(rows []int) { return g.selectionChanged.Handler() }

// SetOnSelectionChanged sets the handler that is called when the selection changes.
// It is given the selected rows as source rows, so they still name the same rows
// after a sort, a filter or a change of page.
func (g *DataGrid) SetOnSelectionChanged(f func(rows []int)) { g.selectionChanged.Set(f, f != nil) }

// AddSelectionChangedListener adds a function that is called after the handler of
// SetOnSelectionChanged, and returns what removes it.
func (g *DataGrid) AddSelectionChangedListener(f func(rows []int)) (remove func()) {
	return g.selectionChanged.Add(f)
}

// OnCellClicked returns the handler of SetOnCellClicked.
func (g *DataGrid) OnCellClicked() func(id CellID) { return g.cellClicked.Handler() }

// SetOnCellClicked sets the handler that is called when a cell is clicked or
// tapped. While there is one, or a listener, the rows show that they take taps: see
// [GridOptions].HideTapFeedback.
func (g *DataGrid) SetOnCellClicked(f func(id CellID)) {
	g.cellClicked.Set(f, f != nil)
	g.clicksChanged()
}

// AddCellClickedListener adds a function that is called after the handler of
// SetOnCellClicked, and returns what removes it.
func (g *DataGrid) AddCellClickedListener(f func(id CellID)) (remove func()) {
	leave := g.cellClicked.Add(f)
	g.clicksChanged()
	return func() {
		leave()
		g.clicksChanged()
	}
}

func (g *DataGrid) fireCellClicked(id CellID) {
	g.cellClicked.Fire(func(f func(id CellID)) { f(id) })
}

// OnCellDoubleClicked returns the handler of SetOnCellDoubleClicked.
func (g *DataGrid) OnCellDoubleClicked() func(id CellID) { return g.cellDoubleClicked.Handler() }

// SetOnCellDoubleClicked sets the handler that is called when a cell is
// double-clicked, before the edit that starts.
func (g *DataGrid) SetOnCellDoubleClicked(f func(id CellID)) { g.cellDoubleClicked.Set(f, f != nil) }

// AddCellDoubleClickedListener adds a function that is called after the handler of
// SetOnCellDoubleClicked, and returns what removes it.
func (g *DataGrid) AddCellDoubleClickedListener(f func(id CellID)) (remove func()) {
	return g.cellDoubleClicked.Add(f)
}

func (g *DataGrid) fireCellDoubleClicked(id CellID) {
	g.cellDoubleClicked.Fire(func(f func(id CellID)) { f(id) })
}

// OnRowActivated returns the handler of SetOnRowActivated.
func (g *DataGrid) OnRowActivated() func(sourceRow int) { return g.rowActivated.Handler() }

// SetOnRowActivated sets the handler that is called when the user presses Enter or
// Space on the focused row: what a click on it is with the pointer, which goes to
// OnCellClicked. On a group header, a row with a detail or a tree row that can
// open, those keys open and close it instead. It is given the source row, which is
// the same after a sort, a filter or a change of page.
func (g *DataGrid) SetOnRowActivated(f func(sourceRow int)) { g.rowActivated.Set(f, f != nil) }

// AddRowActivatedListener adds a function that is called after the handler of
// SetOnRowActivated, and returns what removes it.
func (g *DataGrid) AddRowActivatedListener(f func(sourceRow int)) (remove func()) {
	return g.rowActivated.Add(f)
}

func (g *DataGrid) fireRowActivated(sourceRow int) {
	g.rowActivated.Fire(func(f func(sourceRow int)) { f(sourceRow) })
}

// OnCellSecondaryTapped returns the handler of SetOnCellSecondaryTapped.
func (g *DataGrid) OnCellSecondaryTapped() func(id CellID, e *event.PointEvent) {
	return g.cellSecondaryTapped.Handler()
}

// SetOnCellSecondaryTapped sets the handler that is called when a cell is
// right-clicked, tapped with two fingers or held. Show a menu at
// e.AbsolutePosition, for example with widget.ShowPopUpMenuAtPosition. Without a
// handler the grid shows the row's swipe actions, if it has any. The header keeps
// its own menu.
func (g *DataGrid) SetOnCellSecondaryTapped(f func(id CellID, e *event.PointEvent)) {
	g.cellSecondaryTapped.Set(f, f != nil)
}

// AddCellSecondaryTappedListener adds a function that is called after the handler
// of SetOnCellSecondaryTapped, and returns what removes it.
func (g *DataGrid) AddCellSecondaryTappedListener(f func(id CellID, e *event.PointEvent)) (remove func()) {
	return g.cellSecondaryTapped.Add(f)
}

func (g *DataGrid) fireCellSecondaryTapped(id CellID, e *event.PointEvent) {
	g.cellSecondaryTapped.Fire(func(f func(id CellID, e *event.PointEvent)) { f(id, e) })
}

// OnCellContextMenu returns the handler of SetOnCellContextMenu.
func (g *DataGrid) OnCellContextMenu() func(id CellID, anchor geo.Position) {
	return g.cellContextMenu.Handler()
}

// SetOnCellContextMenu sets the handler that is called when the Menu key or
// Shift+F10 is pressed: OnCellSecondaryTapped for the keyboard. The focused cell
// was scrolled into view and selected before. It is given that cell, by display
// row, as OnCellSecondaryTapped is ([DataGrid.SourceRow] gives the source row), and
// the cell's bottom left corner in the window, for widget.ShowPopUpMenuAtPosition.
// Without a handler the grid shows the row's swipe actions, if it has any.
func (g *DataGrid) SetOnCellContextMenu(f func(id CellID, anchor geo.Position)) {
	g.cellContextMenu.Set(f, f != nil)
}

// AddCellContextMenuListener adds a function that is called after the handler of
// SetOnCellContextMenu, and returns what removes it.
func (g *DataGrid) AddCellContextMenuListener(f func(id CellID, anchor geo.Position)) (remove func()) {
	return g.cellContextMenu.Add(f)
}

func (g *DataGrid) fireCellContextMenu(id CellID, anchor geo.Position) {
	g.cellContextMenu.Fire(func(f func(id CellID, anchor geo.Position)) { f(id, anchor) })
}

// OnSortChanged returns the handler of SetOnSortChanged.
func (g *DataGrid) OnSortChanged() func(model []SortItem) { return g.sortChanged.Handler() }

// SetOnSortChanged sets the handler that is called when the grid is sorted another
// way. It is given what it is sorted by, nothing if by none.
func (g *DataGrid) SetOnSortChanged(f func(model []SortItem)) { g.sortChanged.Set(f, f != nil) }

// AddSortChangedListener adds a function that is called after the handler of
// SetOnSortChanged, and returns what removes it.
func (g *DataGrid) AddSortChangedListener(f func(model []SortItem)) (remove func()) {
	return g.sortChanged.Add(f)
}

func (g *DataGrid) fireSortChanged(model []SortItem) {
	g.sortChanged.Fire(func(f func(model []SortItem)) { f(slices.Clone(model)) })
}

// OnFilterChanged returns the handler of SetOnFilterChanged.
func (g *DataGrid) OnFilterChanged() func() { return g.filterChanged.Handler() }

// SetOnFilterChanged sets the handler that is called when a column filter or the
// quick filter changes.
func (g *DataGrid) SetOnFilterChanged(f func()) { g.filterChanged.Set(f, f != nil) }

// AddFilterChangedListener adds a function that is called after the handler of
// SetOnFilterChanged, and returns what removes it.
func (g *DataGrid) AddFilterChangedListener(f func()) (remove func()) {
	return g.filterChanged.Add(f)
}

func (g *DataGrid) fireFilterChanged() {
	g.filterChanged.Fire(func(f func()) { f() })
}

// OnCellValueChanged returns the handler of SetOnCellValueChanged.
func (g *DataGrid) OnCellValueChanged() func(id CellID, oldValue, newValue any) {
	return g.cellValueChanged.Handler()
}

// SetOnCellValueChanged sets the handler that is called when an edit ends with
// another value, and when one is undone or redone. The app stores the new value.
func (g *DataGrid) SetOnCellValueChanged(f func(id CellID, oldValue, newValue any)) {
	g.cellValueChanged.Set(f, f != nil)
}

// AddCellValueChangedListener adds a function that is called after the handler of
// SetOnCellValueChanged, and returns what removes it.
func (g *DataGrid) AddCellValueChangedListener(f func(id CellID, oldValue, newValue any)) (remove func()) {
	return g.cellValueChanged.Add(f)
}

func (g *DataGrid) fireCellValueChanged(id CellID, oldValue, newValue any) {
	g.cellValueChanged.Fire(func(f func(id CellID, oldValue, newValue any)) { f(id, oldValue, newValue) })
}

// OnRowMoved returns the handler of SetOnRowMoved.
func (g *DataGrid) OnRowMoved() func(fromSourceRow, toSourceRow int) { return g.rowMoved.Handler() }

// SetOnRowMoved sets the handler that is called when the user moves a row, which
// [GridOptions].RowDragEnabled allows, and when [DataGrid.MoveRow] does. The app
// removes the row at fromSourceRow and inserts it where toSourceRow is, so it ends
// up at that place. What the grid keeps by source row (selection, cursor, open
// details) moves the same way.
func (g *DataGrid) SetOnRowMoved(f func(fromSourceRow, toSourceRow int)) { g.rowMoved.Set(f, f != nil) }

// AddRowMovedListener adds a function that is called after the handler of
// SetOnRowMoved, and returns what removes it.
func (g *DataGrid) AddRowMovedListener(f func(fromSourceRow, toSourceRow int)) (remove func()) {
	return g.rowMoved.Add(f)
}

func (g *DataGrid) fireRowMoved(fromSourceRow, toSourceRow int) {
	g.rowMoved.Fire(func(f func(fromSourceRow, toSourceRow int)) { f(fromSourceRow, toSourceRow) })
}

// OnVisibleRowsChanged returns the handler of SetOnVisibleRowsChanged.
func (g *DataGrid) OnVisibleRowsChanged() func(first, last int) {
	return g.visibleRowsChanged.Handler()
}

// SetOnVisibleRowsChanged sets the handler that is called when other rows are in
// view: after a scroll, a resize or new data. It is given the first and last
// display row, both in view, or 0 and -1 when there are none. An app that loads its
// rows in pages compares last with RowCount, and fetches the next page when it
// comes near.
func (g *DataGrid) SetOnVisibleRowsChanged(f func(first, last int)) {
	g.visibleRowsChanged.Set(f, f != nil)
}

// AddVisibleRowsChangedListener adds a function that is called after the handler of
// SetOnVisibleRowsChanged, and returns what removes it.
func (g *DataGrid) AddVisibleRowsChangedListener(f func(first, last int)) (remove func()) {
	return g.visibleRowsChanged.Add(f)
}

func (g *DataGrid) fireVisibleRowsChanged(first, last int) {
	g.visibleRowsChanged.Fire(func(f func(first, last int)) { f(first, last) })
}

// clicksChanged makes the rows show that they take taps, or no longer.
func (g *DataGrid) clicksChanged() {
	heard := g.cellClicked.Heard()
	if g.clicks == heard {
		return
	}
	g.clicks = heard
	if !heard {
		g.cancelTapPress()
	}
	g.redraw()
}

// The buttons a row reveals when a finger swipes it sideways (#1483). Leading ones sit
// at the row's leading edge, the left, or the right in a right-to-left layout, and a
// swipe away from that edge uncovers them. Trailing ones sit at the other edge.
//
// A sideways touch drag scrolls the body while the body can move that way. One that
// starts with the body already at that edge, or on a grid that fits its width, swipes
// the row under the finger instead; a drag that scrolls into the edge stays a scroll.
// Released past half its actions, or flicked open, the row stays open; otherwise it
// slides back. A tap anywhere on the grid, a scroll (at once, before the body moves) or
// new data close an open row, and a sideways drag on it moves it again. Group headers,
// detail bands and a disabled grid do not swipe, and a mouse drag never does: on the
// desktop the actions are in the context menu (see RowSwipeAction).
//
// A swipe must start off the body's vertical scroll bar. A drag that starts on the
// bar's strip, theme.SizeNameScrollBar wide at the body's trailing edge, never reaches
// the grid, so the row under it does not swipe. This is left as it is on purpose (owner,
// 2026-11-29, #1568). It is measured on a desktop touchscreen; phones are not checked.
//
// A finger held still before it moves tints the row, and the drag that follows decides
// what the hold does (owner, 2026-11-29, #1590): sideways it swipes the row as above; up
// or down it lifts the row and moves it where rows can be reordered
// (GridOptions.RowDragEnabled), and scrolls the body where they can't. Released without
// a drag, a hold opens the context menu.

// LeadingSwipeActions returns the function that gives a row its buttons at its
// leading edge, the left, or the right in a right-to-left layout, or nil.
func (g *DataGrid) LeadingSwipeActions() func(sourceRow int) []RowSwipeAction {
	return g.leadingSwipeActions
}

// SetLeadingSwipeActions sets the function that returns the buttons a swipe
// uncovers at its leading edge, the left, or the right in a right-to-left layout,
// for a source row. The first is the outermost. Nil, or an empty list, means none.
// The grid asks when a swipe on the row starts. A row that is open closes.
func (g *DataGrid) SetLeadingSwipeActions(actions func(sourceRow int) []RowSwipeAction) {
	g.leadingSwipeActions = actions
	g.closeSwipe(false)
	g.redraw()
}

// TrailingSwipeActions returns the function that gives a row its buttons at its
// trailing edge, the right, or the left in a right-to-left layout, or nil.
func (g *DataGrid) TrailingSwipeActions() func(sourceRow int) []RowSwipeAction {
	return g.trailingSwipeActions
}

// SetTrailingSwipeActions sets the function that returns the buttons a swipe
// uncovers at its trailing edge, the right, or the left in a right-to-left layout,
// for a source row. The first is the outermost. Nil, or an empty list, means none.
// The grid asks when a swipe on the row starts. A row that is open closes.
func (g *DataGrid) SetTrailingSwipeActions(actions func(sourceRow int) []RowSwipeAction) {
	g.trailingSwipeActions = actions
	g.closeSwipe(false)
	g.redraw()
}
