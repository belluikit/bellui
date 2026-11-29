//go:build (ci || android || ios || mobile) && !wasm

package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
)

// On a phone the canvas starts under the status bar. A touch's
// AbsolutePosition counts from the top of the screen, while the driver's
// AbsolutePositionForObject counts from below the status bar, so a grid that
// took one from the other put the finger one status bar lower than it was:
// the drop line sat a row under the finger, and a hold released on a row
// opened the menu of the row below (seen on a moto g, whose bar is 47 dp). The test
// canvas has an inset too, of 3 points at the top, so these touch just above
// a boundary the grid decides by, closer than that.

// justAbove is a point in the value column 1.5 points above height y in the
// body's content, on the canvas as a driver gives it: the grid sits inside the
// window's padding there, which hg.at leaves out.
func (hg *handleGrid) justAbove(y float32) geo.Position {
	g := hg.g
	return hg.onCanvas(geo.NewPos(100, g.scrollContent.Scroll.Position().Y+y-g.offset.Y-1.5))
}

// onCanvas is point p in the grid on the canvas.
func (hg *handleGrid) onCanvas(p geo.Position) geo.Position { return p.Add(hg.g.Position()) }

// midline is the height in the body's content that decides whether a row
// dropped there goes before display row row or after it.
func (hg *handleGrid) midline(row int) float32 {
	y, h := hg.g.viewport.RowY(row)
	return y + (h-hg.g.DetailBandHeight(row))/2
}

func TestDataGrid_TouchInsetGripDropsWhereTheFingerIs(t *testing.T) {
	hg := newHandleGrid(t, true)
	require.NotZero(t, hg.insetTop(), "the test canvas has no inset, so this proves nothing")
	from := hg.onCanvas(hg.at(1, 20, 0.5))
	to := hg.justAbove(hg.midline(4))
	to.X = 20
	hg.h.TapDown(from, 1)
	hg.drag(1, from, to)
	require.True(t, hg.g.lift.active)
	rowTop := hg.onCanvas(hg.at(1, 20, 0))
	assert.Equal(t, from.Y-rowTop.Y, hg.g.lift.grab, "the copy keeps the point of the row the finger took under it")
	assert.Equal(t, to.Y-hg.g.Position().Y-hg.g.bodyTop(), hg.g.lift.pointerY, "the grid has the finger where it is")
	assert.Equal(t, 5, hg.g.lift.insert, "the copy, held by its middle, has its bottom edge past row 4's middle (#1593)")
	hg.release(1, to)
	assert.Equal(t, [][2]int{{1, 4}}, hg.moved, "row 1 went after row 4")
}

func TestDataGrid_TouchInsetHoldDragDropsWhereTheFingerIs(t *testing.T) {
	hg := newHandleGrid(t, false)
	from := hg.onCanvas(hg.at(1, 100, 0.5))
	to := hg.justAbove(hg.midline(4))
	hg.hold(t, 3, from)
	require.True(t, hg.g.hold.active)
	hg.drag(3, from, to)
	hg.later[0]()
	assert.Equal(t, to.Y-hg.g.Position().Y-hg.g.bodyTop(), hg.g.lift.pointerY, "the grid has the finger where it is")
	assert.Equal(t, 5, hg.g.lift.insert, "the copy, held by its middle, has its bottom edge past row 4's middle (#1593)")
	hg.release(3, to)
	assert.Equal(t, [][2]int{{1, 4}}, hg.moved, "row 1 went after row 4")
}

func TestDataGrid_TouchInsetHoldReleaseMenuIsTheHeldRow(t *testing.T) {
	hg := newHandleGrid(t, false)
	var menus []*event.PointEvent
	hg.g.OnCellSecondaryTapped = func(_ CellID, e *event.PointEvent) { menus = append(menus, e) }
	p := hg.onCanvas(hg.at(2, 100, 0.5))
	hg.hold(t, 4, p)
	require.True(t, hg.g.hold.active)
	require.Equal(t, 2, hg.g.hold.row, "the hold took row 2")
	hg.release(4, p)
	require.Len(t, menus, 1, "the release opened the menu")
	assert.Equal(t, p.Subtract(hg.g.Position()), menus[0].Position, "the menu opened where the finger let go")
}

// The grip a drag began on moves when the body scrolls under the finger, as
// it does at the body's edges, and the finger is still where it is.
func TestDataGrid_TouchGripDragFollowsTheFingerAcrossAScroll(t *testing.T) {
	hg := newHandleGrid(t, true)
	g := hg.g
	from := hg.onCanvas(hg.at(1, 20, 0.5))
	to := hg.onCanvas(hg.at(4, 20, 0.5))
	hg.h.TapDown(from, 1)
	hg.drag(1, from, to)
	require.True(t, g.lift.active)
	g.scrollContent.ScrollTo(geo.NewPos(0, 30))
	g.onScrolled(geo.NewPos(0, 30))
	require.True(t, g.lift.active, "the scroll kept the dragged row")
	to2 := to.AddXY(0, 10)
	hg.h.TapMove(to2, 1, func(d event.Draggable, ev *event.DragEvent) { d.Dragged(ev) })
	assert.Equal(t, to2.Y-g.Position().Y-g.bodyTop(), g.lift.pointerY, "the grid has the finger where it is")
	hg.release(1, to2)
}

// insetTop is the inset at the top of the canvas hg's grid is on.
func (hg *handleGrid) insetTop() float32 {
	p, _ := bellui.CurrentApp().Driver().CanvasForObject(hg.g).InteractiveArea()
	return p.Y
}
