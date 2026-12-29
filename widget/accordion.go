package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget     = (*Accordion)(nil)
	_ core.Accessible = (*Accordion)(nil)
)

// Accordion displays a list of AccordionItems.
// Each item is represented by a button that reveals a detailed view when tapped.
type Accordion struct {
	BaseWidget
	items     []*AccordionItem
	multiOpen bool
}

// AccessibleRole returns [core.RoleAccordion].
func (a *Accordion) AccessibleRole() core.AccessibleRole { return core.RoleAccordion }

// AccessibleLabel returns an empty string; accordions have no intrinsic label.
func (a *Accordion) AccessibleLabel() string { return "" }

// NewAccordion creates a new accordion widget.
func NewAccordion(items ...*AccordionItem) *Accordion {
	a := &Accordion{items: slices.Clone(items)}
	a.ExtendBaseWidget(a)
	return a
}

// Items is the list of items, open and closed. It is a copy.
//
// Since: 2.0
func (a *Accordion) Items() []*AccordionItem {
	own.Check()
	return slices.Clone(a.items)
}

// SetItems replaces the items. The items stay the app's own: after changing one
// in place, call Refresh.
//
// Since: 2.0
func (a *Accordion) SetItems(items []*AccordionItem) {
	own.Check()
	if slices.Equal(a.items, items) {
		return
	}
	a.items = slices.Clone(items)
	a.stateChanged(tree.Layout)
}

// MultiOpen is whether more than one item can be open at a time.
//
// Since: 2.0
func (a *Accordion) MultiOpen() bool {
	own.Check()
	return a.multiOpen
}

// SetMultiOpen sets whether more than one item can be open at a time. Turned off,
// it leaves the items open that are, until the next one is opened.
//
// Since: 2.0
func (a *Accordion) SetMultiOpen(multi bool) {
	own.Check()
	a.multiOpen = multi
}

// Append adds the given item to this Accordion.
func (a *Accordion) Append(item *AccordionItem) {
	own.Check()
	a.items = append(a.items, item)
	a.stateChanged(tree.Layout)
}

// Close collapses the item at the given index.
func (a *Accordion) Close(index int) {
	if index < 0 || index >= len(a.items) {
		return
	}
	a.items[index].Open = false
	a.stateChanged(tree.Layout)
}

// CloseAll collapses all items.
func (a *Accordion) CloseAll() {
	for _, i := range a.items {
		i.Open = false
	}
	a.stateChanged(tree.Layout)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (a *Accordion) CreateRenderer() core.WidgetRenderer {
	a.ExtendBaseWidget(a)
	r := &accordionRenderer{container: a}
	r.updateObjects()
	return r
}

// MinSize returns the size that this widget should not shrink below.
func (a *Accordion) MinSize() geo.Size {
	a.ExtendBaseWidget(a)
	return a.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (a *Accordion) HeightForWidth(width float32) float32 {
	a.ExtendBaseWidget(a)
	return a.BaseWidget.HeightForWidth(width)
}

// Open expands the item at the given index.
func (a *Accordion) Open(index int) {
	if index < 0 || index >= len(a.items) {
		return
	}

	for i, ai := range a.items {
		if i == index {
			ai.Open = true
		} else if !a.multiOpen {
			ai.Open = false
		}
	}
	a.stateChanged(tree.Layout)
}

// OpenAll expands all items, note that your Accordion should allow more than one with [Accordion.SetMultiOpen] for this to operate as
// expected. For single-open accordions it will open only the first item.
func (a *Accordion) OpenAll() {
	if !a.multiOpen {
		a.Open(0)
		return
	}

	for _, i := range a.items {
		i.Open = true
	}
	a.stateChanged(tree.Layout)
}

// Prepend adds the given item to the beginning of this Accordion.
//
// Since: 1.0
func (a *Accordion) Prepend(item *AccordionItem) {
	own.Check()
	a.items = append([]*AccordionItem{item}, a.items...)
	a.stateChanged(tree.Layout)
}

// Remove deletes the given item from this Accordion.
func (a *Accordion) Remove(item *AccordionItem) {
	a.RemoveIndex(slices.Index(a.items, item))
}

// RemoveIndex deletes the item at the given index from this Accordion.
func (a *Accordion) RemoveIndex(index int) {
	own.Check()
	if index < 0 || index >= len(a.items) {
		return
	}
	a.items = slices.Delete(a.items, index, index+1)
	a.stateChanged(tree.Layout)
}

type accordionRenderer struct {
	widget.BaseRenderer
	container    *Accordion
	headers      []*Button
	dividers     []core.CanvasObject
	minSizeCache geo.Size
	laidOutWidth float32
}

func (r *accordionRenderer) Layout(size geo.Size) {
	r.updateObjects()
	th := r.container.Theme()
	pad := th.Size(theme.SizeNamePadding)
	separator := th.Size(theme.SizeNameSeparatorThickness)
	dividerOff := (pad + separator) / 2
	x := float32(0)
	y := float32(0)
	hasOpen := 0
	if size.Width != r.laidOutWidth {
		r.laidOutWidth = size.Width
		r.minSizeCache = geo.Size{} // a wrapped detail has another height now
	}

	// The height each open detail needs at the width it gets.
	heights := make([]float32, len(r.container.items))
	for i, ai := range r.container.items {
		h := r.headers[i]
		min := h.MinSize().Height
		y += min

		if ai.Open {
			heights[i] = ai.Detail.HeightForWidth(size.Width)
			y += pad + heights[i]
			hasOpen++
		}
		if i < len(r.container.items)-1 {
			y += pad
		}
	}

	extra := (size.Height - y) / float32(hasOpen)
	if extra < 0 {
		extra = 0
	}
	y = 0
	for i, ai := range r.container.items {
		if i != 0 {
			div := r.dividers[i-1]
			if i > 0 {
				div.Move(geo.NewPos(x, y-dividerOff))
			}
			div.Resize(geo.NewSize(size.Width, separator))
		}

		h := r.headers[i]
		h.Move(geo.NewPos(x, y))
		min := h.MinSize().Height
		h.Resize(geo.NewSize(size.Width, min))
		y += min

		if ai.Open {
			y += pad
			d := ai.Detail
			d.Move(geo.NewPos(x, y))

			openSize := heights[i] + extra
			d.Resize(geo.NewSize(size.Width, openSize))
			y += openSize
		}
		if i < len(r.container.items)-1 {
			y += pad
		}
	}
}

func (r *accordionRenderer) MinSize() geo.Size {
	if !r.minSizeCache.IsZero() {
		return r.minSizeCache
	}

	r.updateObjects()
	th := r.container.Theme()
	pad := th.Size(theme.SizeNamePadding)
	size := geo.Size{}

	for i, ai := range r.container.items {
		if i != 0 {
			size.Height += pad
		}
		min := r.headers[i].MinSize()
		size.Width = geo.Max(size.Width, min.Width)
		size.Height += min.Height
		min = ai.Detail.MinSize()
		size.Width = geo.Max(size.Width, min.Width)
		if ai.Open {
			size.Height += min.Height
			size.Height += pad
		}
	}

	r.minSizeCache = size
	return size
}

func (r *accordionRenderer) HeightForWidth(width float32) float32 {
	r.MinSize() // makes the headers match the items, when they may not
	pad := r.container.Theme().Size(theme.SizeNamePadding)
	height := float32(0)
	for i, ai := range r.container.items {
		if i != 0 {
			height += pad
		}
		height += r.headers[i].MinSize().Height
		if ai.Open {
			height += pad + ai.Detail.HeightForWidth(width)
		}
	}
	return height
}

func (r *accordionRenderer) Refresh() {
	r.minSizeCache = geo.Size{}
	r.updateObjects()
	r.Layout(r.container.Size())
	canvas.Refresh(r.container.super())
}

func (r *accordionRenderer) updateObjects() {
	th := r.container.Theme()
	is := len(r.container.items)
	hs := len(r.headers)
	ds := len(r.dividers)
	i := 0
	for ; i < is; i++ {
		ai := r.container.items[i]
		var h *Button
		if i < hs {
			h = r.headers[i]
			h.Show()
		} else {
			h = &Button{}
			h.ExtendBaseWidget(h)
			r.headers = append(r.headers, h)
			hs++
		}
		h.alignment = ButtonAlignLeading
		h.iconPlacement = ButtonIconLeadingText
		h.importance = LowImportance
		h.text = ai.Title
		index := i // capture
		h.onTapped = func() {
			if ai.Open {
				r.container.Close(index)
			} else {
				r.container.Open(index)
			}
		}
		if ai.Open {
			h.icon = th.Icon(theme.IconNameArrowDropUp)
			ai.Detail.Show()
		} else {
			h.icon = th.Icon(theme.IconNameArrowDropDown)
			ai.Detail.Hide()
		}
		h.Refresh()
	}
	// Hide extras
	for ; i < hs; i++ {
		r.headers[i].Hide()
	}
	// Set objects
	objects := make([]core.CanvasObject, hs+is+ds)
	for i, header := range r.headers {
		objects[i] = header
	}
	for i, item := range r.container.items {
		objects[hs+i] = item.Detail
	}
	// add dividers
	for i = 0; i < ds; i++ {
		if i < len(r.container.items)-1 {
			r.dividers[i].Show()
		} else {
			r.dividers[i].Hide()
		}
		objects[hs+is+i] = r.dividers[i]
	}
	// make new dividers
	for ; i < is-1; i++ {
		div := NewSeparator()
		r.dividers = append(r.dividers, div)
		objects = append(objects, div)
	}

	r.SetObjects(objects)
}

// AccordionItem represents a single item in an Accordion.
type AccordionItem struct {
	Title  string
	Detail core.CanvasObject
	Open   bool
}

// NewAccordionItem creates a new item for an Accordion.
func NewAccordionItem(title string, detail core.CanvasObject) *AccordionItem {
	return &AccordionItem{
		Title:  title,
		Detail: detail,
	}
}
