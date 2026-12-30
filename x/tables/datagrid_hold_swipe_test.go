//go:build (ci || android || ios || mobile) && !wasm

package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
)

// heldAnimApp is the test app with a driver that starts no animation: the
// test driver runs each one to its end at once, which hides one that a later
// event restarts before it ends.
type heldAnimApp struct {
	bellui.App
	drv *heldAnimDriver
}

func (a *heldAnimApp) Driver() bellui.Driver { return a.drv }

type heldAnimDriver struct {
	bellui.Driver
	started int
}

func (d *heldAnimDriver) StartAnimation(*bellui.Animation) { d.started++ }
func (d *heldAnimDriver) StopAnimation(*bellui.Animation)  {}

// withActions gives every row a trailing Delete, so a swipe left can open it.
func (hg *handleGrid) withActions() *handleGrid {
	hg.g.SetTrailingSwipeActions(func(int) []RowSwipeAction {
		return []RowSwipeAction{{Label: "Delete"}}
	})
	return hg
}

// A finger held still and then moved sideways swipes the row, as a quick
// swipe does (#1590, owner, 2026-11-29). It used never to swipe (#1549):
// people rest a finger before they swipe, and on an iPad 22 of 29 swipes
// were holds that went to the scroll. Reordering on or off, the sideways drag
// moves no row.
func TestDataGrid_HoldThenSidewaysSwipes(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		name := "reorder off"
		if reorder {
			name = "reorder on"
		}
		t.Run(name, func(t *testing.T) {
			hg := newHandleGrid(t, false).withActions()
			setOptions(hg.g, func(o *GridOptions) { o.RowDragEnabled = reorder })
			from := hg.at(2, 150, 0.5)
			to := from.SubtractXY(120, 0)

			hg.hold(t, 2, from)
			require.True(t, hg.g.hold.active, "the hold took the row")
			hg.drag(2, from, to)
			assert.Equal(t, hg.g.sourceRow(2), hg.g.swipe.src, "the drag after the hold swiped the row")
			assert.Negative(t, hg.g.swipe.offset, "to the left, under the finger")
			assert.False(t, hg.g.lift.active, "a sideways drag lifts nothing")
			hg.release(2, to)
			assert.Equal(t, hg.g.sourceRow(2), hg.g.swipe.src, "the release left it open on its action")
			assert.Empty(t, hg.moved, "a sideways drag moved no row")
			assert.Zero(t, hg.menus, "a hold that dragged opens no menu")
		})
	}
}

// A hold tints its row while it waits for a drag (#1590): the hold was
// recognised. The drag's first move takes the tint away, as does a release.
func TestDataGrid_HoldTintsTheRow(t *testing.T) {
	hg := newHandleGrid(t, false).withActions()
	g := hg.g
	setOptions(g, func(o *GridOptions) { o.RowDragEnabled = false }) // the drag below scrolls: no row lands, so no landing tint
	p := hg.at(3, 150, 0.5)
	require.False(t, g.rowTint.Visible())

	hg.hold(t, 1, p)
	require.True(t, g.rowTint.Visible(), "the hold tinted its row")
	y, h := g.viewport.RowY(3)
	assert.InDelta(t, g.bodyTop()+y-g.offset.Y, g.rowTint.Position().Y, 0.5, "over row 3")
	assert.InDelta(t, h, g.rowTint.Size().Height, 0.5)
	hg.drag(1, p, p.SubtractXY(0, 60))
	assert.False(t, g.rowTint.Visible(), "the drag took the tint away")
	hg.release(1, p.SubtractXY(0, 60))

	hg.hold(t, 2, p)
	require.True(t, g.rowTint.Visible())
	hg.release(2, p)
	assert.False(t, g.rowTint.Visible(), "so did the release")
}

// Where rows can't move, a hold and then a drag up or down scrolls the body,
// as a quick drag would (#1590).
func TestDataGrid_HoldThenUpOrDownWithoutReorderScrolls(t *testing.T) {
	hg := newHandleGrid(t, false).withActions()
	setOptions(hg.g, func(o *GridOptions) { o.RowDragEnabled = false })
	from := hg.at(4, 150, 0.5)
	hg.hold(t, 1, from)
	require.True(t, hg.g.hold.active, "the row has actions: the hold takes it")
	hg.drag(1, from, from.SubtractXY(0, 100))
	assert.InDelta(t, 100, hg.g.scrollContent.Offset().Y, 0.5, "the body followed the finger")
	assert.False(t, hg.g.lift.active)
	assert.Less(t, hg.g.swipe.src, 0)
	hg.release(1, from.SubtractXY(0, 100))
	assert.False(t, hg.g.hold.active)
	assert.Empty(t, hg.moved)
}

// A hold with nothing to do (no reordering, no actions, no menu) takes no
// row and tints nothing, so a cut-off cell's tooltip still shows (#1550).
func TestDataGrid_HoldWithNothingToDoTakesNoRow(t *testing.T) {
	hg := newHandleGrid(t, false)
	setOptions(hg.g, func(o *GridOptions) { o.RowDragEnabled = false })
	hg.g.SetOnCellSecondaryTapped(nil)
	hg.g.SetOnCellClicked(func(CellID) {}) // so a press shows, and a hold ends it
	p := hg.at(2, 150, 0.5)
	hg.h.Down(1, p)
	require.Equal(t, 2, hg.g.PressedRow())
	waitFor(t, func() bool { return hg.g.PressedRow() < 0 }, "the hold never fired")
	assert.False(t, hg.g.hold.active)
	assert.False(t, hg.g.rowTint.Visible())
	hg.release(1, p)
}

// An open row closes at once when the body scrolls, before the body moves
// (#1590, owner, 2026-11-29). Animated, its close restarted on every step of
// the scroll, so the row stayed open where it was until the scroll stopped.
func TestDataGrid_ScrollClosesAnOpenRowAtOnce(t *testing.T) {
	hg := newHandleGrid(t, false).withActions()
	g := hg.g
	from := hg.at(2, 150, 0.5)
	hg.h.Down(1, from)
	hg.drag(1, from, from.SubtractXY(120, 0))
	hg.release(1, from.SubtractXY(120, 0))
	require.Equal(t, g.sourceRow(2), g.swipe.src, "precondition: row 2 is open")

	// From here animations start and never end, as a scroll's steps come
	// faster than a close takes.
	app := bellui.CurrentApp()
	drv := &heldAnimDriver{Driver: app.Driver()}
	bellui.SetCurrentApp(&heldAnimApp{App: app, drv: drv})
	t.Cleanup(func() { bellui.SetCurrentApp(app) })

	g.scrollContent.ScrollTo(geo.NewPos(0, 10))
	g.onScrolled(geo.NewPos(0, 10))
	assert.Less(t, g.swipe.src, 0, "the first scroll step closed it")
	assert.Zero(t, g.swipe.offset)
	assert.Nil(t, g.swipe.moving, "with no close left running")
	assert.Zero(t, drv.started, "and no close animated")
}

// Disabling the grid lets a held row go, as it ends a lift (#1590).
func TestDataGrid_DisableLetsTheHeldRowGo(t *testing.T) {
	hg := newHandleGrid(t, false).withActions()
	p := hg.at(2, 150, 0.5)
	hg.hold(t, 1, p)
	require.True(t, hg.g.hold.active)
	hg.g.Disable()
	assert.False(t, hg.g.hold.active)
	assert.False(t, hg.g.rowTint.Visible())
	assert.False(t, hg.g.rowLiftLayer.Visible())
	hg.g.Enable()
	hg.release(1, p)
}
