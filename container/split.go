package container

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Split)(nil)

// Split defines a container whose size is split between two children.
//
// Since: 1.0
type Split struct {
	widget.BaseWidget
	offset     float64
	horizontal bool
	leading    core.CanvasObject
	trailing   core.CanvasObject

	// pending is what the next refresh is for. All the changes since the last
	// frame share one, so an offset must not hide another change.
	pending splitChange
}

// splitChange is what a refresh of a Split has to do.
type splitChange uint8

const (
	splitAny    splitChange = iota // everything: nobody said
	splitOffset                    // the offset alone, so resize and move only
	splitAll                       // everything, whatever the offset does
)

// NewHSplit creates a horizontally arranged container with the specified leading and trailing elements.
// A vertical split bar that can be dragged will be added between the elements.
//
// Since: 1.0
func NewHSplit(leading, trailing core.CanvasObject) *Split {
	return newSplitContainer(true, leading, trailing)
}

// NewVSplit creates a vertically arranged container with the specified top and bottom elements.
// A horizontal split bar that can be dragged will be added between the elements.
//
// Since: 1.0
func NewVSplit(top, bottom core.CanvasObject) *Split {
	return newSplitContainer(false, top, bottom)
}

func newSplitContainer(horizontal bool, leading, trailing core.CanvasObject) *Split {
	s := &Split{
		offset:     0.5, // Sensible default, can be overridden with SetOffset
		horizontal: horizontal,
		leading:    leading,
		trailing:   trailing,
	}
	s.BaseWidget.ExtendBaseWidget(s)
	return s
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (s *Split) CreateRenderer() core.WidgetRenderer {
	s.BaseWidget.ExtendBaseWidget(s)
	s.pending = splitAny
	d := newDivider(s)
	return &splitContainerRenderer{
		split:   s,
		divider: d,
		objects: []core.CanvasObject{s.leading, d, s.trailing},
	}
}

// Refresh redraws the split and what it holds.
func (s *Split) Refresh() {
	own.Check()
	s.pending = splitAll
	s.BaseWidget.Refresh()
}

// contentChanged is called after a change of more than the offset.
func (s *Split) contentChanged() {
	s.pending = splitAll
	intWidget.StateChanged(s, tree.Layout)
}

// Horizontal reports whether the two are side by side, and not one above the
// other.
//
// Since: 2.0
func (s *Split) Horizontal() bool {
	own.Check()
	return s.horizontal
}

// SetHorizontal puts the two side by side, or one above the other.
//
// Since: 2.0
func (s *Split) SetHorizontal(horizontal bool) {
	own.Check()
	if s.horizontal == horizontal {
		return
	}
	s.horizontal = horizontal
	s.contentChanged()
}

// Leading returns the first of the two.
//
// Since: 2.0
func (s *Split) Leading() core.CanvasObject {
	own.Check()
	return s.leading
}

// SetLeading changes the first of the two. Setting the one it has already does
// nothing.
//
// Since: 2.0
func (s *Split) SetLeading(o core.CanvasObject) {
	own.Check()
	if s.leading == o {
		return
	}
	s.leading = o
	s.contentChanged()
}

// Trailing returns the second of the two.
//
// Since: 2.0
func (s *Split) Trailing() core.CanvasObject {
	own.Check()
	return s.trailing
}

// SetTrailing changes the second of the two. Setting the one it has already does
// nothing.
//
// Since: 2.0
func (s *Split) SetTrailing(o core.CanvasObject) {
	own.Check()
	if s.trailing == o {
		return
	}
	s.trailing = o
	s.contentChanged()
}

// Offset returns the offset of the divider: see [Split.SetOffset].
//
// Since: 2.0
func (s *Split) Offset() float64 {
	own.Check()
	return s.offset
}

// SetOffset sets the offset (0.0 to 1.0) of the Split divider.
// 0.0 - Leading is min size, Trailing uses all remaining space.
// 0.5 - Leading & Trailing equally share the available space.
// 1.0 - Trailing is min size, Leading uses all remaining space.
func (s *Split) SetOffset(offset float64) {
	own.Check()
	if s.offset == offset {
		return
	}
	s.offset = offset
	if s.pending == splitAny {
		s.pending = splitOffset
	}
	intWidget.StateChanged(s, tree.Layout)
}

var _ core.WidgetRenderer = (*splitContainerRenderer)(nil)

type splitContainerRenderer struct {
	split   *Split
	divider *divider
	objects []core.CanvasObject
}

func (r *splitContainerRenderer) Destroy() {
}

func (r *splitContainerRenderer) Layout(size geo.Size) {
	var dividerPos, leadingPos, trailingPos geo.Position
	var dividerSize, leadingSize, trailingSize geo.Size

	dividerVisible := r.split.leading.Visible() && r.split.trailing.Visible()
	if !r.split.leading.Visible() {
		trailingPos = geo.NewPos(0, 0)
		trailingSize = size
	} else if !r.split.trailing.Visible() {
		leadingPos = geo.NewPos(0, 0)
		leadingSize = size
	} else if dividerVisible {
		if r.split.horizontal {
			lw, tw := r.computeSplitLengths(size.Width, r.minLeadingWidth(), r.minTrailingWidth())
			leadingPos.X = 0
			leadingSize.Width = lw
			leadingSize.Height = size.Height
			dividerPos.X = lw
			dividerSize.Width = dividerThickness(r.divider)
			dividerSize.Height = size.Height
			trailingPos.X = lw + dividerSize.Width
			trailingSize.Width = tw
			trailingSize.Height = size.Height
		} else {
			lh, th := r.computeSplitLengths(size.Height, r.heightOf(r.split.leading, size.Width), r.heightOf(r.split.trailing, size.Width))
			leadingPos.Y = 0
			leadingSize.Width = size.Width
			leadingSize.Height = lh
			dividerPos.Y = lh
			dividerSize.Width = size.Width
			dividerSize.Height = dividerThickness(r.divider)
			trailingPos.Y = lh + dividerSize.Height
			trailingSize.Width = size.Width
			trailingSize.Height = th
		}
	}

	r.divider.Move(dividerPos)
	r.divider.Resize(dividerSize)
	if dividerVisible {
		r.divider.Show()
	} else {
		r.divider.Hide()
	}

	r.split.leading.Move(leadingPos)
	r.split.leading.Resize(leadingSize)
	r.split.trailing.Move(trailingPos)
	r.split.trailing.Resize(trailingSize)
	// Right-to-left, a horizontal split puts Leading on the right (#779).
	if r.split.horizontal && lang.IsRTLDirection() {
		layout.MirrorChildren([]core.CanvasObject{r.divider, r.split.leading, r.split.trailing}, size.Width)
	}
	canvas.Refresh(r.divider)
}

func (r *splitContainerRenderer) HeightForWidth(width float32) float32 {
	leading, trailing := r.split.leading, r.split.trailing
	switch {
	case !leading.Visible() || !trailing.Visible():
		return r.heightOf(leading, width) + r.heightOf(trailing, width)
	case r.split.horizontal:
		lw, tw := r.computeSplitLengths(width, r.minLeadingWidth(), r.minTrailingWidth())
		return geo.Max(r.divider.MinSize().Height, geo.Max(leading.HeightForWidth(lw), trailing.HeightForWidth(tw)))
	default:
		return leading.HeightForWidth(width) + r.divider.MinSize().Height + trailing.HeightForWidth(width)
	}
}

func (r *splitContainerRenderer) MinSize() geo.Size {
	s := geo.NewSize(0, 0)
	dividerVisible := r.split.leading.Visible() && r.split.trailing.Visible()
	for i, o := range r.objects {
		if (i == 1 /*divider*/ && !dividerVisible) || (i != 1 && !o.Visible()) {
			continue
		}
		min := o.MinSize()
		if r.split.horizontal {
			s.Width += min.Width
			s.Height = geo.Max(s.Height, min.Height)
		} else {
			s.Width = geo.Max(s.Width, min.Width)
			s.Height += min.Height
		}
	}
	return s
}

func (r *splitContainerRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *splitContainerRenderer) Refresh() {
	pending := r.split.pending
	r.split.pending = splitAny
	if pending == splitOffset {
		r.Layout(r.split.Size())
		return
	}

	r.objects[0] = r.split.leading
	// [1] is divider which doesn't change
	r.objects[2] = r.split.trailing
	r.Layout(r.split.Size())

	r.split.leading.Refresh()
	r.divider.Refresh()
	r.split.trailing.Refresh()
	canvas.Refresh(r.split)
}

func (r *splitContainerRenderer) computeSplitLengths(total, lMin, tMin float32) (float32, float32) {
	available := float64(total - dividerThickness(r.divider))
	if available <= 0 {
		return 0, 0
	}
	ld := float64(lMin)
	tr := float64(tMin)
	offset := r.split.offset

	min := ld / available
	max := 1 - tr/available
	if min <= max {
		if offset < min {
			offset = min
		}
		if offset > max {
			offset = max
		}
	} else {
		offset = ld / (ld + tr)
	}

	ld = offset * available
	tr = available - ld
	return float32(ld), float32(tr)
}

func (r *splitContainerRenderer) minLeadingWidth() float32 {
	if r.split.leading.Visible() {
		return r.split.leading.MinSize().Width
	}
	return 0
}

func (r *splitContainerRenderer) minTrailingWidth() float32 {
	if r.split.trailing.Visible() {
		return r.split.trailing.MinSize().Width
	}
	return 0
}

// heightOf is the height a side needs at width, 0 when it is hidden.
func (r *splitContainerRenderer) heightOf(side core.CanvasObject, width float32) float32 {
	if side.Visible() {
		return side.HeightForWidth(width)
	}
	return 0
}

// Declare conformity with interfaces
var (
	_ core.CanvasObject  = (*divider)(nil)
	_ event.Draggable    = (*divider)(nil)
	_ desktop.Cursorable = (*divider)(nil)
	_ event.Hoverable    = (*divider)(nil)
)

type divider struct {
	widget.BaseWidget
	split          *Split
	hovered        bool
	startDragOff   *geo.Position
	currentDragPos geo.Position
}

func newDivider(split *Split) *divider {
	d := &divider{
		split: split,
	}
	d.ExtendBaseWidget(d)
	return d
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (d *divider) CreateRenderer() core.WidgetRenderer {
	d.ExtendBaseWidget(d)
	th := d.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// The separator colour (MD3 OutlineVariant), not the shadow colour, which
	// is opaque black in a dark theme (#494).
	background := canvas.NewRectangle(th.Color(theme.ColorNameSeparator, v))
	foreground := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	return &dividerRenderer{
		divider:    d,
		background: background,
		foreground: foreground,
		objects:    []core.CanvasObject{background, foreground},
	}
}

func (d *divider) Cursor() desktop.Cursor {
	if d.split.horizontal {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

func (d *divider) DragEnd() {
	d.startDragOff = nil
}

func (d *divider) Dragged(e *event.DragEvent) {
	if d.startDragOff == nil {
		d.currentDragPos = d.Position().Add(e.Position)
		start := e.Position.Subtract(e.Dragged)
		d.startDragOff = &start
	} else {
		d.currentDragPos = d.currentDragPos.Add(e.Dragged)
	}

	x, y := d.currentDragPos.Components()
	var offset, leadingRatio, trailingRatio float64
	if d.split.horizontal {
		widthFree := float64(d.split.Size().Width - dividerThickness(d))
		leadingRatio = float64(d.split.leading.MinSize().Width) / widthFree
		trailingRatio = 1. - (float64(d.split.trailing.MinSize().Width) / widthFree)
		offset = float64(x-d.startDragOff.X) / widthFree
		if driver.IsRTLAt(d.split) {
			// Leading is on the right, so its share is what lies right of
			// the divider (#779).
			offset = 1 - offset
		}
	} else {
		heightFree := float64(d.split.Size().Height - dividerThickness(d))
		leadingRatio = float64(d.split.leading.MinSize().Height) / heightFree
		trailingRatio = 1. - (float64(d.split.trailing.MinSize().Height) / heightFree)
		offset = float64(y-d.startDragOff.Y) / heightFree
	}

	if offset < leadingRatio {
		offset = leadingRatio
	}
	if offset > trailingRatio {
		offset = trailingRatio
	}
	d.split.SetOffset(offset)
}

func (d *divider) HoverIn(_ *event.HoverEvent) {
	d.hovered = true
	d.Refresh()
}

func (d *divider) HoverMoved(_ *event.HoverEvent) {}

func (d *divider) HoverOut() {
	d.hovered = false
	d.Refresh()
}

var _ core.WidgetRenderer = (*dividerRenderer)(nil)

type dividerRenderer struct {
	divider    *divider
	background *canvas.Rectangle
	foreground *canvas.Rectangle
	objects    []core.CanvasObject
}

func (r *dividerRenderer) Destroy() {
}

func (r *dividerRenderer) Layout(size geo.Size) {
	r.background.Resize(size)
	var x, y, w, h float32
	if r.divider.split.horizontal {
		x = (dividerThickness(r.divider) - handleThickness(r.divider)) / 2
		y = (size.Height - handleLength(r.divider)) / 2
		w = handleThickness(r.divider)
		h = handleLength(r.divider)
	} else {
		x = (size.Width - handleLength(r.divider)) / 2
		y = (dividerThickness(r.divider) - handleThickness(r.divider)) / 2
		w = handleLength(r.divider)
		h = handleThickness(r.divider)
	}
	r.foreground.Move(geo.NewPos(x, y))
	r.foreground.Resize(geo.NewSize(w, h))
}

func (r *dividerRenderer) MinSize() geo.Size {
	if r.divider.split.horizontal {
		return geo.NewSize(dividerThickness(r.divider), dividerLength(r.divider))
	}
	return geo.NewSize(dividerLength(r.divider), dividerThickness(r.divider))
}

func (r *dividerRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *dividerRenderer) Refresh() {
	th := r.divider.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	if r.divider.hovered {
		r.background.SetFillColor(th.Color(theme.ColorNameHover, v))
	} else {
		r.background.SetFillColor(th.Color(theme.ColorNameSeparator, v))
	}
	r.background.Refresh()
	r.foreground.SetFillColor(th.Color(theme.ColorNameForeground, v))
	r.foreground.Refresh()
	r.Layout(r.divider.Size())
}

func dividerTheme(d *divider) bellui.Theme {
	if d == nil {
		return theme.Current()
	}

	return d.Theme()
}

func dividerThickness(d *divider) float32 {
	th := dividerTheme(d)
	return th.Size(theme.SizeNamePadding) * 2
}

func dividerLength(d *divider) float32 {
	th := dividerTheme(d)
	return th.Size(theme.SizeNamePadding) * 6
}

func handleThickness(d *divider) float32 {
	th := dividerTheme(d)
	return th.Size(theme.SizeNamePadding) / 2
}

func handleLength(d *divider) float32 {
	th := dividerTheme(d)
	return th.Size(theme.SizeNamePadding) * 4
}
