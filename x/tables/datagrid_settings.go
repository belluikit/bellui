package tables

import (
	"reflect"
	"slices"

	"github.com/belluikit/bellui/x/tables/v2/pipeline"
)

// The grid's settings. A setter shows its change by itself, before the next frame.
// One for a plain value does nothing for the value the grid has; one that takes
// functions or column definitions always draws, as it can't tell whether they
// changed.

// redraw is what a setter calls after it stored a value. A grid that was never
// drawn only keeps the value, which its renderer reads when it is made: so setting
// up a new one costs nothing.
func (g *DataGrid) redraw() {
	if g.rendered {
		g.Refresh()
	}
}

// ColumnDefs returns the columns to display.
func (g *DataGrid) ColumnDefs() []*ColumnDef { return slices.Clone(g.columnDefs) }

// SetColumnDefs sets the columns to display. A column the grid had keeps its width
// and its place, as [DataGrid.ResolveColumns] says. To change a definition the grid
// has, change it and call ResolveColumns.
func (g *DataGrid) SetColumnDefs(defs []*ColumnDef) {
	g.columnDefs = slices.Clone(defs)
	g.ResolveColumns()
}

// DefaultColDef returns the defaults shared by all columns, or nil.
func (g *DataGrid) DefaultColDef() *DefaultColumnDef { return g.defaultColDef }

// SetDefaultColDef sets the defaults shared by all columns. Nil means none.
func (g *DataGrid) SetDefaultColDef(def *DefaultColumnDef) {
	g.defaultColDef = def
	g.ResolveColumns()
}

// Length returns the function that says how many rows the data has.
func (g *DataGrid) Length() func() int { return g.length }

// SetLength sets the function that returns how many rows the data has. Nil means
// none. When the number changes later, call [DataGrid.RefreshData].
func (g *DataGrid) SetLength(length func() int) {
	g.length = length
	g.dataChanged()
}

// RowData returns the function that gives the grid its rows.
func (g *DataGrid) RowData() func(row int) any { return g.rowData }

// SetRowData sets the function that returns the row at a source index. When what it
// returns changes later, call [DataGrid.RefreshData].
//
// The grid reads the data at the next frame, or when it is asked about it. So
// SetLength and SetRowData can change both functions, one after the other.
func (g *DataGrid) SetRowData(rowData func(row int) any) {
	g.rowData = rowData
	g.dataChanged()
}

// dataChanged forgets what was read from the data, which may be another now, and
// leaves reading it to the next frame.
func (g *DataGrid) dataChanged() {
	g.closeSwipe(false)
	g.detailContent = nil
	g.pipe.MarkDirty()
	g.redraw()
}

// sourceLen is how many rows the data has.
func (g *DataGrid) sourceLen() int {
	if g.length == nil {
		return 0
	}
	return g.length()
}

// sourceData is the row at a source index.
func (g *DataGrid) sourceData(row int) any {
	if g.rowData == nil {
		return nil
	}
	return g.rowData(row)
}

// SelectionMode returns how cells and rows can be selected.
func (g *DataGrid) SelectionMode() SelectionMode { return g.selectionMode }

// SetSelectionMode sets how cells and rows can be selected. A new grid has
// [SelectionSingleCell]. What is selected stays so:
// clear it with [GridAPI.DeselectAll].
func (g *DataGrid) SetSelectionMode(mode SelectionMode) {
	if g.selectionMode == mode {
		return
	}
	g.selectionMode = mode
	g.redraw()
}

// MasterDetail returns the settings of the detail rows.
func (g *DataGrid) MasterDetail() MasterDetailConfig { return g.masterDetail }

// SetMasterDetail sets up the detail that a row opens below it. The rows that are
// open stay open, with their detail made again.
func (g *DataGrid) SetMasterDetail(config MasterDetailConfig) {
	if reflect.DeepEqual(g.masterDetail, config) { // never so with a function in it
		return
	}
	g.masterDetail = config
	g.detailContent = nil
	g.updateViewportGeometry()
	g.redraw()
}

// Options returns the grid's options.
func (g *DataGrid) Options() GridOptions { return g.options }

// SetOptions sets the grid's options, all of them. To change one, change it in what
// Options returns:
//
//	o := grid.Options()
//	o.RowAlternation = true
//	grid.SetOptions(o)
func (g *DataGrid) SetOptions(options GridOptions) {
	old := g.options
	if reflect.DeepEqual(old, options) { // never so with a RowHeightFunc
		return
	}
	g.options = options

	if old.CheckboxSelection && !options.CheckboxSelection {
		g.unfocus(g.cellsWidget.HoldsFocusable)
	}
	if row := g.floatingFilterRow; row != nil && !options.FloatingFilters {
		g.unfocus(row.HoldsFocusable)
	}
	if g.lift.active && !options.RowDragEnabled {
		g.endLift()
	}
	if options.HideTapFeedback {
		g.cancelTapPress()
	}

	if old.Pagination != options.Pagination || old.PageSize != options.PageSize {
		g.paginate()
		g.rebuildPipeline()
	} else if old.PinnedTopRows != options.PinnedTopRows || old.PinnedBottomRows != options.PinnedBottomRows {
		g.rebuildPipeline()
	} else {
		g.updateViewportGeometry()
	}
	g.redraw()
}

// paginate makes the step that cuts the rows into pages follow the options. A page
// of another size starts at the first page.
func (g *DataGrid) paginate() {
	switch {
	case !g.options.Pagination || g.options.PageSize <= 0:
		g.paginateTransform = nil
	case g.paginateTransform == nil:
		g.paginateTransform = pipeline.NewPaginateTransform(g.options.PageSize)
	case g.paginateTransform.PageSize != g.options.PageSize:
		g.paginateTransform.PageSize = g.options.PageSize
		g.paginateTransform.SetPage(0)
	}
}
