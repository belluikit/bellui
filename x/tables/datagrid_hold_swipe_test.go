//go:build (ci || android || ios || mobile) && !wasm

package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A finger held still before it moves does not swipe a row (owner,
// 2026-11-28, on #1514): the grid answers every hold, and the touch handler
// then gives the drag to what is under the finger without asking the grid.
// With reordering on the drag moves the lifted row; off, it doesn't swipe.
// A swipe that starts by moving opens the row, which shows the grid can
// swipe here at all.
func TestDataGrid_HoldThenSidewaysDoesNotSwipe(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		name := "reorder off"
		if reorder {
			name = "reorder on"
		}
		t.Run(name, func(t *testing.T) {
			hg := newHandleGrid(t, false)
			hg.g.Options.RowDragEnabled = reorder
			hg.g.TrailingSwipeActions = func(int) []RowSwipeAction {
				return []RowSwipeAction{{Label: "Delete"}}
			}

			from := hg.at(2, 150, 0.5)
			to := from.SubtractXY(120, 0)
			hg.h.TapDown(from, 1)
			hg.drag(1, from, to)
			require.GreaterOrEqual(t, hg.g.swipe.src, 0, "a swipe that starts by moving opens the row")
			hg.release(1, to)
			hg.g.closeSwipe(false)
			require.Less(t, hg.g.swipe.src, 0)

			hg.hold(t, 2, from)
			assert.Equal(t, reorder, hg.g.lift.active, "a hold lifts the row only while rows can move")
			hg.drag(2, from, to)
			assert.Less(t, hg.g.swipe.src, 0, "the drag after a hold did not swipe")
			hg.release(2, to)
			assert.Empty(t, hg.moved, "a sideways drag moved no row")
		})
	}
}
