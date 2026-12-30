package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
)

// RadioGroup widget has a list of text labels and checks check icons next to each.
// Changing the selection (only one can be selected) will trigger the changed func.
//
// Since: 1.0
type RadioGroup struct {
	DisableableWidget
	horizontal bool
	required   bool
	options    []string
	selected   string

	onChanged        func(string)
	changedListeners listen.List[func(string)]

	// this index is ONE-BASED so the default zero-value is unselected
	// use r.selectedIndex(), r.setSelectedIndex(int) to maniupulate this field
	// as if it were a zero-based index (with -1 == nothing selected)
	_selIdx int
}

var (
	_ core.Widget     = (*RadioGroup)(nil)
	_ core.Accessible = (*RadioGroup)(nil)
)

// AccessibleRole returns [core.RoleRadioGroup].
func (r *RadioGroup) AccessibleRole() core.AccessibleRole { return core.RoleRadioGroup }

// AccessibleLabel returns the currently selected option.
func (r *RadioGroup) AccessibleLabel() string { return r.selected }

// NewRadioGroup creates a new radio group widget with the set options and change handler
//
// Since: 1.0
func NewRadioGroup(options []string, changed func(string)) *RadioGroup {
	r := &RadioGroup{
		options:   slices.Clone(options),
		onChanged: changed,
	}
	r.ExtendBaseWidget(r)
	return r
}

// Append adds a new option to the end of a RadioGroup widget.
func (r *RadioGroup) Append(option string) {
	r.SetOptions(append(slices.Clone(r.options), option))
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (r *RadioGroup) CreateRenderer() core.WidgetRenderer {
	r.ExtendBaseWidget(r)

	items := make([]core.CanvasObject, len(r.options))
	for i, option := range r.options {
		idx := i
		items[idx] = newRadioItem(option, func(item *radioItem) {
			r.itemTapped(item, idx)
		})
	}

	render := &radioGroupRenderer{widget.NewBaseRenderer(items), items, r}
	r.updateSelectedIndex()
	render.updateItems(false)
	return render
}

// MinSize returns the size that this widget should not shrink below
func (r *RadioGroup) MinSize() geo.Size {
	r.ExtendBaseWidget(r)
	return r.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (r *RadioGroup) HeightForWidth(width float32) float32 {
	r.ExtendBaseWidget(r)
	return r.BaseWidget.HeightForWidth(width)
}

// Selected is the selected option, or "".
//
// Since: 2.0
func (r *RadioGroup) Selected() string {
	own.Check()
	return r.selected
}

// SetSelected selects the option, or none for "", and reports it as a tap does.
// [RadioGroup.SetSelectedSilently] doesn't report.
func (r *RadioGroup) SetSelected(option string) {
	if r.setSelected(option) {
		r.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (r *RadioGroup) SetSelectedSilently(option string) {
	r.setSelected(option)
}

func (r *RadioGroup) setSelected(option string) (changed bool) {
	own.Check()
	if r.selected == option {
		return false
	}
	r.selected = option
	r.stateChanged(tree.Paint)
	return true
}

// fireChanged tells the handler and then the listeners.
func (r *RadioGroup) fireChanged() {
	if r.onChanged != nil {
		r.onChanged(r.selected)
	}
	r.changedListeners.Each(func(changed func(string)) { changed(r.selected) })
}

// Options is the options, one radio button for each. It is a copy.
//
// Since: 2.0
func (r *RadioGroup) Options() []string {
	own.Check()
	return slices.Clone(r.options)
}

// SetOptions sets the options, one radio button for each. It leaves
// [RadioGroup.Selected] alone.
//
// Since: 2.0
func (r *RadioGroup) SetOptions(options []string) {
	own.Check()
	if slices.Equal(r.options, options) {
		return
	}
	r.options = slices.Clone(options)
	r.stateChanged(tree.Layout)
}

// Horizontal is whether the radio buttons are in a row and not in a column.
//
// Since: 2.0
func (r *RadioGroup) Horizontal() bool {
	own.Check()
	return r.horizontal
}

// SetHorizontal puts the radio buttons in a row, or in a column, as they are at
// first.
//
// Since: 2.0
func (r *RadioGroup) SetHorizontal(horizontal bool) {
	own.Check()
	if r.horizontal == horizontal {
		return
	}
	r.horizontal = horizontal
	r.stateChanged(tree.Layout)
}

// Required is whether the user can't take the selection away by a tap on the
// selected option.
//
// Since: 2.0
func (r *RadioGroup) Required() bool {
	own.Check()
	return r.required
}

// SetRequired keeps the user from taking the selection away by a tap on the
// selected option. It selects none itself.
//
// Since: 2.0
func (r *RadioGroup) SetRequired(required bool) {
	own.Check()
	if r.required == required {
		return
	}
	r.required = required
}

// OnChanged is the handler [RadioGroup.SetOnChanged] set, or nil.
//
// Since: 2.0
func (r *RadioGroup) OnChanged() func(string) {
	own.Check()
	return r.onChanged
}

// SetOnChanged sets the one function to call with the selected option, or "",
// when it changes, in place of the one it had. It belongs to whoever makes the
// widget; other code uses [RadioGroup.AddChangedListener].
//
// Since: 2.0
func (r *RadioGroup) SetOnChanged(changed func(string)) {
	own.Check()
	r.onChanged = changed
}

// AddChangedListener adds a function to call with the selected option, or "",
// when it changes, after the handler and the listeners added before. The function
// it returns removes it.
//
// Since: 2.0
func (r *RadioGroup) AddChangedListener(changed func(string)) (remove func()) {
	own.Check()
	return r.changedListeners.Add(changed)
}

func (r *RadioGroup) itemTapped(item *radioItem, idx int) {
	if r.Disabled() {
		return
	}

	r.updateSelectedIndex()
	if r.selectedIndex() == idx {
		if r.required {
			return
		}
		r.selected = ""
		r.setSelectedIndex(-1)
		item.SetSelected(false)
	} else {
		r.selected = item.Label
		r.setSelectedIndex(idx)
		item.SetSelected(true)
	}
	r.stateChanged(tree.Paint)
	r.fireChanged()
}

func (r *RadioGroup) selectedIndex() int {
	return r._selIdx - 1
}

func (r *RadioGroup) setSelectedIndex(idx int) {
	r._selIdx = idx + 1
}

// if selectedIndex does not match the selected option, set it to the index of the
// first radio item with that label
func (r *RadioGroup) updateSelectedIndex() {
	sel := r.selected
	sIdx := r.selectedIndex()
	if sIdx >= 0 && sIdx < len(r.options) && r.options[sIdx] == sel {
		return // they match
	}
	if sIdx == -1 && sel == "" {
		return // nothing selected
	}

	sIdx = -1
	for i, opt := range r.options {
		if sel == opt {
			sIdx = i
			break
		}
	}
	r.setSelectedIndex(sIdx)
}

type radioGroupRenderer struct {
	widget.BaseRenderer

	// slice of *radioItem, but using core.CanvasObject as the type
	// so we can directly set it to the BaseRenderer's objects slice
	items []core.CanvasObject
	radio *RadioGroup
}

// Layout the components of the radio widget
func (r *radioGroupRenderer) Layout(size geo.Size) {
	count := 1
	if len(r.items) > 0 {
		count = len(r.items)
	}
	var itemHeight, itemWidth float32
	minSize := r.radio.MinSize()
	if r.radio.horizontal {
		itemHeight = minSize.Height
		itemWidth = minSize.Width / float32(count)
	} else {
		itemHeight = minSize.Height / float32(count)
		itemWidth = minSize.Width
	}

	itemSize := geo.NewSize(itemWidth, itemHeight)
	x, y := float32(0), float32(0)
	for _, item := range r.items {
		item.Resize(itemSize)
		item.Move(geo.NewPos(x, y))
		if r.radio.horizontal {
			x += itemWidth
		} else {
			y += itemHeight
		}
	}
	// Under RTL the items run from the right edge, the first rightmost
	// (#1392).
	mirrorIfRTL(r.items, size.Width)
}

// MinSize calculates the minimum size of a radio item.
// This is based on the contained text, the radio icon and a standard amount of padding
// between each item.
func (r *radioGroupRenderer) MinSize() geo.Size {
	width := float32(0)
	height := float32(0)
	for _, item := range r.items {
		itemMin := item.MinSize()

		width = geo.Max(width, itemMin.Width)
		height = geo.Max(height, itemMin.Height)
	}

	if r.radio.horizontal {
		width = width * float32(len(r.items))
	} else {
		height = height * float32(len(r.items))
	}

	return geo.NewSize(width, height)
}

func (r *radioGroupRenderer) Refresh() {
	r.radio.updateSelectedIndex()
	r.updateItems(true)
	r.Layout(r.radio.Size())
	canvas.Refresh(r.radio.super())
}

func (r *radioGroupRenderer) updateItems(refresh bool) {
	if len(r.items) < len(r.radio.options) {
		for i := len(r.items); i < len(r.radio.options); i++ {
			idx := i
			item := newRadioItem(r.radio.options[idx], func(item *radioItem) {
				r.radio.itemTapped(item, idx)
			})
			r.items = append(r.items, item)
		}
	} else if len(r.items) > len(r.radio.options) {
		total := len(r.radio.options)
		r.items = r.items[:total]
	}
	r.SetObjects(r.items)

	for i, item := range r.items {
		item := item.(*radioItem)
		changed := false
		if l := r.radio.options[i]; l != item.Label {
			item.Label = r.radio.options[i]
			changed = true
		}
		if sel := i == r.radio.selectedIndex(); sel != item.Selected {
			item.Selected = sel
			changed = true
		}
		if d := r.radio.Disabled(); d != item.Disabled() {
			item.disabled = d
			changed = true
		}

		if refresh || changed {
			item.Refresh()
		}
	}
}
