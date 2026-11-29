//go:build (ci || android || ios || mobile) && !wasm

package tables

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/test"
)

// canvasFinder is pageFinder with the window's canvas, so the touch handler
// arms the tooltip under a finger as the drivers' finders let it.
type canvasFinder struct {
	pageFinder
	c core.Canvas
}

func (f *canvasFinder) CanvasForTouch() core.Canvas { return f.c }

// toolTipShowing reports whether the toolkit's tooltip bubble is on c.
func toolTipShowing(c core.Canvas) bool {
	for _, o := range c.Overlays().List() {
		if fmt.Sprintf("%T", o) == "*widget.tooltipOverlay" {
			return true
		}
	}
	return false
}

// A finger held on a cut-off cell arms the cell's tooltip, which shows after
// the toolkit's delay. A hold that does something answers with that alone, as
// Android's long-press does (#1550): with reordering on, the bubble covered
// the lifted row. A hold that does nothing keeps the bubble, which is then the
// only way to read the cell on touch.
func TestDataGrid_HoldShowsTooltipOnlyWhenItDoesNothingElse(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		reorder, menu, actions bool
		want                   bool
	}{
		{name: "reorder on: the hold takes the row", reorder: true},
		{name: "a menu on release", menu: true},
		{name: "swipe actions on release", actions: true},
		{name: "nothing else: the tooltip shows", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestGrid(t, manyRows(30), []*ColumnDef{
				{ColID: "a", Field: "n", Width: 100, ValueFormatter: func(any) string { return tooLong }},
				{ColID: "b", Field: "n", Width: 100},
			})
			w := test.NewTempWindow(t, g)
			w.Resize(geo.NewSize(300, 300))
			g.Options.RowDragEnabled = tc.reorder
			if tc.menu {
				g.OnCellSecondaryTapped = func(CellID, *event.PointEvent) {}
			}
			if tc.actions {
				g.TrailingSwipeActions = func(int) []RowSwipeAction { return []RowSwipeAction{{Label: "Delete"}} }
			}
			c := bellui.CurrentApp().Driver().CanvasForObject(g)
			require.NotNil(t, c)
			t.Cleanup(func() { core.NotifyToolTip(nil, c) })

			h := &common.TouchHandler{}
			h.InitTouchHandler(&canvasFinder{pageFinder: pageFinder{content: g}, c: c})
			fired := make(chan struct{}, 1)
			h.LongPressCallback = func(w event.LongPressable, ev *event.PointEvent) {
				w.LongPressed(ev)
				fired <- struct{}{}
			}
			p := tipPoint(g, 2, 0)
			require.Equal(t, tooLong, tipAt(g, p), "precondition: the cell is cut off")
			h.TapDown(p, 1)
			select {
			case <-fired:
			case <-time.After(2 * time.Second):
				t.Fatal("the hold never fired")
			}
			assert.Equal(t, !tc.want, g.hold.active, "a hold with something to do takes the row (#1590)")
			assert.False(t, g.lift.active, "and lifts it only when a drag moves it")

			if tc.want {
				assert.Eventually(t, func() bool { return toolTipShowing(c) }, 2*time.Second, 20*time.Millisecond,
					"a hold that does nothing else shows the cell's tooltip")
			} else {
				time.Sleep(time.Second) // well past the toolkit's 500ms delay
				assert.False(t, toolTipShowing(c), "the tooltip showed with the hold's own result")
			}
		})
	}
}
