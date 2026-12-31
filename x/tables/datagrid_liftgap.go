package tables

import (
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
)

// Where a moved row will land (#1593, owner, 2026-11-29). While a row is
// lifted, the rows make room for it: the bands draw the order the drop would
// give, the rows between its old and new place shifted by one, and the slot
// it will land in empty (a gap). A line between two rows used to show it,
// and the lifted copy, which hangs from where the finger took the row, often
// covered the line.
//
// The gap follows the copy's leading edge, not the finger (liftInsertion):
// below where the row started, the copy's bottom edge passing a row's middle
// moves that row up; above, its top edge moves the row above down.
//
// The bands ask the grid about each display row (its cells, selection,
// focus, detail, accessible text); while a row is lifted the grid answers
// for the row shown in that place (shownRow). The lifted copy reads its own
// row through rawRowAccess, which turns the mapping off.
//
// Row heights may vary (Options.RowHeightFunc, or an expanded detail row):
// the bands' heights are built in the shown order too (buildRowHeights), the
// gap takes the lifted row's own height, and the copy is drawn at that height
// from the rows' own geometry, kept when the row lifted (liftVP, #1596).

// liftGap reports whether the bands draw a lifted row's gap now.
func (g *DataGrid) liftGap() bool {
	return g.lift.active && g.dragRow >= 0 && g.liftRaw == 0
}

// liftShown maps display row visual, as the bands draw it, to the display row
// whose data it shows, and reports whether it is the empty slot the lifted
// row will land in. Without a gap every row shows itself.
func (g *DataGrid) liftShown(visual int) (row int, gap bool) {
	if !g.liftGap() {
		return visual, false
	}
	from, to := g.dragRow, g.liftTarget()
	switch {
	case visual == to:
		return from, true
	case from < to && visual >= from && visual < to:
		return visual + 1, false
	case to < from && visual > to && visual <= from:
		return visual - 1, false
	}
	return visual, false
}

// shownRow is the display row whose data visual row shows (liftShown).
func (g *DataGrid) shownRow(visual int) int {
	row, _ := g.liftShown(visual)
	return row
}

// RowIsGap reports whether display row row is the empty slot a lifted row
// will land in, or the place of a row drawn at an edge: the bands draw its
// background alone (render.RowGapper).
func (g *DataGrid) RowIsGap(row int) bool {
	if _, gap := g.liftShown(row); gap {
		return true
	}
	// A row drawn at an edge isn't drawn at its own place too, where assistive
	// technology would find it twice. Its detail stays there, though.
	if g.DetailBandHeight(row) > 0 {
		return false
	}
	for _, s := range g.stuckRows() {
		if s.row == row {
			return true
		}
	}
	return false
}

// rawRowAccess is the grid as the lifted copy reads it: each row as itself,
// not as the bands draw it while that row is lifted. Every row-indexed method
// a cell renderer or cell host calls turns the mapping off for its call.
type rawRowAccess struct {
	*DataGrid
}

func (a rawRowAccess) raw() func() {
	a.liftRaw++
	return func() { a.liftRaw-- }
}

func (a rawRowAccess) UpdateCell(row, col int, obj core.CanvasObject) {
	defer a.raw()()
	a.DataGrid.UpdateCell(row, col, obj)
}

func (a rawRowAccess) PinnedUpdateCell(row, displayCol int, obj core.CanvasObject) {
	defer a.raw()()
	a.DataGrid.PinnedUpdateCell(row, displayCol, obj)
}

func (a rawRowAccess) IsSelected(row, col int) bool {
	defer a.raw()()
	return a.DataGrid.IsSelected(row, col)
}

func (a rawRowAccess) IsFocused(row, col int) bool {
	defer a.raw()()
	return a.DataGrid.IsFocused(row, col)
}

func (a rawRowAccess) SelectCell(row, col int) {
	defer a.raw()()
	a.DataGrid.SelectCell(row, col)
}

func (a rawRowAccess) AccessibleCellText(row, col int) string {
	defer a.raw()()
	return a.DataGrid.AccessibleCellText(row, col)
}

func (a rawRowAccess) AccessibleCellIdentity(row, col int) any {
	defer a.raw()()
	return a.DataGrid.AccessibleCellIdentity(row, col)
}

func (a rawRowAccess) IsHovered(row, col int) bool {
	defer a.raw()()
	return a.DataGrid.IsHovered(row, col)
}

func (a rawRowAccess) ColSpanAt(row, col int) int {
	defer a.raw()()
	return a.DataGrid.ColSpanAt(row, col)
}

func (a rawRowAccess) IsMasterRow(row int) bool {
	defer a.raw()()
	return a.DataGrid.IsMasterRow(row)
}

func (a rawRowAccess) DetailBandHeight(row int) float32 {
	defer a.raw()()
	return a.DataGrid.DetailBandHeight(row)
}

func (a rawRowAccess) DetailContent(row int) core.CanvasObject {
	defer a.raw()()
	return a.DataGrid.DetailContent(row)
}

func (a rawRowAccess) ToggleDetail(row int) {
	defer a.raw()()
	a.DataGrid.ToggleDetail(row)
}

func (a rawRowAccess) ToggleRowSelected(row int) {
	defer a.raw()()
	a.DataGrid.ToggleRowSelected(row)
}

func (a rawRowAccess) CellToolTipText(row, col int) string {
	defer a.raw()()
	return a.DataGrid.CellToolTipText(row, col)
}

func (a rawRowAccess) AccessibleRowActions(row int) []core.AccessibleAction {
	defer a.raw()()
	return a.DataGrid.AccessibleRowActions(row)
}

func (a rawRowAccess) PerformAccessibleRowAction(row int, name string) {
	defer a.raw()()
	a.DataGrid.PerformAccessibleRowAction(row, name)
}

func (a rawRowAccess) RowIsGap(int) bool { return false }

// liftInsertion is the display row the lifted row goes before (lift.insert),
// from its copy's leading edge (owner, 2026-11-29). Below where it came from,
// the copy's bottom edge decides: each row below the slot it takes whose
// middle that edge has passed moves up to make room. Above, its top edge
// does the same with the rows above. The row compared is always the first
// one past the slot, which is drawn where it was before the lift, so it is
// measured in the rows' own geometry (liftVP), whatever heights the rows
// shifted for the gap have (#1596).
func (g *DataGrid) liftInsertion() int {
	l := &g.lift
	from, n := g.dragRow, g.RowCount()
	if from < 0 || n == 0 {
		return 0
	}
	fromY, fromH := g.liftVP.RowY(from)
	cellH := fromH - g.liftBand(from)
	top := l.pointerY - l.grab + g.offset.Y // the copy, in the body's content
	bottom := top + cellH
	pinTop, pinBottom := g.pinnedRows() // their places are not for others
	mid := func(r int) float32 {
		y, h := g.liftVP.RowY(r)
		return y + (h-g.liftBand(r))/2
	}
	if top >= fromY {
		to := from
		for to+1 < n-pinBottom && bottom > mid(to+1) {
			to++
		}
		if to == from {
			return from
		}
		return to + 1 // before the row after the slot it takes
	}
	to := from
	for to-1 >= pinTop && top < mid(to-1) {
		to--
	}
	return to
}

// liftBand is row's detail band height in the rows' own order, not as the
// bands draw them during a lift.
func (g *DataGrid) liftBand(row int) float32 {
	return g.detailBand(row)
}

// landedTint is how long a moved row stays tinted at its new place after the
// drop, so the eye finds where it went (#1593).
const landedTint = 1200 * time.Millisecond

// afterLandedTint runs f on the main goroutine once landedTint has passed;
// tests replace it.
var afterLandedTint = func(f func()) {
	time.AfterFunc(landedTint, func() { bellui.Do(f) })
}

// tintLanded tints display row row, where a moved row just landed, for
// landedTint.
func (g *DataGrid) tintLanded(row int) {
	g.landedGen++
	gen := g.landedGen
	g.landed = row
	g.layoutRowTint(g.Size().Width)
	afterLandedTint(func() {
		if g.landedGen == gen {
			g.landed = -1
			g.layoutRowTint(g.Size().Width)
		}
	})
}
