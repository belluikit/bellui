package tables

import (
	"image/color"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2/cell"
)

// Touch reordering (#1512, owner decision 1): a drag that starts on a
// ColumnDef.RowDragHandle column's grip moves its row at once, and a row held
// still and then dragged moves from anywhere. A plain vertical swipe can't be
// the gesture, because it scrolls the grid.
//
// A grip is a widget in the body's cells. On a phone the body's Scroll is a
// Draggable too, and a drag goes to the innermost Draggable that claims it,
// so the grip, inside the Scroll, gets its drag first. The mouse drags it the
// same way.
//
// A hold goes through LongPressed: the touch handler fires it while the finger
// is still down, and then gives the drag that follows to the topmost Draggable
// under the finger without asking ClaimsDrag. The held row's cover
// (liftCover) is that Draggable, and its first move decides what the hold
// does (datagrid_rowhold.go, #1590): up or down lifts the row and moves it. A
// hold released without a drag ends in TappedSecondary, as before, which
// opens the context menu: the iOS rule.

// hasRowDragHandle reports whether a visible column is the rows' drag handle.
func (g *DataGrid) hasRowDragHandle() bool {
	for _, rc := range g.resolvedCols {
		if rc.def.RowDragHandle && !rc.def.Hidden {
			return true
		}
	}
	return false
}

// rowHandleRenderer makes a handle column's cells.
type rowHandleRenderer struct{ grid *DataGrid }

var _ cell.RendererFactory = (*rowHandleRenderer)(nil)

func (r *rowHandleRenderer) CreateCell() core.CanvasObject {
	h := &rowHandle{grid: r.grid, row: -1}
	h.icon = widget.NewIcon(theme.MenuIcon())
	h.ExtendBaseWidget(h)
	return h
}

func (r *rowHandleRenderer) UpdateCell(obj core.CanvasObject, p cell.Params) {
	h, ok := obj.(*rowHandle)
	if !ok {
		return
	}
	h.row = p.RowIndex
	res := theme.MenuIcon()
	if !r.grid.rowMovable(p.RowIndex) {
		res = theme.NewDisabledResource(res)
	}
	h.icon.SetResource(res)
}

// greyGripAt is the display row whose grip is at pos and moves nothing now, or -1.
func (g *DataGrid) greyGripAt(pos geo.Position) int {
	if row := g.cellAtPosition(pos).Row; g.onRowDragHandle(pos) && !g.rowMovable(row) {
		return row
	}
	return -1
}

// reorderOffReason is the hint row's grey grip gives when it is touched or
// clicked (owner, 2026-11-28): why the grid has turned row moving off, and
// how to turn it back on. It is "" while rows can move, and when the app
// turned it off itself (RowDragEnabled unset, or the grid disabled), which
// the app explains if it wants to.
func (g *DataGrid) reorderOffReason(row int) string {
	switch {
	case !g.options.RowDragEnabled || g.disabled:
		return ""
	case g.rowPinned(row):
		return "Pinned rows can't be reordered"
	case len(g.sortModel) > 0:
		return "Clear the sort to reorder rows"
	case g.groupTransform != nil:
		return "Remove the grouping to reorder rows"
	case g.pivotTransform != nil:
		return "Turn off the pivot to reorder rows"
	case g.treeTransform != nil:
		return "Rows in a tree can't be reordered"
	}
	return ""
}

// showReorderHint shows reorderOffReason as a toast, one at a time: a second
// touch replaces the first rather than stacking another. A toast is a status
// message, so screen readers announce it.
func (g *DataGrid) showReorderHint(row int) {
	msg := g.reorderOffReason(row)
	if msg == "" {
		return
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(g)
	if c == nil {
		return
	}
	// One hint at a time, and the same one left up while it shows: a press
	// asked twice (the press and its click, or a held mouse's long-press),
	// and replacing the toast each time made it blink out and back (seen on
	// a Mac). A different message, or one after the last has gone, replaces
	// it.
	if g.reorderHint != nil {
		if g.reorderHint.Text() == msg && time.Since(g.reorderHintAt) < hintShowing(g.reorderHint) {
			return
		}
		g.reorderHint.Dismiss()
	}
	g.reorderHint = widget.ShowToast(msg, c)
	g.reorderHintAt = time.Now()
}

// hintShowing is how long after it appears a toast is still showing: its
// duration, the toolkit's default of 3s when unset. Replacing it any earlier
// put a second toast up before the first one's timer took it down, and the
// two overlapped (seen on a Mac).
func hintShowing(t *widget.Toast) time.Duration {
	if t.Duration() > 0 {
		return t.Duration()
	}
	return 3 * time.Second
}

// onRowDragHandle reports whether pos, in the grid's coordinates, is in a
// handle column's cell.
func (g *DataGrid) onRowDragHandle(pos geo.Position) bool {
	id := g.cellAtPosition(pos)
	if id.Row < 0 || id.Col < 0 {
		return false
	}
	rc := g.visibleCol(id.Col)
	return rc != nil && rc.def.RowDragHandle
}

// rowHandle is a grip in a handle column's cell. Dragging it moves its row.
type rowHandle struct {
	widget.BaseWidget
	grid *DataGrid
	icon *widget.Icon
	row  int // the display row it is in, -1 before its first update
}

var (
	_ event.Draggable   = (*rowHandle)(nil)
	_ event.DragClaimer = (*rowHandle)(nil)
)

// A grip is deliberately not Tappable (or Mouseable). The desktop driver
// gives a mouse press to the innermost object that is either, and a
// Tappable grip took the press from the grid: its MouseDown never ran, so a
// grip drag did not focus the grid and Escape could not put the row back
// (#1512). The grid's Tapped gives a grey grip's hint instead.

func (h *rowHandle) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(h.icon)
}

// ClaimsDrag takes every drag while rows can be moved, and none otherwise, so
// a swipe on a disabled grip scrolls the grid.
func (h *rowHandle) ClaimsDrag(geo.Delta) bool { return h.grid.rowMovable(h.row) }

// Dragged lifts the row on the drag's first move and moves it after.
func (h *rowHandle) Dragged(e *event.DragEvent) {
	g := h.grid
	if !g.rowMovable(h.row) || h.row < 0 || g.liftCancelled {
		return
	}
	if !g.lift.active {
		// e.Position is from where the grip was when the drag began. Its cell
		// moves when the body scrolls, so that place is kept rather than
		// asked again on each move.
		top := g.pointIn(h, geo.Position{}).Y
		g.dragRow = h.row
		g.liftRow(top + e.Position.Y - e.Dragged.DY)
		g.lift.dragTop = top
	}
	g.moveLift(g.lift.dragTop + e.Position.Y)
}

// DragEnd drops the row where the gap shows (#1593).
func (h *rowHandle) DragEnd() {
	g := h.grid
	g.dropLift()
	g.dragRow = -1
	g.liftCancelled = false
}

// pointIn is point p in object o's own coordinates (an event's Position) in
// the grid's. It goes through the two objects' places in the driver's frame,
// never through an event's AbsolutePosition: the mobile driver counts that
// from the top of the screen, but AbsolutePositionForObject from below the
// status bar, so subtracting one from the other put a finger one status bar
// lower than it was (seen on a moto g: the drop line sat a row under the
// finger, and a hold released on a row opened the next row's menu).
//
// It maps p onto the canvas from o and back into the grid, so a transform on
// either, or above them, moves the point with the drawing (#1010).
func (g *DataGrid) pointIn(o core.CanvasObject, p geo.Position) geo.Position {
	return bellui.PositionForAbsolutePoint(g, bellui.AbsolutePositionForPoint(o, p))
}

// LongPressed takes the row under a held finger and tints it (#1590): the
// drag that follows decides what the hold does (datagrid_rowhold.go).
//
// The desktop fires a long-press for a mouse held still too, and then sends
// no tap for its release. A held click is a click: the grid answers it with
// the tap it would have been, and the mouse moves rows from its press as
// before.
func (g *DataGrid) LongPressed(e *event.PointEvent) {
	if g.disabled {
		return
	}
	if row := g.greyGripAt(e.Position); row >= 0 {
		g.showReorderHint(row) // a held grey grip says why, as a tapped one does
	}
	if g.mousePressed {
		g.Tapped(e)
		return
	}
	// A hold is not a tap: a held finger's press ends, whatever the hold
	// does (#1763).
	g.cancelTapPress()
	if !g.holdHasResult(e.Position) {
		return // nothing for it to do: the cut-off cell's tooltip shows (#1550)
	}
	// The finger also armed the tooltip of a cut-off cell, which shows after
	// the toolkit's delay, later than this. A hold that does something answers
	// with that alone, as Android's long-press does (#1550): the bubble
	// covered the lifted row.
	core.NotifyToolTip(nil, nil)
	id := g.cellAtPosition(e.Position)
	if id.Row < 0 {
		return
	}
	g.closeSwipe(false)
	g.takeHold(id.Row, e.Position.Y)
}

// holdHasResult reports whether a touch held at pos, in the grid's
// coordinates, on a body cell, does something: the drag after it can lift the
// row there or swipe it, or its release opens a menu (TappedSecondary: the
// consumer's OnCellSecondaryTapped, or the row's swipe actions). A hold that does none of these is left the
// tooltip of the cell under it, which is then the only way to read a cut-off
// cell on touch (#1550).
func (g *DataGrid) holdHasResult(pos geo.Position) bool {
	id := g.cellAtPosition(pos)
	if id.Row < 0 || id.Col < 0 {
		return false
	}
	if g.rowMovable(id.Row) || g.cellSecondaryTapped.Heard() {
		return true
	}
	return len(g.RowSwipeMenuItems(g.sourceRow(id.Row))) > 0
}

// holdCancelWait is how long a cancelled hold's touch waits for the drag
// that may have caused the cancel before the row goes back, and
// afterHoldCancel runs f on the main goroutine after it; tests replace it.
const holdCancelWait = 150 * time.Millisecond

var afterHoldCancel = func(f func()) {
	time.AfterFunc(holdCancelWait, func() { bellui.Do(f) })
}

// TouchDown starts a new touch: a row an earlier hold took and no drag
// decided is let go.
func (g *DataGrid) TouchDown(e *mobile.TouchEvent) {
	g.releaseUndecidedHold()
	g.liftCancelled = false
	if e != nil {
		g.pressTapRow(e.Position, func() { g.tapPress.TouchDown(e) })
	}
}

// TouchUp ends the touch: a row its hold took and no drag decided is let go.
// The context menu still opens, through TappedSecondary.
func (g *DataGrid) TouchUp(e *mobile.TouchEvent) {
	g.releaseUndecidedHold()
	g.releaseTapPress(func() { g.tapPress.TouchUp(e) })
}

// TouchCancel ends the touch without a release. Either the system took it,
// and the held row is let go, or a drag is latching the held row's cover: the
// touch handler cancels the touch on the grid at the drag's first move, just
// before it picks the cover. The hold waits briefly for that drag, which
// decides it (liftCover.Dragged), before it is let go. Before, the line and
// the lifted copy stayed on screen after a cancelled touch (#1512, seen on an
// iPad).
func (g *DataGrid) TouchCancel(*mobile.TouchEvent) {
	g.cancelTapPress()
	if !g.hold.active || g.hold.mode != holdUndecided {
		return
	}
	g.hold.cancelPending = true
	gen := g.holdGen
	afterHoldCancel(func() {
		if g.holdGen == gen && g.hold.cancelPending {
			g.endHold()
		}
	})
}

// liftCover lies over a row a hold took, and takes the drag that follows (a
// drag after a hold-fired long-press goes to the topmost Draggable under the
// finger). Its first move decides the hold (decideHold); the rest of the drag
// does what that decided.
type liftCover struct {
	widget.BaseWidget
	grid *DataGrid
}

var (
	_ event.Draggable         = (*liftCover)(nil)
	_ event.SecondaryTappable = (*liftCover)(nil)
)

func newLiftCover(g *DataGrid) *liftCover {
	c := &liftCover{grid: g}
	c.ExtendBaseWidget(c)
	c.Hide()
	return c
}

func (c *liftCover) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (c *liftCover) Dragged(e *event.DragEvent) {
	g := c.grid
	if !g.hold.active {
		return
	}
	if g.hold.mode == holdUndecided {
		g.decideHold(c, e)
	}
	switch g.hold.mode {
	case holdLift:
		if g.lift.active { // Escape put it back: the rest of the drag does nothing
			g.moveLift(g.lift.dragTop + e.Position.Y)
		}
	case holdSwipe:
		g.moveSwipe(e.Dragged.DX)
	case holdScroll:
		g.scrollContent.Scroll().Scrolled(&event.ScrollEvent{
			PointEvent: e.PointEvent,
			Scrolled:   e.Dragged,
			Source:     event.ScrollSourceTouch,
		})
	}
}

func (c *liftCover) DragEnd() {
	g := c.grid
	mode := g.hold.mode
	g.endHold()
	switch mode {
	case holdLift:
		g.dropLift()
		g.dragRow = -1
	case holdSwipe:
		g.endSwipeGesture()
	}
	g.liftCancelled = false
}

// TappedSecondary is the release of a hold that did not drag: the hold ends,
// and the grid opens its context menu as for any hold.
func (c *liftCover) TappedSecondary(e *event.PointEvent) {
	g := c.grid
	pos := g.pointIn(c, e.Position) // while the cover shows: the driver finds no hidden object
	g.endHold()
	g.TappedSecondary(&event.PointEvent{Position: pos, AbsolutePosition: e.AbsolutePosition})
}
