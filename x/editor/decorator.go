package editor

import (
	"image/color"
	"maps"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// RowDecorator provides visual decorations for individual text rows.
// Decorators render behind or over the text content and span the full
// editor width (including the gutter area).
//
// Multiple decorators can be stacked; the editor renders them in order.
//
// A disabled [Editor] leaves what a RowDecorator or [SpanDecorator] of the
// app's draws as the app drew it, and dims only the decorations it adds itself
// (find matches, diagnostics, links, the hover outline, redaction bars).
type RowDecorator interface {
	// Decorate returns canvas objects to render for the given line.
	// line is 1-based. pos is the top-left corner of the row area and
	// size is (full editor width, row height).
	// Return nil to skip decoration for this line.
	Decorate(line int, pos geo.Position, size geo.Size) []core.CanvasObject
}

// CurrentLineDecorator highlights a single row with a background color,
// typically used to indicate the current execution line in a debugger.
type CurrentLineDecorator struct {
	decoratorOwner
	row   int         // from 1; 0 for none
	color color.Color // nil = the default
}

// NewCurrentLineDecorator creates a decorator that highlights the given
// line (1-based). Pass 0 to start with no highlight.
func NewCurrentLineDecorator(row int) *CurrentLineDecorator {
	return &CurrentLineDecorator{row: row}
}

// Row returns the highlighted line, counted from 1, or 0 for none.
func (d *CurrentLineDecorator) Row() int { return d.row }

// SetRow sets the highlighted line, counted from 1. 0 highlights none.
func (d *CurrentLineDecorator) SetRow(row int) {
	if d.row == row {
		return
	}
	d.row = row
	d.redraw()
}

// Color returns the color behind the line, or nil for the default, a translucent
// yellow.
func (d *CurrentLineDecorator) Color() color.Color { return d.color }

// SetColor sets the color behind the line. With nil it is a translucent yellow.
func (d *CurrentLineDecorator) SetColor(c color.Color) {
	if same(d.color, c) {
		return
	}
	d.color = c
	d.redraw()
}

// Decorate implements [RowDecorator]. line is 1-based.
func (d *CurrentLineDecorator) Decorate(line int, pos geo.Position, size geo.Size) []core.CanvasObject {
	if line != d.row {
		return nil
	}
	c := d.color
	if c == nil {
		c = color.NRGBA{R: 255, G: 255, B: 100, A: 40}
	}
	bg := canvas.NewRectangle(c)
	bg.Move(pos)
	bg.Resize(size)
	return []core.CanvasObject{bg}
}

// SearchHighlightDecorator highlights rows that contain search matches.
type SearchHighlightDecorator struct {
	decoratorOwner
	rows  map[int]bool // by 1-based line number
	color color.Color  // nil = the default
}

// NewSearchHighlightDecorator creates a decorator for search result rows.
func NewSearchHighlightDecorator() *SearchHighlightDecorator {
	return &SearchHighlightDecorator{}
}

// Rows returns the 1-based numbers of the highlighted lines.
func (d *SearchHighlightDecorator) Rows() map[int]bool { return maps.Clone(d.rows) }

// SetRows sets the 1-based numbers of the highlighted lines.
func (d *SearchHighlightDecorator) SetRows(rows map[int]bool) {
	if maps.Equal(d.rows, rows) {
		return
	}
	d.rows = maps.Clone(rows)
	d.redraw()
}

// Color returns the color behind the lines, or nil for the default, a translucent
// orange.
func (d *SearchHighlightDecorator) Color() color.Color { return d.color }

// SetColor sets the color behind the lines. With nil it is a translucent orange.
func (d *SearchHighlightDecorator) SetColor(c color.Color) {
	if same(d.color, c) {
		return
	}
	d.color = c
	d.redraw()
}

// Decorate implements [RowDecorator]. line is 1-based.
func (d *SearchHighlightDecorator) Decorate(line int, pos geo.Position, size geo.Size) []core.CanvasObject {
	if !d.rows[line] {
		return nil
	}
	c := d.color
	if c == nil {
		c = color.NRGBA{R: 255, G: 180, B: 50, A: 30}
	}
	bg := canvas.NewRectangle(c)
	bg.Move(pos)
	bg.Resize(size)
	return []core.CanvasObject{bg}
}
