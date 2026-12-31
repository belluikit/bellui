package tables

import (
	"bytes"
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/tables/v2/cell"
	"github.com/belluikit/bellui/x/tables/v2/pipeline"
)

// fallingRows has n rows whose price goes down from the first to the last.
func fallingRows(n int) []map[string]any {
	rows := make([]map[string]any, n)
	for i := range rows {
		rows[i] = map[string]any{"n": fmt.Sprint("row ", i), "v": (n - i) * 10, "k": []string{"x", "y"}[i%2]}
	}
	return rows
}

// pinGrid is a grid of n rows on screen, top and bottom of them pinned.
func pinGrid(t *testing.T, n, top, bottom int, change ...func(*DataGrid)) (*DataGrid, core.Canvas, []map[string]any) {
	t.Helper()
	test.NewTempApp(t)
	rows := fallingRows(n)
	g := priceGrid(rows)
	g.SetColumnDefs(append(g.ColumnDefs(), &ColumnDef{Field: "k"}))
	setOptions(g, func(o *GridOptions) { o.PinnedTopRows, o.PinnedBottomRows = top, bottom })
	for _, f := range change {
		f(g)
	}
	return g, onScreen(t, g), rows
}

func scrollTo(g *DataGrid, c core.Canvas, y float32) {
	g.scrollContent.ScrollTo(geo.NewPos(g.scrollContent.Scroll().Offset().X, y))
	drawFrame(g, c)
}

func shownSources(g *DataGrid) []int { return g.pipe.Index().Indices() }

func TestPinnedRows_KeepTheirPlace(t *testing.T) {
	sorted := func(g *DataGrid) { g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending}) }
	for name, tc := range map[string]struct {
		n, top, bottom int
		change         func(*DataGrid)
		want           []int
	}{
		"plain":                {6, 2, 1, func(*DataGrid) {}, []int{0, 1, 2, 3, 4, 5}},
		"sorted":               {6, 2, 1, sorted, []int{0, 1, 4, 3, 2, 5}},
		"filtered":             {6, 2, 1, func(g *DataGrid) { g.API().SetColumnFilter("v", func(v any) bool { return v == 30 }) }, []int{0, 1, 3, 5}},
		"none left":            {6, 2, 1, func(g *DataGrid) { g.API().SetQuickFilter("nothing") }, []int{0, 1, 5}},
		"paged":                {8, 1, 1, func(g *DataGrid) { sorted(g); g.API().EnablePagination(4); g.API().SetPage(1) }, []int{0, 2, 1, 7}},
		"grouped":              {6, 1, 1, func(g *DataGrid) { g.API().SetRowGroupColumn("k") }, []int{0, -1, 1, 3, -1, 2, 4, 5}},
		"too many":             {3, 2, 2, sorted, []int{0, 1, 2}},
		"negative":             {3, -1, -2, sorted, []int{2, 1, 0}},
		"one of them negative": {3, -1, 1, sorted, []int{1, 0, 2}},
	} {
		t.Run(name, func(t *testing.T) {
			g, _, _ := pinGrid(t, tc.n, tc.top, tc.bottom, tc.change)
			got := shownSources(g)
			for i, src := range got {
				got[i] = max(src, -1) // a group header
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// Setting the counts on a grid on screen shows at once, also when the data grows.
func TestPinnedRows_SetLater(t *testing.T) {
	g, c, _ := pinGrid(t, 6, 0, 0, func(g *DataGrid) {
		g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
	})
	setOptions(g, func(o *GridOptions) { o.PinnedTopRows = 1 })
	drawFrame(g, c)
	assert.Equal(t, []int{0, 5, 4, 3, 2, 1}, shownSources(g))
	setOptions(g, func(o *GridOptions) { o.PinnedBottomRows = 1 })
	assert.Equal(t, []int{0, 4, 3, 2, 1, 5}, shownSources(g))
	g.SetLength(func() int { return 4 })
	g.RefreshData()
	assert.Equal(t, []int{0, 2, 1, 3}, shownSources(g))
}

// A pivot table's rows are not the data's, so none is pinned.
func TestPinnedRows_NotInAPivotTable(t *testing.T) {
	g, _, _ := pinGrid(t, 6, 1, 1)
	g.pivotTransform = &pipeline.PivotTransform{}
	assert.False(t, g.rowPinned(0))
	for _, tr := range g.buildTransforms(true) {
		switch tr.(type) {
		case pinned, unpinned:
			t.Errorf("%T is applied", tr)
		}
	}
}

// Group headers and tree nodes are known by their place among the rows the
// transforms made, which the pinned rows and the page shift.
func TestPinnedRows_BesideGroupsAndTrees(t *testing.T) {
	sum := pipeline.AggSum
	g, _, _ := pinGrid(t, 9, 1, 1, func(g *DataGrid) {
		g.ColumnDefs()[1].AggFunc = &sum
		g.ResolveColumns()
		g.API().SetRowGroupColumn("k")
	})
	heads := func() (out []int) {
		for row := range g.RowCount() {
			if g.IsGroupRow(row) {
				_, n, _, _ := g.GroupRowInfo(row)
				out = append(out, row, n)
			}
		}
		return out
	}
	assert.Equal(t, []int{1, 4, 6, 3}, heads())
	assert.NotEmpty(t, g.GroupRowAggregates(1))
	assert.Empty(t, g.GroupRowAggregates(0))
	assert.Empty(t, g.GroupRowAggregates(2))
	g.API().EnablePagination(5)
	g.API().SetPage(1)
	assert.Equal(t, []int{1, 3}, heads())
	g.API().SetPage(0)
	assert.Equal(t, []int{1, 4}, heads(), "the pinned row after the page isn't the next header")
	assert.Equal(t, 2, g.PageCount(), "9 rows and headers in pages of 5, without the pinned ones")
	g.API().EnablePagination(3)
	assert.Equal(t, 3, g.PageCount())
	assert.Equal(t, -1, g.pageForSource(0), "it is on each page")

	test.NewTempApp(t)
	rows := []map[string]any{{"id": 0, "up": -1}, {"id": 1, "up": -1}, {"id": 2, "up": 1}, {"id": 3, "up": -1}}
	tree := NewDataGrid([]*ColumnDef{{Field: "id"}}, func() int { return 4 }, func(i int) any { return rows[i] })
	setOptions(tree, func(o *GridOptions) { o.PinnedTopRows, o.PinnedBottomRows = 1, 1 })
	tree.API().SetTreeData(
		func(r any) any { return r.(map[string]any)["id"] },
		func(r any) int { return r.(map[string]any)["up"].(int) })
	assert.False(t, tree.IsTreeRow(0))
	_, kids, _ := tree.TreeRowInfo(1)
	assert.True(t, kids)
	tree.ToggleTreeNode(1)
	depth, _, _ := tree.TreeRowInfo(2)
	assert.Equal(t, 1, depth)
	assert.False(t, tree.IsTreeRow(3))
}

// crop is the picture of a part of the grid's body: from x0, short of the scroll
// bar, and from height y0 to y1.
func crop(g *DataGrid, c core.Canvas, x0, y0, y1 float32) []byte {
	img := c.Capture()
	scale := float32(img.Bounds().Dx()) / c.Size().Width
	at := bellui.CurrentApp().Driver().AbsolutePositionForObject(g).Add(geo.NewPos(0, g.bodyTop()))
	var out []byte
	r := image.Rect(int((at.X+x0)*scale), int((at.Y+y0)*scale), int((at.X+300)*scale), int((at.Y+y1)*scale))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			out = append(out, byte(r>>8), byte(g>>8), byte(b>>8))
		}
	}
	return out
}

// However far the body scrolls, the pinned rows look as they do at their own
// places, and the body doesn't draw them there too.
func TestPinnedRows_StayInView(t *testing.T) {
	for name, change := range map[string]func(*DataGrid){
		"plain":            func(*DataGrid) {},
		"sideways columns": func(g *DataGrid) { g.API().SetColumnPinned("n", PinLeft) },
		"checkboxes":       func(g *DataGrid) { setOptions(g, func(o *GridOptions) { o.CheckboxSelection = true }) },
		"alternating":      func(g *DataGrid) { setOptions(g, func(o *GridOptions) { o.RowAlternation = true }) },
	} {
		t.Run(name, func(t *testing.T) {
			g, c, _ := pinGrid(t, 40, 2, 1, change)
			_, _, above, below := g.pinnedInView(g.bodyRoom())
			require.Equal(t, 2*g.rowHeight()+2*g.cellPadding(), above)
			above -= g.cellPadding() // the line is at the row's end
			room := g.bodyRoom()
			scrollTo(g, c, 1e6)
			end := g.offset.Y
			require.Positive(t, end)
			assert.Len(t, g.stuckRows(), 2, "the last row is at its own place")

			scrollTo(g, c, 0)
			first := crop(g, c, 0, 0, above-2)
			scrollTo(g, c, end)
			last := crop(g, c, 0, room-below+g.cellPadding()+1, room-1)
			assert.False(t, bytes.Equal(first, crop(g, c, 0, 2*above, 3*above-2)))

			for _, y := range []float32{1, 57, end / 2, end - 1, end} {
				scrollTo(g, c, y)
				assert.True(t, bytes.Equal(first, crop(g, c, 0, 0, above-2)), "top at %v", y)
				assert.True(t, bytes.Equal(last, crop(g, c, 0, room-below+g.cellPadding()+1, room-1)), "bottom at %v", y)
				for _, s := range g.stuckRows() {
					assert.True(t, g.RowIsGap(s.row))
					assert.False(t, rawRowAccess{g}.RowIsGap(s.row))
				}
				if y < end {
					assert.Len(t, g.stuckRows(), 3)
				}
			}
		})
	}
}

// Rows that would leave no room for another one scroll.
func TestPinnedRows_LeaveRoom(t *testing.T) {
	g, c, _ := pinGrid(t, 60, 30, 5)
	top, bottom, above, below := g.pinnedInView(g.bodyRoom())
	assert.Zero(t, bottom)
	assert.Positive(t, top)
	assert.LessOrEqual(t, above+below, g.bodyRoom()-g.rowHeight())
	assert.Greater(t, above+below, g.bodyRoom()-2*g.rowHeight()-2*g.cellPadding())
	scrollTo(g, c, 900)
	assert.Len(t, g.stuckRows(), top)

	setOptions(g, func(o *GridOptions) { o.PinnedTopRows, o.PinnedBottomRows = 1, 30 })
	top, bottom, _, _ = g.pinnedInView(g.bodyRoom())
	assert.Equal(t, 1, top)
	assert.Positive(t, bottom)
	assert.Less(t, bottom, 30)
}

// drawnPos is a place on display row row's second column, where that is drawn.
func drawnPos(g *DataGrid, row int) geo.Position {
	y, _ := g.drawnRowY(row)
	return geo.NewPos(100, g.bodyTop()+y+g.rowHeight()/2)
}

// The mouse finds a row where it is drawn, and its hover and press show there.
func TestPinnedRows_TakeTheMouse(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 1, 1, func(g *DataGrid) { g.SetOnCellClicked(func(CellID) {}) })
	scrollTo(g, c, 300)
	for _, row := range []int{0, 39, g.viewport.RowAtY(300 + 100)} {
		pos := drawnPos(g, row)
		assert.Equal(t, CellID{Row: row, Col: 1}, g.cellAtPosition(pos))
		g.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: pos}, Button: desktop.MouseButtonPrimary})
		assert.Equal(t, row, g.selectedCell.Row)
		assert.Equal(t, row, g.PressedRow())
		g.MouseUp(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: pos}, Button: desktop.MouseButtonPrimary})
		g.HoverMoved(hoverAt(pos))
		drawFrame(g, c)
		y, _ := g.drawnRowY(row)
		assert.Equal(t, g.bodyTop()+y, g.hoverTint.Position().Y)
		assert.Equal(t, g.rowHeight(), g.hoverTint.Size().Height)
		at, _ := g.cellWidgetRect(CellID{Row: row})
		assert.Equal(t, g.bodyTop()+y, at.Y)
		at, _ = g.cellRealizeRect(row, 0)
		assert.Equal(t, g.bodyTop()+y, at.Y)
	}

	// A row partly under a pinned one is tinted as far as it shows.
	_, _, above, below := g.pinnedInView(g.bodyRoom())
	under := g.viewport.RowAtY(300 + above)
	pos, size, ok := g.rowBand(under)
	require.True(t, ok)
	assert.Equal(t, g.bodyTop()+above-g.cellPadding(), pos.Y)
	assert.Less(t, size.Height, g.rowHeight())
	pos, size, ok = g.rowBand(g.viewport.RowAtY(300 + g.bodyRoom() - below))
	require.True(t, ok)
	assert.InDelta(t, g.bodyTop()+g.bodyRoom()-below+g.cellPadding(), pos.Y+size.Height, 0.01)
	_, _, ok = g.rowBand(5)
	assert.False(t, ok)
	assert.Equal(t, -1, g.bodyRowAt(geo.NewPos(100, 2)), "the header")

	setOptions(g, func(o *GridOptions) { o.PinnedTopRows, o.PinnedBottomRows = 2, 2 })
	drawFrame(g, c)
	for _, row := range []int{0, 38, 39} {
		p := drawnPos(g, row).Add(geo.NewPos(0, g.rowHeight()/2+2))
		assert.Equal(t, row, g.bodyRowAt(p), "in the gap under row %d", row)
	}
}

// The keyboard cursor's row is brought out from under the pinned ones.
func TestPinnedRows_DoNotCoverTheCursor(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 2, 2)
	_, _, above, below := g.pinnedInView(g.bodyRoom())
	for _, row := range []int{30, 10, 37, 2, 20} {
		g.scrollToCell(CellID{Row: row})
		drawFrame(g, c)
		y, h := g.drawnRowY(row)
		assert.GreaterOrEqual(t, y, above, "row %d", row)
		assert.LessOrEqual(t, y+h, g.bodyRoom()-below+0.01, "row %d", row)
	}
	g.takeHold(0, 0)
	require.True(t, g.rowTint.Visible())
	assert.Equal(t, g.bodyTop(), g.rowTint.Position().Y, "a held row's tint is on it")
	g.endHold()
	at := g.offset
	for _, row := range []int{0, 1, 38, 39} {
		g.scrollToCell(CellID{Row: row})
		assert.Equal(t, at, g.offset, "row %d is in view", row)
	}
}

// The user can't move a pinned row, nor another one to its place.
func TestPinnedRows_AreNotMoved(t *testing.T) {
	g, _, _ := pinGrid(t, 6, 1, 1, func(g *DataGrid) { setOptions(g, func(o *GridOptions) { o.RowDragEnabled = true }) })
	var moved []int
	g.SetOnRowMoved(func(from, to int) { moved = append(moved, from, to) })
	for _, m := range [][2]int{{0, 1}, {1, -1}, {5, -1}, {4, 1}} {
		g.selectCell(CellID{Row: m[0]})
		assert.True(t, g.moveFocusedRow(m[1]))
	}
	assert.Empty(t, moved)
	assert.Empty(t, g.accessibleMoveActions(0))
	assert.Empty(t, g.accessibleMoveActions(5))
	assert.Len(t, g.accessibleMoveActions(1), 1)
	assert.Len(t, g.accessibleMoveActions(4), 1)
	assert.Len(t, g.accessibleMoveActions(2), 2)

	for row, moves := range map[int]bool{0: false, 2: true} {
		g.takeHold(row, drawnPos(g, row).Y)
		g.decideHold(g.rowLiftLayer.holdCover, &event.DragEvent{Dragged: geo.NewDelta(0, 20)})
		assert.Equal(t, moves, g.lift.active)
		g.endLift()
		g.endHold()
		h := &rowHandle{grid: g, row: row}
		h.ExtendBaseWidget(h)
		h.Dragged(&event.DragEvent{Dragged: geo.NewDelta(0, 20)})
		assert.Equal(t, moves, g.lift.active)
		g.endLift()
	}
	g.dragRow = -1

	press := func(row int) {
		g.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: drawnPos(g, row)}, Button: desktop.MouseButtonPrimary})
	}
	press(0)
	assert.Equal(t, -1, g.dragRow)
	press(3)
	require.Equal(t, 3, g.dragRow)
	g.liftRow(drawnPos(g, 3).Y)
	g.moveLift(0)
	assert.Equal(t, 1, g.liftTarget())
	g.moveLift(5000)
	assert.Equal(t, 4, g.liftTarget())
	g.dropLift()
	assert.Equal(t, []int{3, 4}, moved)
}

// An expanded row's detail stays at the row's own place.
func TestPinnedRows_WithADetail(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 1, 0, func(g *DataGrid) {
		g.SetMasterDetail(MasterDetailConfig{Enabled: true, DetailHeight: 50, DetailRenderer: func(int) core.CanvasObject { return nil }})
	})
	g.ToggleDetail(0)
	scrollTo(g, c, 20)
	require.Len(t, g.stuckRows(), 1)
	assert.Equal(t, g.rowHeight(), g.stuckRows()[0].h)
	_, _, above, _ := g.pinnedInView(g.bodyRoom())
	assert.Equal(t, g.rowHeight()+g.cellPadding(), above)
	assert.False(t, g.RowIsGap(0), "the body draws its detail")
	assert.Equal(t, 0, g.swipeRowAt(drawnPos(g, 0)))
	assert.Equal(t, -1, g.swipeRowAt(geo.NewPos(100, g.bodyTop()+g.rowHeight()+10)), "in the detail")
	assert.Equal(t, -1, g.bodyRowAt(geo.NewPos(100, g.bodyTop()+g.rowHeight()+10)), "in the detail")
	assert.Equal(t, 0, g.detailToggleAt(geo.NewPos(3, g.bodyTop()+5)))
}

// The row being edited is whole and in view wherever its place goes, beside the
// pinned rows, with its editor over it (#2288).
func TestEditedRow_StaysInView(t *testing.T) {
	for name, pins := range map[string][2]int{"alone": {0, 0}, "beside pinned rows": {2, 1}} {
		t.Run(name, func(t *testing.T) {
			g, c, rows := pinGrid(t, 40, pins[0], pins[1])
			_, _, above, below := g.pinnedInView(g.bodyRoom())
			g.StartEditing(CellID{Row: 3, Col: 0})
			check := func(atTop, atBottom bool) {
				t.Helper()
				drawFrame(g, c)
				row := g.EditingCell().Row
				require.Equal(t, 3, g.sourceRow(row))
				y, h := g.drawnRowY(row)
				own, _ := g.viewport.RowY(row)
				switch {
				case atTop:
					assert.Equal(t, above, y)
				case atBottom:
					assert.Equal(t, g.bodyRoom()-below-h, y)
				default:
					assert.Equal(t, own-g.offset.Y, y)
				}
				assert.True(t, g.editClip.Visible())
				at := g.editClip.Position().Add(g.editWidget.Position())
				assert.Equal(t, g.bodyTop()+y, at.Y)
				assert.Equal(t, row, g.bodyRowAt(geo.NewPos(100, at.Y+5)))
			}
			cells := func(src int) []byte {
				y, h := g.drawnRowY(g.displayRowForSource(src))
				return crop(g, c, 90, y+2, y+h-8)
			}
			check(false, false)
			own := cells(3)
			assert.False(t, bytes.Equal(own, cells(4)))
			for y := float32(0); y < 1200; y += 97 {
				scrollTo(g, c, y)
				own, _ := g.viewport.RowY(3)
				check(own-y < above, false)
			}
			scrollTo(g, c, 0)
			g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
			check(false, true)
			assert.True(t, bytes.Equal(own, cells(3)), "it isn't the row")
			rows[3]["v"] = 0
			g.API().RefreshRow(3)
			check(false, false)
			rows[3]["v"] = 9999
			g.RefreshData()
			check(false, true)

			n := len(g.stuckRows())
			g.commitEdit("typed")
			drawFrame(g, c)
			assert.Equal(t, "typed", rows[3]["n"])
			assert.Len(t, g.stuckRows(), n-1)
		})
	}
}

// What is drawn at the edge is the row itself, its other cells beside the editor.
func TestEditedRow_IsDrawnWhole(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 0, 0)
	h := g.rowHeight()
	g.StartEditing(CellID{Row: 0, Col: 0})
	scrollTo(g, c, 0)
	own := crop(g, c, 90, 2, h-2)
	scrollTo(g, c, 400)
	assert.True(t, bytes.Equal(own, crop(g, c, 90, 2, h-2)))
	g.StopEditing()
	drawFrame(g, c)
	assert.False(t, bytes.Equal(own, crop(g, c, 90, 2, h-2)))
}

// The copy leaves the scroll bars in view, on the side they are on.
func TestStuckRows_LeaveTheScrollBars(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 1, 1, func(g *DataGrid) { g.API().SetColumnWidth("v", 900) })
	scrollTo(g, c, 200)
	right, bottom := g.scrollBarInsets(g.scrollContent.Scroll().Size())
	require.Positive(t, right)
	require.Positive(t, bottom)
	assert.Equal(t, g.scrollContent.Scroll().Size().Height-bottom, g.bodyRoom())
	copies := test.WidgetRenderer(g.stuckLayer).(*stuckRowsRenderer).copies
	require.Len(t, copies, 2)
	for i, s := range g.stuckRows() {
		clip := test.WidgetRenderer(copies[i]).(*rowSwipeLayerRenderer).clip
		assert.Equal(t, g.Size().Width-right, clip.Size().Width)
		assert.Equal(t, s.y, clip.Position().Y)
	}
}

// A pinned row's grip is grey and says why, and a hold there moves nothing.
func TestPinnedRows_HaveAGreyGrip(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 1, 0, func(g *DataGrid) {
		g.SetColumnDefs([]*ColumnDef{{ColID: "h", RowDragHandle: true, Width: 40}, {Field: "n", Width: 100}})
		setOptions(g, func(o *GridOptions) { o.RowDragEnabled = true })
	})
	scrollTo(g, c, 100)
	grip := func(row int) geo.Position { return geo.NewPos(20, drawnPos(g, row).Y) }
	assert.Equal(t, 0, g.greyGripAt(grip(0)))
	assert.Equal(t, -1, g.greyGripAt(grip(5)))
	assert.Equal(t, -1, g.greyGripAt(drawnPos(g, 0)), "not on the grip")
	assert.False(t, g.holdHasResult(grip(0)))
	assert.True(t, g.holdHasResult(grip(5)))

	icon := func(row int) string {
		r := &rowHandleRenderer{grid: g}
		h := r.CreateCell().(*rowHandle)
		r.UpdateCell(h, cell.Params{RowIndex: row})
		assert.Equal(t, row > 0, h.ClaimsDrag(geo.Delta{}))
		return h.icon.Resource().Name()
	}
	assert.NotEqual(t, icon(5), icon(0))

	g.Tapped(&event.PointEvent{Position: grip(5)})
	assert.Nil(t, g.reorderHint)
	g.Tapped(&event.PointEvent{Position: grip(0)})
	require.NotNil(t, g.reorderHint)
	assert.Equal(t, "Pinned rows can't be reordered", g.reorderHint.Text())
}

// Editing a pinned row leaves it where it is, drawn once.
func TestEditedRow_ThatIsPinned(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 2, 1)
	scrollTo(g, c, 300)
	before := g.stuckRows()
	g.StartEditing(CellID{Row: 1, Col: 0})
	drawFrame(g, c)
	assert.Equal(t, before, g.stuckRows())
}

// A line parts the rows at an edge from those that scroll under them.
func TestStuckRows_HaveALine(t *testing.T) {
	g, c, _ := pinGrid(t, 40, 1, 1)
	lines := func() (out []float32) {
		for _, o := range drawnBy(g.stuckLayer).Objects() {
			if l, ok := o.(*canvas.Rectangle); ok && l.Size().Height == 1 {
				out = append(out, l.Position().Y)
			}
		}
		return out
	}
	bottom := g.stuckRows()[0].y
	assert.Equal(t, []float32{bottom}, lines(), "the first row is at its own place")
	scrollTo(g, c, 100)
	assert.Equal(t, []float32{g.rowHeight() - 1, bottom}, lines())
	setOptions(g, func(o *GridOptions) { o.HideSeparators = true })
	drawFrame(g, c)
	assert.Empty(t, lines())
}

// Group headers scroll under the pinned rows, and new values show in these.
func TestPinnedRows_ShowNewValues(t *testing.T) {
	g, c, rows := pinGrid(t, 40, 1, 0, func(g *DataGrid) { g.API().SetRowGroupColumn("k") })
	scrollTo(g, c, 60)
	before := crop(g, c, 0, 0, g.rowHeight()-2)
	for _, change := range []func(){
		func() { g.RefreshData() },
		func() { g.API().RefreshRow(0) },
	} {
		rows[0]["n"] = rows[0]["n"].(string) + "!"
		change()
		drawFrame(g, c)
		now := crop(g, c, 0, 0, g.rowHeight()-2)
		assert.False(t, bytes.Equal(before, now))
		before = now
	}
}

// A right-to-left grid draws the copy as it draws the row, clear of the bar.
func TestPinnedRows_RightToLeft(t *testing.T) {
	setup := func(g *DataGrid) { setOptions(g, func(o *GridOptions) { o.PinnedTopRows = 1 }) }
	gridDirectionsRows(t, 40, geo.NewSize(360, 300), setup, func(t *testing.T, rtl bool, g *DataGrid, w bellui.Window) {
		c := w.Canvas()
		bar, _ := g.scrollBarInsets(g.scrollContent.Scroll().Size())
		pic := func() []byte {
			img := c.Capture()
			at := bellui.CurrentApp().Driver().AbsolutePositionForObject(g).Add(geo.NewPos(0, g.bodyTop()))
			var out []byte
			for y := int(at.Y) + 1; y < int(at.Y+g.rowHeight())-2; y++ {
				for x := int(at.X+bar) + 1; x < int(at.X+g.Size().Width-bar)-1; x++ {
					r, g, b, _ := img.At(x, y).RGBA()
					out = append(out, byte(r>>8), byte(g>>8), byte(b>>8))
				}
			}
			return out
		}
		own := pic()
		scrollTo(g, c, 200)
		require.Len(t, g.stuckRows(), 1)
		assert.True(t, bytes.Equal(own, pic()))

		copies := drawnBy(g.stuckLayer).(*stuckRowsRenderer).copies
		clip := drawnBy(copies[0]).(*rowSwipeLayerRenderer).clip
		want := float32(0)
		if rtl {
			want = bar
		}
		assert.Equal(t, want, clip.Position().X)
		for _, o := range drawnBy(g.stuckLayer).Objects()[:1] {
			assert.Equal(t, want, o.Position().X)
		}
		assert.False(t, copies[0].cover.Visible(), "it takes no input")
	})
}
