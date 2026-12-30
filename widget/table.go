package widget

import (
	"math"
	"strconv"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

const noCellMatch = math.MaxInt

var (
	// allTableCellsID represents all table cells when refreshing requested cells
	allTableCellsID = TableCellID{-1, -1}

	// onlyNewTableCellsID represents newly visible table cells when refreshing requested cells
	onlyNewTableCellsID = TableCellID{-2, -2}
)

// Declare conformity with interfaces.
var (
	_ core.Accessible    = (*Table)(nil)
	_ desktop.Cursorable = (*Table)(nil)
	_ event.Draggable    = (*Table)(nil)
	_ event.Focusable    = (*Table)(nil)
	_ event.Hoverable    = (*Table)(nil)
	_ event.Tappable     = (*Table)(nil)
	_ core.Widget        = (*Table)(nil)
)

// TableCellID is a type that represents a cell's position in a table based on its row and column location.
type TableCellID struct {
	Row int
	Col int
}

// Table widget is a grid of items that can be scrolled and a cell selected.
// Its performance is provided by caching cell templates created with CreateCell and re-using them with UpdateCell.
// The size of the content rows/columns is returned by the Length callback.
//
// Since: 1.0
type Table struct {
	BaseWidget

	length            func() (rows int, cols int)
	createCell        func() core.CanvasObject
	updateCell        func(id TableCellID, template core.CanvasObject)
	showHeaderRow     bool
	showHeaderColumn  bool
	createHeader      func() core.CanvasObject
	updateHeader      func(id TableCellID, template core.CanvasObject)
	stickyRowCount    int
	stickyColumnCount int
	hideSeparators    bool

	onSelected          func(id TableCellID)
	selectedListeners   listen.List[func(id TableCellID)]
	onUnselected        func(id TableCellID)
	unselectedListeners listen.List[func(id TableCellID)]
	boundSelected       listen.List[func(id TableCellID)] // of BindTableEditing

	currentFocus              TableCellID
	focused                   bool
	selectedCell, hoveredCell *TableCellID
	cells                     *tableCells
	columnWidths, rowHeights  map[int]float32
	moveCallback              func()
	offset                    geo.Position
	content                   *widget.Scroll

	cellSize, headerSize                                         geo.Size
	stuckXOff, stuckYOff, stuckWidth, stuckHeight, dragStartSize float32
	top, left                                                    *headerClip
	corner, dividerLayer                                         *clip
	hoverHeaderRow, hoverHeaderCol, dragCol, dragRow             int
	dragStartPos                                                 geo.Position

	// rtl is the direction the table was last laid out in (#779). Its parts
	// are placed left-to-right and then mirrored, and pointer input is mapped
	// back the same way; offset is then measured from the right, where the
	// first column is. Hit-testing and scrolling read it, not a lookup, so
	// they agree with what is drawn.
	rtl bool
}

// AccessibleRole returns [core.RoleTable].
func (t *Table) AccessibleRole() core.AccessibleRole { return core.RoleTable }

// AccessibleLabel returns an empty string; tables have no intrinsic label.
func (t *Table) AccessibleLabel() string { return "" }

// AccessibleGridDimensions returns the table's row and column count from the
// Length callback. Only realized (visible) cells produce semantic nodes, so
// this is how assistive technologies learn the full extent (pre-rebrand tracker #487). Table has
// no built-in sort or filter, so the presented extent equals the data extent;
// a widget that reorders or filters rows returns its current-view count (see
// [core.AccessibleGridDimensioner]).
func (t *Table) AccessibleGridDimensions() (rows, cols int) {
	if t.length == nil {
		return 0, 0
	}
	return t.length()
}

// NewTable returns a new performant table widget defined by the passed functions.
// The first returns the data size in rows and columns, second parameter is a function that returns cell
// template objects that can be cached and the third is used to apply data at specified data location to the
// passed template CanvasObject.
//
// Since: 1.0
func NewTable(length func() (rows int, cols int), create func() core.CanvasObject, update func(TableCellID, core.CanvasObject)) *Table {
	t := &Table{length: length, createCell: create, updateCell: update}
	t.ExtendBaseWidget(t)
	return t
}

// NewTableWithHeaders returns a new performant table widget defined by the passed functions including sticky headers.
// The first returns the data size in rows and columns, second parameter is a function that returns cell
// template objects that can be cached and the third is used to apply data at specified data location to the
// passed template CanvasObject.
// The row and column headers will stick to the leading and top edges of the table and contain "1-10" and "A-Z" formatted labels.
//
// Since: 1.0
func NewTableWithHeaders(length func() (rows int, cols int), create func() core.CanvasObject, update func(TableCellID, core.CanvasObject)) *Table {
	t := NewTable(length, create, update)
	t.showHeaderRow = true
	t.showHeaderColumn = true

	return t
}

// Length is the function that says how many rows and columns of data there are,
// or nil.
//
// Since: 2.0
func (t *Table) Length() func() (rows int, cols int) {
	own.Check()
	return t.length
}

// SetLength sets the function that says how many rows and columns of data there
// are. Call Refresh when it would answer something else than before.
//
// Since: 2.0
func (t *Table) SetLength(length func() (rows int, cols int)) {
	own.Check()
	if t.length == nil && length == nil {
		return
	}
	t.length = length
	t.stateChanged(tree.Layout)
}

// CreateCell is the function that makes the object a cell is shown with, or nil.
//
// Since: 2.0
func (t *Table) CreateCell() func() core.CanvasObject {
	own.Check()
	return t.createCell
}

// SetCreateCell sets the function that makes the object a cell is shown with. The
// Table makes only as many as it shows, and uses them again for other cells.
// Setting it lets go of those made before. When UpdateCell has to change with it,
// set both one after the other: the new objects are made for the next frame.
//
// Since: 2.0
func (t *Table) SetCreateCell(createCell func() core.CanvasObject) {
	own.Check()
	if t.createCell == nil && createCell == nil {
		return
	}
	t.createCell = createCell
	t.dropCells()
	t.stateChanged(tree.Layout)
}

// UpdateCell is the function that fills in an object of CreateCell, or nil.
//
// Since: 2.0
func (t *Table) UpdateCell() func(id TableCellID, template core.CanvasObject) {
	own.Check()
	return t.updateCell
}

// SetUpdateCell sets the function that fills in an object of CreateCell for the
// cell it is to show.
//
// Since: 2.0
func (t *Table) SetUpdateCell(updateCell func(id TableCellID, template core.CanvasObject)) {
	own.Check()
	if t.updateCell == nil && updateCell == nil {
		return
	}
	t.updateCell = updateCell
	t.stateChanged(tree.Paint)
}

// ShowHeaderRow is whether there is a row of headers above the data.
//
// Since: 2.0
func (t *Table) ShowHeaderRow() bool {
	own.Check()
	return t.showHeaderRow
}

// SetShowHeaderRow adds a row of headers above the data, or takes it away. It
// doesn't scroll. The headers are A, B, C and so on unless
// [Table.SetCreateHeader] and [Table.SetUpdateHeader] make others.
//
// Since: 2.0
func (t *Table) SetShowHeaderRow(show bool) {
	own.Check()
	if t.showHeaderRow == show {
		return
	}
	t.showHeaderRow = show
	t.stateChanged(tree.Layout)
}

// ShowHeaderColumn is whether there is a column of headers before the data.
//
// Since: 2.0
func (t *Table) ShowHeaderColumn() bool {
	own.Check()
	return t.showHeaderColumn
}

// SetShowHeaderColumn adds a column of headers before the data, or takes it away.
// It doesn't scroll. The headers are 1, 2, 3 and so on unless
// [Table.SetCreateHeader] and [Table.SetUpdateHeader] make others.
//
// Since: 2.0
func (t *Table) SetShowHeaderColumn(show bool) {
	own.Check()
	if t.showHeaderColumn == show {
		return
	}
	t.showHeaderColumn = show
	t.stateChanged(tree.Layout)
}

// CreateHeader is the function that makes the object a header is shown with, or
// nil for a label.
//
// Since: 2.0
func (t *Table) CreateHeader() func() core.CanvasObject {
	own.Check()
	return t.createHeader
}

// SetCreateHeader sets the function that makes the object a header is shown with,
// or nil for a label. One that makes something else needs a
// [Table.SetUpdateHeader] too, to fill it in.
//
// Since: 2.0
func (t *Table) SetCreateHeader(createHeader func() core.CanvasObject) {
	own.Check()
	if t.createHeader == nil && createHeader == nil {
		return
	}
	t.createHeader = createHeader
	t.dropHeaders()
	t.stateChanged(tree.Layout)
}

// UpdateHeader is the function that fills in a header, or nil for the default
// text.
//
// Since: 2.0
func (t *Table) UpdateHeader() func(id TableCellID, template core.CanvasObject) {
	own.Check()
	return t.updateHeader
}

// SetUpdateHeader sets the function that fills in an object of CreateHeader. The
// id has -1 as its row for a header above a column, and as its column for one
// before a row. With nil a label gets the default text.
//
// Since: 2.0
func (t *Table) SetUpdateHeader(updateHeader func(id TableCellID, template core.CanvasObject)) {
	own.Check()
	if t.updateHeader == nil && updateHeader == nil {
		return
	}
	t.updateHeader = updateHeader
	t.stateChanged(tree.Paint)
}

// StickyRowCount is how many rows of data stay in place when the others scroll.
//
// Since: 2.0
func (t *Table) StickyRowCount() int {
	own.Check()
	return t.stickyRowCount
}

// SetStickyRowCount keeps the first rows of data in place when the others scroll,
// above the data, under the row of headers. Less than zero is zero.
//
// Since: 2.0
func (t *Table) SetStickyRowCount(count int) {
	own.Check()
	count = max(0, count)
	if t.stickyRowCount == count {
		return
	}
	t.stickyRowCount = count
	t.stateChanged(tree.Layout)
}

// StickyColumnCount is how many columns of data stay in place when the others
// scroll.
//
// Since: 2.0
func (t *Table) StickyColumnCount() int {
	own.Check()
	return t.stickyColumnCount
}

// SetStickyColumnCount keeps the first columns of data in place when the others
// scroll, before the data, after the column of headers. Less than zero is zero.
//
// Since: 2.0
func (t *Table) SetStickyColumnCount(count int) {
	own.Check()
	count = max(0, count)
	if t.stickyColumnCount == count {
		return
	}
	t.stickyColumnCount = count
	t.stateChanged(tree.Layout)
}

// HideSeparators is whether there are no lines between the cells.
//
// Since: 2.0
func (t *Table) HideSeparators() bool {
	own.Check()
	return t.hideSeparators
}

// SetHideSeparators hides the lines between the cells, or shows them, as they are
// at first.
//
// Since: 2.0
func (t *Table) SetHideSeparators(hide bool) {
	own.Check()
	if t.hideSeparators == hide {
		return
	}
	t.hideSeparators = hide
	t.stateChanged(tree.Paint)
}

// OnSelected is the handler [Table.SetOnSelected] set, or nil.
//
// Since: 2.0
func (t *Table) OnSelected() func(id TableCellID) {
	own.Check()
	return t.onSelected
}

// SetOnSelected sets the one function to call with a cell that was selected, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [Table.AddSelectedListener].
//
// Since: 2.0
func (t *Table) SetOnSelected(selected func(id TableCellID)) {
	own.Check()
	t.onSelected = selected
}

// AddSelectedListener adds a function to call with a cell that was selected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Table) AddSelectedListener(selected func(id TableCellID)) (remove func()) {
	own.Check()
	return t.selectedListeners.Add(selected)
}

// OnUnselected is the handler [Table.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (t *Table) OnUnselected() func(id TableCellID) {
	own.Check()
	return t.onUnselected
}

// SetOnUnselected sets the one function to call with a cell that was unselected,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Table.AddUnselectedListener].
//
// Since: 2.0
func (t *Table) SetOnUnselected(unselected func(id TableCellID)) {
	own.Check()
	t.onUnselected = unselected
}

// AddUnselectedListener adds a function to call with a cell that was unselected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *Table) AddUnselectedListener(unselected func(id TableCellID)) (remove func()) {
	own.Check()
	return t.unselectedListeners.Add(unselected)
}

// fireSelected tells what is bound to the table, the handler and then the
// listeners.
func (t *Table) fireSelected(id TableCellID) {
	t.boundSelected.Each(func(f func(id TableCellID)) { f(id) })
	if f := t.onSelected; f != nil {
		f(id)
	}
	t.selectedListeners.Each(func(selected func(id TableCellID)) { selected(id) })
}

// fireUnselected tells the handler and then the listeners.
func (t *Table) fireUnselected(id TableCellID) {
	if f := t.onUnselected; f != nil {
		f(id)
	}
	t.unselectedListeners.Each(func(unselected func(id TableCellID)) { unselected(id) })
}

// setHeaders sets both functions of the headers at once, for a binding.
func (t *Table) setHeaders(create func() core.CanvasObject, update func(id TableCellID, template core.CanvasObject)) {
	t.createHeader, t.updateHeader = create, update
	t.dropHeaders()
	t.stateChanged(tree.Layout)
}

func (t *Table) cellsRenderer() *tableCellsRenderer {
	if t.cells == nil {
		return nil
	}
	cached, _ := cache.CachedRenderer(t.cells)
	r, _ := cached.(*tableCellsRenderer)
	return r
}

// dropCells lets go of the objects CreateCell made, shown or kept for later.
func (t *Table) dropCells() {
	if r := t.cellsRenderer(); r != nil {
		for _, cell := range r.visible {
			unfocusInside(t.super(), cell)
		}
		clear(r.visible)
		r.pool.drain()
	}
}

// dropHeaders is dropCells for the headers.
func (t *Table) dropHeaders() {
	if r := t.cellsRenderer(); r != nil {
		for _, header := range r.headers {
			unfocusInside(t.super(), header)
		}
		clear(r.headers)
		r.headerPool.drain()
	}
}

// CreateRenderer returns a new renderer for the table.
func (t *Table) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)

	t.headerSize = measureTemplate(t.newHeader())
	if t.columnWidths != nil {
		if v, ok := t.columnWidths[-1]; ok {
			t.headerSize.Width = v
		}
	}
	if t.rowHeights != nil {
		if v, ok := t.rowHeights[-1]; ok {
			t.headerSize.Height = v
		}
	}
	t.cellSize = t.templateSize()
	t.cells = newTableCells(t)
	t.content = widget.NewScroll(t.cells)
	t.top = newHeaderClip(t, &bellui.Container{})
	t.left = newHeaderClip(t, &bellui.Container{})
	t.corner = newClip(t, &bellui.Container{})
	t.dividerLayer = newClip(t, &bellui.Container{})
	t.dragCol = noCellMatch
	t.dragRow = noCellMatch
	// No header divider is under the pointer until hoverAt finds one. Left at
	// zero, these named row 0 and column 0, so a touch, which never hovers,
	// began resizing row 0 on TouchDown and a later drag resized it (#1266).
	t.hoverHeaderRow = noCellMatch
	t.hoverHeaderCol = noCellMatch

	r := &tableRenderer{t: t}
	r.SetObjects([]core.CanvasObject{t.top, t.left, t.corner, t.dividerLayer, t.content})
	t.content.SetOnScrolled(func(pos geo.Position) {
		t.offset = pos
		t.offset.X = t.scrollX()
		t.cells.refreshForID(onlyNewTableCellsID)
	})

	r.Layout(t.Size())
	return r
}

func (t *Table) Cursor() desktop.Cursor {
	if t.hoverHeaderRow != noCellMatch {
		return desktop.VResizeCursor
	} else if t.hoverHeaderCol != noCellMatch {
		return desktop.HResizeCursor
	}

	return desktop.DefaultCursor
}

func (t *Table) Dragged(e *event.DragEvent) {
	min := t.cellSize
	col := t.dragCol
	row := t.dragRow
	startPos := t.dragStartPos
	startSize := t.dragStartSize

	if col != noCellMatch {
		dx := e.Position.X - startPos.X
		if t.rtl {
			dx = -dx // a column's trailing edge is its left one (#779)
		}
		newSize := startSize + dx
		if newSize < min.Width {
			newSize = min.Width
		}
		t.SetColumnWidth(t.dragCol, newSize)
	}
	if row != noCellMatch {
		newSize := startSize + (e.Position.Y - startPos.Y)
		if newSize < min.Height {
			newSize = min.Height
		}
		t.SetRowHeight(t.dragRow, newSize)
	}
}

// ClaimsDrag takes a touch drag only while a header resize is under way, and
// leaves every other drag to the scrolls inside and around the table
// (event.DragClaimer, #1266). A resize starts from a mouse press over a header
// divider, or on touch from a long-press on one (#1293), so a plain swipe
// claims nothing: the content scroll takes the drags it can follow, and the
// page the rest.
func (t *Table) ClaimsDrag(geo.Delta) bool {
	return t.dragCol != noCellMatch || t.dragRow != noCellMatch
}

func (t *Table) DragEnd() {
	t.dragCol = noCellMatch
	t.dragRow = noCellMatch
}

// FocusGained is called after this table has gained focus.
func (t *Table) FocusGained() {
	t.focused = true
	t.RefreshItem(t.currentFocus)
}

// FocusLost is called after this Table has lost focus.
func (t *Table) FocusLost() {
	t.focused = false
	t.Refresh() // Item(t.currentFocus)
}

func (t *Table) HoverIn(ev *event.HoverEvent) {
	t.hoverAt(ev.Position)
}

// MouseDown response to desktop mouse event
func (t *Table) MouseDown(e *desktop.MouseEvent) {
	t.tapped(e.Position)
}

func (t *Table) HoverMoved(ev *event.HoverEvent) {
	t.hoverAt(ev.Position)
}

func (t *Table) HoverOut() {
	t.hoverOut()
}

// MouseUp response to desktop mouse event
func (t *Table) MouseUp(*desktop.MouseEvent) {
}

// RefreshItem refreshes a single item, specified by the item ID passed in.
//
// Since: 1.0
func (t *Table) RefreshItem(id TableCellID) {
	if t.cells == nil {
		return
	}
	t.cells.refreshForID(id)
}

// Select will mark the specified cell as selected.
func (t *Table) Select(id TableCellID) {
	if t.length == nil {
		return
	}

	rows, cols := t.length()
	if id.Row < 0 || id.Row >= rows || id.Col < 0 || id.Col >= cols {
		return
	}

	if t.selectedCell != nil && *t.selectedCell == id {
		return
	}
	if t.selectedCell != nil {
		t.fireUnselected(*t.selectedCell)
	}
	t.selectedCell = &id
	t.currentFocus = id

	t.ScrollTo(id)

	t.fireSelected(id)
}

// SetColumnWidth supports changing the width of the specified column. Columns normally take the width of the template
// cell returned from the CreateCell callback. The width parameter uses the same units as a geo.Size type and refers
// to the internal content width not including the divider size.
//
// Since: 1.0
func (t *Table) SetColumnWidth(id int, width float32) {
	if id < 0 {
		if t.headerSize.Width == width {
			return
		}
		t.headerSize.Width = width
	}

	if t.columnWidths == nil {
		t.columnWidths = make(map[int]float32)
	}

	if set, ok := t.columnWidths[id]; ok && set == width {
		return
	}
	t.columnWidths[id] = width
	t.Refresh()
}

// SetRowHeight supports changing the height of the specified row. Rows normally take the height of the template
// cell returned from the CreateCell callback. The height parameter uses the same units as a geo.Size type and refers
// to the internal content height not including the divider size.
//
// Since: 1.0
func (t *Table) SetRowHeight(id int, height float32) {
	if id < 0 {
		if t.headerSize.Height == height {
			return
		}
		t.headerSize.Height = height
	}

	if t.rowHeights == nil {
		t.rowHeights = make(map[int]float32)
	}

	if set, ok := t.rowHeights[id]; ok && set == height {
		return
	}
	t.rowHeights[id] = height
	t.Refresh()
}

// TouchDown response to mobile touch event
func (t *Table) TouchDown(e *mobile.TouchEvent) {
	t.tapped(e.Position)
}

// TouchUp response to mobile touch event
func (t *Table) TouchUp(*mobile.TouchEvent) {
}

// TouchCancel response to mobile touch event
func (t *Table) TouchCancel(*mobile.TouchEvent) {
}

// TypedKey is called if a key event happens while this Table is focused.
func (t *Table) TypedKey(ev *event.KeyEvent) {
	switch ev.Name {
	case event.KeySpace:
		t.Select(t.currentFocus)
		// Keyboard activation targets the focused cell; report the realized
		// cell object (not the Table) so autocapture sees RoleTableCell,
		// matching the pointer path which selects the hit-tested cell (pre-rebrand tracker #851).
		if cell := t.realizedCell(t.currentFocus); cell != nil {
			core.NotifyActivation(cell, true)
		}
	case event.KeyDown:
		if f := t.length; f != nil {
			rows, _ := f()
			if t.currentFocus.Row >= rows-1 {
				return
			}
		}
		t.RefreshItem(t.currentFocus)
		t.currentFocus.Row++
		t.ScrollTo(t.currentFocus)
		t.RefreshItem(t.currentFocus)
	case t.towardFirstColumn():
		if t.currentFocus.Col <= 0 {
			return
		}
		t.RefreshItem(t.currentFocus)
		t.currentFocus.Col--
		t.ScrollTo(t.currentFocus)
		t.RefreshItem(t.currentFocus)
	case t.towardLastColumn():
		if f := t.length; f != nil {
			_, cols := f()
			if t.currentFocus.Col >= cols-1 {
				return
			}
		}
		t.RefreshItem(t.currentFocus)
		t.currentFocus.Col++
		t.ScrollTo(t.currentFocus)
		t.RefreshItem(t.currentFocus)
	case event.KeyUp:
		if t.currentFocus.Row <= 0 {
			return
		}
		t.RefreshItem(t.currentFocus)
		t.currentFocus.Row--
		t.ScrollTo(t.currentFocus)
		t.RefreshItem(t.currentFocus)
	}
}

// TypedRune is called if a text event happens while this Table is focused.
func (t *Table) TypedRune(_ rune) {
	// intentionally left blank
}

// Unselect will mark the cell provided by id as unselected.
func (t *Table) Unselect(id TableCellID) {
	if t.selectedCell == nil || id != *t.selectedCell {
		return
	}
	t.selectedCell = nil

	if t.moveCallback != nil {
		t.moveCallback()
	}

	t.fireUnselected(id)
}

// UnselectAll will mark all cells as unselected.
//
// Since: 1.0
func (t *Table) UnselectAll() {
	if t.selectedCell == nil {
		return
	}

	selected := *t.selectedCell
	t.selectedCell = nil

	if t.moveCallback != nil {
		t.moveCallback()
	}

	t.fireUnselected(selected)
}

// ScrollTo will scroll to the given cell without changing the selection.
// Attempting to scroll beyond the limits of the table will scroll to
// the edge of the table instead.
//
// Since: 1.0
func (t *Table) ScrollTo(id TableCellID) {
	if t.length == nil {
		return
	}

	if t.content == nil {
		return
	}

	rows, cols := t.length()
	if id.Row >= rows {
		id.Row = rows - 1
	}

	if id.Col >= cols {
		id.Col = cols - 1
	}

	scrollPos := t.offset

	cellX, cellWidth := t.findX(id.Col)
	stickCols := t.stickyColumnCount
	if stickCols > 0 {
		cellX -= t.stuckXOff + t.stuckWidth
	}
	if t.showHeaderColumn {
		cellX += t.headerSize.Width
		stickCols--
	}
	if stickCols == 0 || id.Col > stickCols {
		if cellX < scrollPos.X {
			scrollPos.X = cellX
		} else if cellX+cellWidth > scrollPos.X+t.content.Size().Width {
			scrollPos.X = cellX + cellWidth - t.content.Size().Width
		}
	}

	cellY, cellHeight := t.findY(id.Row)
	stickRows := t.stickyRowCount
	if stickRows > 0 {
		cellY -= t.stuckYOff + t.stuckHeight
	}
	if t.showHeaderRow {
		cellY += t.headerSize.Height
		stickRows--
	}
	if stickRows == 0 || id.Row >= stickRows {
		if cellY < scrollPos.Y {
			scrollPos.Y = cellY
		} else if cellY+cellHeight > scrollPos.Y+t.content.Size().Height {
			scrollPos.Y = cellY + cellHeight - t.content.Size().Height
		}
	}

	t.offset = scrollPos
	widget.StoreScrollOffset(t.content, geo.NewPos(t.visualScrollX(scrollPos.X), scrollPos.Y))
	t.content.Refresh()
	t.finishScroll()
}

// ScrollToBottom scrolls to the last row in the table
//
// Since: 1.0
func (t *Table) ScrollToBottom() {
	if t.length == nil || t.content == nil {
		return
	}

	rows, _ := t.length()
	cellY, cellHeight := t.findY(rows - 1)
	y := cellY + cellHeight - t.content.Size().Height
	if y <= 0 {
		return
	}

	widget.StoreScrollOffset(t.content, geo.NewPos(t.content.Offset().X, y))
	t.offset.Y = y
	t.finishScroll()
}

// ScrollToLeading scrolls horizontally to the leading edge of the table
//
// Since: 1.0
func (t *Table) ScrollToLeading() {
	if t.content == nil {
		return
	}

	widget.StoreScrollOffset(t.content, geo.NewPos(t.visualScrollX(0), t.content.Offset().Y))
	t.offset.X = 0
	t.finishScroll()
}

// ScrollToOffset scrolls the table to a specific position. Under a
// right-to-left layout, X is measured from the right edge, where the first
// column is.
//
// Since: 1.0
func (t *Table) ScrollToOffset(off geo.Position) {
	if t.content == nil {
		return
	}

	t.content.ScrollToOffset(geo.NewPos(t.visualScrollX(off.X), off.Y))
	t.offset = t.content.Offset()
	t.offset.X = t.scrollX()
	t.finishScroll()
}

// ScrollToTop scrolls to the first row in the table
//
// Since: 1.0
func (t *Table) ScrollToTop() {
	if t.content == nil {
		return
	}

	widget.StoreScrollOffset(t.content, geo.NewPos(t.content.Offset().X, 0))
	t.offset.Y = 0
	t.finishScroll()
}

// ScrollToTrailing scrolls horizontally to the trailing edge of the table
//
// Since: 1.0
func (t *Table) ScrollToTrailing() {
	if t.content == nil || t.length == nil {
		return
	}

	_, cols := t.length()
	cellX, cellWidth := t.findX(cols - 1)
	scrollX := cellX + cellWidth - t.content.Size().Width
	if scrollX <= 0 {
		return
	}

	widget.StoreScrollOffset(t.content, geo.NewPos(t.visualScrollX(scrollX), t.content.Offset().Y))
	t.offset.X = scrollX
	t.finishScroll()
}

func (t *Table) Tapped(e *event.PointEvent) {
	if e.Position.X < 0 || e.Position.X >= t.Size().Width || e.Position.Y < 0 || e.Position.Y >= t.Size().Height {
		t.selectedCell = nil
		t.Refresh()
		return
	}

	col := t.columnAt(e.Position)
	if col == noCellMatch || col < 0 {
		return // out of col range
	}
	row := t.rowAt(e.Position)
	if row == noCellMatch || row < 0 {
		return // out of row range
	}

	if !bellui.CurrentDevice().IsMobile() {
		t.RefreshItem(t.currentFocus)
		canvas := bellui.CurrentApp().Driver().CanvasForObject(t.super())
		if canvas != nil {
			canvas.Focus(t.super().(event.Focusable))
		}
		t.RefreshItem(t.currentFocus)
	}
	id := TableCellID{row, col}
	t.Select(id)
	// Report the realized cell object (RoleTableCell) so pointer activation is
	// captured at cell granularity, matching the keyboard path (pre-rebrand tracker #851).
	if cell := t.realizedCell(id); cell != nil {
		core.NotifyActivation(cell, false)
	}
}

// realizedCell returns the currently visible cell host for id, or nil when the
// cell is not realized. Used to report the cell object to autocapture on
// activation (pre-rebrand tracker #851); the realized cells live in the tableCells renderer.
func (t *Table) realizedCell(id TableCellID) core.CanvasObject {
	if t.cells == nil {
		return nil
	}
	r, ok := cache.CachedRenderer(t.cells)
	if !ok {
		return nil
	}
	cr, ok := r.(*tableCellsRenderer)
	if !ok {
		return nil
	}
	return cr.visible[id]
}

// columnAt returns a positive integer (or 0) for the column that is found at the `pos` X position.
// If the position is between cells the method will return a negative integer representing the next column,
// i.e. -1 means the gap between 0 and 1.
func (t *Table) columnAt(pos geo.Position) int {
	dataCols := 0
	if f := t.length; f != nil {
		_, dataCols = t.length()
	}

	visibleColWidths, offX, minCol, maxCol := t.visibleColumnWidths(t.cellSize.Width, dataCols)
	pos.X = t.ltrX(pos.X)
	i := minCol
	end := maxCol
	if pos.X < t.stuckXOff+t.stuckWidth {
		offX = t.stuckXOff
		end = t.stickyColumnCount
		i = 0
	} else {
		pos.X += t.scrollX()
		offX += t.stuckXOff
	}
	padding := t.Theme().Size(theme.SizeNamePadding)
	for x := offX; i < end; x += visibleColWidths[i-1] + padding {
		if pos.X < x {
			return -i // the space between i-1 and i
		} else if pos.X < x+visibleColWidths[i] {
			return i
		}
		i++
	}
	return noCellMatch
}

// newHeader makes a header cell, with CreateHeader or as the default label.
func (t *Table) newHeader() core.CanvasObject {
	if f := t.createHeader; f != nil {
		return f()
	}

	l := NewLabel("00")
	l.textStyle.Bold = true
	l.alignment = bellui.TextAlignCenter
	return l
}

func (t *Table) findX(col int) (cellX float32, cellWidth float32) {
	return findCell(col, t.templateSize().Width, t.Theme().Size(theme.SizeNamePadding), t.columnWidths)
}

func (t *Table) findY(row int) (cellY float32, cellHeight float32) {
	return findCell(row, t.templateSize().Height, t.Theme().Size(theme.SizeNamePadding), t.rowHeights)
}

// findCell is the offset and size of cell i in a run of cells that are each
// size long unless custom says otherwise, with padding after each cell that
// has a length. It computes them as visibleColumnWidths and visibleRowHeights
// place cells, so a cell is scrolled to where it is drawn: by multiplying when
// no size is custom, which no longer walks every cell before i (a keypress or
// ScrollTo far down a long table took milliseconds, and the walk's float32 sum
// drifted from the drawn position by thousands of pixels; #1831), and by the
// same walk as those when one is.
func findCell(i int, size, padding float32, custom map[int]float32) (offset, length float32) {
	if i < 0 {
		return 0, 0
	}
	if len(custom) == 0 {
		if size > 0 {
			return float32(i) * (size + padding), size
		}
		return 0, size
	}
	for j := 0; j <= i; j++ {
		if length > 0 {
			offset += length + padding
		}
		length = size
		if l, ok := custom[j]; ok {
			length = l
		}
	}
	return offset, length
}

func (t *Table) finishScroll() {
	if t.moveCallback != nil {
		t.moveCallback()
	}
	t.cells.Refresh()
}

// Right-to-left (#779), the table is placed as it would be left-to-right and
// then mirrored, region by region: the header column and sticky columns go
// to the right edge and the scrolling cells to their left, column 0 first.
// The cells scroll in the Scroll's own coordinates, so offset, which the
// placement reads, is kept measured from the right, where the first column
// is, and converted where the table sets or reads the Scroll's offset.

// scrollMaxX is how far the cells scroll horizontally.
func (t *Table) scrollMaxX() float32 {
	return geo.Max(0, t.cells.Size().Width-t.content.Size().Width)
}

// scrollX is the horizontal scroll measured from the leading edge: the
// Scroll's offset left-to-right, its distance from the right end
// right-to-left.
func (t *Table) scrollX() float32 {
	if !t.rtl {
		return t.content.Offset().X
	}
	return geo.Max(0, t.scrollMaxX()-t.content.Offset().X)
}

// visualScrollX is the Scroll offset for a scroll x measured from the
// leading edge.
func (t *Table) visualScrollX(x float32) float32 {
	if !t.rtl {
		return x
	}
	return geo.Max(0, t.scrollMaxX()-x)
}

// mirrorPlaced mirrors an object placed on the table left-to-right, in the
// divider layer's coordinates, across the whole table. That holds for the
// scrolling part too: right-to-left, the Scroll puts its vertical bar's strip
// at its left edge, the outer edge of the table, as left-to-right it is at the
// right one (#1496).
func (t *Table) mirrorPlaced(o core.CanvasObject) {
	if !t.rtl {
		return
	}
	layout.MirrorChildren([]core.CanvasObject{o}, t.Size().Width)
}

// ltrX maps an x on the table, as drawn, to where it is left-to-right, which
// is what hit-testing measures in. The table is drawn mirrored, the strip a
// vertical scroll bar takes included.
func (t *Table) ltrX(x float32) float32 {
	if !t.rtl {
		return x
	}
	return t.Size().Width - x
}

// towardFirstColumn is the arrow key that moves the focus a column toward
// column 0: Left, or Right under right-to-left, where column 0 is at the
// right.
func (t *Table) towardFirstColumn() event.KeyName {
	if t.rtl {
		return event.KeyRight
	}
	return event.KeyLeft
}

// towardLastColumn is the other horizontal arrow key.
func (t *Table) towardLastColumn() event.KeyName {
	if t.rtl {
		return event.KeyLeft
	}
	return event.KeyRight
}

// mirror mirrors the cells and headers placed left-to-right by refreshForID:
// the scrolling cells across their own width, the column headers and sticky
// rows across the cells' viewport, and the header column and sticky columns
// across theirs. A strip the Scroll reserves for its vertical bar is at the
// viewport's left, before the cells (#1496), so the headers above them line
// up with them mirrored across the whole viewport. The header row's background spans the table and
// stays put.
func (r *tableCellsRenderer) mirror(cells []core.CanvasObject) {
	t := r.cells.t
	layout.MirrorChildren(cells, r.cells.Size().Width)
	layout.MirrorChildren(kids.Of(t.top.Content().(*bellui.Container)), t.content.Size().Width)
	r.headRowBG.Move(geo.Position{})
	layout.MirrorChildren(kids.Of(t.left.Content().(*bellui.Container)), t.left.Size().Width)
	layout.MirrorChildren(kids.Of(t.corner.Content().(*bellui.Container)), t.corner.Size().Width)
}

func (t *Table) hoverAt(pos geo.Position) {
	col := t.columnAt(pos)
	row := t.rowAt(pos)
	t.hoveredCell = &TableCellID{row, col}
	overHeaderRow := t.showHeaderRow && pos.Y < t.headerSize.Height
	overHeaderCol := t.showHeaderColumn && t.ltrX(pos.X) < t.headerSize.Width
	if overHeaderRow && !overHeaderCol {
		if col >= 0 {
			t.hoverHeaderCol = noCellMatch
		} else {
			t.hoverHeaderCol = -col - 1
		}
	} else {
		t.hoverHeaderCol = noCellMatch
	}
	if overHeaderCol && !overHeaderRow {
		if row >= 0 {
			t.hoverHeaderRow = noCellMatch
		} else {
			t.hoverHeaderRow = -row - 1
		}
	} else {
		t.hoverHeaderRow = noCellMatch
	}

	rows, cols := 0, 0
	if f := t.length; f != nil {
		rows, cols = t.length()
	}
	if t.hoveredCell.Col >= cols || t.hoveredCell.Row >= rows || t.hoveredCell.Col < 0 || t.hoveredCell.Row < 0 {
		t.hoverOut()
		return
	}

	if t.moveCallback != nil {
		t.moveCallback()
	}
}

func (t *Table) hoverOut() {
	t.hoveredCell = nil

	if t.moveCallback != nil {
		t.moveCallback()
	}
}

// rowAt returns a positive integer (or 0) for the row that is found at the `pos` Y position.
// If the position is between cells the method will return a negative integer representing the next row,
// i.e. -1 means the gap between rows 0 and 1.
func (t *Table) rowAt(pos geo.Position) int {
	dataRows := 0
	if f := t.length; f != nil {
		dataRows, _ = t.length()
	}

	visibleRowHeights, offY, minRow, maxRow := t.visibleRowHeights(t.cellSize.Height, dataRows)
	i := minRow
	end := maxRow
	if pos.Y < t.stuckYOff+t.stuckHeight {
		offY = t.stuckYOff
		end = t.stickyRowCount
		i = 0
	} else {
		pos.Y += t.content.Offset().Y
		offY += t.stuckYOff
	}
	padding := t.Theme().Size(theme.SizeNamePadding)
	for y := offY; i < end; y += visibleRowHeights[i-1] + padding {
		if pos.Y < y {
			return -i // the space between i-1 and i
		} else if pos.Y >= y && pos.Y < y+visibleRowHeights[i] {
			return i
		}
		i++
	}
	return noCellMatch
}

func (t *Table) tapped(pos geo.Position) {
	if t.dragCol == noCellMatch && t.dragRow == noCellMatch {
		t.dragStartPos = pos
		if t.hoverHeaderRow != noCellMatch {
			t.dragCol = noCellMatch
			t.dragRow = t.hoverHeaderRow
			size, ok := t.rowHeights[t.hoverHeaderRow]
			if !ok {
				size = t.cellSize.Height
			}
			t.dragStartSize = size
		} else if t.hoverHeaderCol != noCellMatch {
			t.dragCol = t.hoverHeaderCol
			t.dragRow = noCellMatch
			size, ok := t.columnWidths[t.hoverHeaderCol]
			if !ok {
				size = t.cellSize.Width
			}
			t.dragStartSize = size
		}
	}
}

// longPressHeader starts resizing the header divider nearest pos, in the
// table's coordinates, when one is within a finger's reach (#1293). A finger
// never hovers, so nothing found the divider before, and a touch had no way to
// resize a column or row. The held finger's drag then goes to the header strip
// it pressed (a drag after a hold-fired long-press is not offered around) and
// resizes, as a mouse drag from the divider does. start is the press in the
// strip's coordinates, which its drags are reported in. It reports whether a
// resize is under way.
func (t *Table) longPressHeader(pos, start geo.Position) bool {
	if t.dragCol != noCellMatch || t.dragRow != noCellMatch {
		return true // a mouse press on the divider armed it already
	}
	defer func() {
		// A finger leaves no hover behind.
		t.hoverHeaderRow, t.hoverHeaderCol = noCellMatch, noCellMatch
		t.hoverOut()
	}()
	reach := t.Theme().Size(theme.SizeNameIconButtonSize) / 4
	for d := float32(0); d <= reach; d++ {
		for _, near := range []geo.Position{pos.AddXY(d, 0), pos.AddXY(-d, 0), pos.AddXY(0, d), pos.AddXY(0, -d)} {
			t.hoverAt(near)
			if t.hoverHeaderCol != noCellMatch || t.hoverHeaderRow != noCellMatch {
				t.tapped(start)
				return true
			}
		}
	}
	return false
}

func (t *Table) templateSize() geo.Size {
	if f := t.createCell; f != nil {
		size := measureTemplate(createItemAndApplyThemeScope(f, t)) // don't use cache, we need new template
		if !t.showHeaderRow && !t.showHeaderColumn {
			return size
		}
		return size.Max(measureTemplate(createItemAndApplyThemeScope(t.newHeader, t)))
	}

	bellui.LogError("Missing CreateCell callback required for Table", nil)
	return geo.Size{}
}

// fillHeader fills in a header cell, with UpdateHeader or the default text.
func (t *Table) fillHeader(id TableCellID, o core.CanvasObject) {
	if f := t.updateHeader; f != nil {
		f(id, o)
		return
	}

	l, ok := o.(*Label)
	if !ok {
		return // of a CreateHeader set without an UpdateHeader
	}
	if id.Row < 0 {
		ids := []rune{'A' + rune(id.Col%26)}
		pre := (id.Col - id.Col%26) / 26
		for pre > 0 {
			ids = append([]rune{'A' - 1 + rune(pre%26)}, ids...)
			pre = (pre - pre%26) / 26
		}
		l.SetText(string(ids))
	} else if id.Col < 0 {
		l.SetText(strconv.Itoa(id.Row + 1))
	} else {
		l.SetText("")
	}
}

func (t *Table) stickyColumnWidths(colWidth float32, cols int) (visible []float32) {
	if cols == 0 {
		return []float32{}
	}

	max := t.stickyColumnCount
	if max > cols {
		max = cols
	}

	visible = make([]float32, max)

	if len(t.columnWidths) == 0 {
		for i := 0; i < max; i++ {
			visible[i] = colWidth
		}
		return visible
	}

	for i := 0; i < max; i++ {
		height := colWidth

		if h, ok := t.columnWidths[i]; ok {
			height = h
		}

		visible[i] = height
	}
	return visible
}

func (t *Table) visibleColumnWidths(colWidth float32, cols int) (visible map[int]float32, offX float32, minCol, maxCol int) {
	maxCol = cols
	colOffset, headWidth := float32(0), float32(0)
	isVisible := false
	visible = make(map[int]float32)

	if t.content.Size().Width <= 0 {
		return visible, offX, minCol, maxCol
	}

	padding := t.Theme().Size(theme.SizeNamePadding)
	stick := t.stickyColumnCount
	size := t.Size()

	if len(t.columnWidths) == 0 {
		paddedWidth := colWidth + padding

		offX = float32(math.Floor(float64(t.offset.X/paddedWidth))) * paddedWidth
		minCol = int(math.Floor(float64(offX / paddedWidth)))
		maxCol = int(math.Ceil(float64((t.offset.X + size.Width) / paddedWidth)))

		if minCol > cols-1 {
			minCol = cols - 1
		}
		if minCol < 0 {
			minCol = 0
		}

		if maxCol > cols {
			maxCol = cols
		}

		visible = make(map[int]float32, maxCol-minCol+stick)
		for i := minCol; i < maxCol; i++ {
			visible[i] = colWidth
		}
		for i := 0; i < stick; i++ {
			visible[i] = colWidth
		}
		return visible, offX, minCol, maxCol
	}

	for i := 0; i < cols; i++ {
		width := colWidth
		if w, ok := t.columnWidths[i]; ok {
			width = w
		}

		if colOffset <= t.offset.X-width-padding {
			// before visible content
		} else if colOffset <= headWidth || colOffset <= t.offset.X {
			minCol = i
			offX = colOffset
			isVisible = true
		}
		if colOffset < t.offset.X+size.Width {
			maxCol = i + 1
		} else {
			break
		}

		colOffset += width + padding
		if isVisible || i < stick {
			visible[i] = width
		}
	}
	return visible, offX, minCol, maxCol
}

func (t *Table) stickyRowHeights(rowHeight float32, rows int) (visible []float32) {
	if rows == 0 {
		return []float32{}
	}

	max := t.stickyRowCount
	if max > rows {
		max = rows
	}

	visible = make([]float32, max)

	if len(t.rowHeights) == 0 {
		for i := 0; i < max; i++ {
			visible[i] = rowHeight
		}
		return visible
	}

	for i := 0; i < max; i++ {
		height := rowHeight

		if h, ok := t.rowHeights[i]; ok {
			height = h
		}

		visible[i] = height
	}
	return visible
}

func (t *Table) visibleRowHeights(rowHeight float32, rows int) (visible map[int]float32, offY float32, minRow, maxRow int) {
	maxRow = rows
	rowOffset, headHeight := float32(0), float32(0)
	isVisible := false
	visible = make(map[int]float32)

	if t.content.Size().Height <= 0 {
		return visible, offY, minRow, maxRow
	}

	padding := t.Theme().Size(theme.SizeNamePadding)
	stick := t.stickyRowCount
	size := t.Size()

	if len(t.rowHeights) == 0 {
		paddedHeight := rowHeight + padding

		offY = float32(math.Floor(float64(t.offset.Y/paddedHeight))) * paddedHeight
		minRow = int(math.Floor(float64(offY / paddedHeight)))
		maxRow = int(math.Ceil(float64((t.offset.Y + size.Height) / paddedHeight)))

		if minRow > rows-1 {
			minRow = rows - 1
		}
		if minRow < 0 {
			minRow = 0
		}

		if maxRow > rows {
			maxRow = rows
		}

		visible = make(map[int]float32, maxRow-minRow+stick)
		for i := minRow; i < maxRow; i++ {
			visible[i] = rowHeight
		}
		for i := 0; i < stick; i++ {
			visible[i] = rowHeight
		}
		return visible, offY, minRow, maxRow
	}

	for i := 0; i < rows; i++ {
		height := rowHeight
		if h, ok := t.rowHeights[i]; ok {
			height = h
		}

		if rowOffset <= t.offset.Y-height-padding {
			// before visible content
		} else if rowOffset <= headHeight || rowOffset <= t.offset.Y {
			minRow = i
			offY = rowOffset
			isVisible = true
		}
		if rowOffset < t.offset.Y+size.Height {
			maxRow = i + 1
		} else {
			break
		}

		rowOffset += height + padding
		if isVisible || i < stick {
			visible[i] = height
		}
	}
	return visible, offY, minRow, maxRow
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*tableRenderer)(nil)

type tableRenderer struct {
	widget.BaseRenderer
	t *Table
}

func (t *tableRenderer) Layout(s geo.Size) {
	th := t.t.Theme()
	t.t.rtl = lang.IsRTLDirection()

	t.calculateHeaderSizes(th)
	off := geo.NewPos(t.t.stuckWidth, t.t.stuckHeight)
	if t.t.showHeaderRow {
		off.Y += t.t.headerSize.Height
	}
	if t.t.showHeaderColumn {
		off.X += t.t.headerSize.Width
	}

	t.t.content.Move(off)
	t.t.content.Resize(s.SubtractWidthHeight(off.X, off.Y))

	t.t.top.Move(geo.NewPos(off.X, 0))
	t.t.top.Resize(geo.NewSize(s.Width-off.X, off.Y))
	t.t.left.Move(geo.NewPos(0, off.Y))
	t.t.left.Resize(geo.NewSize(off.X, s.Height-off.Y))
	t.t.corner.Move(geo.Position{})
	t.t.corner.Resize(geo.NewSize(off.X, off.Y))
	// Right-to-left, the header column and sticky columns are on the right
	// and the scrolling cells on their left (#779).
	if t.t.rtl {
		layout.MirrorChildren([]core.CanvasObject{t.t.content, t.t.top, t.t.left, t.t.corner}, s.Width)
	}

	t.t.dividerLayer.Resize(s)
	if t.t.hideSeparators {
		t.t.dividerLayer.Hide()
	} else {
		t.t.dividerLayer.Show()
	}
}

func (t *tableRenderer) MinSize() geo.Size {
	sep := t.t.Theme().Size(theme.SizeNamePadding)
	min := t.t.content.MinSize().Max(t.t.cellSize)
	if t.t.showHeaderRow {
		min.Height += t.t.headerSize.Height + sep
	}
	if t.t.showHeaderColumn {
		min.Width += t.t.headerSize.Width + sep
	}
	if t.t.stickyRowCount > 0 {
		for i := 0; i < t.t.stickyRowCount; i++ {
			height := t.t.cellSize.Height
			if h, ok := t.t.rowHeights[i]; ok {
				height = h
			}

			min.Height += height + sep
		}
	}
	if t.t.stickyColumnCount > 0 {
		for i := 0; i < t.t.stickyColumnCount; i++ {
			width := t.t.cellSize.Width
			if w, ok := t.t.columnWidths[i]; ok {
				width = w
			}

			min.Width += width + sep
		}
	}
	return min
}

func (t *tableRenderer) Refresh() {
	th := t.t.Theme()
	t.t.headerSize = measureTemplate(createItemAndApplyThemeScope(t.t.newHeader, t.t))
	if t.t.columnWidths != nil {
		if v, ok := t.t.columnWidths[-1]; ok {
			t.t.headerSize.Width = v
		}
	}
	if t.t.rowHeights != nil {
		if v, ok := t.t.rowHeights[-1]; ok {
			t.t.headerSize.Height = v
		}
	}
	t.t.cellSize = t.t.templateSize()
	t.calculateHeaderSizes(th)

	t.Layout(t.t.Size())
	t.t.content.Refresh() // the cells, and the scroll bars when their size is another
}

func (t *tableRenderer) calculateHeaderSizes(th bellui.Theme) {
	t.t.stuckXOff = 0
	t.t.stuckYOff = 0

	if t.t.showHeaderRow {
		t.t.stuckYOff = t.t.headerSize.Height
	}
	if t.t.showHeaderColumn {
		t.t.stuckXOff = t.t.headerSize.Width
	}

	separatorThickness := th.Size(theme.SizeNamePadding)
	stickyColWidths := t.t.stickyColumnWidths(t.t.cellSize.Width, t.t.stickyColumnCount)
	stickyRowHeights := t.t.stickyRowHeights(t.t.cellSize.Height, t.t.stickyRowCount)

	var stuckHeight float32
	for _, rowHeight := range stickyRowHeights {
		stuckHeight += rowHeight + separatorThickness
	}
	t.t.stuckHeight = stuckHeight
	var stuckWidth float32
	for _, colWidth := range stickyColWidths {
		stuckWidth += colWidth + separatorThickness
	}
	t.t.stuckWidth = stuckWidth
}

// tableCellHost wraps a pooled cell template so each realized cell is an
// accessible semantic node carrying its coordinates (pre-rebrand tracker #524). It is
// deliberately not Tappable/Hoverable: the Table's own hit-testing keeps
// handling input, and UpdateCell still receives the bare template via
// unwrapTableCell.
type tableCellHost struct {
	BaseWidget
	table   *Table
	content core.CanvasObject
	id      TableCellID
}

func newTableCellHost(t *Table, content core.CanvasObject) *tableCellHost {
	h := &tableCellHost{table: t, content: content}
	h.ExtendBaseWidget(h)
	return h
}

func (h *tableCellHost) CreateRenderer() core.WidgetRenderer {
	h.ExtendBaseWidget(h)
	return NewSimpleRenderer(h.content)
}

// AccessibleRole returns [core.RoleTableCell].
func (h *tableCellHost) AccessibleRole() core.AccessibleRole { return core.RoleTableCell }

// AccessibleLabel returns an empty string; the cell's template content
// provides its own semantics as child nodes.
func (h *tableCellHost) AccessibleLabel() string { return "" }

// AccessibleState reports whether the cell is selected.
func (h *tableCellHost) AccessibleState() core.AccessibleState {
	if h.table.selectedCell != nil && *h.table.selectedCell == h.id {
		return core.StateSelected
	}
	return 0
}

// AccessibleActions returns the "select" action.
func (h *tableCellHost) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this cell"}}
}

// PerformAccessibleAction selects the cell like a tap would.
func (h *tableCellHost) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		h.table.Select(h.id)
	}
}

// AccessibleCellPosition returns the cell's zero-based row and column. Table
// does not reorder or filter rows, so the cell's TableCellID row and column
// are already display coordinates in presentation order, as
// [core.AccessibleGridItem] requires.
func (h *tableCellHost) AccessibleCellPosition() (row, col int) {
	return h.id.Row, h.id.Col
}

// unwrapTableCell returns the app-created template inside a cell host, so
// the UpdateCell callback keeps receiving exactly what CreateCell returned.
func unwrapTableCell(o core.CanvasObject) core.CanvasObject {
	if h, ok := o.(*tableCellHost); ok {
		return h.content
	}
	return o
}

// Declare conformity with Widget interface.
var _ core.Widget = (*tableCells)(nil)

type tableCells struct {
	BaseWidget
	t *Table

	nextRefreshCellsID TableCellID
}

func newTableCells(t *Table) *tableCells {
	c := &tableCells{t: t, nextRefreshCellsID: allTableCellsID}
	c.ExtendBaseWidget(c)
	return c
}

func (c *tableCells) CreateRenderer() core.WidgetRenderer {
	th := c.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	marker := canvas.NewRectangle(th.Color(theme.ColorNameSecondaryContainer, v))
	marker.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	hover := canvas.NewRectangle(theme.StateLayerHover(th.Color(theme.ColorNameOnSurface, v)))
	hover.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))

	r := &tableCellsRenderer{
		cells:   c,
		visible: make(map[TableCellID]core.CanvasObject), headers: make(map[TableCellID]core.CanvasObject),
		headRowBG: canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v)), headColBG: canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v)),
		headRowStickyBG: canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v)), headColStickyBG: canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v)),
		marker: marker, hover: hover,
	}

	c.t.moveCallback = r.moveIndicators
	return r
}

func (c *tableCells) Resize(s geo.Size) {
	c.BaseWidget.Resize(s)
	if c.t.rtl {
		// Right-to-left the cells grow and shrink at their left end, so the
		// scroll keeps its distance from the right, where the first column
		// is (#779). The scroll applies this offset right after resizing us.
		widget.StoreScrollOffset(c.t.content, geo.NewPos(c.t.visualScrollX(c.t.offset.X), c.t.content.Offset().Y))
	}
	c.refreshForID(onlyNewTableCellsID) // trigger a redraw
}

func (c *tableCells) refreshForID(id TableCellID) {
	c.nextRefreshCellsID = id
	c.BaseWidget.Refresh()
}

func (c *tableCells) Refresh() {
	c.nextRefreshCellsID = allTableCellsID
	c.BaseWidget.Refresh()
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*tableCellsRenderer)(nil)

type tableCellsRenderer struct {
	widget.BaseRenderer

	cells            *tableCells
	pool, headerPool rowPool[core.CanvasObject]
	visible, headers map[TableCellID]core.CanvasObject
	hover, marker    *canvas.Rectangle
	dividers         []core.CanvasObject

	headColBG, headRowBG, headRowStickyBG, headColStickyBG *canvas.Rectangle
}

func (r *tableCellsRenderer) Layout(geo.Size) {
	r.moveIndicators()
}

func (r *tableCellsRenderer) MinSize() geo.Size {
	rows, cols := 0, 0
	if f := r.cells.t.length; f != nil {
		rows, cols = r.cells.t.length()
	} else {
		bellui.LogError("Missing Length callback required for Table", nil)
	}

	stickRows := r.cells.t.stickyRowCount
	stickCols := r.cells.t.stickyColumnCount

	width := float32(0)
	if len(r.cells.t.columnWidths) == 0 {
		width = r.cells.t.cellSize.Width * float32(cols-stickCols)
	} else {
		cellWidth := r.cells.t.cellSize.Width
		for col := stickCols; col < cols; col++ {
			colWidth, ok := r.cells.t.columnWidths[col]
			if ok {
				width += colWidth
			} else {
				width += cellWidth
			}
		}
	}

	height := float32(0)
	if len(r.cells.t.rowHeights) == 0 {
		height = r.cells.t.cellSize.Height * float32(rows-stickRows)
	} else {
		cellHeight := r.cells.t.cellSize.Height
		for row := stickRows; row < rows; row++ {
			rowHeight, ok := r.cells.t.rowHeights[row]
			if ok {
				height += rowHeight
			} else {
				height += cellHeight
			}
		}
	}

	separatorSize := r.cells.t.Theme().Size(theme.SizeNamePadding)
	return geo.NewSize(width+float32(cols-stickCols-1)*separatorSize, height+float32(rows-stickRows-1)*separatorSize)
}

func (r *tableCellsRenderer) Refresh() {
	r.refreshForID(r.cells.nextRefreshCellsID)
}

func (r *tableCellsRenderer) refreshForID(toDraw TableCellID) {
	th := r.cells.t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	separatorThickness := th.Size(theme.SizeNamePadding)
	dataRows, dataCols := 0, 0
	if f := r.cells.t.length; f != nil {
		dataRows, dataCols = r.cells.t.length()
	}
	visibleColWidths, offX, minCol, maxCol := r.cells.t.visibleColumnWidths(r.cells.t.cellSize.Width, dataCols)
	if len(visibleColWidths) == 0 && dataCols > 0 { // we can't show anything until we have some dimensions
		return
	}
	visibleRowHeights, offY, minRow, maxRow := r.cells.t.visibleRowHeights(r.cells.t.cellSize.Height, dataRows)
	if len(visibleRowHeights) == 0 && dataRows > 0 { // we can't show anything until we have some dimensions
		return
	}

	var cellXOffset, cellYOffset float32
	stickRows := r.cells.t.stickyRowCount
	if r.cells.t.showHeaderRow {
		cellYOffset += r.cells.t.headerSize.Height
	}
	stickCols := r.cells.t.stickyColumnCount
	if r.cells.t.showHeaderColumn {
		cellXOffset += r.cells.t.headerSize.Width
	}
	startRow := minRow + stickRows
	if startRow < stickRows {
		startRow = stickRows
	}
	startCol := minCol + stickCols
	if startCol < stickCols {
		startCol = stickCols
	}

	wasVisible := r.visible
	r.visible = make(map[TableCellID]core.CanvasObject, len(wasVisible))
	var cells []core.CanvasObject
	displayCol := func(row, col int, rowHeight float32, cells *[]core.CanvasObject) {
		id := TableCellID{row, col}
		colWidth := visibleColWidths[col]
		c, ok := wasVisible[id]
		if !ok {
			c, _ = r.pool.get()
			if f := r.cells.t.createCell; f != nil && c == nil {
				c = newTableCellHost(r.cells.t, createItemAndApplyThemeScope(f, r.cells.t))
			}
			if c == nil {
				return
			}
			c = matchThemeScope(c, r.cells.t)
		}
		if host, isHost := c.(*tableCellHost); isHost {
			host.id = id
		}

		c.Move(geo.NewPos(cellXOffset, cellYOffset))
		c.Resize(geo.NewSize(colWidth, rowHeight))

		r.visible[id] = c
		*cells = append(*cells, c)
		cellXOffset += colWidth + separatorThickness
	}

	displayRow := func(row int, cells *[]core.CanvasObject) {
		rowHeight := visibleRowHeights[row]
		cellXOffset = offX

		for col := startCol; col < maxCol; col++ {
			displayCol(row, col, rowHeight, cells)
		}
		cellXOffset = r.cells.t.scrollX()
		if r.cells.t.showHeaderColumn {
			cellXOffset += r.cells.t.headerSize.Width
		}
		cellYOffset += rowHeight + separatorThickness
	}

	cellYOffset = offY
	for row := startRow; row < maxRow; row++ {
		displayRow(row, &cells)
	}

	inline := r.refreshHeaders(visibleRowHeights, visibleColWidths, offX, offY, startRow, maxRow, startCol, maxCol,
		separatorThickness, th, v)
	cells = append(cells, inline...)

	offX -= r.cells.t.scrollX()
	cellYOffset = r.cells.t.stuckYOff
	top := r.cells.t.top.Content().(*bellui.Container)
	topCells := kids.Of(top)
	for row := 0; row < stickRows; row++ {
		displayRow(row, &topCells)
	}
	kids.Set(top, topCells)

	left := r.cells.t.left.Content().(*bellui.Container)
	leftCells := kids.Of(left)
	cellYOffset = offY - r.cells.t.content.Offset().Y
	for row := startRow; row < maxRow; row++ {
		cellXOffset = r.cells.t.stuckXOff
		rowHeight := visibleRowHeights[row]
		for col := 0; col < stickCols; col++ {
			displayCol(row, col, rowHeight, &leftCells)
		}
		cellYOffset += rowHeight + separatorThickness
	}
	kids.Set(left, leftCells)

	corner := r.cells.t.corner.Content().(*bellui.Container)
	cornerCells := kids.Of(corner)
	cellYOffset = r.cells.t.stuckYOff
	for row := 0; row < stickRows; row++ {
		cellXOffset = r.cells.t.stuckXOff
		rowHeight := visibleRowHeights[row]
		for col := 0; col < stickCols; col++ {
			displayCol(row, col, rowHeight, &cornerCells)
		}
		cellYOffset += rowHeight + separatorThickness
	}
	kids.Set(corner, cornerCells)

	for id, old := range wasVisible {
		if _, ok := r.visible[id]; !ok {
			unfocusInside(r.cells.t.super(), old)
			r.pool.put(old, r.cells)
		}
	}

	if r.cells.t.rtl {
		r.mirror(cells)
	}
	r.SetObjects(cells)

	r.updateCells(toDraw, r.visible, wasVisible)
	for id, head := range r.headers {
		r.cells.t.fillHeader(id, head)
	}

	r.moveIndicators()
	r.marker.SetFillColor(th.Color(theme.ColorNameSecondaryContainer, v))
	r.marker.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	r.marker.Refresh()
	r.hover.SetFillColor(theme.StateLayerHover(th.Color(theme.ColorNameOnSurface, v)))
	r.hover.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	r.hover.Refresh()
}

func (r *tableCellsRenderer) updateCells(toDraw TableCellID, visible, wasVisible map[TableCellID]core.CanvasObject) {
	updateCell := r.cells.t.updateCell
	if updateCell == nil {
		bellui.LogError("Missing UpdateCell callback required for Table", nil)
		return
	}

	if toDraw == onlyNewTableCellsID {
		for id, cell := range visible {
			if _, ok := wasVisible[id]; !ok {
				updateCell(id, unwrapTableCell(cell))
			}
		}
		return
	}

	for id, cell := range visible {
		if toDraw != allTableCellsID && toDraw != id {
			continue
		}
		updateCell(id, unwrapTableCell(cell))
	}
}

func (r *tableCellsRenderer) moveIndicators() {
	rows, cols := 0, 0
	if f := r.cells.t.length; f != nil {
		rows, cols = r.cells.t.length()
	}
	visibleColWidths, offX, minCol, maxCol := r.cells.t.visibleColumnWidths(r.cells.t.cellSize.Width, cols)
	visibleRowHeights, offY, minRow, maxRow := r.cells.t.visibleRowHeights(r.cells.t.cellSize.Height, rows)
	th := r.cells.t.Theme()
	separatorThickness := th.Size(theme.SizeNameSeparatorThickness)
	padding := th.Size(theme.SizeNamePadding)
	dividerOff := (padding - separatorThickness) / 2

	stickRows := r.cells.t.stickyRowCount
	stickCols := r.cells.t.stickyColumnCount

	if r.cells.t.showHeaderColumn {
		offX += r.cells.t.headerSize.Width
	}
	if r.cells.t.showHeaderRow {
		offY += r.cells.t.headerSize.Height
	}
	if r.cells.t.selectedCell == nil {
		r.moveMarker(r.marker, -1, -1, offX, offY, minCol, minRow, visibleColWidths, visibleRowHeights)
	} else {
		r.moveMarker(r.marker, r.cells.t.selectedCell.Row, r.cells.t.selectedCell.Col, offX, offY, minCol, minRow, visibleColWidths, visibleRowHeights)
	}
	if r.cells.t.hoveredCell == nil && !r.cells.t.focused {
		r.moveMarker(r.hover, -1, -1, offX, offY, minCol, minRow, visibleColWidths, visibleRowHeights)
	} else if r.cells.t.focused {
		r.moveMarker(r.hover, r.cells.t.currentFocus.Row, r.cells.t.currentFocus.Col, offX, offY, minCol, minRow, visibleColWidths, visibleRowHeights)
	} else {
		r.moveMarker(r.hover, r.cells.t.hoveredCell.Row, r.cells.t.hoveredCell.Col, offX, offY, minCol, minRow, visibleColWidths, visibleRowHeights)
	}

	colDivs := stickCols + maxCol - minCol - 1
	if colDivs < 0 {
		colDivs = 0
	}
	rowDivs := stickRows + maxRow - minRow - 1
	if rowDivs < 0 {
		rowDivs = 0
	}

	needed := colDivs + rowDivs
	if len(r.dividers) < needed {
		for i := len(r.dividers); i < needed; i++ {
			r.dividers = append(r.dividers, matchThemeScope(NewSeparator(), r.cells.t))
		}

		objs := []core.CanvasObject{r.marker, r.hover}
		kids.Set(r.cells.t.dividerLayer.Content().(*bellui.Container), append(objs, r.dividers...))
		r.cells.t.dividerLayer.Content().Refresh()
	} else if needed < len(r.dividers) {
		// A dropped divider leaves the tree, so its renderer goes with it (#722).
		for _, d := range r.dividers[needed:] {
			d.Hide()
		}
		r.dividers = dropObjects(r.dividers, needed)
		objs := []core.CanvasObject{r.marker, r.hover}
		kids.Set(r.cells.t.dividerLayer.Content().(*bellui.Container), append(objs, r.dividers...))
		r.cells.t.dividerLayer.Content().Refresh()
	}

	size := r.cells.t.Size()

	divs := 0
	i := 0
	if stickCols > 0 {
		for x := r.cells.t.stuckXOff + visibleColWidths[i]; i < stickCols && divs < colDivs; x += visibleColWidths[i] + padding {
			i++

			xPos := x + dividerOff
			r.dividers[divs].Resize(geo.NewSize(separatorThickness, size.Height))
			r.dividers[divs].Move(geo.NewPos(xPos, 0))
			r.dividers[divs].Show()
			r.cells.t.mirrorPlaced(r.dividers[divs])
			divs++
		}
	}
	i = minCol + stickCols
	for x := offX + r.cells.t.stuckWidth + visibleColWidths[i]; i < maxCol-1 && divs < colDivs; x += visibleColWidths[i] + padding {
		i++

		xPos := x - r.cells.t.scrollX() + dividerOff
		r.dividers[divs].Resize(geo.NewSize(separatorThickness, size.Height))
		r.dividers[divs].Move(geo.NewPos(xPos, 0))
		r.dividers[divs].Show()
		r.cells.t.mirrorPlaced(r.dividers[divs])
		divs++
	}

	i = 0
	if stickRows > 0 {
		for y := r.cells.t.stuckYOff + visibleRowHeights[i]; i < stickRows && divs-colDivs < rowDivs; y += visibleRowHeights[i] + padding {
			i++

			yPos := y + dividerOff
			r.dividers[divs].Resize(geo.NewSize(size.Width, separatorThickness))
			r.dividers[divs].Move(geo.NewPos(0, yPos))
			r.dividers[divs].Show()
			divs++
		}
	}
	i = minRow + stickRows
	for y := offY + r.cells.t.stuckHeight + visibleRowHeights[i]; i < maxRow-1 && divs-colDivs < rowDivs; y += visibleRowHeights[i] + padding {
		i++

		yPos := y - r.cells.t.content.Offset().Y + dividerOff
		r.dividers[divs].Resize(geo.NewSize(size.Width, separatorThickness))
		r.dividers[divs].Move(geo.NewPos(0, yPos))
		r.dividers[divs].Show()
		divs++
	}

	for i := divs; i < len(r.dividers); i++ {
		r.dividers[i].Hide()
	}
}

func (r *tableCellsRenderer) moveMarker(marker core.CanvasObject, row, col int, offX, offY float32, minCol, minRow int, widths, heights map[int]float32) {
	if col == -1 || row == -1 {
		marker.Hide()
		marker.Refresh()
		return
	}

	xPos := offX
	stickCols := r.cells.t.stickyColumnCount
	if col < stickCols {
		if r.cells.t.showHeaderColumn {
			xPos = r.cells.t.stuckXOff
		} else {
			xPos = 0
		}
		minCol = 0
	}

	padding := r.cells.t.Theme().Size(theme.SizeNamePadding)

	for i := minCol; i < col; i++ {
		xPos += widths[i]
		xPos += padding
	}
	x1 := xPos
	if col >= stickCols {
		x1 -= r.cells.t.scrollX()
	}
	x2 := x1 + widths[col]

	yPos := offY
	stickRows := r.cells.t.stickyRowCount
	if row < stickRows {
		if r.cells.t.showHeaderRow {
			yPos = r.cells.t.stuckYOff
		} else {
			yPos = 0
		}
		minRow = 0
	}
	for i := minRow; i < row; i++ {
		yPos += heights[i]
		yPos += padding
	}
	y1 := yPos
	if row >= stickRows {
		y1 -= r.cells.t.content.Offset().Y
	}
	y2 := y1 + heights[row]

	size := r.cells.t.Size()
	if x2 < 0 || x1 > size.Width || y2 < 0 || y1 > size.Height {
		marker.Hide()
	} else {
		left := x1
		if col >= stickCols { // clip X
			left = geo.Max(r.cells.t.stuckXOff+r.cells.t.stuckWidth, x1)
		}
		top := y1
		if row >= stickRows { // clip Y
			top = geo.Max(r.cells.t.stuckYOff+r.cells.t.stuckHeight, y1)
		}
		marker.Move(geo.NewPos(left, top))
		marker.Resize(geo.NewSize(x2-left, y2-top))

		marker.Show()
		r.cells.t.mirrorPlaced(marker)
	}
	marker.Refresh()
}

func (r *tableCellsRenderer) refreshHeaders(visibleRowHeights, visibleColWidths map[int]float32, offX, offY float32,
	startRow, maxRow, startCol, maxCol int, separatorThickness float32, th bellui.Theme, v bellui.ThemeVariant,
) []core.CanvasObject {
	wasVisible := r.headers
	r.headers = make(map[TableCellID]core.CanvasObject)
	headerMin := r.cells.t.headerSize
	rowHeight := headerMin.Height
	colWidth := headerMin.Width

	var cells, over []core.CanvasObject
	corner := []core.CanvasObject{r.headColStickyBG, r.headRowStickyBG}
	over = []core.CanvasObject{r.headRowBG}
	if r.cells.t.showHeaderRow {
		cellXOffset := offX - r.cells.t.scrollX()
		displayColHeader := func(col int, list *[]core.CanvasObject) {
			id := TableCellID{-1, col}
			colWidth := visibleColWidths[col]
			c, ok := wasVisible[id]
			if !ok {
				c, _ = r.headerPool.get()
				if c == nil {
					c = r.cells.t.newHeader()
				}
				if c == nil {
					return
				}
				c = matchThemeScope(c, r.cells.t)
			}

			c.Move(geo.NewPos(cellXOffset, 0))
			c.Resize(geo.NewSize(colWidth, rowHeight))

			r.headers[id] = c
			*list = append(*list, c)
			cellXOffset += colWidth + separatorThickness
		}
		for col := startCol; col < maxCol; col++ {
			displayColHeader(col, &over)
		}

		if r.cells.t.stickyColumnCount > 0 {
			cellXOffset = 0
			if r.cells.t.showHeaderColumn {
				cellXOffset += r.cells.t.headerSize.Width
			}

			for col := 0; col < r.cells.t.stickyColumnCount; col++ {
				displayColHeader(col, &corner)
			}
		}
	}
	kids.Set(r.cells.t.top.Content().(*bellui.Container), over)
	r.cells.t.top.Content().Refresh()

	over = []core.CanvasObject{r.headColBG}
	if r.cells.t.showHeaderColumn {
		cellYOffset := offY - r.cells.t.content.Offset().Y
		displayRowHeader := func(row int, list *[]core.CanvasObject) {
			id := TableCellID{row, -1}
			rowHeight := visibleRowHeights[row]
			c, ok := wasVisible[id]
			if !ok {
				c, _ = r.headerPool.get()
				if c == nil {
					c = r.cells.t.newHeader()
				}
				if c == nil {
					return
				}
				c = matchThemeScope(c, r.cells.t)
			}

			c.Move(geo.NewPos(0, cellYOffset))
			c.Resize(geo.NewSize(colWidth, rowHeight))

			r.headers[id] = c
			*list = append(*list, c)
			cellYOffset += rowHeight + separatorThickness
		}
		for row := startRow; row < maxRow; row++ {
			displayRowHeader(row, &over)
		}

		if r.cells.t.stickyRowCount > 0 {
			cellYOffset = 0
			if r.cells.t.showHeaderRow {
				cellYOffset += r.cells.t.headerSize.Height
			}

			for row := 0; row < r.cells.t.stickyRowCount; row++ {
				displayRowHeader(row, &corner)
			}
		}
	}
	kids.Set(r.cells.t.left.Content().(*bellui.Container), over)
	r.cells.t.left.Content().Refresh()

	widget.ShowIf(r.headColBG, r.cells.t.showHeaderColumn)
	r.headColBG.SetFillColor(th.Color(theme.ColorNameSurfaceContainerLow, v))
	r.headColBG.Move(geo.Position{}) // mirrored below under RTL, so placed afresh
	r.headColBG.Resize(geo.NewSize(colWidth, r.cells.t.Size().Height))

	widget.ShowIf(r.headColStickyBG, r.cells.t.showHeaderColumn)
	r.headColStickyBG.SetFillColor(th.Color(theme.ColorNameSurfaceContainerLow, v))
	r.headColStickyBG.Move(geo.Position{})
	r.headColStickyBG.Resize(geo.NewSize(colWidth, r.cells.t.stuckHeight+rowHeight))
	widget.ShowIf(r.headRowBG, r.cells.t.showHeaderRow)
	r.headRowBG.SetFillColor(th.Color(theme.ColorNameSurfaceContainerLow, v))
	r.headRowBG.Resize(geo.NewSize(r.cells.t.Size().Width, rowHeight))
	widget.ShowIf(r.headRowStickyBG, r.cells.t.showHeaderRow)
	r.headRowStickyBG.SetFillColor(th.Color(theme.ColorNameSurfaceContainerLow, v))
	r.headRowStickyBG.Move(geo.Position{})
	r.headRowStickyBG.Resize(geo.NewSize(r.cells.t.stuckWidth+colWidth, rowHeight))
	kids.Set(r.cells.t.corner.Content().(*bellui.Container), corner)
	r.cells.t.corner.Content().Refresh()

	for id, old := range wasVisible {
		if _, ok := r.headers[id]; !ok {
			unfocusInside(r.cells.t.super(), old)
			r.headerPool.put(old, r.cells)
		}
	}
	return cells
}

type clip struct {
	widget.Scroll

	t *Table
}

func newClip(t *Table, o core.CanvasObject) *clip {
	c := &clip{t: t}
	c.SetContent(o)
	c.SetDirection(widget.ScrollNone)

	return c
}

// headerClip is the clip of the header row or the header column. It also takes
// a long-press, which on touch starts resizing the divider under the finger
// (#1293). Only the headers do: a long-press elsewhere in the table keeps its
// old handling.
type headerClip struct {
	clip
}

func newHeaderClip(t *Table, o core.CanvasObject) *headerClip {
	c := &headerClip{}
	c.t = t
	c.SetContent(o)
	c.SetDirection(widget.ScrollNone)
	return c
}

// LongPressed starts a resize when the long-press is on a header divider.
//
// Anywhere else it answers as the tap it would otherwise have been (as a
// TreeView row does, #1296). The drivers send no tap for the release of a
// hold-fired press, and the desktop fires a long-press for a mouse held still
// too, so without this a slow click on a button in a header, such as a sort
// button, would do nothing. The tap goes to the Tappable under the press in
// the header. A plain header has none, and the table's own tap does nothing
// on a header.
func (c *headerClip) LongPressed(e *event.PointEvent) {
	if c.t.longPressHeader(e.Position.Add(c.Position()), e.Position) {
		return
	}
	// The strip's container has no size of its own, so the hit test starts
	// from the header cells in it.
	var cells []core.CanvasObject
	if box, ok := c.Content().(*bellui.Container); ok {
		cells = kids.Of(box)
	}
	co, pos, _ := intdriver.FindObjectAtPositionMatching(e.Position.Subtract(c.Content().Position()), func(o core.CanvasObject) bool {
		_, ok := o.(event.Tappable)
		return ok
	}, nil, cells...)
	if tap, ok := co.(event.Tappable); ok {
		tap.Tapped(&event.PointEvent{Position: pos, AbsolutePosition: e.AbsolutePosition})
	}
}

func (c *clip) DragEnd() {
	c.t.DragEnd()
	c.t.dragCol = noCellMatch
	c.t.dragRow = noCellMatch
}

func (c *clip) Dragged(e *event.DragEvent) {
	c.t.Dragged(e)
}

// ClaimsDrag is the table's: a clip's drag resizes a header (#1266). On
// touch builds it would otherwise be the embedded Scroll's, which never
// claims a drag for a ScrollNone clip, and on the desktop, where Scroll has
// no ClaimsDrag, the clip took every touchscreen drag.
func (c *clip) ClaimsDrag(d geo.Delta) bool {
	return c.t.ClaimsDrag(d)
}

// DragMomentum turns off the coast the embedded Scroll would give a touch
// drag (#751): a clip's drag resizes a column or row, which must stop where
// the finger lifts.
func (c *clip) DragMomentum() bool {
	return false
}
