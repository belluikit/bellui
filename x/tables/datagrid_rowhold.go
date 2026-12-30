package tables

import (
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// A hold on a row (#1590, owner, 2026-11-29). A finger held still on a body
// row tints it: the hold was recognised. The drag that follows decides what
// the hold does from its first move:
//
//   - up or down, where rows can move: the row pops and moves (#1512);
//   - sideways, where the row has actions that way and the body cannot
//     scroll that way: the row swipe (#1483), as a quick swipe would;
//   - anything else: the body scrolls, as a quick drag would.
//
// Released without a drag, the hold opens the context menu, as before.
// Before, a hold lifted the row at once and a hold then a sideways drag
// never swiped it (#1549). People rest a finger before swiping, all the more
// when the row answers the touch, and on an iPad 22 of 29 swipes were holds
// that went to the scroll.
//
// The touch handler gives the drag after a hold to the topmost Draggable
// under the finger without asking ClaimsDrag. The hold cover (liftCover,
// shown over the held row by the lift layer) is that Draggable.

// holdMode is what the drag after a hold decided.
type holdMode int

const (
	holdUndecided holdMode = iota // no move yet
	holdLift                      // up or down: the row moves
	holdSwipe                     // sideways: the row swipe
	holdScroll                    // anything else: the body scrolls
)

// rowHold is a row a hold took.
type rowHold struct {
	active bool
	row    int     // the display row held
	pressY float32 // where the finger held it, in the grid's coordinates
	mode   holdMode
	// cancelPending marks a hold whose touch was cancelled, waiting for the
	// drag that may have caused it (DataGrid.TouchCancel).
	cancelPending bool
}

// takeHold takes display row row for a finger held at height pressY: it
// tints the row and puts the cover over it to take the drag that follows.
func (g *DataGrid) takeHold(row int, pressY float32) {
	g.holdGen++
	g.hold = rowHold{active: true, row: row, pressY: pressY}
	g.rowLiftLayer.holdCover.Show()
	g.rowLiftLayer.Show()
	g.rowLiftLayer.Refresh()
	g.layoutRowTint(g.Size().Width)
}

// endHold lets go of the held row: the tint and the cover go, and the layer
// with them unless a lift is drawing in it.
func (g *DataGrid) endHold() {
	if !g.hold.active {
		return
	}
	g.hold = rowHold{}
	g.rowLiftLayer.holdCover.Hide()
	if !g.lift.active {
		g.rowLiftLayer.Hide()
	}
	g.layoutRowTint(g.Size().Width)
}

// releaseUndecidedHold ends a hold no drag has decided yet: its touch ended
// or was cancelled without one, a new touch landed, or the body scrolled.
func (g *DataGrid) releaseUndecidedHold() {
	if g.hold.active && g.hold.mode == holdUndecided {
		g.endHold()
	}
}

// decideHold decides the hold from the first move of the drag after it, e,
// on the cover c. The tint goes: the drag has taken over.
func (g *DataGrid) decideHold(c *liftCover, e *event.DragEvent) {
	h := &g.hold
	h.cancelPending = false
	d := e.Dragged
	switch {
	case !sideways(d) && g.rowsReorderable():
		h.mode = holdLift
		g.dragRow = h.row
		g.liftRow(h.pressY)
		// Every e.Position of this drag counts from where the cover was
		// when it began, over the held row.
		g.lift.dragTop = g.pointIn(c, geo.Position{}).Y
	case sideways(d) && g.swipeClaims(d) && g.startHeldSwipe():
		h.mode = holdSwipe
	default:
		h.mode = holdScroll
	}
	g.layoutRowTint(g.Size().Width)
}

// startHeldSwipe starts the row swipe on the held row, as a quick sideways
// drag would (startSwipeGesture), and reports whether the row has actions to
// swipe to.
func (g *DataGrid) startHeldSwipe() bool {
	src := g.sourceRow(g.hold.row)
	left, right := g.swipeActionsFor(src)
	if len(left) == 0 && len(right) == 0 {
		return false
	}
	s := &g.swipe
	s.src, s.left, s.right = src, left, right
	s.offset = 0
	g.continueSwipe()
	s.gesture = gestureSwipe
	return true
}

// newRowTint makes the tint over a held row, or one that just landed.
func newRowTint() *canvas.Rectangle {
	r := canvas.NewRectangle(nil)
	r.Hide()
	return r
}

// tintedRow is the display row the tint is over: a held row while its drag
// has not decided (#1590), else one that just landed after a move (#1593),
// else -1.
func (g *DataGrid) tintedRow() int {
	switch {
	case g.hold.active && g.hold.mode == holdUndecided:
		return g.hold.row
	case g.landed >= 0:
		return g.landed
	}
	return -1
}

// layoutRowTint places the tint over tintedRow, across every band, and
// hides it when there is none.
func (g *DataGrid) layoutRowTint(width float32) {
	r := g.rowTint
	if r == nil {
		return
	}
	row := g.tintedRow()
	if row < 0 || row >= g.RowCount() {
		r.Hide()
		return
	}
	y, h := g.viewport.RowY(row)
	r.SetFillColor(theme.Color(theme.ColorNamePressed))
	r.Move(geo.NewPos(0, g.bodyTop()+y-g.offset.Y))
	r.Resize(geo.NewSize(width, h-g.DetailBandHeight(row)))
	r.Show()
	r.Refresh()
}
