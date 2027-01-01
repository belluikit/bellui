package widget

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

const (
	textAreaSpaceSymbol   = '·'
	textAreaTabSymbol     = '→'
	textAreaNewLineSymbol = '↵'
)

var (
	// TextGridStyleDefault is a default style for test grid cells
	TextGridStyleDefault TextGridStyle
	// TextGridStyleWhitespace is the style used for whitespace characters, if enabled
	TextGridStyleWhitespace TextGridStyle
)

// TextGridCell represents a single cell in a text grid.
// It has a rune for the text content and a style associated with it.
type TextGridCell struct {
	Rune  rune
	Style TextGridStyle
}

// TextGridRow represents a row of cells cell in a text grid.
// It contains the cells for the row and an optional style.
type TextGridRow struct {
	Cells []TextGridCell
	Style TextGridStyle
}

// TextGridStyle defines a style that can be applied to a TextGrid cell.
type TextGridStyle interface {
	Style() bellui.TextStyle
	TextColor() color.Color
	BackgroundColor() color.Color
}

// CustomTextGridStyle is a utility type for those not wanting to define their own style types.
type CustomTextGridStyle struct {
	// Since: 1.0
	TextStyle        bellui.TextStyle
	FGColor, BGColor color.Color
}

// TextColor is the color a cell should use for the text.
func (c *CustomTextGridStyle) TextColor() color.Color {
	return c.FGColor
}

// BackgroundColor is the color a cell should use for the background.
func (c *CustomTextGridStyle) BackgroundColor() color.Color {
	return c.BGColor
}

// Style is the text style a cell should use.
func (c *CustomTextGridStyle) Style() bellui.TextStyle {
	return c.TextStyle
}

// TextGrid is a monospaced grid of characters.
// This is designed to be used by a text editor, code preview or terminal emulator.
type TextGrid struct {
	BaseWidget
	rows            []TextGridRow
	showLineNumbers bool
	showWhitespace  bool
	tabWidth        int // 0 for the default
	scroll          bellui.ScrollDirection

	scroller *widget.Scroll
	content  *textGridContent
}

// Append will add new lines to the end of this TextGrid.
// The first character will be at the beginning of a new line and any newline characters will split the text further.
//
// Since: 1.0
func (t *TextGrid) Append(text string) {
	own.Check()
	t.rows = append(t.rows, t.parseRows(text)...)
	t.stateChanged(tree.Layout)
}

// CursorLocationForPosition returns the location where a cursor would be if it was located in the cell under the
// requested position. If the grid is scrolled the position will refer to the visible offset and not the distance
// from the top left of the overall document.
//
// col is a text column: the index into Rows[row].Cells, the same col that SetCell, SetStyle and SetRune take. With
// ShowLineNumbers the line-number gutter is not counted, and a point over the gutter returns col 0, so a cursor
// placed there goes to the start of the line (#1434).
//
// Since: 1.0
func (t *TextGrid) CursorLocationForPosition(p geo.Position) (row, col int) {
	content := t.measured()
	y := p.Y
	x := p.X

	if t.scroller != nil && t.scroller.Visible() {
		y += t.scroller.Offset().Y
		x += t.scroller.Offset().X
	}

	row = int(y / content.cellSize.Height)
	col = max(int(x/content.cellSize.Width)-content.gutterCells(), 0)
	return row, col
}

// canScroll reports whether the grid has a live, content-backed scroller. It is
// false for a ScrollNone grid (whose scroller is built with nil Content) and before
// the first render (scroller not yet created), so the ScrollTo* helpers no-op
// instead of dereferencing a nil scroller/content (pre-rebrand tracker #387). Mirrors the guard SetText
// already applies before touching t.scroller.
func (t *TextGrid) canScroll() bool {
	return t.scroller != nil && t.scroll != bellui.ScrollNone && t.scroller.Content() != nil
}

// ScrollToTop will scroll content to container top
//
// Since: 1.0
func (t *TextGrid) ScrollToTop() {
	if !t.canScroll() {
		return
	}
	t.scroller.ScrollToTop()
	t.Refresh()
}

// ScrollToBottom will scroll content to container bottom - to show latest info which end user just added
//
// Since: 1.0
func (t *TextGrid) ScrollToBottom() {
	if !t.canScroll() {
		return
	}
	t.scroller.ScrollToBottom()
	t.Refresh()
}

// PositionForCursorLocation returns the relative position in this TextGrid for the cell at position row, col.
// If the grid has been scrolled this will be taken into account so that the position compared to top left will
// refer to the requested location.
//
// col is a text column, as CursorLocationForPosition returns it: the index into Rows[row].Cells. With
// ShowLineNumbers, col 0 is the line's first character, after the line-number gutter (#1434).
//
// Since: 1.0
func (t *TextGrid) PositionForCursorLocation(row, col int) geo.Position {
	return t.positionForDrawnCell(row, t.measured().gutterCells()+col)
}

// positionForDrawnCell is the relative position of the cell drawn at index
// cell of row, counting the line-number gutter's cells; scrolling is taken
// into account as PositionForCursorLocation does.
func (t *TextGrid) positionForDrawnCell(row, cell int) geo.Position {
	y := float32(row) * t.content.cellSize.Height
	x := float32(cell) * t.content.cellSize.Width

	if t.scroller != nil && t.scroller.Visible() {
		y -= t.scroller.Offset().Y
		x -= t.scroller.Offset().X
	}

	return geo.NewPos(x, y)
}

// MinSize returns the smallest size this widget can shrink to
func (t *TextGrid) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *TextGrid) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// Resize is called when this widget changes size. We should make sure that we refresh cells.
func (t *TextGrid) Resize(size geo.Size) {
	t.BaseWidget.Resize(size)
	t.Refresh()
}

// SetText updates the buffer of this textgrid to contain the specified text.
// New lines and columns will be added as required. Lines are separated by '\n'.
// The grid will use default text style and any previous content and style will be removed.
// Tab characters are padded with spaces to the next tab stop.
func (t *TextGrid) SetText(text string) {
	own.Check()
	rows := t.parseRows(text)
	if slices.EqualFunc(t.rows, rows, sameTextGridRow) {
		return
	}

	oldRowsLen := len(t.rows)
	t.rows = rows

	// If we don't update the scroll offset when the text is shorter,
	// we may end up with no text displayed or text appearing partially cut off
	if t.scroller != nil && t.scroll != bellui.ScrollNone && len(rows) < oldRowsLen && t.scroller.Content() != nil {
		// The drawn cell 0, not text column 0: that would scroll the
		// line-number gutter out of view.
		offset := t.positionForDrawnCell(len(rows), 0)
		t.scroller.ScrollToOffset(geo.NewPos(offset.X, t.scroller.Offset().Y))
		t.scroller.Refresh()
	}

	t.stateChanged(tree.Layout)
}

// Text returns the contents of the buffer as a single string (with no style information).
// It reconstructs the lines by joining with a `\n` character.
// Tab characters have padded spaces removed.
func (t *TextGrid) Text() string {
	count := len(t.rows) - 1 // newlines
	for _, row := range t.rows {
		count += len(row.Cells)
	}

	if count <= 0 {
		return ""
	}

	runes := make([]rune, 0, count)

	for i, row := range t.rows {
		next := 0
		for col, cell := range row.Cells {
			if col < next {
				continue
			}
			runes = append(runes, cell.Rune)
			if cell.Rune == '\t' {
				next = nextTab(col, t.tabStops())
			}
		}
		if i < len(t.rows)-1 {
			runes = append(runes, '\n')
		}
	}

	return string(runes)
}

// Row returns a copy of the content in a specified row as a TextGridRow.
// If the index is out of bounds it returns an empty row object.
func (t *TextGrid) Row(row int) TextGridRow {
	own.Check()
	if row < 0 || row >= len(t.rows) {
		return TextGridRow{}
	}

	return TextGridRow{Cells: slices.Clone(t.rows[row].Cells), Style: t.rows[row].Style}
}

// RowText returns a string representation of the content at the row specified.
// If the index is out of bounds it returns an empty string.
func (t *TextGrid) RowText(row int) string {
	own.Check()
	if row < 0 || row >= len(t.rows) {
		return ""
	}
	rowData := t.rows[row]
	count := len(rowData.Cells)

	if count <= 0 {
		return ""
	}

	runes := make([]rune, 0, count)

	next := 0
	for col, cell := range rowData.Cells {
		if col < next {
			continue
		}
		runes = append(runes, cell.Rune)
		if cell.Rune == '\t' {
			next = nextTab(col, t.tabStops())
		}
	}
	return string(runes)
}

// SetRow sets the content and style of a row, and keeps a copy.
// If the row is beyond the end of the current buffer it will be expanded.
// Tab characters are not padded with spaces.
func (t *TextGrid) SetRow(row int, content TextGridRow) {
	own.Check()
	if row < 0 || row < len(t.rows) && sameTextGridRow(t.rows[row], content) {
		return
	}
	for len(t.rows) <= row {
		t.rows = append(t.rows, TextGridRow{})
	}

	t.rows[row] = TextGridRow{Cells: slices.Clone(content.Cells), Style: content.Style}
	t.stateChanged(tree.Layout)
}

// SetRowStyle sets a grid style to all the cells cell at the specified row.
// Any cells in this row with their own style will override this value when displayed.
func (t *TextGrid) SetRowStyle(row int, style TextGridStyle) {
	own.Check()
	if row < 0 || row < len(t.rows) && same.Value(t.rows[row].Style, style) {
		return
	}
	for len(t.rows) <= row {
		t.rows = append(t.rows, TextGridRow{})
	}
	t.rows[row].Style = style
	t.stateChanged(tree.Layout)
}

// SetCell sets a grid data to the cell at named row and column.
func (t *TextGrid) SetCell(row, col int, cell TextGridCell) {
	t.changeCell(row, col, func(c *TextGridCell) { *c = cell })
}

// SetRune sets a character to the cell at named row and column.
func (t *TextGrid) SetRune(row, col int, r rune) {
	t.changeCell(row, col, func(c *TextGridCell) { c.Rune = r })
}

// SetStyle sets a grid style to the cell at named row and column.
func (t *TextGrid) SetStyle(row, col int, style TextGridStyle) {
	t.changeCell(row, col, func(c *TextGridCell) { c.Style = style })
}

// changeCell changes one cell, which it adds when it isn't there. A cell that is
// there is drawn by itself, as a terminal changes many of them in a frame, and that
// draws nothing when it looks the same.
func (t *TextGrid) changeCell(row, col int, change func(*TextGridCell)) {
	own.Check()
	if row < 0 || col < 0 {
		return
	}
	added := t.ensureCells(row, col)
	change(&t.rows[row].Cells[col])
	if added {
		t.stateChanged(tree.Layout)
	} else if t.content != nil {
		t.content.refreshCell(row, col)
	}
}

// SetStyleRange sets a grid style to all the cells between the start row and column through to the end row and column.
func (t *TextGrid) SetStyleRange(startRow, startCol, endRow, endCol int, style TextGridStyle) {
	if startRow >= len(t.rows) || endRow < 0 {
		return
	}
	if startRow < 0 {
		startRow = 0
		startCol = 0
	}
	if endRow >= len(t.rows) {
		endRow = len(t.rows) - 1
		endCol = len(t.rows[endRow].Cells) - 1
	}

	if startRow == endRow {
		for col := startCol; col <= endCol; col++ {
			t.SetStyle(startRow, col, style)
		}
		return
	}

	// first row
	for col := startCol; col < len(t.rows[startRow].Cells); col++ {
		t.SetStyle(startRow, col, style)
	}

	// possible middle rows
	for rowNum := startRow + 1; rowNum < endRow; rowNum++ {
		for col := 0; col < len(t.rows[rowNum].Cells); col++ {
			t.SetStyle(rowNum, col, style)
		}
	}

	// last row
	for col := 0; col <= endCol; col++ {
		t.SetStyle(endRow, col, style)
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *TextGrid) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)

	th := t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	TextGridStyleDefault = &CustomTextGridStyle{}
	TextGridStyleWhitespace = &CustomTextGridStyle{FGColor: th.Color(theme.ColorNameOnSurfaceVariant, v)}

	var scroll *widget.Scroll
	content := newTextGridContent(t)
	objs := make([]core.CanvasObject, 1)
	if t.scroll == widget.ScrollNone {
		scroll = widget.NewScroll(nil)
		objs[0] = content
	} else {
		scroll = widget.NewScroll(content)
		scroll.SetDirection(t.scroll)
		objs[0] = scroll
	}
	t.scroller = scroll
	t.content = content
	r := &textGridRenderer{text: content, scroll: scroll}
	r.SetObjects(objs)
	return r
}

// ensureCells adds the cells up to row and col, and reports whether it had to.
func (t *TextGrid) ensureCells(row, col int) (added bool) {
	for len(t.rows) <= row {
		t.rows = append(t.rows, TextGridRow{})
		added = true
	}
	for len(t.rows[row].Cells) <= col {
		t.rows[row].Cells = append(t.rows[row].Cells, TextGridCell{})
		added = true
	}
	return added
}

func (t *TextGrid) parseRows(text string) []TextGridRow {
	lines := strings.Split(text, "\n")
	rows := make([]TextGridRow, len(lines))
	for i, line := range lines {
		cells := make([]TextGridCell, 0, len(line))
		for _, r := range line {
			cells = append(cells, TextGridCell{Rune: r})
			if r == '\t' {
				col := len(cells)
				next := nextTab(col-1, t.tabStops())
				for i := col; i < next; i++ {
					cells = append(cells, TextGridCell{Rune: ' '})
				}
			}
		}
		rows[i] = TextGridRow{Cells: cells}
	}

	return rows
}

// NewTextGrid creates a new empty TextGrid widget.
func NewTextGrid() *TextGrid {
	grid := &TextGrid{}
	grid.scroll = widget.ScrollNone
	grid.ExtendBaseWidget(grid)
	return grid
}

// NewTextGridFromString creates a new TextGrid widget with the specified string content.
func NewTextGridFromString(content string) *TextGrid {
	grid := NewTextGrid()
	grid.SetText(content)
	return grid
}

// nextTab finds the column of the next tab stop for the given column
func nextTab(column int, tabWidth int) int {
	tabStop, _ := math.Modf(float64(column+tabWidth) / float64(tabWidth))
	return tabWidth * int(tabStop)
}

type textGridRenderer struct {
	widget.BaseRenderer

	text   *textGridContent
	scroll *widget.Scroll
	shown  geo.Size // how large the content was at the last refresh
}

func (t *textGridRenderer) Layout(s geo.Size) {
	t.Objects()[0].Resize(s)
}

func (t *textGridRenderer) MinSize() geo.Size {
	if t.text.text.scroll == widget.ScrollNone {
		return t.text.MinSize()
	}

	return t.scroll.MinSize()
}

func (t *textGridRenderer) Refresh() {
	content := t.text
	turned := t.text.text.scroll != widget.ScrollNone && t.scroll.Direction() != t.text.text.scroll
	if turned {
		widget.StoreScrollDirection(t.scroll, t.text.text.scroll)
	}
	if t.text.text.scroll == widget.ScrollNone && t.scroll.Content() != nil {
		t.scroll.Hide()
		widget.StoreScrollContent(t.scroll, nil)
		content.Resize(t.text.Size())
		t.SetObjects([]core.CanvasObject{t.text})
	} else if (t.text.text.scroll != widget.ScrollNone) && t.scroll.Content() == nil {
		widget.StoreScrollContent(t.scroll, content)
		t.scroll.Show()

		t.scroll.Resize(t.text.Size())
		content.Resize(content.MinSize())
		t.SetObjects([]core.CanvasObject{t.scroll})
	}

	canvas.Refresh(t.text.text.super())
	t.text.Refresh()
	size := t.text.MinSize()
	if turned || t.text.text.scroll != widget.ScrollNone && size != t.shown {
		t.scroll.Refresh() // for its bars
	}
	t.shown = size
}

type textGridContent struct {
	BaseWidget
	text *TextGrid

	rows     int
	cellSize geo.Size

	visible []core.CanvasObject
}

func newTextGridContent(t *TextGrid) *textGridContent {
	grid := &textGridContent{text: t}
	grid.ExtendBaseWidget(grid)
	return grid
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *textGridContent) CreateRenderer() core.WidgetRenderer {
	r := &textGridContentRenderer{text: t}

	r.updateCellSize()
	t.text.scroller.SetOnScrolled(func(_ geo.Position) {
		r.addRowsIfRequired()
		r.Layout(t.Size())
	})
	return r
}

// lineNumberWidth is how many digits the line-number gutter holds. It counts
// the document's rows, not the blank rows a tall view adds below them: those
// have no number, and counting them made the gutter, and with it the grid's
// minimum width, change with the grid's height.
func (t *textGridContent) lineNumberWidth() int {
	return len(strconv.Itoa(len(t.text.rows) + 1))
}

// gutterCells is how many cells come before a row's text: with
// ShowLineNumbers, the right-aligned line number and its "|" separator.
func (t *textGridContent) gutterCells() int {
	if !t.text.showLineNumbers {
		return 0
	}
	return t.lineNumberWidth() + 1
}

// contentCells is how many cells the longest row needs: the gutter, its text,
// and the newline marker ShowWhitespace adds. A row never has fewer cells than
// this, so nothing it shows is cut off, and the grid's minimum width is this
// many cells wide, so a scroller can reach all of them (#1422).
func (t *textGridContent) contentCells() int {
	longest := 0
	for _, row := range t.text.rows {
		longest = max(longest, len(row.Cells))
	}
	n := t.gutterCells() + longest
	if t.text.showWhitespace {
		n++
	}
	return n
}

func (t *textGridContent) refreshCell(row, col int) {
	// Match the pooled widget by the document row it shows — the pool is
	// not positional: after scrolling, visible[0] can be the widget for
	// any document row (and the old positional lookup also skipped the
	// last visible row). A row not currently in the pool needs no cell
	// refresh.
	for _, o := range t.visible {
		if wid := o.(*textGridRow); wid.row == row {
			wid.refreshCell(col)
			return
		}
	}
}

type textGridContentRenderer struct {
	text     *textGridContent
	itemPool rowPool[*textGridRow]
}

func (t *textGridContentRenderer) updateGridSize(size geo.Size) {
	bufRows := len(t.text.text.rows)
	sizeRows := int(size.Height / t.text.cellSize.Height)

	if sizeRows > bufRows {
		t.text.rows = sizeRows
	} else {
		t.text.rows = bufRows
	}
	t.addRowsIfRequired()
}

func (t *textGridContentRenderer) Destroy() {
}

func (t *textGridContentRenderer) Layout(s geo.Size) {
	size := geo.NewSize(s.Width, t.text.cellSize.Height)
	t.updateGridSize(s)

	for _, o := range t.text.visible {
		o.Move(geo.NewPos(0, float32(o.(*textGridRow).row)*t.text.cellSize.Height))
		o.Resize(size)
	}
}

func (t *textGridContentRenderer) MinSize() geo.Size {
	return geo.NewSize(t.text.cellSize.Width*float32(t.text.contentCells()),
		t.text.cellSize.Height*float32(len(t.text.text.rows)))
}

func (t *textGridContentRenderer) Objects() []core.CanvasObject {
	return t.text.visible
}

func (t *textGridContentRenderer) Refresh() {
	// theme could change text size
	t.updateCellSize()
	t.Layout(t.text.Size().Max(t.text.text.Size())) // there may be rows it adds here

	for _, o := range t.text.visible {
		o.Refresh()
	}
}

func (t *textGridContentRenderer) addRowsIfRequired() {
	start := 0
	end := t.text.rows
	if t.text.text.scroll == widget.ScrollBoth || t.text.text.scroll == widget.ScrollVerticalOnly {
		off := t.text.text.scroller.Offset().Y
		start = int(math.Floor(float64(off / t.text.cellSize.Height)))

		off += t.text.text.Size().Height
		end = int(math.Ceil(float64(off / t.text.cellSize.Height)))
	}

	remain := t.text.visible[:0]
	for _, row := range t.text.visible {
		if row.(*textGridRow).row < start || row.(*textGridRow).row > end {
			t.itemPool.put(row.(*textGridRow), t.text)
			continue
		}

		remain = append(remain, row.(*textGridRow))
	}
	t.text.visible = remain

	var newItems []core.CanvasObject
	for i := start; i <= end; i++ {
		found := false
		for _, row := range t.text.visible {
			if i == row.(*textGridRow).row {
				found = true
				break
			}
		}

		if found {
			continue
		}

		newRow, ok := t.itemPool.get()
		if !ok {
			newRow = newTextGridRow(t.text, i)
		} else {
			newRow.setRow(i)
		}
		newItems = append(newItems, newRow)
	}

	if len(newItems) > 0 {
		t.text.visible = append(t.text.visible, newItems...)
	}
}

func (t *textGridContentRenderer) updateCellSize() {
	th := t.text.Theme()
	size := measureText(t.text, "M", th.Size(theme.SizeNameText), bellui.TextStyle{Monospace: true})

	// round it for seamless background
	size.Width = float32(math.Round(float64(size.Width)))
	size.Height = float32(math.Round(float64(size.Height)))

	t.text.cellSize = size
}

type textGridRow struct {
	BaseWidget
	text *textGridContent

	objects []core.CanvasObject
	row     int
	cols    int

	cachedFGColor  color.Color
	cachedTextSize float32
}

func newTextGridRow(t *textGridContent, row int) *textGridRow {
	newRow := &textGridRow{text: t, row: row}
	newRow.ExtendBaseWidget(newRow)

	return newRow
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *textGridRow) CreateRenderer() core.WidgetRenderer {
	render := &textGridRowRenderer{obj: t}

	render.Refresh() // populate
	return render
}

func (t *textGridRow) setRow(row int) {
	t.row = row
	t.Refresh()
}

func (t *textGridRow) appendTextCell(str rune) {
	th := t.text.text.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	text := canvas.NewText(string(str), th.Color(theme.ColorNameOnSurface, v))
	style := text.TextStyle()
	style.Monospace = true
	text.SetTextStyle(style)

	bg := canvas.NewRectangle(color.Transparent)

	ul := canvas.NewLine(color.Transparent)

	t.objects = append(t.objects, bg, text, ul)
}

func (t *textGridRow) refreshCell(col int) {
	// A pooled row widget can briefly point at a document row that no
	// longer exists: the buffer was cleared and repopulated within one
	// UI callback while scrolled, before any relayout re-assigned the
	// pool (observed as a crash in a console that clears between runs).
	// refreshCells already guards this; guard here too.
	if t.row < 0 || t.row >= len(t.text.text.rows) {
		return
	}

	// The text's first cell comes after the line-number gutter (#1422).
	pos := t.text.gutterCells() + col
	if pos*3+2 >= len(t.objects) {
		return
	}

	row := t.text.text.rows[t.row]

	if len(row.Cells) > col {
		t.setTextCell(pos, row.Cells[col], row.Style)
	}
}

// setTextCell draws one of the row's text cells at cell position x, showing a
// space or tab as its whitespace symbol when ShowWhitespace is on.
func (t *textGridRow) setTextCell(x int, r TextGridCell, rowStyle TextGridStyle) {
	if !t.text.text.showWhitespace || (r.Rune != ' ' && r.Rune != '\t') {
		t.setCellRune(r.Rune, x, r.Style, rowStyle) // regular char
		return
	}

	sym := textAreaSpaceSymbol
	if r.Rune == '\t' {
		sym = textAreaTabSymbol
	}
	if r.Style != nil && r.Style.BackgroundColor() != nil {
		whitespaceBG := &CustomTextGridStyle{
			FGColor: TextGridStyleWhitespace.TextColor(),
			BGColor: r.Style.BackgroundColor(),
		}
		t.setCellRune(sym, x, whitespaceBG, rowStyle) // whitespace char
		return
	}
	t.setCellRune(sym, x, TextGridStyleWhitespace, rowStyle) // whitespace char
}

func (t *textGridRow) setCellRune(str rune, pos int, style, rowStyle TextGridStyle) {
	if str == 0 {
		str = ' '
	}
	rect := t.objects[pos*3].(*canvas.Rectangle)
	text := t.objects[pos*3+1].(*canvas.Text)
	underline := t.objects[pos*3+2].(*canvas.Line)

	fg := t.cachedFGColor
	text.SetTextSize(t.cachedTextSize)

	var underlineStrokeWidth float32 = 1
	var underlineStrokeColor color.Color = color.Transparent
	textStyle := bellui.TextStyle{}
	if style != nil {
		textStyle = style.Style()
	} else if rowStyle != nil {
		textStyle = rowStyle.Style()
	}
	if textStyle.Bold {
		underlineStrokeWidth = 2
	}
	if textStyle.Underline {
		underlineStrokeColor = fg
	}
	textStyle.Monospace = true

	if style != nil && style.TextColor() != nil {
		fg = style.TextColor()
	} else if rowStyle != nil && rowStyle.TextColor() != nil {
		fg = rowStyle.TextColor()
	}

	newStr := string(str)
	if text.Text() != newStr || text.Color() != fg || textStyle != text.TextStyle() {
		text.SetText(newStr)
		text.SetColor(fg)
		text.SetTextStyle(textStyle)
		text.Refresh()
	}

	if underlineStrokeWidth != underline.StrokeWidth() || underlineStrokeColor != underline.StrokeColor() {
		underline.SetStrokeWidth(underlineStrokeWidth)
		underline.SetStrokeColor(underlineStrokeColor)
		underline.Refresh()
	}

	bg := color.Color(color.Transparent)
	if style != nil && style.BackgroundColor() != nil {
		bg = style.BackgroundColor()
	} else if rowStyle != nil && rowStyle.BackgroundColor() != nil {
		bg = rowStyle.BackgroundColor()
	}
	if rect.FillColor() != bg {
		rect.SetFillColor(bg)
		rect.Refresh()
	}
}

func (t *textGridRow) addCellsIfRequired() {
	cellCount := t.cols
	if len(t.objects) == cellCount*3 {
		return
	}
	for i := len(t.objects); i < cellCount*3; i += 3 {
		t.appendTextCell(' ')
	}
}

func (t *textGridRow) refreshCells() {
	x := 0
	if t.row >= len(t.text.text.rows) {
		for ; x < len(t.objects)/3; x++ {
			t.setCellRune(' ', x, TextGridStyleDefault, nil) // blank rows no longer needed
		}

		return // we can have more rows than content rows (filling space)
	}

	row := t.text.text.rows[t.row]
	rowStyle := row.Style
	i := 0
	if t.text.text.showLineNumbers {
		lineStr := []rune(strconv.Itoa(t.row + 1))
		pad := t.text.lineNumberWidth() - len(lineStr)
		for ; i < pad; i++ {
			t.setCellRune(' ', x, TextGridStyleWhitespace, rowStyle) // padding space
			x++
		}
		for c := 0; c < len(lineStr); c++ {
			t.setCellRune(lineStr[c], x, TextGridStyleDefault, rowStyle) // line numbers
			i++
			x++
		}

		t.setCellRune('|', x, TextGridStyleWhitespace, rowStyle) // last space
		i++
		x++
	}
	for _, r := range row.Cells {
		if i >= t.cols { // would be an overflow - bad
			continue
		}
		t.setTextCell(x, r, rowStyle)
		i++
		x++
	}
	if t.text.text.showWhitespace && i < t.cols && t.row < len(t.text.text.rows)-1 {
		t.setCellRune(textAreaNewLineSymbol, x, TextGridStyleWhitespace, rowStyle) // newline
		i++
		x++
	}
	for ; i < t.cols; i++ {
		t.setCellRune(' ', x, TextGridStyleDefault, rowStyle) // blanks
		x++
	}

	for ; x < len(t.objects)/3; x++ {
		t.setCellRune(' ', x, TextGridStyleDefault, nil) // trailing cells and blank lines
	}
}

// tabStops either returns the set tab width or if not set the returns the DefaultTabWidth
func (t *TextGrid) tabStops() int {
	if t.tabWidth <= 0 {
		return painter.DefaultTabWidth
	}
	return t.tabWidth
}

// updateGridSize sets how many cells the row has: as many as fit its width,
// or more when the longest row needs them. The gutter and the newline marker
// are part of what the longest row needs, never added on top of what fits:
// that pushed a row style's background past the grid's right edge (#1422).
//
// It reports whether there are cells that the row's Layout hasn't placed.
func (t *textGridRow) updateGridSize(size geo.Size) (added bool) {
	before := len(t.objects)
	t.cols = max(int(size.Width/t.text.cellSize.Width), t.text.contentCells())
	t.addCellsIfRequired()
	return len(t.objects) > before
}

type textGridRowRenderer struct {
	obj *textGridRow
}

func (t *textGridRowRenderer) Layout(size geo.Size) {
	t.obj.updateGridSize(size)

	cellPos := geo.NewPos(0, 0)
	off := 0
	for x := 0; x < t.obj.cols; x++ {
		// rect
		t.obj.objects[off].Resize(t.obj.text.cellSize)
		t.obj.objects[off].Move(cellPos)

		// text
		t.obj.objects[off+1].Move(cellPos)

		// underline
		t.obj.objects[off+2].Move(cellPos.Add(geo.Position{X: 0, Y: t.obj.text.cellSize.Height}))
		t.obj.objects[off+2].Resize(geo.Size{Width: t.obj.text.cellSize.Width})

		cellPos.X += t.obj.text.cellSize.Width
		off += 3
	}
}

func (t *textGridRowRenderer) MinSize() geo.Size {
	return geo.NewSize(t.obj.text.cellSize.Width*float32(t.obj.text.contentCells()), t.obj.text.cellSize.Height)
}

func (t *textGridRowRenderer) Refresh() {
	th := t.obj.text.text.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	t.obj.cachedFGColor = th.Color(theme.ColorNameOnSurface, v)
	t.obj.cachedTextSize = th.Size(theme.SizeNameText)
	TextGridStyleWhitespace = &CustomTextGridStyle{FGColor: th.Color(theme.ColorNameOnSurfaceVariant, v)}
	if size := t.obj.text.text.Size(); t.obj.updateGridSize(size) {
		t.Layout(size)
	}
	t.obj.refreshCells()
}

func (t *textGridRowRenderer) ApplyTheme() {
}

func (t *textGridRowRenderer) Objects() []core.CanvasObject {
	return t.obj.objects
}

func (t *textGridRowRenderer) Destroy() {
}
