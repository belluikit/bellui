package layout

import (
	"slices"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with Layout interface
var _ core.Layout = (*borderLayout)(nil)

type borderLayout struct {
	top, bottom, left, right core.CanvasObject
}

// NewBorderLayout creates a new BorderLayout instance with top, bottom, left
// and right objects set. All other items in the container will fill the remaining space in the middle.
// Multiple extra items will be stacked in the specified order as a Stack container.
func NewBorderLayout(top, bottom, left, right core.CanvasObject) core.Layout {
	return &borderLayout{top, bottom, left, right}
}

// Layout is called to pack all child objects into a specified size.
// For BorderLayout this arranges the top, bottom, left and right widgets at
// the sides and any remaining widgets are maximised in the middle space.
func (b *borderLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	padding := theme.Padding()
	var topSize, bottomSize, leftSize, rightSize geo.Size
	if b.top != nil && b.top.Visible() {
		topHeight := b.top.HeightForWidth(size.Width)
		b.top.Resize(geo.NewSize(size.Width, topHeight))
		b.top.Move(geo.NewPos(0, 0))
		topSize = geo.NewSize(size.Width, topHeight+padding)
	}
	if b.bottom != nil && b.bottom.Visible() {
		bottomHeight := b.bottom.HeightForWidth(size.Width)
		b.bottom.Resize(geo.NewSize(size.Width, bottomHeight))
		b.bottom.Move(geo.NewPos(0, size.Height-bottomHeight))
		bottomSize = geo.NewSize(size.Width, bottomHeight+padding)
	}
	if b.left != nil && b.left.Visible() {
		leftWidth := b.left.MinSize().Width
		b.left.Resize(geo.NewSize(leftWidth, size.Height-topSize.Height-bottomSize.Height))
		b.left.Move(geo.NewPos(0, topSize.Height))
		leftSize = geo.NewSize(leftWidth+padding, size.Height-topSize.Height-bottomSize.Height)
	}
	if b.right != nil && b.right.Visible() {
		rightWidth := b.right.MinSize().Width
		b.right.Resize(geo.NewSize(rightWidth, size.Height-topSize.Height-bottomSize.Height))
		b.right.Move(geo.NewPos(size.Width-rightWidth, topSize.Height))
		rightSize = geo.NewSize(rightWidth+padding, size.Height-topSize.Height-bottomSize.Height)
	}

	middleSize := geo.NewSize(size.Width-(leftSize.Width+rightSize.Width), size.Height-topSize.Height-bottomSize.Height)
	middlePos := geo.NewPos(leftSize.Width, topSize.Height)
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		if child != b.top && child != b.bottom && child != b.left && child != b.right {
			child.Resize(middleSize)
			child.Move(middlePos)
		}
	}

	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}

// MinSize finds the smallest size that satisfies all the child objects.
// For BorderLayout this is determined by the MinSize height of the top and
// plus the MinSize width of the left and right, plus any padding needed.
// This is then added to the union of the MinSize for any remaining content.
func (b *borderLayout) MinSize(objects []core.CanvasObject) geo.Size {
	minSize := geo.NewSize(0, 0)
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		if child != b.top && child != b.bottom && child != b.left && child != b.right {
			minSize = minSize.Max(child.MinSize())
		}
	}

	padding := theme.Padding()

	if b.left != nil && b.left.Visible() {
		leftMin := b.left.MinSize()
		minHeight := geo.Max(minSize.Height, leftMin.Height)
		minSize = geo.NewSize(minSize.Width+leftMin.Width+padding, minHeight)
	}
	if b.right != nil && b.right.Visible() {
		rightMin := b.right.MinSize()
		minHeight := geo.Max(minSize.Height, rightMin.Height)
		minSize = geo.NewSize(minSize.Width+rightMin.Width+padding, minHeight)
	}

	if b.top != nil && b.top.Visible() {
		topMin := b.top.MinSize()
		minWidth := geo.Max(minSize.Width, topMin.Width)
		minSize = geo.NewSize(minWidth, minSize.Height+topMin.Height+padding)
	}
	if b.bottom != nil && b.bottom.Visible() {
		bottomMin := b.bottom.MinSize()
		minWidth := geo.Max(minSize.Width, bottomMin.Width)
		minSize = geo.NewSize(minWidth, minSize.Height+bottomMin.Height+padding)
	}

	return minSize
}

// HeightForWidth returns the height of the top and the bottom at width, plus the
// most that what is between them needs: the left and the right at their minimum
// widths, and the middle in the width they leave.
//
// Since: 2.0
func (b *borderLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	padding := theme.Padding()
	var ends, sides, between float32
	for _, o := range []core.CanvasObject{b.top, b.bottom} {
		if o != nil && o.Visible() {
			ends += o.HeightForWidth(width) + padding
		}
	}
	for _, o := range []core.CanvasObject{b.left, b.right} {
		if o != nil && o.Visible() {
			w := o.MinSize().Width
			between = geo.Max(between, o.HeightForWidth(w))
			sides += w + padding
		}
	}
	for _, child := range objects {
		if child.Visible() && child != b.top && child != b.bottom && child != b.left && child != b.right {
			between = geo.Max(between, child.HeightForWidth(width-sides))
		}
	}
	return ends + between
}

// ReadingOrder returns objects in the order a screen reader reads a border
// layout: top, left, the centre objects in their own order, right, bottom.
// Under a right-to-left direction the left object is drawn on the right, so
// it is still the leading side and still read second. The accessibility
// walker uses this in place of child order, because container.NewBorder
// lists the centre objects first (#592).
func (b *borderLayout) ReadingOrder(objects []core.CanvasObject) []core.CanvasObject {
	order := make([]core.CanvasObject, 0, len(objects))
	side := func(o core.CanvasObject) {
		if o != nil && slices.Contains(objects, o) {
			order = append(order, o)
		}
	}
	side(b.top)
	side(b.left)
	for _, o := range objects {
		if o != b.top && o != b.bottom && o != b.left && o != b.right {
			order = append(order, o)
		}
	}
	side(b.right)
	side(b.bottom)
	return order
}
