package tables

import (
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/theme"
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
	g.layoutHoldTint(g.Size().Width)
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
	g.layoutHoldTint(g.Size().Width)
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
	g.layoutHoldTint(g.Size().Width)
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

// newHoldTint makes the tint a held row shows until its drag decides.
func newHoldTint() *canvas.Rectangle {
	r := canvas.NewRectangle(nil)
	r.Hide()
	return r
}

// layoutHoldTint places the tint over the held row, across every band, while
// a hold is undecided, and hides it otherwise.
func (g *DataGrid) layoutHoldTint(width float32) {
	r := g.holdTint
	if r == nil {
		return
	}
	if !g.hold.active || g.hold.mode != holdUndecided || g.hold.row >= g.RowCount() {
		r.Hide()
		return
	}
	y, h := g.viewport.RowY(g.hold.row)
	r.FillColor = theme.Color(theme.ColorNamePressed)
	r.Move(geo.NewPos(0, g.bodyTop()+y-g.offset.Y))
	r.Resize(geo.NewSize(width, h-g.DetailBandHeight(g.hold.row)))
	r.Show()
	r.Refresh()
}
