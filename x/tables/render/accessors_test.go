package render

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

func TestLoadingOverlay_Message(t *testing.T) {
	test.NewTempApp(t)
	text := func(o *LoadingOverlay) string {
		return test.WidgetRenderer(o).Objects()[1].(*canvas.Text).Text()
	}
	o := NewLoadingOverlay()
	assert.Equal(t, "Loading...", o.Message())
	o.SetMessage("Computing...")
	assert.Equal(t, "Computing...", text(o), "set before it was drawn")
	w := test.NewTempWindow(t, o)
	o.SetMessage("Sorting...")
	assert.Equal(t, "Sorting...", o.Message())
	test.Frame(w.Canvas())
	assert.Equal(t, "Sorting...", text(o))
}

// What a part is made for is read through methods.
func TestParts_Accessors(t *testing.T) {
	test.NewTempApp(t)
	grid := &fakeGrid{}
	view := &Viewport{}
	cells := NewCellsWidget(grid, view, NewCellPool())
	assert.Same(t, grid, cells.Grid())
	assert.Same(t, grid, NewGroupRowOverlay(grid, view).Grid())
	pinned := NewPinnedCellsWidget(grid, PinnedRight, NewCellPool(), view)
	assert.Same(t, grid, pinned.Grid())
	assert.Equal(t, PinnedRight, pinned.Side())
	assert.Same(t, cells, NewScrollContainer(cells).Scroll().Content())

	region := NewClipRegion()
	region.Resize(geo.NewSquareSize(30))
	assert.Equal(t, geo.NewSquareSize(30), region.Container().Size())

	layer := NewOverlayLayer()
	layer.ShowHover(geo.NewPos(1, 2), geo.NewSquareSize(3))
	layer.ShowFocus(geo.NewPos(4, 5), geo.NewSquareSize(6))
	layer.SetSelections([]selectionRect{{geo.NewPos(7, 8), geo.NewSquareSize(9)}}, color.Black)
	assert.Equal(t, geo.NewPos(1, 2), layer.HoverRect().Position())
	assert.Equal(t, geo.NewPos(4, 5), layer.FocusRect().Position())
	assert.Equal(t, geo.NewPos(7, 8), layer.SelectionRects()[0].Position())
	layer.SelectionRects()[0] = nil
	assert.NotNil(t, layer.SelectionRects()[0], "the list is a copy")
}
