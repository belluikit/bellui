package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// NewVBoxLayout returns a vertical box layout for stacking a number of child
// canvas objects or widgets top to bottom. The objects are always displayed
// at the height they need at the width of the box. Use a different layout if
// the objects are intended to be taller than that.
func NewVBoxLayout() core.Layout {
	return vBoxLayout{
		paddingFunc: theme.Padding,
	}
}

// NewHBoxLayout returns a horizontal box layout for stacking a number of child
// canvas objects or widgets left to right. The objects are displayed at their
// horizontal MinSize, except that a [core.FitWidther], such as wrapping text,
// gets the wider width it asks for while the row has room for it. Use a
// different layout if the objects are intended to be larger than that.
func NewHBoxLayout() core.Layout {
	return hBoxLayout{
		paddingFunc: theme.Padding,
	}
}

// NewCustomPaddedHBoxLayout returns a layout similar to HBoxLayout that uses a custom
// amount of padding in between objects instead of the theme.Padding value.
//
// Since: 1.0
func NewCustomPaddedHBoxLayout(padding float32) core.Layout {
	return hBoxLayout{
		paddingFunc: func() float32 { return padding },
	}
}

// NewCustomPaddedVBoxLayout returns a layout similar to VBoxLayout that uses a custom
// amount of padding in between objects instead of the theme.Padding value.
//
// Since: 1.0
func NewCustomPaddedVBoxLayout(padding float32) core.Layout {
	return vBoxLayout{
		paddingFunc: func() float32 { return padding },
	}
}

// Declare conformity with Layout interface
var _ core.Layout = (*vBoxLayout)(nil)

type vBoxLayout struct {
	paddingFunc func() float32
}

// Layout is called to pack all child objects into a specified size.
// This will pack objects into a single column where each item
// is full width but the height is the minimum required.
// Any spacers added will pad the view, sharing the space if there are two or more.
func (v vBoxLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	spacers := 0
	visibleObjects := 0

	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		if isVerticalSpacer(child) {
			spacers++
			continue
		}

		visibleObjects++
	}

	padding := v.paddingFunc()

	// Spacers split equally the space not taken up by visible objects and the
	// padding between them.
	spacerSize := float32(0)
	if spacers > 0 {
		total := padding * float32(visibleObjects-1)
		for _, child := range objects {
			if child.Visible() && !isVerticalSpacer(child) {
				total += child.HeightForWidth(size.Width)
			}
		}
		spacerSize = (size.Height - total) / float32(spacers)
	}

	x, y := float32(0), float32(0)
	for _, child := range objects {
		if !child.Visible() {
			continue
		}

		if isVerticalSpacer(child) {
			child.Move(geo.NewPos(x, y))
			child.Resize(geo.NewSize(size.Width, spacerSize))
			y += spacerSize
			continue
		}
		child.Move(geo.NewPos(x, y))

		height := child.HeightForWidth(size.Width)
		y += padding + height
		child.Resize(geo.NewSize(size.Width, height))
	}
}

// MinSize finds the smallest size that satisfies all the child objects.
// For a BoxLayout this is the width of the widest item and the height is
// the sum of all children combined with padding between each.
func (v vBoxLayout) MinSize(objects []core.CanvasObject) geo.Size {
	minSize := geo.NewSize(0, 0)
	addPadding := false
	padding := v.paddingFunc()
	for _, child := range objects {
		if !child.Visible() || isVerticalSpacer(child) {
			continue
		}

		childMin := child.MinSize()
		minSize.Width = geo.Max(childMin.Width, minSize.Width)
		minSize.Height += childMin.Height
		if addPadding {
			minSize.Height += padding
		}
		addPadding = true
	}
	return minSize
}

// HeightForWidth returns the sum of the heights the children need at width, with
// padding between each.
//
// Since: 2.0
func (v vBoxLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	height, count := float32(0), 0
	for _, child := range objects {
		if child.Visible() && !isVerticalSpacer(child) {
			height += child.HeightForWidth(width)
			count++
		}
	}
	return height + v.paddingFunc()*float32(max(count-1, 0))
}

// Declare conformity with Layout interface
var _ core.Layout = (*hBoxLayout)(nil)

type hBoxLayout struct {
	paddingFunc func() float32
}

// Layout is called to pack all child objects into a specified size.
// For a VBoxLayout this will pack objects into a single column where each item
// is full width but the height is the minimum required.
// Any spacers added will pad the view, sharing the space if there are two or more.
func (g hBoxLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	padding := g.paddingFunc()
	widths, spacerSize := g.widths(objects, size.Width, nil)
	if more := wishes(objects, widths, all(size.Height)); more != nil {
		widths = grant(objects, size.Height, widths, more, func(more []float32) []float32 {
			got, _ := g.widths(objects, size.Width, more)
			if g.used(objects, got) > size.Width+0.01 {
				return nil
			}
			return got
		})
		if n := spacers(objects); n > 0 {
			spacerSize = (size.Width - g.used(objects, widths)) / float32(n)
		}
	}

	x, y := float32(0), float32(0)
	for i, child := range objects {
		if !child.Visible() {
			continue
		}

		if isHorizontalSpacer(child) {
			child.Move(geo.NewPos(x, y))
			child.Resize(geo.NewSize(spacerSize, size.Height))

			x += spacerSize
			continue
		}
		child.Move(geo.NewPos(x, y))

		width := widths[i]
		x += padding + width
		child.Resize(geo.NewSize(width, size.Height))
	}

	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}

// MinSize finds the smallest size that satisfies all the child objects.
// For a BoxLayout this is the width of the widest item and the height is
// the sum of all children combined with padding between each.
func (g hBoxLayout) MinSize(objects []core.CanvasObject) geo.Size {
	minSize := geo.NewSize(0, 0)
	addPadding := false
	padding := g.paddingFunc()
	for _, child := range objects {
		if !child.Visible() || isHorizontalSpacer(child) {
			continue
		}

		childMin := child.MinSize()
		minSize.Height = geo.Max(childMin.Height, minSize.Height)
		minSize.Width += childMin.Width
		if addPadding {
			minSize.Width += padding
		}
		addPadding = true
	}
	return minSize
}

// widths returns the width each child gets in a row of width, 0 for one that
// is hidden or a spacer, and the width of a spacer. more, if any, is added to
// the least a child gets.
func (g hBoxLayout) widths(objects []core.CanvasObject, width float32, more []float32) (widths []float32, spacer float32) {
	spacers := 0
	visibleObjects := 0
	// Size taken up by visible objects
	total := float32(0)
	// Width the children's FitWidths ask beyond their MinSizes (#1195)
	give := make([]float32, len(objects))
	totalGive := float32(0)

	widths = make([]float32, len(objects))
	for i, child := range objects {
		if !child.Visible() {
			continue
		}

		if isHorizontalSpacer(child) {
			spacers++
			continue
		}

		visibleObjects++
		w := child.MinSize().Width + entry(more, i)
		widths[i] = w
		total += w
		give[i] = fitGive(child, w, 0)
		totalGive += give[i]
	}

	spacing := g.paddingFunc() * float32(visibleObjects-1)
	keep := fitKeep(total+totalGive+spacing-width, totalGive)
	for i := range widths {
		widths[i] += give[i] * keep
	}

	// Spacers share the space not taken by visible objects and the padding
	if spacers > 0 {
		spacer = (width - total - totalGive*keep - spacing) / float32(spacers)
	}
	return widths, spacer
}

// HeightForWidth returns the height of the tallest child, each at the width it
// gets in a row of width.
//
// Since: 2.0
func (g hBoxLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	widths, _ := g.widths(objects, width, nil)
	height := float32(0)
	for i, child := range objects {
		if child.Visible() && !isHorizontalSpacer(child) {
			height = geo.Max(height, child.HeightForWidth(widths[i]))
		}
	}
	return height
}

// WidthForHeight is the width of the row when each child gets the width it would
// like at height: see [core.WidthForHeighter].
//
// Since: 2.0
func (g hBoxLayout) WidthForHeight(objects []core.CanvasObject, height float32) float32 {
	return rowWidthAt(objects, g.paddingFunc(), func(int) float32 { return 0 }, all(height))
}

// used is the width the children take at widths, with the padding between them
// and without the spacers.
func (g hBoxLayout) used(objects []core.CanvasObject, widths []float32) float32 {
	used, n := float32(0), 0
	for i, o := range objects {
		if o.Visible() && !isHorizontalSpacer(o) {
			used += widths[i]
			n++
		}
	}
	return used + g.paddingFunc()*float32(max(n-1, 0))
}

func spacers(objects []core.CanvasObject) (n int) {
	for _, o := range objects {
		if o.Visible() && isHorizontalSpacer(o) {
			n++
		}
	}
	return n
}

func isVerticalSpacer(obj core.CanvasObject) bool {
	spacer, ok := obj.(SpacerObject)
	return ok && spacer.ExpandVertical()
}

func isHorizontalSpacer(obj core.CanvasObject) bool {
	spacer, ok := obj.(SpacerObject)
	return ok && spacer.ExpandHorizontal()
}
