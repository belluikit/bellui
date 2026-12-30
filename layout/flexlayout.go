package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// CrossAlign says where a flex box places a child on its cross axis: the
// vertical one of a FlexHBoxLayout, the horizontal one of a FlexVBoxLayout.
//
// Since: 1.3
type CrossAlign int

const (
	// CrossStretch, the default, stretches each child to the container's
	// cross extent, clamped by the per-child cross Min/Max arrays; a clamped
	// child sits at the start of the freed space.
	CrossStretch CrossAlign = iota
	// CrossStart gives each child its MinSize on the cross axis (within the
	// per-child cross Min/Max) and puts it at the start: the top of a row, the
	// leading edge of a column. In a column, a core.FitWidther gets its
	// FitWidth instead, up to the column's width.
	CrossStart
	// CrossCenter sizes a child as CrossStart does and centres it.
	CrossCenter
	// CrossEnd sizes a child as CrossStart does and puts it at the end.
	CrossEnd
)

// place returns a child's cross-axis offset and size within extent. natural
// is its MinSize on that axis; minC and maxC are its cross Min/Max entries,
// 0 meaning unset.
func (a CrossAlign) place(extent, natural, minC, maxC float32) (pos, size float32) {
	size = extent
	if a != CrossStretch {
		size = natural
	}
	if minC > 0 && size < minC {
		size = minC
	}
	if maxC > 0 && size > maxC {
		size = maxC
	}
	switch a {
	case CrossCenter:
		pos = (extent - size) / 2
	case CrossEnd:
		pos = extent - size
	}
	return pos, size
}

// entry returns s[i], or 0 when s is too short.
func entry(s []float32, i int) float32 {
	if i < len(s) {
		return s[i]
	}
	return 0
}

// FlexHBoxLayout is a horizontal layout where children can have flex grow
// factors and min/max width constraints. Children with flex=0 get their
// natural MinSize, or the wider width a [core.FitWidther] asks for while the
// row has room for it. Remaining space is distributed proportionally among
// children with flex>0.
//
// The main axis is horizontal: Flex/MinWidth/MaxWidth constrain width. The
// cross axis is vertical and children are stretched to the container height by
// default; the optional MinHeight/MaxHeight arrays clamp a child's height
// instead (start/top-aligned within the freed space). CrossAlign places
// children at their natural height instead, at the top, centre or bottom.
//
// Under a right-to-left layout the row is mirrored: the first child sits at
// the right edge (#1372).
//
// Since: 1.0
type FlexHBoxLayout struct {
	Flex       []float32  // flex grow factor per child (0 = fixed size)
	MinWidth   []float32  // minimum width per child (0 = use MinSize)
	MaxWidth   []float32  // maximum width per child (0 = no limit)
	MinHeight  []float32  // cross-axis minimum height per child (0 = unset); Since: 1.0
	MaxHeight  []float32  // cross-axis maximum height per child (0 = no limit, full stretch); Since: 1.0
	Padding    float32    // spacing between children (0 = theme default, unless ExactPadding)
	CrossAlign CrossAlign // cross-axis placement (default CrossStretch); Since: 1.3

	// ExactPadding makes Padding the spacing as given, so 0 puts the children
	// flush against each other. Without it, a Padding of 0 or less means the
	// theme's padding.
	//
	// Since: 1.3
	ExactPadding bool
}

// NewFlexHBoxLayout creates a horizontal flex layout with the given per-child
// grow factors. Children with flex=0 use their natural MinSize; remaining
// space is split proportionally among children with flex>0.
func NewFlexHBoxLayout(flex []float32) *FlexHBoxLayout {
	return &FlexHBoxLayout{Flex: flex}
}

func (l *FlexHBoxLayout) padding() float32 {
	if l.ExactPadding || l.Padding > 0 {
		return l.Padding
	}
	return theme.Padding()
}

func (l *FlexHBoxLayout) MinSize(objects []core.CanvasObject) geo.Size {
	pad := l.padding()
	var w, h float32
	first := true
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		ms := o.MinSize()
		childW := ms.Width
		if i < len(l.MinWidth) && l.MinWidth[i] > childW {
			childW = l.MinWidth[i]
		}
		childH := ms.Height
		if i < len(l.MinHeight) && l.MinHeight[i] > childH {
			childH = l.MinHeight[i]
		}
		if !first {
			w += pad
		}
		w += childW
		if childH > h {
			h = childH
		}
		first = false
	}
	return geo.NewSize(w, h)
}

// widths returns the width each child gets in a row of width, 0 for one that
// is hidden. more, if any, is added to the least a child without flex gets.
func (l *FlexHBoxLayout) widths(objects []core.CanvasObject, width float32, more []float32) []float32 {
	// Pass 1: compute fixed widths and total flex. A child with no flex gets
	// its MinSize width plus what its FitWidth asks beyond that, given back as
	// the row runs out of room (#1195).
	var totalFixed, totalFlex, totalGive float32
	widths := make([]float32, len(objects))
	give := make([]float32, len(objects))
	visible := 0
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if entry(l.Flex, i) > 0 {
			totalFlex += l.Flex[i]
		} else {
			w := max(o.MinSize().Width, entry(l.MinWidth, i)) + entry(more, i)
			widths[i] = w
			give[i] = fitGive(o, w, entry(l.MaxWidth, i))
			totalFixed += w
			totalGive += give[i]
		}
		visible++
	}

	spacing := l.padding() * float32(max(0, visible-1))
	keep := fitKeep(totalFixed+totalGive+spacing-width, totalGive)
	available := max(width-(totalFixed+totalGive*keep)-spacing, 0)

	// Pass 2: share what is left.
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		w := widths[i] + give[i]*keep
		if f := entry(l.Flex, i); f > 0 {
			w = available * (f / totalFlex)
		}
		if minW := entry(l.MinWidth, i); minW > 0 && w < minW {
			w = minW
		}
		if maxW := entry(l.MaxWidth, i); maxW > 0 && w > maxW {
			w = maxW
		}
		widths[i] = w
	}
	return widths
}

// ask is who is asked for a width in a row that is height high. A child with
// flex has a width already. One that is not stretched is as tall as it needs, so
// it is asked at its MinHeight, if it has one.
func (l *FlexHBoxLayout) ask(height float32) asked {
	return func(i int) (float32, float32) {
		if entry(l.Flex, i) > 0 {
			return 0, 0
		}
		_, h := l.CrossAlign.place(height, 0, entry(l.MinHeight, i), entry(l.MaxHeight, i))
		return h, entry(l.MaxWidth, i)
	}
}

// widthsIn returns the width each child gets in a row of size: widths, and what
// a child asks for because of its height as far as the row has room.
func (l *FlexHBoxLayout) widthsIn(objects []core.CanvasObject, size geo.Size) []float32 {
	widths := l.widths(objects, size.Width, nil)
	return grant(objects, size.Height, widths, wishes(objects, widths, l.ask(size.Height)), func(more []float32) []float32 {
		got := l.widths(objects, size.Width, more)
		used, n := float32(0), 0
		for i, o := range objects {
			if o.Visible() {
				used += got[i]
				n++
			}
		}
		if used+l.padding()*float32(max(n-1, 0)) > size.Width+0.01 {
			return nil
		}
		return got
	})
}

// WidthForHeight is the width of the row when each child gets the width it would
// like at height: see [core.WidthForHeighter].
//
// Since: 2.0
func (l *FlexHBoxLayout) WidthForHeight(objects []core.CanvasObject, height float32) float32 {
	return rowWidthAt(objects, l.padding(), func(i int) float32 { return entry(l.MinWidth, i) }, l.ask(height))
}

// HeightForWidth returns the height of the tallest child, each at the width it
// gets in a row of width and no less than its MinHeight.
//
// Since: 2.0
func (l *FlexHBoxLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	widths := l.widths(objects, width, nil)
	height := float32(0)
	for i, o := range objects {
		if o.Visible() {
			height = max(height, o.HeightForWidth(widths[i]), entry(l.MinHeight, i))
		}
	}
	return height
}

func (l *FlexHBoxLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	pad := l.padding()
	widths := l.widthsIn(objects, size)

	x := float32(0)
	first := true
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if !first {
			x += pad
		}
		w := widths[i]

		// Cross axis (height): full stretch by default, clamped to [MinHeight, MaxHeight].
		natural := float32(0)
		if l.CrossAlign != CrossStretch {
			natural = o.HeightForWidth(w)
		}
		y, h := l.CrossAlign.place(size.Height, natural, entry(l.MinHeight, i), entry(l.MaxHeight, i))

		o.Move(geo.NewPos(x, y))
		o.Resize(geo.NewSize(w, h))
		x += w
		first = false
	}
	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}

// FlexVBoxLayout is the vertical equivalent of FlexHBoxLayout.
// Children with flex>0 share remaining vertical space proportionally.
//
// The main axis is vertical: Flex/MinHeight/MaxHeight constrain height. The
// cross axis is horizontal and children are stretched to the container width by
// default; the optional MinWidth/MaxWidth arrays clamp a child's width instead
// (start-aligned within the freed space). CrossAlign places children at
// their natural width instead, at the start, centre or end: their MinSize
// width, or for a core.FitWidther such as wrapping text its FitWidth, up to the
// column's width (#1198). Start is the left edge, or the right one under a
// right-to-left layout (#1372).
//
// Since: 1.0
type FlexVBoxLayout struct {
	Flex       []float32  // flex grow factor per child
	MinHeight  []float32  // minimum height per child
	MaxHeight  []float32  // maximum height per child
	MinWidth   []float32  // cross-axis minimum width per child (0 = unset); Since: 1.0
	MaxWidth   []float32  // cross-axis maximum width per child (0 = no limit, full stretch); Since: 1.0
	Padding    float32    // spacing between children (0 = theme default, unless ExactPadding)
	CrossAlign CrossAlign // cross-axis placement (default CrossStretch); Since: 1.3

	// ExactPadding makes Padding the spacing as given, so 0 puts the children
	// flush against each other. Without it, a Padding of 0 or less means the
	// theme's padding.
	//
	// Since: 1.3
	ExactPadding bool
}

// NewFlexVBoxLayout creates a vertical flex layout with the given per-child
// grow factors.
func NewFlexVBoxLayout(flex []float32) *FlexVBoxLayout {
	return &FlexVBoxLayout{Flex: flex}
}

func (l *FlexVBoxLayout) padding() float32 {
	if l.ExactPadding || l.Padding > 0 {
		return l.Padding
	}
	return theme.Padding()
}

func (l *FlexVBoxLayout) MinSize(objects []core.CanvasObject) geo.Size {
	pad := l.padding()
	var w, h float32
	first := true
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		ms := o.MinSize()
		childH := ms.Height
		if i < len(l.MinHeight) && l.MinHeight[i] > childH {
			childH = l.MinHeight[i]
		}
		childW := ms.Width
		if i < len(l.MinWidth) && l.MinWidth[i] > childW {
			childW = l.MinWidth[i]
		}
		if !first {
			h += pad
		}
		h += childH
		if childW > w {
			w = childW
		}
		first = false
	}
	return geo.NewSize(w, h)
}

// across returns where child i, which is o, sits across a column of width, and
// how wide it is: the full width by default, clamped to [MinWidth, MaxWidth].
func (l *FlexVBoxLayout) across(o core.CanvasObject, i int, width float32) (x, w float32) {
	natural := float32(0)
	if l.CrossAlign != CrossStretch {
		natural = o.MinSize().Width
		if width > 0 {
			natural += fitGive(o, natural, width) // #1198
		}
	}
	return l.CrossAlign.place(width, natural, entry(l.MinWidth, i), entry(l.MaxWidth, i))
}

// HeightForWidth returns the sum of the heights the children need, each at the
// width it gets in a column of width and no less than its MinHeight, with
// padding between them.
//
// Since: 2.0
func (l *FlexVBoxLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	height, count := float32(0), 0
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		_, w := l.across(o, i, width)
		height += max(o.HeightForWidth(w), entry(l.MinHeight, i))
		count++
	}
	return height + l.padding()*float32(max(count-1, 0))
}

func (l *FlexVBoxLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	pad := l.padding()

	var totalFixed, totalFlex float32
	visible := 0
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if i < len(l.Flex) && l.Flex[i] > 0 {
			totalFlex += l.Flex[i]
		} else {
			_, w := l.across(o, i, size.Width)
			h := o.HeightForWidth(w)
			if i < len(l.MinHeight) && l.MinHeight[i] > h {
				h = l.MinHeight[i]
			}
			totalFixed += h
		}
		visible++
	}

	spacing := pad * float32(max(0, visible-1))
	available := size.Height - totalFixed - spacing
	if available < 0 {
		available = 0
	}

	y := float32(0)
	first := true
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		if !first {
			y += pad
		}

		x, w := l.across(o, i, size.Width)

		var h float32
		if i < len(l.Flex) && l.Flex[i] > 0 && totalFlex > 0 {
			h = available * (l.Flex[i] / totalFlex)
		} else {
			h = o.HeightForWidth(w)
		}

		if i < len(l.MinHeight) && l.MinHeight[i] > 0 && h < l.MinHeight[i] {
			h = l.MinHeight[i]
		}
		if i < len(l.MaxHeight) && l.MaxHeight[i] > 0 && h > l.MaxHeight[i] {
			h = l.MaxHeight[i]
		}

		o.Move(geo.NewPos(x, y))
		o.Resize(geo.NewSize(w, h))
		y += h
		first = false
	}
	if layoutRTL() {
		MirrorChildren(objects, size.Width)
	}
}
