package tables

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/test"
)

// rowEdge is a point in column a of display row r, frac of the way down its
// cells (0.25 is its upper half, 0.75 its lower half).
func rowEdge(g *DataGrid, r int, frac float32) geo.Position {
	y, h := g.viewport.RowY(r)
	return geo.NewPos(40, g.bodyTop()+y-g.offset.Y+h*frac)
}

// mouseDragRow presses on display row from and drags through the points,
// leaving the drag under way.
func mouseDragRow(g *DataGrid, from int, to ...geo.Position) {
	g.MouseDown(pressAt(rowAt(g, from), 0))
	for _, p := range to {
		g.Dragged(dragTo(p, geo.Delta{DY: 10}))
	}
}

func release(g *DataGrid, p geo.Position) {
	g.MouseUp(pressAt(p, 0))
	g.DragEnd()
}

// copyEdgeAt is the point, in the grid, at which the lifted copy of display
// row from, pressed at press, has its bottom edge (down) or its top edge (up)
// at height edge in the body's content.
func copyEdgeAt(g *DataGrid, from int, press geo.Position, down bool, edge float32) geo.Position {
	y, h := g.viewport.RowY(from)
	grab := press.Y - g.bodyTop() - (y - g.offset.Y)
	top := edge
	if down {
		top = edge - h
	}
	return geo.NewPos(press.X, g.bodyTop()+top-g.offset.Y+grab)
}

// rowMid is the middle of display row r's cells, in the body's content.
func rowMid(g *DataGrid, r int) float32 {
	y, h := g.viewport.RowY(r)
	return y + h/2
}

// shownText is the text the main band draws in column a of display row r.
func shownText(g *DataGrid, r int) string {
	c := g.CreateCell(0).(*canvas.Text)
	g.UpdateCell(r, 0, c)
	return c.Text
}

// The drop rule (owner, 2026-11-29, #1593): the copy's leading edge decides.
// Moving down, the row goes after each row whose middle the copy's bottom
// edge has passed; moving up, before each row whose middle its top edge has
// passed. It replaces #1512's decision 4, which went by the pointer: held by
// its middle, the copy had already covered a row's upper half before the
// pointer reached it. OnRowMoved gets the place the row ends up at.
func TestDataGrid_LiftDropsBetweenRows(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from     int
		down     bool
		mid      int     // the row whose middle the leading edge is near
		by       float32 // how far past that middle (negative: short of it)
		wantMove [][2]int
	}{
		{"down, bottom edge short of row 4's middle", 1, true, 4, -1, [][2]int{{1, 3}}},
		{"down, bottom edge past row 4's middle", 1, true, 4, 1, [][2]int{{1, 4}}},
		{"up, top edge past row 0's middle", 3, false, 0, 1, [][2]int{{3, 0}}},
		{"up, top edge short of row 0's middle", 3, false, 0, -1, [][2]int{{3, 1}}},
		{"down, not past the next row's middle: no move", 2, true, 3, -1, [][2]int{}},
		{"up, not past the row above's middle: no move", 2, false, 1, -1, [][2]int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, moved := pressGrid(t)
			edge := rowMid(g, tc.mid) + tc.by // down: past means lower
			if !tc.down {
				edge = rowMid(g, tc.mid) - tc.by // up: past means higher
			}
			p := copyEdgeAt(g, tc.from, rowAt(g, tc.from), tc.down, edge)
			mouseDragRow(g, tc.from, p)
			require.True(t, g.lift.active, "the drag lifted the row")
			release(g, p)
			assert.Equal(t, tc.wantMove, *moved)
			assert.False(t, g.lift.active)
			assert.False(t, g.rowLiftLayer.Visible(), "the copy went away with the drag")
		})
	}
}

// While a row is lifted a copy of it follows the pointer, keeping the point
// the press took it by under it, and the rows make room where it will land:
// they show the order the drop would give, with an empty slot (#1593). No
// line is drawn.
func TestDataGrid_LiftOpensAGap(t *testing.T) {
	g, moved := pressGrid(t)
	press := rowAt(g, 1)
	y1, _ := g.viewport.RowY(1)
	grab := press.Y - g.bodyTop() - y1

	p := copyEdgeAt(g, 1, press, true, rowMid(g, 4)+1) // lands after row 4
	mouseDragRow(g, 1, p)
	require.True(t, g.rowLiftLayer.Visible())
	r, ok := test.TempWidgetRenderer(t, g.rowLiftLayer).(*rowSwipeLayerRenderer)
	require.True(t, ok)
	assert.InDelta(t, p.Y-g.bodyTop()-grab, r.band.Position().Y+r.clip.Position().Y, 0.5, "the copy's top is grab above the pointer")

	require.Equal(t, 4, g.liftTarget())
	assert.Equal(t, []string{"a0", "a2", "a3", "a4", "", "a5"},
		[]string{shownText(g, 0), shownText(g, 1), shownText(g, 2), shownText(g, 3), "", shownText(g, 5)},
		"rows 2-4 moved up one, the rest stayed")
	assert.True(t, g.RowIsGap(4), "row 4's place is the empty slot")
	for _, row := range []int{0, 1, 2, 3, 5} {
		assert.False(t, g.RowIsGap(row), "row %d", row)
	}

	// The copy draws the lifted row itself.
	assert.Equal(t, "a1", rawText(g, 1))

	release(g, p)
	assert.Equal(t, [][2]int{{1, 4}}, *moved, "the row went where the slot was")
	assert.False(t, g.RowIsGap(4), "the drop closed the gap")
	assert.Equal(t, "a4", shownText(g, 4), "and the bands show the data's own order again (this app reorders nothing)")
}

// rawText is the text the lifted copy draws in column a of display row r.
func rawText(g *DataGrid, r int) string {
	c := g.CreateCell(0).(*canvas.Text)
	rawRowAccess{g}.UpdateCell(r, 0, c)
	return c.Text
}

// Moving up, the rows between shift down and the slot opens above.
func TestDataGrid_LiftOpensAGapAbove(t *testing.T) {
	g, _ := pressGrid(t)
	p := copyEdgeAt(g, 5, rowAt(g, 5), false, rowMid(g, 2)-1) // its top past row 2's middle
	mouseDragRow(g, 5, p)
	require.Equal(t, 2, g.liftTarget())
	assert.Equal(t, []string{"a1", "", "a2", "a3", "a4", "a6"},
		[]string{shownText(g, 1), "", shownText(g, 3), shownText(g, 4), shownText(g, 5), shownText(g, 6)})
	assert.True(t, g.RowIsGap(2))
	release(g, p)
}

// Escape closes the gap: the rows go back to their order.
func TestDataGrid_LiftEscapeClosesTheGap(t *testing.T) {
	g, moved := pressGrid(t)
	p := copyEdgeAt(g, 1, rowAt(g, 1), true, rowMid(g, 4)+1)
	mouseDragRow(g, 1, p)
	require.True(t, g.RowIsGap(4))
	g.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	for row := 0; row < 6; row++ {
		assert.False(t, g.RowIsGap(row))
		assert.Equal(t, fmt.Sprintf("a%d", row), shownText(g, row))
	}
	release(g, p)
	assert.Empty(t, *moved)
}

// Where row heights vary the gap shifts heights too (#1596): each place takes
// the height of the row shown in it, the empty slot the lifted row's own, and
// where the row lands is measured in the rows' own geometry.
func TestDataGrid_LiftWithVaryingHeightsOpensAGap(t *testing.T) {
	g, moved := pressGrid(t)
	g.Options.RowHeightFunc = func(src int) float32 {
		if src == 3 {
			return 60
		}
		return 0
	}
	g.updateViewportGeometry()
	require.NotNil(t, g.viewport.RowHeights)
	_, def := g.viewport.RowY(1)
	_, tall := g.viewport.RowY(3)
	require.Equal(t, float32(60), tall)
	require.Less(t, def, tall)

	// Measured before the lift: the bottom edge just past row 4's middle.
	press := rowAt(g, 1)
	p := copyEdgeAt(g, 1, press, true, rowMid(g, 4)+1)
	back := copyEdgeAt(g, 1, press, true, rowMid(g, 3)+1)
	mouseDragRow(g, 1, p)
	require.Equal(t, 4, g.liftTarget())
	assert.True(t, g.RowIsGap(4))
	heights := func() []float32 {
		var hs []float32
		for r := 0; r < 6; r++ {
			_, h := g.viewport.RowY(r)
			hs = append(hs, h)
		}
		return hs
	}
	assert.Equal(t, []float32{def, def, tall, def, def, def}, heights(),
		"row 3 (60 high) moved up into place 2 with its height, and the slot at 4 is the lifted row's height")
	assert.Equal(t, "a3", shownText(g, 2))

	r, ok := test.TempWidgetRenderer(t, g.rowLiftLayer).(*rowSwipeLayerRenderer)
	require.True(t, ok)
	assert.Equal(t, def, r.band.Size().Height, "the copy keeps its own row's height")
	assert.Equal(t, "a1", rawText(g, 1))

	// Back up, with the gap open: the bottom edge just past row 3's own
	// middle, which the shifted heights draw lower down (the tall row moved
	// up above it). Measured in the rows' own places, the slot is 3.
	g.Dragged(dragTo(back, geo.Delta{DY: -1}))
	assert.Equal(t, 3, g.liftTarget(), "decided against the rows' own places, not the shifted ones")
	g.Dragged(dragTo(p, geo.Delta{DY: 1}))
	require.Equal(t, 4, g.liftTarget())

	release(g, p)
	assert.Equal(t, [][2]int{{1, 4}}, *moved)
	assert.Equal(t, []float32{def, def, def, tall, def, def}, heights(), "the heights went back with the order")

	// The tall row itself, lifted: its copy and its slot are 60 high, while
	// its old place shows a row of the default height.
	*moved = nil
	press = rowAt(g, 3)
	p = copyEdgeAt(g, 3, press, true, rowMid(g, 5)+1)
	mouseDragRow(g, 3, p)
	require.Equal(t, 5, g.liftTarget())
	// A second move, with the gap open and the heights shifted: still
	// measured against the rows' own places, so the slot stays.
	p.Y++
	g.Dragged(dragTo(p, geo.Delta{DY: 1}))
	require.Equal(t, 5, g.liftTarget(), "a move with the gap open keeps the slot")
	assert.Equal(t, []float32{def, def, def, def, def, tall}, heights(), "the slot at 5 is the tall row's height")
	r, ok = test.TempWidgetRenderer(t, g.rowLiftLayer).(*rowSwipeLayerRenderer)
	require.True(t, ok)
	assert.Equal(t, tall, r.band.Size().Height, "the copy is drawn at its own row's height, not its old place's")
	release(g, p)
	assert.Equal(t, [][2]int{{3, 5}}, *moved)
}

// Moving up past a taller row: the rows between shift down with their
// heights, and Escape puts the heights back with the order (#1596).
func TestDataGrid_LiftUpWithVaryingHeightsOpensAGap(t *testing.T) {
	g, moved := pressGrid(t)
	g.Options.RowHeightFunc = func(src int) float32 {
		if src == 2 {
			return 60
		}
		return 0
	}
	g.updateViewportGeometry()
	_, def := g.viewport.RowY(0)
	_, tall := g.viewport.RowY(2)
	require.Equal(t, float32(60), tall)
	heights := func() []float32 {
		var hs []float32
		for r := 0; r < 6; r++ {
			_, h := g.viewport.RowY(r)
			hs = append(hs, h)
		}
		return hs
	}
	before := heights()

	// The top edge just short of row 1's own middle: the row goes before row 1.
	press := rowAt(g, 4)
	p := copyEdgeAt(g, 4, press, false, rowMid(g, 1)-1)
	mouseDragRow(g, 4, p)
	require.Equal(t, 1, g.liftTarget())
	assert.True(t, g.RowIsGap(1))
	var shown []string
	for r := 0; r < 6; r++ {
		shown = append(shown, shownText(g, r))
	}
	assert.Equal(t, "a0", shownText(g, 0))
	assert.Equal(t, []string{"a1", "a2", "a3"}, shown[2:5], "rows 1-3 shifted down one place")
	assert.Equal(t, []float32{def, def, def, tall, def, def}, heights(),
		"the tall row 2 moved down into place 3 with its height; the slot at 1 is the lifted row's")

	g.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	assert.Equal(t, before, heights(), "Escape puts the heights back")
	release(g, p)
	assert.Empty(t, *moved)
}

// Moving an expanded detail row up: its band goes with it into the slot
// above, and the rows it passes shift down without one (#1596).
func TestDataGrid_LiftUpCarriesADetailBand(t *testing.T) {
	g, moved := pressGrid(t)
	g.MasterDetail = defaultDetailCfg(40)
	g.toggleDetailSource(4)
	band := g.DetailBandHeight(4)
	require.Equal(t, float32(40), band)
	detail := g.DetailContent(4)
	require.NotNil(t, detail)
	_, def := g.viewport.RowY(0)

	// Pressed on the row's cells: rowAt's middle of the whole row is in the band.
	y4, _ := g.viewport.RowY(4)
	press := geo.NewPos(40, g.bodyTop()+y4+def/2)
	p := copyEdgeAt(g, 4, press, false, rowMid(g, 2)-1)
	g.MouseDown(pressAt(press, 0))
	g.Dragged(dragTo(p, geo.Delta{DY: -10}))
	require.Equal(t, 2, g.liftTarget())
	assert.True(t, g.RowIsGap(2))
	assert.Nil(t, g.DetailContent(2), "the slot shows no detail")
	assert.Equal(t, band, g.DetailBandHeight(2), "the slot keeps the band's height, drawn empty")
	for r := 0; r < 6; r++ {
		if r != 2 {
			assert.Zero(t, g.DetailBandHeight(r), "row %d: only the lifted row has a band", r)
		}
	}
	_, h2 := g.viewport.RowY(2)
	assert.Equal(t, def+band, h2, "the slot is as tall as the row with its band")
	_, h4 := g.viewport.RowY(4)
	assert.Equal(t, def, h4, "place 4 shows row 3, at its own height")
	release(g, p)
	assert.Equal(t, [][2]int{{4, 2}}, *moved)
	assert.Equal(t, band, g.DetailBandHeight(2), "after the drop the band is on the moved row")
	assert.NotNil(t, g.DetailContent(2), "rebuilt: a drop refreshes the data, which drops the cached content")
}

// An expanded detail row moves with its row, detail band and all, and the
// empty slot shows none (#1596).
func TestDataGrid_LiftGapCarriesADetailBand(t *testing.T) {
	g, moved := pressGrid(t)
	g.MasterDetail = defaultDetailCfg(40)
	g.toggleDetailSource(3)
	require.True(t, g.IsDetailExpanded(3))
	band := g.DetailBandHeight(3)
	require.Equal(t, float32(40), band)
	detail := g.DetailContent(3)
	require.NotNil(t, detail)

	p := copyEdgeAt(g, 1, rowAt(g, 1), true, rowMid(g, 4)+1)
	mouseDragRow(g, 1, p)
	require.Equal(t, 4, g.liftTarget())
	assert.Equal(t, band, g.DetailBandHeight(2), "place 2 shows row 3, with its detail band")
	assert.Same(t, detail, g.DetailContent(2), "and its own detail content")
	assert.Zero(t, g.DetailBandHeight(3), "place 3 shows row 4, which has none")
	assert.Nil(t, g.DetailContent(4), "the empty slot shows no detail")
	_, h2 := g.viewport.RowY(2)
	_, h1 := g.viewport.RowY(1)
	assert.Equal(t, h1+band, h2, "place 2 is as tall as row 3 with its band")
	release(g, p)
	assert.Equal(t, [][2]int{{1, 4}}, *moved)
}

// After a drop the moved row is tinted at its new place, then the tint goes.
func TestDataGrid_LandedRowIsTinted(t *testing.T) {
	var later []func()
	old := afterLandedTint
	afterLandedTint = func(f func()) { later = append(later, f) }
	t.Cleanup(func() { afterLandedTint = old })

	g, _ := pressGrid(t)
	p := copyEdgeAt(g, 1, rowAt(g, 1), true, rowMid(g, 4)+1)
	mouseDragRow(g, 1, p)
	assert.False(t, g.rowTint.Visible(), "no tint while it moves")
	release(g, p)
	require.True(t, g.rowTint.Visible(), "the landed row is tinted")
	y4, _ := g.viewport.RowY(4)
	assert.InDelta(t, g.bodyTop()+y4-g.offset.Y, g.rowTint.Position().Y, 0.5, "at row 4, where it landed")
	require.Len(t, later, 1)
	later[0]()
	assert.False(t, g.rowTint.Visible(), "then it goes")
}

// Escape puts the lifted row back: the drag's end then moves nothing.
func TestDataGrid_LiftEscapeCancels(t *testing.T) {
	g, moved := pressGrid(t)
	p := rowEdge(g, 5, 0.25)
	mouseDragRow(g, 1, p)
	require.True(t, g.lift.active)
	assert.True(t, g.focused, "a mouse lift focuses the grid, so Escape reaches it")

	g.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	assert.False(t, g.lift.active)
	assert.False(t, g.rowLiftLayer.Visible())
	g.Dragged(dragTo(rowEdge(g, 6, 0.25), geo.Delta{DY: 10}))
	assert.False(t, g.lift.active, "the pointer moving on after Escape lifted the row again")
	release(g, p)
	assert.Empty(t, *moved, "a cancelled drag moved nothing")
	assert.Equal(t, -1, g.dragRow)
}

// Near the body's bottom edge the body scrolls under a still pointer, faster
// nearer the edge, and the row lands where the line has moved to; at the end
// of the rows it stops. Near the top with the body at its start, nothing
// scrolls.
func TestDataGrid_LiftScrollsAtTheEdges(t *testing.T) {
	g, moved := pressGrid(t)
	bodyH := g.bodyHeight(g.Size().Height)
	near := geo.NewPos(40, g.bodyTop()+bodyH-reorderEdge/2)
	mouseDragRow(g, 1, near)
	g.stopEdgeScroll() // the test steps it by hand
	half := g.edgeScrollSpeed()
	require.Positive(t, half, "near the bottom it scrolls down")

	g.lift.pointerY = bodyH - 1
	assert.Greater(t, g.edgeScrollSpeed(), half, "faster at the edge itself")
	g.lift.pointerY = near.Y - g.bodyTop()

	insertBefore := g.lift.insert
	require.True(t, g.edgeScrollStep())
	assert.InDelta(t, half, g.scrollContent.Offset().Y, 0.01, "one step scrolled the body")
	for g.edgeScrollStep() {
	}
	limit := g.scrollContent.Scroll.Content.MinSize().Height - g.scrollContent.Scroll.Size().Height
	assert.InDelta(t, limit, g.scrollContent.Offset().Y, 0.01, "it stopped at the end")
	assert.Greater(t, g.lift.insert, insertBefore, "the line moved with the rows")
	ins := g.lift.insert

	release(g, near)
	require.Len(t, *moved, 1)
	assert.Equal(t, [2]int{1, ins - 1}, (*moved)[0], "the row landed where the line was")

	// Back at the top, the pointer near the top edge scrolls nothing.
	g.scrollContent.Scroll.ScrollToTop()
	g.Refresh()
	mouseDragRow(g, 3, geo.NewPos(40, g.bodyTop()+2))
	assert.Zero(t, g.edgeScrollSpeed(), "the body cannot scroll up past its start")
	assert.False(t, g.lift.ticking)
	release(g, geo.NewPos(40, g.bodyTop()+2))
}

// The edge scroll's ticker starts when the pointer reaches the edge and ends
// with the drag.
func TestDataGrid_LiftEdgeScrollTickerStops(t *testing.T) {
	g, _ := pressGrid(t)
	bodyH := g.bodyHeight(g.Size().Height)
	near := geo.NewPos(40, g.bodyTop()+bodyH-4)
	mouseDragRow(g, 1, near)
	assert.True(t, g.lift.ticking, "at the edge the ticker runs")
	stop := g.lift.stop
	require.NotNil(t, stop)
	release(g, near)
	assert.False(t, g.lift.ticking)
	assert.Nil(t, g.lift.stop)
	select {
	case <-stop:
	default:
		t.Error("the drag's end did not stop the ticker")
	}
}

// Disabling the grid in the middle of a lift puts the row down, and a press
// after a lift whose drag never ended (no DragEnd came) starts afresh: the old
// row goes back and the press is a plain click.
func TestDataGrid_LiftEndsOnDisableAndOnANewPress(t *testing.T) {
	g, moved := pressGrid(t)
	mouseDragRow(g, 1, rowEdge(g, 4, 0.25))
	require.True(t, g.lift.active)
	g.Disable()
	assert.False(t, g.lift.active, "a disabled grid kept a row lifted")
	assert.False(t, g.rowLiftLayer.Visible())
	g.Enable()

	mouseDragRow(g, 1, rowEdge(g, 4, 0.25))
	require.True(t, g.lift.active)
	// The drag's end never comes; the next press does.
	g.MouseDown(pressAt(rowAt(g, 6), 0))
	assert.False(t, g.lift.active, "a new press left the old row lifted")
	g.MouseUp(pressAt(rowAt(g, 6), 0))
	assert.Equal(t, -1, g.dragRow, "the new press was a plain click")
	assert.Empty(t, *moved)
}

// A pinned column shows the same order as the main band while a row is
// lifted: the row slides as one piece of the order, pinned cells and all.
func TestDataGrid_LiftGapInThePinnedBand(t *testing.T) {
	g, _ := pressGrid(t)
	g.ColumnDefs[0].Pinned = PinLeft
	g.ResolveColumns()
	layOut(t, g)
	require.Equal(t, 1, g.PinnedLeftCount())
	pinnedText := func(r int) string {
		c := g.PinnedCreateCell(0).(*canvas.Text)
		g.PinnedUpdateCell(r, 0, c)
		return c.Text
	}
	p := copyEdgeAt(g, 1, rowAt(g, 1), true, rowMid(g, 3)+1) // lands after row 3
	mouseDragRow(g, 1, p)
	require.Equal(t, 3, g.liftTarget())
	assert.Equal(t, []string{"a0", "a2", "a3", "a4"},
		[]string{pinnedText(0), pinnedText(1), pinnedText(2), pinnedText(4)}, "the pinned column shifted with the rows")
	assert.True(t, g.RowIsGap(3))
	release(g, p)
}

// drawnTexts is what the main band has drawn in column a, by display row: the
// text of each cell host it holds, placed by its height. It reads the band as
// drawn, not the grid's answers, so it sees a band that was not redrawn.
func drawnTexts(t *testing.T, g *DataGrid) map[int]string {
	t.Helper()
	out := map[int]string{}
	var walk func(o core.CanvasObject, y float32)
	walk = func(o core.CanvasObject, y float32) {
		if !o.Visible() {
			return
		}
		switch v := o.(type) {
		case *canvas.Text:
			if v.Text != "" && strings.HasPrefix(v.Text, "a") {
				for r := 0; r < g.RowCount(); r++ {
					ry, rh := g.viewport.RowY(r)
					if y >= ry && y < ry+rh {
						out[r] = v.Text
					}
				}
			}
		case core.Widget:
			for _, c := range test.TempWidgetRenderer(t, v).Objects() {
				walk(c, y+c.Position().Y)
			}
		}
	}
	for _, o := range test.TempWidgetRenderer(t, g.cellsWidget).Objects() {
		walk(o, o.Position().Y)
	}
	return out
}

// The band itself is redrawn as the gap moves and when it closes: what it
// holds, not only what the grid answers, follows the lift.
func TestDataGrid_LiftRedrawsTheBand(t *testing.T) {
	g, _ := pressGrid(t)
	require.Equal(t, "a2", drawnTexts(t, g)[2])
	press := rowAt(g, 1)
	mouseDragRow(g, 1, copyEdgeAt(g, 1, press, true, rowMid(g, 2)+1))
	require.Equal(t, 2, g.liftTarget())
	drawn := drawnTexts(t, g)
	assert.Equal(t, "a2", drawn[1], "row 2 moved up into the lifted row's place")
	assert.Empty(t, drawn[2], "the gap is empty")

	g.Dragged(dragTo(copyEdgeAt(g, 1, press, true, rowMid(g, 4)+1), geo.Delta{DY: 10}))
	require.Equal(t, 4, g.liftTarget())
	drawn = drawnTexts(t, g)
	assert.Equal(t, "a4", drawn[3], "the gap moved down: the band was redrawn")
	assert.Empty(t, drawn[4])

	g.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	drawn = drawnTexts(t, g)
	assert.Equal(t, "a1", drawn[1], "Escape closed the gap in the band")
	assert.Equal(t, "a4", drawn[4])
	release(g, rowAt(g, 4))
}

// A selected row's selection follows it while the rows make room: it is
// drawn where the row is shown, not where it was.
func TestDataGrid_LiftGapKeepsTheSelectionOnItsRow(t *testing.T) {
	g, _ := pressGrid(t)
	g.SelectionMode = SelectionMultiRow
	mouseDragRow(g, 1, copyEdgeAt(g, 1, rowAt(g, 1), true, rowMid(g, 4)+1))
	require.Equal(t, 4, g.liftTarget())
	g.selectedRows = map[int]bool{3: true} // after the press, which selects the row it presses
	assert.True(t, g.IsSelected(2, -1), "row 3, shown in place 2, is still selected")
	assert.False(t, g.IsSelected(3, -1), "place 3 shows row 4, which is not")
	release(g, rowAt(g, 4))
}
