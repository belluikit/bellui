package layout

import (
	"math"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with Layout interface
var _ core.Layout = (*gridWrapLayout)(nil)

type gridWrapLayout struct {
	CellSize geo.Size
	colCount int
	rowCount int
}

// NewGridWrapLayout returns a new GridWrapLayout instance
func NewGridWrapLayout(size geo.Size) core.Layout {
	return &gridWrapLayout{size, 1, 1}
}

// Layout is called to pack all child objects into a specified size.
// For a GridWrapLayout this will attempt to lay all the child objects in a row
// and wrap to a new row if the size is not large enough.
// Under a right-to-left layout the rows fill from the right edge (#1372).
func (g *gridWrapLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	padding := theme.Padding()
	g.colCount = g.columns(size.Width)
	g.rowCount = 0

	i, x, y := 0, float32(0), float32(0)
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		if i%g.colCount == 0 {
			g.rowCount++
		}

		child.Move(geo.NewPos(x, y))
		child.Resize(g.CellSize)

		if (i+1)%g.colCount == 0 {
			x = 0
			y += g.CellSize.Height + padding
		} else {
			x += g.CellSize.Width + padding
		}
		i++
	}
	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}

// columns is how many cells fit side by side in width, at least one.
func (g *gridWrapLayout) columns(width float32) int {
	if width <= g.CellSize.Width {
		return 1
	}
	padding := theme.Padding()
	return int(math.Floor(float64(width+padding) / float64(g.CellSize.Width+padding)))
}

// HeightForWidth returns the height of the rows it takes to show every cell in
// width.
//
// Since: 2.0
func (g *gridWrapLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	count := 0
	for _, child := range objects {
		if child.Visible() {
			count++
		}
	}
	cols := g.columns(width)
	return g.height((count + cols - 1) / cols)
}

// height is the height of rows, at least one.
func (g *gridWrapLayout) height(rows int) float32 {
	rows = max(rows, 1)
	return g.CellSize.Height*float32(rows) + float32(rows-1)*theme.Padding()
}

// MinSize finds the smallest size that satisfies all the child objects.
// For a GridWrapLayout this is simply the specified cellsize as a single column
// layout has no padding. The returned size does not take into account the number
// of columns as this layout re-flows dynamically.
func (g *gridWrapLayout) MinSize(objects []core.CanvasObject) geo.Size {
	return geo.NewSize(g.CellSize.Width, g.height(g.rowCount))
}
