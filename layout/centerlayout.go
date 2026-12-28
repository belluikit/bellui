package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// Declare conformity with Layout interface
var _ core.Layout = (*centerLayout)(nil)

type centerLayout struct{}

// NewCenterLayout creates a new CenterLayout instance
func NewCenterLayout() core.Layout {
	return &centerLayout{}
}

// Layout is called to pack all child objects into a specified size.
// For CenterLayout this sets all children to their minimum size, centered within the space.
// A core.FitWidther, such as wrapping text, gets its FitWidth instead, up to the
// container's width, and the height it needs at that width (#1198).
func (c *centerLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	for _, child := range objects {
		childSize := fitSize(child, size.Width)
		child.Resize(childSize)
		child.Move(geo.NewPos((size.Width-childSize.Width)/2, (size.Height-childSize.Height)/2))
	}
}

// HeightForWidth returns the height of the tallest child, each at the width
// Layout gives it.
//
// Since: 2.0
func (c *centerLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	height := float32(0)
	for _, child := range objects {
		if child.Visible() {
			height = geo.Max(height, fitSize(child, width).Height)
		}
	}
	return height
}

// MinSize finds the smallest size that satisfies all the child objects.
// For CenterLayout this is determined simply as the MinSize of the largest child.
func (c *centerLayout) MinSize(objects []core.CanvasObject) geo.Size {
	minSize := geo.NewSize(0, 0)
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		minSize = minSize.Max(child.MinSize())
	}

	return minSize
}
