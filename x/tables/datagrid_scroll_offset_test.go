package tables

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An offset set on a laid-out grid reads back as set, clamped to the rows, and
// scrolls every band; the horizontal offset stays (#2057).
func TestDataGrid_ScrollToOffset(t *testing.T) {
	gridDirectionsRows(t, 200, geo.NewSize(600, 300), nil, func(t *testing.T, _ bool, g *DataGrid, _ bellui.Window) {
		s := g.scrollContent.Scroll()
		g.scrollContent.ScrollTo(geo.NewPos(g.flipScrollX(40), 0))
		require.Equal(t, float32(40), g.ScrollOffsetX())

		g.ScrollToOffset(1234.5)
		assert.Equal(t, float32(1234.5), g.GetScrollOffset())
		assert.Equal(t, float32(1234.5), s.Offset().Y, "the body is there too")
		assert.Equal(t, float32(40), g.ScrollOffsetX(), "sideways it stays")
		y, h := g.viewport.RowY(g.viewport.VisibleRows.Min)
		assert.True(t, y <= 1234.5 && y+h+g.cellPadding() >= 1234.5, "the rows there are the visible ones")

		g.ScrollToOffset(-10)
		assert.Zero(t, g.GetScrollOffset())

		g.ScrollToOffset(1e9)
		bottom := g.cellsWidget.MinSize().Height - s.Size().Height
		assert.Equal(t, bottom, g.GetScrollOffset(), "past the end is the end")

		g.Refresh()
		assert.Equal(t, bottom, g.GetScrollOffset(), "a refresh keeps it")
	})
}

// An offset set before the first layout shows once the grid is laid out,
// clamped to the size it gets, and sideways the grid still opens at its first
// column.
func TestDataGrid_ScrollToOffsetBeforeLayout(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, tt := range []struct {
			name string
			set  float32
		}{{"within the rows", 1000}, {"past the end", 1e9}} {
			name := "ltr " + tt.name
			if rtl {
				name = "rtl " + tt.name
			}
			t.Run(name, func(t *testing.T) {
				g := newTestGrid(t, manyRows(200), []*ColumnDef{{Field: "n", Width: 300}, {ColID: "m", Field: "n", Width: 500}})
				g.ScrollToOffset(tt.set)

				dir := bellui.DirectionLTR
				if rtl {
					dir = bellui.DirectionRTL
				}
				w := test.NewTempWindow(t, container.NewDirectionScope(g, dir))
				w.Resize(geo.NewSize(400, 300))

				bottom := g.cellsWidget.MinSize().Height - g.scrollContent.Scroll().Size().Height
				assert.Equal(t, min(tt.set, bottom), g.GetScrollOffset())
				assert.Equal(t, g.GetScrollOffset(), g.scrollContent.Scroll().Offset().Y)
				assert.Zero(t, g.ScrollOffsetX())
			})
		}
	}
}
