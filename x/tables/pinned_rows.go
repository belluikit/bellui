package tables

import (
	"image/color"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2/pipeline"
	"github.com/belluikit/bellui/x/tables/v2/render"
)

// Rows that stay in view: those GridOptions.PinnedTopRows and PinnedBottomRows
// name (#1737) and the one being edited (#2288).
//
// Each has a place among the display rows as any other row has, so selection,
// the keyboard, editing and undo need nothing more. The pinned rows' places are
// the first and the last ones. When the scroll would take such a row out of the
// body, stuckRowsLayer draws it whole at the body's edge, and hit-testing finds
// it there.

// pinnedRows is how many records at the start and at the end of the data are
// pinned. A pivot table's rows are not the data's records, so it pins none.
func (g *DataGrid) pinnedRows() (top, bottom int) {
	if g.pivotTransform != nil {
		return 0, 0
	}
	return clampPins(g.options.PinnedTopRows, g.options.PinnedBottomRows, g.pipe.Source().Length())
}

// clampPins fits the two counts into n records, those at the start first.
func clampPins(top, bottom, n int) (int, int) {
	top = min(max(top, 0), n)
	return top, min(max(bottom, 0), n-top)
}

// unpinned leaves the pinned records out, before the rows are filtered, sorted,
// grouped and paged; pinned puts them around what those made.
type (
	unpinned struct{ top, bottom int }
	pinned   struct{ top, bottom int }
)

var _, _ pipeline.Transform = unpinned{}, pinned{}

func (p unpinned) Apply(rows []int, source pipeline.DataSource) []int {
	top, bottom := clampPins(p.top, p.bottom, source.Length())
	return rows[top : len(rows)-bottom]
}

func (p pinned) Apply(rows []int, source pipeline.DataSource) []int {
	n := source.Length()
	top, bottom := clampPins(p.top, p.bottom, n)
	out := make([]int, 0, top+len(rows)+bottom)
	for src := range top {
		out = append(out, src)
	}
	out = append(out, rows...)
	for src := n - bottom; src < n; src++ {
		out = append(out, src)
	}
	return out
}

// rowPinned reports whether display row row is one of the pinned ones.
func (g *DataGrid) rowPinned(row int) bool {
	top, bottom := g.pinnedRows()
	return row >= 0 && row < top || row >= g.RowCount()-bottom && row < g.RowCount()
}

// rowMovable reports whether the user may move display row row now: a pinned
// row's place is in the data.
func (g *DataGrid) rowMovable(row int) bool {
	return g.rowsReorderable() && !g.rowPinned(row)
}

// pinnedInView is how many of the pinned rows, from the top and from the bottom,
// fit in a body of height room with one row more, and the height they take. Those
// that don't fit scroll with the others.
func (g *DataGrid) pinnedInView(room float32) (top, bottom int, above, below float32) {
	nTop, nBottom := g.pinnedRows()
	if nTop+nBottom == 0 {
		return 0, 0, 0, 0
	}
	room -= g.rowHeight()
	n, pad := g.RowCount(), g.cellPadding()
	fits := func(row int) (h float32, ok bool) {
		_, h = g.viewport.RowY(row)
		h += pad - g.DetailBandHeight(row)
		room -= h
		return h, room >= 0
	}
	for ; top < nTop; top++ {
		h, ok := fits(top)
		if !ok {
			break // and none at the bottom fits either
		}
		above += h
	}
	for ; bottom < nBottom; bottom++ {
		h, ok := fits(n - 1 - bottom)
		if !ok {
			break
		}
		below += h
	}
	if bottom > 0 {
		// The content goes on a little under its last row. The pinned rows leave
		// as much, so that the end of the scroll doesn't move them.
		y, h := g.viewport.RowY(n - 1)
		below += g.viewport.ContentSize().Height - y - h
	}
	return top, bottom, above, below
}

// bodyRoom is the height of the body above the horizontal scroll bar.
func (g *DataGrid) bodyRoom() float32 {
	size := g.scrollContent.Scroll().Size()
	_, bar := g.scrollBarInsets(size)
	return size.Height - bar
}

// stuckRow is a row drawn at an edge of the body. y is where, from the body's
// top, and h the height of its cells.
type stuckRow struct {
	row   int
	y, h  float32
	atTop bool // else at the bottom
}

// stuckRows lists the rows drawn at an edge of the body now: the pinned rows and
// the edited one, as far as their own places are out of view or covered.
func (g *DataGrid) stuckRows() []stuckRow {
	edited := -1
	if g.editingCell != nil && !g.rowPinned(g.editingCell.Row) {
		edited = g.editingCell.Row
	}
	nTop, nBottom := g.pinnedRows()
	if nTop+nBottom == 0 && edited < 0 {
		return nil
	}
	room := g.bodyRoom()
	if room <= 0 {
		return nil
	}

	var rows []stuckRow
	pad, n := g.cellPadding(), g.RowCount()
	// stick puts row between top and bottom, where it isn't already.
	stick := func(row int, top, bottom float32) (h float32) {
		y, h := g.viewport.RowY(row)
		y -= g.offset.Y
		h -= g.DetailBandHeight(row)
		if y < top {
			rows = append(rows, stuckRow{row, top, h, true})
		} else if y+h > bottom {
			rows = append(rows, stuckRow{row, max(top, bottom-h), h, false})
		}
		return h + pad
	}
	nTop, nBottom, above, below := g.pinnedInView(room)
	var top float32
	for row := range nTop {
		top += stick(row, top, room)
	}
	// From the innermost one, as the pinned rows end where they do at the end
	// of the scroll.
	bottom := room - below
	for row := n - nBottom; row < n; row++ {
		_, h := g.viewport.RowY(row)
		h -= g.DetailBandHeight(row)
		bottom += pad + h
		stick(row, 0, bottom)
	}
	if edited >= 0 && edited < n {
		stick(edited, above, room-below)
	}
	return rows
}

// stuckEdges is where the rows at the top of the body end and those at its bottom
// begin; room is its height.
func stuckEdges(rows []stuckRow, room float32) (above, below float32) {
	below = room
	for _, s := range rows {
		if s.atTop {
			above = max(above, s.y+s.h)
		} else {
			below = min(below, s.y)
		}
	}
	return above, below
}

// drawnRowY is where display row row is drawn, from the body's top, and its
// whole height: at its own place in the scrolled rows, or at an edge.
func (g *DataGrid) drawnRowY(row int) (y, h float32) {
	y, h = g.viewport.RowY(row)
	for _, s := range g.stuckRows() {
		if s.row == row {
			return s.y, h
		}
	}
	return y - g.offset.Y, h
}

// rowDrawnAt is the display row drawn at height y in the grid, or -1, and how
// far below that row's top y is.
func (g *DataGrid) rowDrawnAt(y float32) (row int, into float32) {
	y -= g.bodyTop()
	if y < 0 {
		return -1, 0
	}
	stuck := g.stuckRows()
	if above, below := stuckEdges(stuck, g.bodyRoom()); y < above || y >= below {
		// As among the other rows, the gap under a row is its own.
		row = -1
		for _, s := range stuck {
			if y >= s.y && (row < 0 || y-s.y < into) {
				row, into = s.row, y-s.y
			}
		}
		if row >= 0 {
			return row, into
		}
	}
	y += g.offset.Y
	if row = g.viewport.RowAtY(y); row >= 0 {
		ry, _ := g.viewport.RowY(row)
		into = y - ry
	}
	return row, into
}

// stuckRowsLayer draws the rows stuckRows lists over the body, and a line
// between them and the rows that scroll.
type stuckRowsLayer struct {
	widget.BaseWidget
	grid *DataGrid
}

// newRowStuckLayer makes the copy of one row that stuckRowsLayer draws.
func newRowStuckLayer(g *DataGrid) *rowSwipeLayer {
	l := newRowSwipeLayer(g)
	l.sticking = true
	l.cover.Hide()
	return l
}

func newStuckRowsLayer(g *DataGrid) *stuckRowsLayer {
	l := &stuckRowsLayer{grid: g}
	l.ExtendBaseWidget(l)
	return l
}

func (l *stuckRowsLayer) CreateRenderer() core.WidgetRenderer {
	l.ExtendBaseWidget(l)
	return &stuckRowsRenderer{
		layer:      l,
		topLine:    canvas.NewRectangle(color.Transparent),
		bottomLine: canvas.NewRectangle(color.Transparent),
		topBack:    canvas.NewRectangle(color.Transparent),
		bottomBack: canvas.NewRectangle(color.Transparent),
	}
}

type stuckRowsRenderer struct {
	layer               *stuckRowsLayer
	copies              []*rowSwipeLayer // one for each row, kept for the next
	topLine, bottomLine *canvas.Rectangle
	topBack, bottomBack *canvas.Rectangle // hide what scrolls between the rows
	objects             []core.CanvasObject
}

func (r *stuckRowsRenderer) Layout(geo.Size)              { r.Refresh() }
func (r *stuckRowsRenderer) MinSize() geo.Size            { return geo.Size{} }
func (r *stuckRowsRenderer) Objects() []core.CanvasObject { return r.objects }
func (r *stuckRowsRenderer) Destroy()                     {}

func (r *stuckRowsRenderer) Refresh() {
	g := r.layer.grid
	size := r.layer.Size()
	rows := g.stuckRows()
	for len(r.copies) < len(rows) {
		r.copies = append(r.copies, newRowStuckLayer(g))
	}
	objects := make([]core.CanvasObject, 0, len(rows)+4)
	room := g.bodyRoom()
	above, below := stuckEdges(rows, room)
	for i, s := range rows {
		c := r.copies[i]
		c.stuck = s
		c.Resize(size)
		c.Show()
		c.Refresh()
		objects = append(objects, c)
	}

	barRight, _ := g.scrollBarInsets(g.scrollContent.Scroll().Size())
	x := float32(0)
	if g.rtl {
		x = barRight
	}
	line := func(l *canvas.Rectangle, y float32, show bool) {
		if !show || g.options.HideSeparators {
			l.Hide()
			return
		}
		l.SetFillColor(render.ResolveThemeColors().Separator)
		l.Move(geo.NewPos(x, y))
		l.Resize(geo.NewSize(size.Width-barRight, 1))
		l.Show()
		objects = append(objects, l)
	}
	back := func(b *canvas.Rectangle, y0, y1 float32) {
		if y1 <= y0 {
			return
		}
		b.SetFillColor(render.ResolveThemeColors().Background)
		b.Move(geo.NewPos(x, y0))
		b.Resize(geo.NewSize(size.Width-barRight, y1-y0))
		objects = append([]core.CanvasObject{b}, objects...)
	}
	back(r.topBack, 0, above)
	back(r.bottomBack, below, room)
	line(r.topLine, above-1, above > 0)
	line(r.bottomLine, below, below < room)
	r.objects = objects
}
