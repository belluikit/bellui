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
	leftWidth, rightWidth := b.sides(objects, geo.NewSize(size.Width, size.Height-topSize.Height-bottomSize.Height))
	if b.left != nil && b.left.Visible() {
		b.left.Resize(geo.NewSize(leftWidth, size.Height-topSize.Height-bottomSize.Height))
		b.left.Move(geo.NewPos(0, topSize.Height))
		leftSize = geo.NewSize(leftWidth+padding, size.Height-topSize.Height-bottomSize.Height)
	}
	if b.right != nil && b.right.Visible() {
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

		if b.isMiddle(child) {
			child.Resize(middleSize)
			child.Move(middlePos)
		}
	}

	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}

func (b *borderLayout) isMiddle(o core.CanvasObject) bool {
	return o != b.top && o != b.bottom && o != b.left && o != b.right
}

// sides returns the widths of the left and the right, 0 for one that is not
// there or hidden, between a top and a bottom that leave size: their MinSizes,
// and what they ask for because of their height as far as the middle has room.
func (b *borderLayout) sides(objects []core.CanvasObject, size geo.Size) (left, right float32) {
	padding := theme.Padding()
	row := make([]core.CanvasObject, 0, len(objects)+2)
	var had []float32
	middle, ends := size.Width, 0
	for _, o := range []core.CanvasObject{b.left, b.right} {
		if o == nil || !o.Visible() {
			continue
		}
		w := o.MinSize().Width
		row, had = append(row, o), append(had, w)
		middle -= w + padding
		ends++
	}
	if ends > 0 {
		ask := all(size.Height)
		more := wishes(row, had, ask)
		if more != nil {
			for _, o := range objects {
				if o.Visible() && b.isMiddle(o) {
					row, had, more = append(row, o), append(had, middle), append(more, 0)
				}
			}
			had = grant(row, size.Height, had, more, func(more []float32) []float32 {
				got, rest := make([]float32, len(row)), middle
				for i := range ends {
					got[i] = had[i] + more[i]
					rest -= more[i]
				}
				if rest < 0 {
					return nil
				}
				for i := ends; i < len(row); i++ {
					got[i] = rest
				}
				return got
			})
		}
	}
	i := 0
	if b.left != nil && b.left.Visible() {
		left = had[i]
		i++
	}
	if b.right != nil && b.right.Visible() {
		right = had[i]
	}
	return left, right
}

// WidthForHeight is the width of the left, the middle and the right when each
// gets the width it would like at height less the top and the bottom, which are
// as tall as they need at that width: see [core.WidthForHeighter].
//
// Since: 2.0
func (b *borderLayout) WidthForHeight(objects []core.CanvasObject, height float32) float32 {
	padding := theme.Padding()
	at := func(height float32) float32 {
		left, right, middle := float32(0), float32(0), float32(0)
		if b.left != nil && b.left.Visible() {
			left = widthAt(b.left, height)
		}
		if b.right != nil && b.right.Visible() {
			right = widthAt(b.right, height)
		}
		for _, o := range objects {
			if o.Visible() && b.isMiddle(o) {
				middle = geo.Max(middle, widthAt(o, height))
			}
		}
		if left == 0 && right == 0 && middle == 0 {
			return 0 // most borders end here, with no MinSize asked for
		}
		for _, o := range objects {
			if o.Visible() && b.isMiddle(o) {
				middle = geo.Max(middle, o.MinSize().Width)
			}
		}
		width := middle
		if b.left != nil && b.left.Visible() {
			width += geo.Max(left, b.left.MinSize().Width) + padding
		}
		if b.right != nil && b.right.Visible() {
			width += geo.Max(right, b.right.MinSize().Width) + padding
		}
		return width
	}
	least, ends := height, height
	for _, o := range []core.CanvasObject{b.top, b.bottom} {
		if o != nil && o.Visible() {
			least -= o.MinSize().Height + padding
		}
	}
	width := at(least)
	if width == 0 || least == height {
		return width
	}
	for _, o := range []core.CanvasObject{b.top, b.bottom} {
		if o != nil && o.Visible() {
			ends -= o.HeightForWidth(width) + padding
		}
	}
	return at(ends)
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
