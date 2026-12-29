package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Rows is a copy of the content, its cells included. For the number of rows, or for
// one of them, [TextGrid.RowCount] and [TextGrid.Row] copy less.
//
// Since: 2.0
func (t *TextGrid) Rows() []TextGridRow {
	own.Check()
	return cloneTextGridRows(t.rows)
}

// SetRows sets the content. It keeps a copy, and does nothing when the content is
// the same. Tab characters are not padded with spaces, as [TextGrid.SetText] does.
//
// Since: 2.0
func (t *TextGrid) SetRows(rows []TextGridRow) {
	own.Check()
	if slices.EqualFunc(t.rows, rows, sameTextGridRow) {
		return
	}
	t.rows = cloneTextGridRows(rows)
	t.stateChanged(tree.Layout)
}

// RowCount is the number of rows.
//
// Since: 2.0
func (t *TextGrid) RowCount() int {
	own.Check()
	return len(t.rows)
}

// ShowLineNumbers is whether each row starts with its number.
//
// Since: 2.0
func (t *TextGrid) ShowLineNumbers() bool {
	own.Check()
	return t.showLineNumbers
}

// SetShowLineNumbers sets whether each row starts with its number.
//
// Since: 2.0
func (t *TextGrid) SetShowLineNumbers(show bool) {
	own.Check()
	if t.showLineNumbers == show {
		return
	}
	t.showLineNumbers = show
	t.stateChanged(tree.Layout)
}

// ShowWhitespace is whether spaces, tabs and line ends are shown as symbols.
//
// Since: 2.0
func (t *TextGrid) ShowWhitespace() bool {
	own.Check()
	return t.showWhitespace
}

// SetShowWhitespace sets whether spaces, tabs and line ends are shown as symbols.
//
// Since: 2.0
func (t *TextGrid) SetShowWhitespace(show bool) {
	own.Check()
	if t.showWhitespace == show {
		return
	}
	t.showWhitespace = show
	t.stateChanged(tree.Layout)
}

// TabWidth is how many cells apart the tab stops are, or 0 for the default.
//
// Since: 2.0
func (t *TextGrid) TabWidth() int {
	own.Check()
	return t.tabWidth
}

// SetTabWidth sets how many cells apart the tab stops are. 0 is the default. The
// tabs in the content move to the new stops, and [TextGrid.Text] stays the same.
//
// Since: 2.0
func (t *TextGrid) SetTabWidth(width int) {
	own.Check()
	before := t.tabStops()
	t.tabWidth = width
	after := t.tabStops()
	if before == after {
		return
	}
	for i, row := range t.rows {
		if slices.ContainsFunc(row.Cells, isTabCell) {
			t.rows[i].Cells = moveTabs(row.Cells, before, after)
		}
	}
	t.stateChanged(tree.Layout)
}

func isTabCell(c TextGridCell) bool { return c.Rune == '\t' }

// moveTabs pads the tabs in cells up to stops that are after cells apart, in place
// of before.
func moveTabs(cells []TextGridCell, before, after int) []TextGridCell {
	moved := make([]TextGridCell, 0, len(cells))
	for col := 0; col < len(cells); col++ {
		cell := cells[col]
		moved = append(moved, cell)
		if !isTabCell(cell) {
			continue
		}
		for stop := nextTab(col, before); col+1 < stop && col+1 < len(cells) && cells[col+1].Rune == ' '; {
			col++
		}
		for stop := nextTab(len(moved)-1, after); len(moved) < stop; {
			moved = append(moved, TextGridCell{Rune: ' ', Style: cell.Style})
		}
	}
	return moved
}

// Scroll is the directions the grid scrolls in by itself.
//
// Since: 2.0
func (t *TextGrid) Scroll() bellui.ScrollDirection {
	own.Check()
	return t.scroll
}

// SetScroll sets the directions the grid scrolls in by itself. With
// [bellui.ScrollNone], as NewTextGrid makes it, the grid is as large as its content.
//
// Since: 2.0
func (t *TextGrid) SetScroll(scroll bellui.ScrollDirection) {
	own.Check()
	if t.scroll == scroll {
		return
	}
	t.scroll = scroll
	t.stateChanged(tree.Layout)
}

// measured returns the grid's content with the size of a cell known, also when the
// grid isn't drawn yet or has changed since.
func (t *TextGrid) measured() *textGridContent {
	t.Size() // a change not drawn yet
	if t.content == nil {
		t.ExtendBaseWidget(t)
		cache.Renderer(t.super())
	}
	if t.content.cellSize.IsZero() {
		cache.Renderer(t.content)
	}
	return t.content
}

func cloneTextGridRows(rows []TextGridRow) []TextGridRow {
	copied := slices.Clone(rows)
	for i, row := range copied {
		copied[i].Cells = slices.Clone(row.Cells)
	}
	return copied
}

func sameTextGridRow(a, b TextGridRow) bool {
	return same.Value(a.Style, b.Style) && slices.EqualFunc(a.Cells, b.Cells, func(a, b TextGridCell) bool {
		return a.Rune == b.Rune && same.Value(a.Style, b.Style)
	})
}
