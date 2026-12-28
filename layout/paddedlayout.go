package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with Layout interface
var _ core.Layout = (*paddedLayout)(nil)

type paddedLayout struct{}

// Layout is called to pack all child objects into a specified size.
// For PaddedLayout this sets all children to the full size passed minus padding all around.
func (l paddedLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	padding := theme.Padding()
	pos := geo.NewSquareOffsetPos(padding)
	siz := geo.NewSize(size.Width-2*padding, size.Height-2*padding)
	for _, child := range objects {
		child.Resize(siz)
		child.Move(pos)
	}
}

// HeightForWidth returns the height the tallest child needs in width less the
// padding, plus the padding.
//
// Since: 2.0
func (l paddedLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	padding := theme.Padding()
	return tallest(objects, width-2*padding) + 2*padding
}

// WidthForHeight is the most width any child would like at height less the
// padding, plus the padding: see [core.WidthForHeighter].
//
// Since: 2.0
func (l paddedLayout) WidthForHeight(objects []core.CanvasObject, height float32) float32 {
	padding := theme.Padding()
	if w := widestAt(objects, height-2*padding); w > 0 {
		return w + 2*padding
	}
	return 0
}

// MinSize finds the smallest size that satisfies all the child objects.
// For PaddedLayout this is determined simply as the MinSize of the largest child plus padding all around.
func (l paddedLayout) MinSize(objects []core.CanvasObject) (min geo.Size) {
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		min = min.Max(child.MinSize())
	}
	min = min.Add(geo.NewSquareSize(2 * theme.Padding()))
	return min
}

// NewPaddedLayout creates a new PaddedLayout instance
//
// Since: 1.0
func NewPaddedLayout() core.Layout {
	return paddedLayout{}
}
