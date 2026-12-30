package tables

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/x/tables/v2/cell"
)

// ColumnAlign is where a column places its text, in its cells and its header
// (#1670). The zero value keeps the column type's own: numbers at the end,
// the rest at the start, and every header at the start.
type ColumnAlign int

const (
	// AlignAuto is the column type's own alignment.
	AlignAuto ColumnAlign = iota
	// AlignStart puts the text at the column's start (the left, or the right
	// in a right-to-left language).
	AlignStart
	// AlignCenter centres the text in the column.
	AlignCenter
	// AlignEnd puts the text at the column's end.
	AlignEnd
)

// textAlign is a's text alignment, and false for AlignAuto.
func (a ColumnAlign) textAlign() (bellui.TextAlign, bool) {
	switch a {
	case AlignStart:
		return bellui.TextAlignLeading, true
	case AlignCenter:
		return bellui.TextAlignCenter, true
	case AlignEnd:
		return bellui.TextAlignTrailing, true
	}
	return bellui.TextAlignLeading, false
}

// alignRenderer places the text of a built-in renderer's cells at align: the
// text, number and date renderers draw a canvas.Text and set its alignment as
// they update it, so the alignment is set again after. A screen reader reads
// the value as the renderer it wraps gives it.
func alignRenderer(r cell.RendererFactory, align bellui.TextAlign) cell.RendererFactory {
	a := alignedRenderer{RendererFactory: r, align: align}
	if t, ok := r.(cell.AccessibleValueTexter); ok {
		return alignedTexter{alignedRenderer: a, texter: t}
	}
	return a
}

type alignedRenderer struct {
	cell.RendererFactory
	align bellui.TextAlign
}

func (r alignedRenderer) CreateCell() core.CanvasObject {
	obj := r.RendererFactory.CreateCell()
	if t, ok := obj.(*canvas.Text); ok {
		t.SetAlignment(r.align)
	}
	return obj
}

func (r alignedRenderer) UpdateCell(obj core.CanvasObject, params cell.Params) {
	r.RendererFactory.UpdateCell(obj, params)
	if t, ok := obj.(*canvas.Text); ok && t.Alignment() != r.align {
		t.SetAlignment(r.align)
		t.Refresh()
	}
}

type alignedTexter struct {
	alignedRenderer
	texter cell.AccessibleValueTexter
}

func (r alignedTexter) TextForValue(v any) string { return r.texter.TextForValue(v) }

// ColumnHeaderAlign is where the header of the column at display index col
// places its title: the column's Align, or the start for AlignAuto (#1670).
func (g *DataGrid) ColumnHeaderAlign(col int) bellui.TextAlign {
	rc := g.visibleCol(col)
	if rc == nil {
		return bellui.TextAlignLeading
	}
	a, _ := rc.def.Align.textAlign()
	return a
}
