//go:build (ci || android || ios || mobile) && !wasm

// These drive row reordering through the touch handler the mobile, embedded
// and desktop-touch drivers share, where the body Scroll is Draggable as on a
// phone (bellui's scroller_mobile.go is built for ci too).

package tables

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/driver/desktop"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/theme"

	"github.com/belluikit/bellui/x/tables/pipeline"
)

// handleGrid is a 300x400 window filled by a grid of 100 rows with a grip
// column h before the value column n, that can move rows, the moves it
// reports, and the touch handler that reaches it.
type handleGrid struct {
	g     *DataGrid
	h     *common.TouchHandler
	moved [][2]int
	menus int
	// later holds what a cancelled hold scheduled (afterHoldCancel), for the
	// test to run when it chooses.
	later []func()
}

func newHandleGrid(t *testing.T, handle bool) *handleGrid {
	t.Helper()
	cols := []*ColumnDef{{ColID: "h", RowDragHandle: handle, Width: 40}, {ColID: "n", Field: "n", Width: 120}}
	hg := &handleGrid{g: newTestGrid(t, manyRows(100), cols)}
	hg.g.Options.RowDragEnabled = true
	hg.g.OnRowMoved = func(from, to int) { hg.moved = append(hg.moved, [2]int{from, to}) }
	hg.g.OnCellSecondaryTapped = func(CellID, *event.PointEvent) { hg.menus++ }
	w := test.NewTempWindow(t, hg.g)
	w.Resize(geo.NewSize(300, 400))
	hg.h = &common.TouchHandler{}
	hg.h.InitTouchHandler(&pageFinder{content: hg.g})
	old := afterHoldCancel
	afterHoldCancel = func(f func()) { hg.later = append(hg.later, f) }
	t.Cleanup(func() { afterHoldCancel = old })
	return hg
}

// hold presses contact id at p and waits for the hold to fire. The handler
// fires it from its timer's goroutine; the channel orders that before the
// test goes on.
func (hg *handleGrid) hold(t *testing.T, id int, p geo.Position) {
	t.Helper()
	fired := make(chan struct{}, 1)
	hg.h.LongPressCallback = func(w event.LongPressable, ev *event.PointEvent) {
		w.LongPressed(ev)
		fired <- struct{}{}
	}
	hg.h.TapDown(p, id)
	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("the hold never fired")
	}
}

// at is a point in display row row's cells, frac of the way down, at x.
func (hg *handleGrid) at(row int, x, frac float32) geo.Position {
	g := hg.g
	y, h := g.viewport.RowY(row)
	return geo.NewPos(x, g.scrollContent.Scroll.Position().Y+y-g.offset.Y+h*frac)
}

func (hg *handleGrid) release(id int, p geo.Position) {
	hg.h.TapUp(p, id, func(event.Tappable, *event.PointEvent) {},
		func(w event.SecondaryTappable, ev *event.PointEvent) { w.TappedSecondary(ev) },
		func(event.LongPressable, *event.PointEvent) {}, func(event.DoubleTappable, *event.PointEvent) {},
		func(d event.Draggable, _ *event.DragEvent) { d.DragEnd() })
}

func (hg *handleGrid) drag(id int, from, to geo.Position) {
	drag := func(d event.Draggable, ev *event.DragEvent) { d.Dragged(ev) }
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		hg.h.TapMove(geo.NewPos(from.X+(to.X-from.X)*f, from.Y+(to.Y-from.Y)*f), id, drag)
	}
}

// A finger dragging a grip moves its row at once (#1512): the grip, inside
// the body's Scroll, takes the drag before the Scroll can scroll.
func TestDataGrid_TouchHandleMovesTheRow(t *testing.T) {
	hg := newHandleGrid(t, true)
	from, to := hg.at(1, 20, 0.5), hg.at(4, 20, 0.25)
	hg.h.TapDown(from, 1)
	hg.drag(1, from, to)
	require.True(t, hg.g.lift.active, "the grip lifted the row")
	assert.False(t, hg.g.focused, "a touch lift does not focus the grid, which would raise the keyboard")
	hg.release(1, to)
	// The finger is over row 4's upper half, and the copy, held by its
	// middle, has its bottom edge past row 4's middle: the row goes after
	// row 4 (#1593).
	assert.Equal(t, [][2]int{{1, 4}}, hg.moved, "row 1 went after row 4")
	assert.Zero(t, hg.g.scrollContent.Offset().Y, "the body did not scroll")
	assert.False(t, hg.g.lift.active)
}

// A plain swipe off the grips scrolls the grid and moves no row, and with
// the rows sorted the grips are drawn disabled and a swipe on one scrolls.
func TestDataGrid_TouchHandleOnlyFromTheGrip(t *testing.T) {
	hg := newHandleGrid(t, true)
	from := hg.at(4, 100, 0.5)
	touchSwipe(hg.h, 1, from, from.SubtractXY(0, 80))
	assert.Equal(t, float32(80), hg.g.scrollContent.Offset().Y, "a swipe off the grips scrolled")
	assert.Empty(t, hg.moved)

	hg.g.scrollContent.ScrollTo(geo.Position{})
	hg.g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
	grip := hg.at(4, 20, 0.5)
	touchSwipe(hg.h, 2, grip, grip.SubtractXY(0, 80))
	assert.Equal(t, float32(80), hg.g.scrollContent.Offset().Y, "a sorted grid's grip leaves the swipe to the scroll")
	assert.Empty(t, hg.moved)
	h := hg.handleIn(t, 4)
	_, disabled := h.icon.Resource.(*theme.DisabledResource)
	assert.True(t, disabled, "a sorted grid draws its grips disabled")
}

// gripAt is where grip h is in the grid now. Take it before a drag starts:
// a drag's events count from there.
func gripAt(g *DataGrid, h *rowHandle) geo.Position {
	d := bellui.CurrentApp().Driver()
	return d.AbsolutePositionForObject(h).Subtract(d.AbsolutePositionForObject(g))
}

// gripDrag is a mouse drag on a grip that was at grip in the grid when the
// drag began, and has reached point p, as the desktop driver gives it:
// Position from where the grip was then, whatever has moved it since (the
// body scrolling, or the bands drawing the row's gap, #1593).
func gripDrag(g *DataGrid, grip, p geo.Position) *event.DragEvent {
	d := bellui.CurrentApp().Driver()
	return &event.DragEvent{
		PointEvent: event.PointEvent{Position: p.Subtract(grip), AbsolutePosition: d.AbsolutePositionForObject(g).Add(p)},
		Dragged:    geo.NewDelta(0, 10),
	}
}

// handleIn finds display row row's grip.
func (hg *handleGrid) handleIn(t *testing.T, row int) *rowHandle {
	t.Helper()
	o, _, _ := hg.h.Finder.FindObjectAtPositionMatching(hg.at(row, 20, 0.5), func(o core.CanvasObject) bool {
		_, ok := o.(*rowHandle)
		return ok
	})
	require.IsType(t, &rowHandle{}, o)
	return o.(*rowHandle)
}

// With a grip column the mouse moves rows only from a grip (owner decision
// 2): a press elsewhere arms nothing, and a mouse drag on a grip moves.
func TestDataGrid_MouseWithAHandle(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	g.MouseDown(pressAt(hg.at(1, 100, 0.5), 0))
	assert.Equal(t, -1, g.dragRow, "a press off the grips armed no row drag")
	g.MouseUp(pressAt(hg.at(1, 100, 0.5), 0))

	h := hg.handleIn(t, 1)
	grip := gripAt(g, h)
	for _, p := range []geo.Position{hg.at(1, 20, 0.5).AddXY(0, 10), hg.at(3, 20, 0.6), hg.at(3, 20, 0.8)} {
		h.Dragged(gripDrag(g, grip, p))
	}
	h.DragEnd()
	assert.Equal(t, [][2]int{{1, 3}}, hg.moved, "row 1 went after row 3")
}

// Without a grip column, a held finger lifts the row under it, and the drag
// that follows moves it (owner decision 1, hold-then-drag).
func TestDataGrid_TouchHoldThenDragMovesTheRow(t *testing.T) {
	hg := newHandleGrid(t, false)
	from, to := hg.at(1, 100, 0.5), hg.at(5, 100, 0.25)
	hg.hold(t, 3, from)
	require.True(t, hg.g.hold.active, "the hold took the row")
	require.False(t, hg.g.lift.active, "and lifts it only when a drag moves it up or down (#1590)")
	hg.drag(3, from, to)
	require.True(t, hg.g.lift.active, "the drag down lifted it")
	// The drag's latch cancelled the hold's touch on the grid; the wait it
	// started must find the drag under way and leave the row up.
	require.Len(t, hg.later, 1, "the latch cancelled the grid's touch")
	hg.later[0]()
	require.True(t, hg.g.lift.active, "the drag kept its row")
	hg.release(3, to)
	assert.Equal(t, [][2]int{{1, 5}}, hg.moved, "the copy's bottom edge passed row 5's middle: after row 5 (#1593)")
	assert.Zero(t, hg.menus, "a hold that dragged opens no menu")
	assert.Zero(t, hg.g.scrollContent.Offset().Y)
}

// A hold released without a drag puts the row back and opens the context
// menu, as a hold did before (the iOS rule).
func TestDataGrid_TouchHoldReleaseOpensTheMenu(t *testing.T) {
	hg := newHandleGrid(t, false)
	p := hg.at(2, 100, 0.5)
	hg.hold(t, 4, p)
	require.True(t, hg.g.hold.active)
	hg.release(4, p)
	assert.Equal(t, 1, hg.menus, "the release opened the menu")
	assert.Empty(t, hg.moved)
	assert.False(t, hg.g.hold.active, "the hold let the row go")
	assert.False(t, hg.g.lift.active)
}

// The desktop fires a long-press for a mouse held still and sends no tap for
// its release: the grid answers with the tap, and lifts nothing.
func TestDataGrid_MouseHeldStillIsAClick(t *testing.T) {
	hg := newHandleGrid(t, false)
	g := hg.g
	clicked := 0
	g.OnCellClicked = func(CellID) { clicked++ }
	p := hg.at(2, 100, 0.5)
	g.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: p}, Button: desktop.MouseButtonPrimary})
	g.LongPressed(&event.PointEvent{Position: p})
	assert.Equal(t, 1, clicked, "the held click clicked")
	assert.False(t, g.lift.active, "a mouse hold lifts nothing")
	g.MouseUp(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: p}, Button: desktop.MouseButtonPrimary})
}

// A hidden grip column is no handle: the mouse moves rows from anywhere.
func TestDataGrid_HiddenHandleColumn(t *testing.T) {
	hg := newHandleGrid(t, true)
	hg.g.ColumnDefs[0].Hidden = true
	hg.g.ResolveColumns()
	require.False(t, hg.g.hasRowDragHandle())
	p := hg.at(1, 60, 0.5)
	hg.g.MouseDown(pressAt(p, 0))
	assert.Equal(t, 1, hg.g.dragRow, "without a visible grip, a press on a row arms its drag")
	hg.g.MouseUp(pressAt(p, 0))
}

// While the rows are sorted nothing lifts: not a hold and a drag up or down
// after it, which scrolls the body instead, and not a mouse drag on a grip,
// which the desktop gives the grip without asking ClaimsDrag.
func TestDataGrid_NothingLiftsWhileSorted(t *testing.T) {
	hg := newHandleGrid(t, false)
	hg.g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
	from := hg.at(4, 100, 0.5)
	hg.hold(t, 5, from)
	hg.drag(5, from, from.SubtractXY(0, 120))
	assert.False(t, hg.g.lift.active, "a hold on a sorted grid lifted a row")
	assert.Positive(t, hg.g.scrollContent.Offset().Y, "the drag up after the hold scrolled the body")
	hg.release(5, from.SubtractXY(0, 120))
	assert.Empty(t, hg.moved)

	hg = newHandleGrid(t, true)
	hg.g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
	h := hg.handleIn(t, 1)
	h.Dragged(gripDrag(hg.g, gripAt(hg.g, h), hg.at(3, 20, 0.8)))
	assert.False(t, hg.g.lift.active, "a mouse drag on a sorted grid's grip lifted a row")
	h.DragEnd()
	assert.Empty(t, hg.moved)
}

// A hold whose touch the system cancels (iOS touchesCancelled, Android
// ACTION_CANCEL) puts the row back: the line and the lifted copy used to stay
// on screen with nothing left to end them (seen on an iPad).
func TestDataGrid_TouchHoldCancelledPutsTheRowBack(t *testing.T) {
	hg := newHandleGrid(t, false)
	p := hg.at(2, 100, 0.5)
	hg.hold(t, 6, p)
	require.True(t, hg.g.hold.active)
	hg.h.TapCancel(p, 6)
	require.Len(t, hg.later, 1, "the cancel waits for a drag that may follow")
	assert.True(t, hg.g.hold.active, "until then the row stays held")
	hg.later[0]()
	assert.False(t, hg.g.hold.active, "the cancelled hold kept the row")
	assert.False(t, hg.g.rowLiftLayer.Visible())
	assert.False(t, hg.g.rowTint.Visible(), "nor its tint")
	assert.Empty(t, hg.moved)
	assert.Zero(t, hg.menus, "a cancelled touch opens no menu")
}

// A row a hold took and no drag decided is let go when the body scrolls
// under it, whatever took the touch, and when a new touch lands on the grid.
func TestDataGrid_TouchHoldLeftoversGoBack(t *testing.T) {
	hg := newHandleGrid(t, false)
	g := hg.g
	g.takeHold(2, hg.at(2, 100, 0.5).Y)
	g.scrollContent.ScrollTo(geo.NewPos(0, 40))
	g.onScrolled(geo.NewPos(0, 40))
	assert.False(t, g.hold.active, "a scroll under a held row let it go")

	g.takeHold(2, hg.at(2, 100, 0.5).Y)
	g.TouchDown(nil)
	assert.False(t, g.hold.active, "a new touch let the held row go")

	// A hold a drag decided is not a leftover.
	g.takeHold(2, hg.at(2, 100, 0.5).Y)
	g.hold.mode = holdScroll
	g.onScrolled(geo.NewPos(0, 80))
	g.TouchDown(nil)
	assert.True(t, g.hold.active, "a decided hold was let go")
	g.endHold()

	// A row a drag is moving is not a leftover: neither a scroll nor a
	// second finger landing drops it.
	g.dragRow = 2
	g.liftRow(hg.at(2, 100, 0.5).Y)
	g.onScrolled(geo.NewPos(0, 80))
	assert.True(t, g.lift.active)
	g.TouchDown(nil)
	assert.True(t, g.lift.active, "a second finger dropped a dragged row")
	g.cancelLift()
}

// A cancelled hold's wait that ends during a later hold leaves that hold
// alone: it belongs to the hold it came from.
func TestDataGrid_TouchHoldOldWaitLeavesANewLift(t *testing.T) {
	hg := newHandleGrid(t, false)
	p := hg.at(2, 100, 0.5)
	hg.hold(t, 7, p)
	hg.h.TapCancel(p, 7)
	require.Len(t, hg.later, 1)
	hg.g.TouchDown(nil) // the next touch lets the first row go
	require.False(t, hg.g.hold.active)

	hg.hold(t, 8, hg.at(4, 100, 0.5))
	require.True(t, hg.g.hold.active)
	hg.g.TouchCancel(nil)
	hg.later[0]() // the first hold's wait
	assert.True(t, hg.g.hold.active, "an old wait let a newer held row go")
	hg.later[1]()
	assert.False(t, hg.g.hold.active, "its own wait did")
}

// The hint a grey grip gives says what turned reordering off; there is none
// while rows can move, or when the app turned it off itself.
func TestDataGrid_ReorderOffReason(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*DataGrid)
		want string
	}{
		{"on", func(*DataGrid) {}, ""},
		{"sorted", func(g *DataGrid) { g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending}) }, "Clear the sort to reorder rows"},
		{"grouped", func(g *DataGrid) { g.API().SetRowGroupColumn("n") }, "Remove the grouping to reorder rows"},
		{"pivot", func(g *DataGrid) { g.API().SetPivot("n", "n", "n", pipeline.AggCount) }, "Turn off the pivot to reorder rows"},
		{"tree", func(g *DataGrid) {
			g.API().SetTreeData(func(r any) any { return r.(map[string]any)["n"] }, func(any) int { return -1 })
		}, "Rows in a tree can't be reordered"},
		{"app turned it off", func(g *DataGrid) {
			g.Options.RowDragEnabled = false
			g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
		}, ""},
		{"disabled", func(g *DataGrid) { g.Disable() }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hg := newHandleGrid(t, true)
			tc.set(hg.g)
			assert.Equal(t, tc.want, hg.g.reorderOffReason())
		})
	}
}

// dismissHint takes a hint's toast down so its timer does not outlive the
// test.
func dismissHint(t *testing.T, g *DataGrid) {
	t.Cleanup(func() {
		if g.reorderHint != nil {
			g.reorderHint.Dismiss()
		}
	})
}

// Tapping a grey grip shows why it is grey, once at a time; tapping a live
// grip is a tap on its cell, as before it had a grip.
func TestDataGrid_GreyGripTapShowsTheHint(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	dismissHint(t, g)
	var clicked []CellID
	g.OnCellClicked = func(id CellID) { clicked = append(clicked, id) }
	// Taps go where the drivers send them: the innermost Tappable under
	// the point, which on a grip is the grid itself.
	tap := func(row int) {
		p := hg.at(row, 20, 0.5)
		o, pos, _ := hg.h.Finder.FindObjectAtPositionMatching(p, func(o core.CanvasObject) bool {
			_, ok := o.(event.Tappable)
			return ok
		})
		require.Same(t, g, o, "a tap on a grip goes to the grid")
		o.(event.Tappable).Tapped(&event.PointEvent{Position: pos, AbsolutePosition: p})
	}

	tap(2)
	assert.Nil(t, g.reorderHint, "a live grip gives no hint")
	require.Len(t, clicked, 1, "a tap on a live grip is a tap on its cell")
	assert.Equal(t, 2, clicked[0].Row)

	g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
	tap(2)
	require.NotNil(t, g.reorderHint)
	assert.Equal(t, "Clear the sort to reorder rows", g.reorderHint.Text)
	first := g.reorderHint
	overlays := func() int { return len(bellui.CurrentApp().Driver().CanvasForObject(g).Overlays().List()) }
	shown := overlays()
	tap(3)
	assert.Same(t, first, g.reorderHint, "a second tap while the hint shows leaves it up")
	assert.Equal(t, shown, overlays(), "no second hint stacked on the first")
	assert.Len(t, clicked, 1, "a tap on a grey grip is only the hint")
}

// Holding a grey grip shows the hint too, by finger or held mouse button;
// holding elsewhere on a sorted grid does not.
func TestDataGrid_GreyGripHoldShowsTheHint(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	dismissHint(t, g)
	g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})

	g.LongPressed(&event.PointEvent{Position: hg.at(2, 100, 0.5)})
	assert.Nil(t, g.reorderHint, "a hold off the grips gives no hint")

	hg.hold(t, 9, hg.at(2, 20, 0.5))
	require.NotNil(t, g.reorderHint, "a held grey grip gives the hint")
	hg.release(9, hg.at(2, 20, 0.5))

	g.reorderHint.Dismiss()
	g.reorderHint = nil
	p := hg.at(4, 20, 0.5)
	g.MouseDown(pressAt(p, 0))
	g.LongPressed(&event.PointEvent{Position: p})
	assert.NotNil(t, g.reorderHint, "a mouse held on a grey grip gives the hint")
	g.MouseUp(pressAt(p, 0))
}

// Escape during a grip drag puts the row back, and the rest of that drag
// lifts nothing: the pointer keeps moving after the key, and a grip's next
// move used to lift the row again (seen on a Mac). The next drag works.
func TestDataGrid_EscapeOnAGripDragStaysCancelled(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	h := hg.handleIn(t, 1)
	grip := gripAt(g, h)
	drag := func(row int, frac float32) { h.Dragged(gripDrag(g, grip, hg.at(row, 20, frac))) }
	press := hg.at(1, 20, 0.5)
	g.MouseDown(pressAt(press, 0))
	drag(1, 0.5+10/hg.rowH()) // the first move, from the grip
	drag(2, 0.5)
	drag(3, 0.5)
	require.True(t, g.lift.active)
	g.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	require.False(t, g.lift.active)
	drag(3, 0.8)
	drag(4, 0.3)
	assert.False(t, g.lift.active, "the drag lifted the row again after Escape")
	g.MouseUp(pressAt(hg.at(4, 20, 0.3), 0))
	h.DragEnd()
	assert.Empty(t, hg.moved, "a drag cancelled by Escape moved a row")

	// The next drag lifts and moves as usual.
	g.MouseDown(pressAt(press, 0))
	drag(1, 0.5+10/hg.rowH())
	drag(2, 0.5)
	drag(3, 0.8)
	require.True(t, g.lift.active, "the drag after a cancelled one lifts")
	g.MouseUp(pressAt(hg.at(3, 20, 0.8), 0))
	h.DragEnd()
	assert.Equal(t, [][2]int{{1, 3}}, hg.moved)
}

// A mouse press on a grip reaches the grid, as the desktop driver picks its
// target: the innermost object that is Tappable, SecondaryTappable,
// DoubleTappable, Focusable or Mouseable. A Tappable grip took the press, so
// the grid's MouseDown never ran, the grip drag did not focus the grid, and
// Escape could not put the row back (seen on a Mac).
func TestDataGrid_MousePressOnAGripReachesTheGrid(t *testing.T) {
	hg := newHandleGrid(t, true)
	o, _, _ := hg.h.Finder.FindObjectAtPositionMatching(hg.at(2, 20, 0.5), func(o core.CanvasObject) bool {
		switch o.(type) {
		case event.Tappable, event.SecondaryTappable, event.DoubleTappable, event.Focusable, desktop.Mouseable:
			return true
		}
		return false
	})
	assert.Same(t, hg.g, o, "a press on a grip went to %T, not the grid", o)
}

// A mouse press on a grey grip shows the hint by itself: a click that moves a
// little becomes a drag and sends no tap. The press, its long-press and its
// tap all ask for the hint, and it appears once and stays up, rather than
// blinking out and back each time (seen on a Mac). Once it has had its time,
// a press shows it again, and a different reason replaces it at once.
func TestDataGrid_GreyGripHintOncePerShowing(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	dismissHint(t, g)
	g.API().SetSort(SortItem{ColID: "n", Direction: SortAscending})
	p := hg.at(2, 20, 0.5)

	g.MouseDown(pressAt(p, 0))
	require.NotNil(t, g.reorderHint, "the press alone showed the hint")
	first := g.reorderHint
	g.LongPressed(&event.PointEvent{Position: p})
	g.MouseUp(pressAt(p, 0))
	g.Tapped(&event.PointEvent{Position: p})
	assert.Same(t, first, g.reorderHint, "one click showed one hint")

	g.reorderHintAt = time.Now().Add(-2900 * time.Millisecond) // about to go
	g.MouseDown(pressAt(p, 0))
	assert.Same(t, first, g.reorderHint, "a press while it still shows leaves it up")
	g.MouseUp(pressAt(p, 0))

	g.reorderHintAt = g.reorderHintAt.Add(-3 * time.Second) // it has gone
	g.MouseDown(pressAt(p, 0))
	assert.NotSame(t, first, g.reorderHint, "a press after the hint went shows it again")
	g.MouseUp(pressAt(p, 0))

	second := g.reorderHint
	g.API().ClearSort()
	g.API().SetRowGroupColumn("n")
	g.showReorderHint()
	assert.NotSame(t, second, g.reorderHint, "a different reason replaced the hint")
	assert.Equal(t, "Remove the grouping to reorder rows", g.reorderHint.Text)
}

// A grip has no hover tooltip: it shows no value. Its "value" was the whole
// row printed, too long for the column, so hovering a grip popped a tooltip
// over the grid, which took the keyboard focus and the next click (seen on a
// Mac). A text cell cut short still has its tooltip.
func TestDataGrid_GripHasNoTooltip(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	assert.Empty(t, g.truncatedCellTooltip(2, 0), "a grip offered a tooltip")

	g.ColumnDefs[1].ValueFormatter = func(any) string { return "a value far too long for its 120-point column" }
	g.ResolveColumns()
	layOut(t, g)
	assert.NotEmpty(t, g.truncatedCellTooltip(2, 1), "a cut-short text cell keeps its tooltip")
}

// rowH is a display row's height in hg's grid.
func (hg *handleGrid) rowH() float32 {
	_, h := hg.g.viewport.RowY(0)
	return h
}
