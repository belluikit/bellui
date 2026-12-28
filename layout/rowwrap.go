package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

type rowWrapLayout struct {
	horizontalPadding float32
	minSize           geo.Size
	verticalPadding   float32
}

// NewRowWrapLayout returns a layout that dynamically arranges objects of similar height
// in rows and wraps them dynamically. Each row is as tall as its tallest object.
// Objects are separated with horizontal and vertical padding.
//
// Since: 1.0
func NewRowWrapLayout() core.Layout {
	p := theme.Padding()
	return &rowWrapLayout{
		horizontalPadding: p,
		verticalPadding:   p,
	}
}

// NewRowWrapLayoutWithCustomPadding returns a new RowWrapLayout instance
// with custom horizontal and inner padding.
//
// Since: 1.0
func NewRowWrapLayoutWithCustomPadding(horizontal, vertical float32) core.Layout {
	return &rowWrapLayout{
		horizontalPadding: horizontal,
		verticalPadding:   vertical,
	}
}

var _ core.Layout = (*rowWrapLayout)(nil)

// MinSize finds the smallest size that satisfies all the child objects.
// For a RowWrapLayout this is initially the width of the widest child
// and the height of the tallest child multiplied by the number of children,
// with appropriate padding between them.
// After Layout() has run it is the widest child's width and the height the
// rows took at the width laid out. Not the width of the widest row, which
// would keep the parent from ever getting narrower than it (#1346).
func (l *rowWrapLayout) MinSize(objects []core.CanvasObject) geo.Size {
	if len(objects) == 0 {
		return geo.NewSize(0, 0)
	}
	if !l.minSize.IsZero() {
		return l.minSize
	}
	var maxW, maxH float32
	var objCount int
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		objCount++
		s := o.MinSize()
		maxW = geo.Max(maxW, s.Width)
		maxH = geo.Max(maxH, s.Height)
	}
	return geo.NewSize(maxW, l.minHeight(maxH, objCount))
}

func (l *rowWrapLayout) minHeight(rowHeight float32, rowCount int) float32 {
	return rowHeight*float32(rowCount) + l.verticalPadding*float32(rowCount-1)
}

// arrange returns the size of each object in rows of width, the row it is in,
// and the height of each row. Hidden objects are left out.
func (l *rowWrapLayout) arrange(objects []core.CanvasObject, width float32) (sizes []geo.Size, row []int, rowHeights []float32) {
	sizes = make([]geo.Size, len(objects))
	row = make([]int, len(objects))
	x := float32(0)
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		sizes[i] = fitSize(o, width)
		if len(rowHeights) == 0 {
			rowHeights = append(rowHeights, 0)
		} else if x+sizes[i].Width+l.horizontalPadding >= width {
			rowHeights = append(rowHeights, 0)
			x = 0
		}
		r := len(rowHeights) - 1
		row[i] = r
		rowHeights[r] = geo.Max(rowHeights[r], sizes[i].Height)
		x += sizes[i].Width + l.horizontalPadding
	}
	return sizes, row, rowHeights
}

// HeightForWidth returns the height of the rows the objects take in width, with
// padding between them.
//
// Since: 2.0
func (l *rowWrapLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	_, _, rowHeights := l.arrange(objects, width)
	height := l.verticalPadding * float32(max(len(rowHeights)-1, 0))
	for _, h := range rowHeights {
		height += h
	}
	return height
}

// Layout is called to pack all child objects into a specified size.
// For RowWrapLayout this will arrange all objects into rows, each as tall as
// its tallest object, and wrap objects into additional rows as needed.
// A core.FitWidther, such as wrapping text, gets its FitWidth, up to the
// container's width, and the height it needs at that width (#1199).
// Under a right-to-left layout each row starts at the right edge (#1372).
func (l *rowWrapLayout) Layout(objects []core.CanvasObject, containerSize geo.Size) {
	if len(objects) == 0 {
		return
	}
	sizes, row, rowHeights := l.arrange(objects, containerSize.Width)

	var minSize geo.Size
	y := float32(0)
	x := float32(0)
	current := 0
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if row[i] != current {
			y += rowHeights[current] + l.verticalPadding
			current = row[i]
			x = 0
		}
		o.Resize(sizes[i])
		o.Move(geo.NewPos(x, y))
		minSize.Width = geo.Max(minSize.Width, o.MinSize().Width)
		x += sizes[i].Width + l.horizontalPadding
	}
	if len(rowHeights) > 0 {
		minSize.Height = y + rowHeights[current]
	}
	l.minSize = minSize
	if layoutRTL() {
		MirrorChildren(objects, containerSize.Width)
	}
}
