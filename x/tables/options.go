package tables

import "github.com/belluikit/bellui/x/tables/v2/theme"

// GridOptions configures the behaviour and appearance of a DataGrid.
type GridOptions struct {
	// RowHeight is the fixed row height in pixels. Zero uses the default from the cell template.
	RowHeight float32

	// RowHeightFunc, when set, returns the height in pixels for a given SOURCE
	// row, enabling variable per-row heights. Return 0 (or a negative value) to
	// use the default row height for that row. Keyed by source row so heights
	// follow rows across sort/filter/paginate. Leaving it nil keeps every row at
	// the uniform RowHeight (the O(1) fast path).
	RowHeightFunc func(sourceRow int) float32
	// HeaderHeight is the fixed header height. Zero uses the default.
	HeaderHeight float32

	// Density controls the visual density of the grid.
	Density theme.DensityMode

	// Pagination enables paginated display.
	Pagination bool
	// PageSize is the number of rows per page when pagination is enabled.
	PageSize int

	// HideSeparators hides the grid's separator lines: those between the
	// header's columns and the one under the header. The body draws no lines
	// between its cells either way.
	HideSeparators bool

	// HideTapFeedback hides what shows that rows take taps while the grid's
	// OnCellClicked is set: the pressed state on a pressed row, and on the
	// desktop the hover state layer on the row under the mouse and the
	// pointer cursor over it. Without OnCellClicked none of them shows. Set
	// it for a grid where only some cells act, such as an icon column that
	// plays or deletes, where a whole-row highlight would say the whole row
	// does something.
	//
	// Since: 1.12
	HideTapFeedback bool
	// RowAlternation enables alternating row background colors.
	RowAlternation bool

	// CheckboxSelection shows checkboxes in the first column for row selection.
	// The column is the first of the scrolling band, after any pinned-left
	// columns, and scrolls sideways with the others. With SelectionMultiRow its
	// header holds a select-all box, which selects every row, those a filter
	// hides and those on other pages too (GridAPI.SelectAll selects only the
	// displayed rows), or clears them all. A click on a row's box
	// toggles that row: with SelectionMultiRow it keeps the other rows, with
	// SelectionSingleRow it replaces or clears the selected one.
	CheckboxSelection bool

	// ShowStatusBar shows a status bar at the bottom with selection count and aggregations.
	ShowStatusBar bool

	// FloatingFilters shows inline filter input fields below each column header.
	FloatingFilters bool

	// RowDragEnabled allows rows to be reordered by dragging.
	RowDragEnabled bool

	// AccessibleLabel is the grid's human-readable name reported to assistive
	// technologies via core.Accessible. Empty leaves the grid unnamed.
	AccessibleLabel string

	// PinnedTopRows keeps the first records of the data in view above the others,
	// as many as it says. Sorting, filtering, grouping and paging leave them where
	// they are, and every page shows them, besides the PageSize others. The user
	// can't move them. A pivot table pins none.
	//
	// When the pinned rows, here and in PinnedBottomRows, would leave no room for
	// another row, those that don't fit scroll with the others.
	PinnedTopRows int
	// PinnedBottomRows does the same with the last records of the data, below the
	// others: a row of totals, for one.
	PinnedBottomRows int
}
