package tables

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// While OnCellClicked is set a grid shows that its rows take taps (#1763): a
// press on a row shows the pressed state across the row and releases on lift,
// the row under the mouse shows the hover state layer, and the cursor over it
// is the pointer. GridOptions.HideTapFeedback turns it off.

// tapGrid is a 300x300 grid of 30 rows and columns a and b, 100 wide, with
// b pinned right so a row spans two bands, and the cells it reports clicked.
// Without onClick it has no OnCellClicked.
func tapGrid(t *testing.T, onClick bool) (*DataGrid, *[]CellID) {
	t.Helper()
	data := make([]map[string]any, 30)
	for i := range data {
		data[i] = map[string]any{"a": fmt.Sprintf("a%d", i), "b": fmt.Sprintf("b%d", i)}
	}
	g := newTestGrid(t, data, []*ColumnDef{{ColID: "a", Field: "a"}, {ColID: "b", Field: "b", Pinned: PinRight}})
	clicked := &[]CellID{}
	if onClick {
		g.SetOnCellClicked(func(id CellID) { *clicked = append(*clicked, id) })
	}
	layOut(t, g)
	return g, clicked
}

func touchAt(p geo.Position) *mobile.TouchEvent {
	return &mobile.TouchEvent{PointEvent: event.PointEvent{Position: p}}
}

func hoverAt(p geo.Position) *event.HoverEvent {
	return &event.HoverEvent{PointEvent: event.PointEvent{Position: p}}
}

// assertOverRow checks the pressed state's ripple lies over display row r,
// the grid's whole width.
func assertOverRow(t *testing.T, g *DataGrid, r int) {
	t.Helper()
	y, h := g.viewport.RowY(r)
	assert.Equal(t, geo.NewPos(0, g.bodyTop()+y-g.offset.Y), g.tapRipple.Position(), "the press is not on row %d", r)
	assert.Equal(t, geo.NewSize(g.Size().Width, h), g.tapRipple.Size(), "the press does not span row %d", r)
}

func TestDataGrid_TapFeedback_TouchPressShowsAndReleases(t *testing.T) {
	g, clicked := tapGrid(t, true)
	p := rowAt(g, 3)

	g.TouchDown(touchAt(p))
	assert.Equal(t, 3, g.PressedRow(), "a touch on row 3 shows no press")
	assert.True(t, g.tapRipple.Visible())
	assertOverRow(t, g, 3)

	g.TouchUp(touchAt(p))
	g.Tapped(&event.PointEvent{Position: p})
	assert.Equal(t, -1, g.PressedRow(), "the lift leaves the row pressed")
	require.Len(t, *clicked, 1)
	assert.Equal(t, 3, (*clicked)[0].Row)
}

func TestDataGrid_TapFeedback_MousePressShowsAndReleases(t *testing.T) {
	g, _ := tapGrid(t, true)
	p := rowAt(g, 4)

	g.MouseDown(pressAt(p, 0))
	assert.Equal(t, 4, g.PressedRow(), "a click on row 4 shows no press")
	assertOverRow(t, g, 4)
	g.MouseUp(pressAt(p, 0))
	assert.Equal(t, -1, g.PressedRow(), "the release leaves the row pressed")

	// A secondary button shows no press.
	g.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: p}, Button: desktop.MouseButtonSecondary})
	assert.Equal(t, -1, g.PressedRow(), "a right click shows a press")
	g.MouseUp(pressAt(p, 0))
}

// A held click taps while its press shows; the press stays until the
// release ends it.
func TestDataGrid_TapFeedback_HeldClickKeepsPress(t *testing.T) {
	g, clicked := tapGrid(t, true)
	p := rowAt(g, 2)
	g.MouseDown(pressAt(p, 0))
	g.LongPressed(&event.PointEvent{Position: p})
	require.Len(t, *clicked, 1)
	assert.Equal(t, 2, g.PressedRow(), "the held click's tap ended its press")
	g.MouseUp(pressAt(p, 0))
	assert.Equal(t, -1, g.PressedRow(), "the release did not end the held click's press")
}

// A tap with no press before it, from code or a driver that sent none, shows
// a press and its release. The test app runs the release at once, so what is
// left of it is where it showed.
func TestDataGrid_TapFeedback_TapWithoutPress(t *testing.T) {
	g, _ := tapGrid(t, true)
	g.Tapped(&event.PointEvent{Position: rowAt(g, 4)})
	assertOverRow(t, g, 4)
	assert.Equal(t, -1, g.PressedRow(), "a tap left its row pressed")
}

// A row the body's edge cuts shows its press inside the body only.
func TestDataGrid_TapFeedback_CutToTheBody(t *testing.T) {
	g, _ := tapGrid(t, true)
	y, h := g.viewport.RowY(5)
	bottom := g.bodyTop() + g.bodyHeight(g.Size().Height)
	require.Greater(t, g.bodyTop()+y+h, bottom, "row 5 is not cut by the body's end")
	g.TouchDown(touchAt(geo.NewPos(40, g.bodyTop()+y+2)))
	require.Equal(t, 5, g.PressedRow())
	assert.Equal(t, bottom, g.tapRipple.Position().Y+g.tapRipple.Size().Height, "the press runs past the body")
}

func TestDataGrid_TapFeedback_CancelledWhenTheTouchIsNotATap(t *testing.T) {
	for name, end := range map[string]func(g *DataGrid, p geo.Position){
		"drag": func(g *DataGrid, p geo.Position) {
			g.Dragged(dragTo(p.AddXY(0, -20), geo.Delta{DY: -20}))
		},
		"touch cancel": func(g *DataGrid, p geo.Position) { g.TouchCancel(touchAt(p)) },
		"hold":         func(g *DataGrid, p geo.Position) { g.LongPressed(&event.PointEvent{Position: p}) },
		"scroll": func(g *DataGrid, p geo.Position) {
			g.Scrolled(&event.ScrollEvent{PointEvent: event.PointEvent{Position: p}, Scrolled: geo.Delta{DY: -40}})
		},
		"disable": func(g *DataGrid, p geo.Position) { g.Disable() },
	} {
		t.Run(name, func(t *testing.T) {
			g, _ := tapGrid(t, true)
			p := rowAt(g, 3)
			g.TouchDown(touchAt(p))
			require.Equal(t, 3, g.PressedRow())
			end(g, p)
			assert.Equal(t, -1, g.PressedRow(), "the press stayed")
			assert.False(t, g.tapRipple.Visible(), "the press left a ripple")
		})
	}
}

// A mouse press that drags clicks nothing, whatever the drag does.
func TestDataGrid_TapFeedback_MouseDragCancels(t *testing.T) {
	g, _ := tapGrid(t, true)
	p := rowAt(g, 2)
	g.MouseDown(pressAt(p, 0))
	require.Equal(t, 2, g.PressedRow())
	g.Dragged(dragTo(p.AddXY(30, 0), geo.Delta{DX: 30}))
	assert.Equal(t, -1, g.PressedRow(), "a mouse drag kept the press")
	assert.False(t, g.tapRipple.Visible())
	g.DragEnd()
	g.MouseUp(pressAt(p, 0))
}

func TestDataGrid_TapFeedback_MouseLeavingCancels(t *testing.T) {
	g, _ := tapGrid(t, true)
	p := rowAt(g, 1)
	g.HoverMoved(hoverAt(p))
	g.MouseDown(pressAt(p, 0))
	require.Equal(t, 1, g.PressedRow())
	g.HoverOut()
	assert.Equal(t, -1, g.PressedRow(), "the mouse left and the press stayed")
	assert.False(t, g.tapRipple.Visible())
}

func TestDataGrid_TapFeedback_HoverAndCursor(t *testing.T) {
	g, _ := tapGrid(t, true)
	p := rowAt(g, 4)
	g.HoverMoved(hoverAt(p))
	assert.Equal(t, 4, g.RowHovered(), "the row under the mouse shows no hover")
	y, h := g.viewport.RowY(4)
	assert.Equal(t, geo.NewPos(0, g.bodyTop()+y), g.hoverTint.Position())
	assert.Equal(t, geo.NewSize(g.Size().Width, h), g.hoverTint.Size())
	assert.Equal(t, theme.Color(theme.ColorNameHover), g.hoverTint.FillColor(), "the hover is not the theme's hover state layer")
	assert.Equal(t, desktop.PointerCursor, g.Cursor(), "the cursor over a row is not the pointer")

	// The header keeps the default cursor, and its borders the resize one.
	g.HoverMoved(hoverAt(geo.NewPos(40, g.HeaderHeight()/2)))
	assert.Equal(t, -1, g.RowHovered(), "the header shows a row's hover")
	assert.Equal(t, desktop.DefaultCursor, g.Cursor())
	g.HoverMoved(hoverAt(borderAt(t, g)))
	assert.Equal(t, desktop.HResizeCursor, g.Cursor())

	g.HoverMoved(hoverAt(p))
	g.HoverOut()
	assert.Equal(t, -1, g.RowHovered(), "the hover stayed after the mouse left")
	assert.False(t, g.hoverTint.Visible())
}

// A scroll under a still mouse moves the hover to the row now under it, by
// part of a row, so the row's band is somewhere else on screen.
func TestDataGrid_TapFeedback_HoverFollowsScroll(t *testing.T) {
	g, _ := tapGrid(t, true)
	p := rowAt(g, 2)
	g.HoverMoved(hoverAt(p))
	require.Equal(t, 2, g.RowHovered())
	pitch, _ := g.viewport.RowY(1)
	g.Scrolled(&event.ScrollEvent{PointEvent: event.PointEvent{Position: p}, Scrolled: geo.Delta{DY: -pitch * 3 / 4}})
	require.Equal(t, pitch*3/4, g.offset.Y, "the body did not scroll")
	assert.Equal(t, 3, g.RowHovered(), "the row under the mouse is not the one that scrolled under it")
	assertTint(t, g, 3)
}

func assertTint(t *testing.T, g *DataGrid, r int) {
	t.Helper()
	y, _ := g.viewport.RowY(r)
	assert.Equal(t, g.bodyTop()+y-g.offset.Y, g.hoverTint.Position().Y, "the hover is not on row %d", r)
}

func TestDataGrid_TapFeedback_Off(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T) *DataGrid{
		"without OnCellClicked": func(t *testing.T) *DataGrid {
			g, _ := tapGrid(t, false)
			return g
		},
		"HideTapFeedback": func(t *testing.T) *DataGrid {
			g, _ := tapGrid(t, true)
			setOptions(g, func(o *GridOptions) { o.HideTapFeedback = true })
			return g
		},
		"disabled": func(t *testing.T) *DataGrid {
			g, _ := tapGrid(t, true)
			g.Disable()
			return g
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := setup(t)
			p := rowAt(g, 3)
			g.HoverMoved(hoverAt(p))
			assert.Equal(t, -1, g.RowHovered(), "a row shows hover")
			assert.False(t, g.hoverTint.Visible())
			assert.Equal(t, desktop.DefaultCursor, g.Cursor())
			g.TouchDown(touchAt(p))
			assert.Equal(t, -1, g.PressedRow(), "a touch shows a press")
			g.TouchUp(touchAt(p))
			g.MouseDown(pressAt(p, 0))
			assert.Equal(t, -1, g.PressedRow(), "a click shows a press")
			g.MouseUp(pressAt(p, 0))
			g.Tapped(&event.PointEvent{Position: p})
			assert.Equal(t, geo.Position{}, g.tapRipple.Position(), "a tap showed a press")
		})
	}
}

// A group header toggles its group, which is not a cell click: no press, no
// hover, no pointer there.
func TestDataGrid_TapFeedback_NotOnGroupHeader(t *testing.T) {
	data := []map[string]any{
		{"dept": "A", "name": "Alice"},
		{"dept": "B", "name": "Bob"},
	}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "dept", Width: 80}, {Field: "name", Width: 100}})
	g.API().SetRowGroupColumn("dept")
	g.SetOnCellClicked(func(CellID) {})
	layOut(t, g)
	require.True(t, g.IsGroupRow(0))
	p := rowAt(g, 0)
	g.HoverMoved(hoverAt(p))
	assert.Equal(t, -1, g.RowHovered(), "a group header shows hover")
	assert.Equal(t, desktop.DefaultCursor, g.Cursor())
	g.TouchDown(touchAt(p))
	assert.Equal(t, -1, g.PressedRow(), "a group header shows a press")

	// Alice's row, under it, does.
	g.TouchUp(touchAt(p))
	require.False(t, g.IsGroupRow(1))
	g.TouchDown(touchAt(rowAt(g, 1)))
	assert.Equal(t, 1, g.PressedRow())
}

// The two layers lie above every cell band, and above the rows kept in view at an
// edge, which cover the group headers. They stay off the headers by their place
// (TestDataGrid_TapFeedback_NotOnGroupHeader).
func TestDataGrid_TapFeedback_Layers(t *testing.T) {
	g, _ := tapGrid(t, true)
	objs := drawnBy(g).Objects()
	index := func(o any) int {
		for i, x := range objs {
			if x == o {
				return i
			}
		}
		return -1
	}
	hover, ripple := index(g.hoverTint), index(g.tapRipple)
	require.GreaterOrEqual(t, hover, 0, "the hover layer is not drawn")
	require.GreaterOrEqual(t, ripple, 0, "the press is not drawn")
	for _, band := range []any{g.pinnedLeftCells, g.scrollContent.Scroll(), g.pinnedRightCells} {
		assert.Less(t, index(band), hover)
		assert.Less(t, index(band), ripple)
	}
	assert.Less(t, index(g.groupRowOverlay), index(g.stuckLayer))
	assert.Less(t, index(g.stuckLayer), hover)
}
