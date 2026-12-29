package widget

import (
	"slices"
	"strings"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
)

var _ core.Widget = (*CheckGroup)(nil)

// CheckGroup widget has a list of text labels and checkbox icons next to each.
// Changing the selection (any number can be selected) will trigger the changed func.
//
// Since: 1.0
type CheckGroup struct {
	DisableableWidget
	horizontal bool
	required   bool
	options    []string // no option twice
	selected   []string

	onChanged        func([]string)
	changedListeners listen.List[func([]string)]

	items []*Check
}

// NewCheckGroup creates a new check group widget with the set options and change handler
//
// Since: 1.0
func NewCheckGroup(options []string, changed func([]string)) *CheckGroup {
	r := &CheckGroup{
		options:   removeDuplicates(options),
		onChanged: changed,
	}
	r.ExtendBaseWidget(r)
	r.update()
	return r
}

// Append adds a new option to the end of a CheckGroup widget.
func (r *CheckGroup) Append(option string) {
	r.SetOptions(append(slices.Clone(r.options), option))
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (r *CheckGroup) CreateRenderer() core.WidgetRenderer {
	r.ExtendBaseWidget(r)

	r.update()
	return &checkGroupRenderer{widget.NewBaseRenderer(r.itemObjects()), r}
}

// MinSize returns the size that this widget should not shrink below
func (r *CheckGroup) MinSize() geo.Size {
	r.ExtendBaseWidget(r)
	return r.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (r *CheckGroup) HeightForWidth(width float32) float32 {
	r.ExtendBaseWidget(r)
	return r.BaseWidget.HeightForWidth(width)
}

// Remove removes the first occurrence of the specified option found from a CheckGroup widget.
// Return true if an option was removed.
//
// Since: 1.0
func (r *CheckGroup) Remove(option string) bool {
	own.Check()
	same := func(o string) bool { return strings.EqualFold(option, o) }
	i := slices.IndexFunc(r.options, same)
	if i < 0 {
		return false
	}
	r.options = slices.Delete(slices.Clone(r.options), i, i+1)
	if j := slices.IndexFunc(r.selected, same); j >= 0 {
		r.selected = slices.Delete(slices.Clone(r.selected), j, j+1)
	}
	r.update()
	r.stateChanged(tree.Layout)
	return true
}

// Selected is the checked options, in the order they were checked. It is a copy.
//
// Since: 2.0
func (r *CheckGroup) Selected() []string {
	own.Check()
	return slices.Clone(r.selected)
}

// SetSelected checks these options and unchecks the others, and reports it as a
// tap does. [CheckGroup.SetSelectedSilently] doesn't report.
func (r *CheckGroup) SetSelected(options []string) {
	if r.setSelected(options) {
		r.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (r *CheckGroup) SetSelectedSilently(options []string) {
	r.setSelected(options)
}

func (r *CheckGroup) setSelected(options []string) (changed bool) {
	own.Check()
	if slices.Equal(r.selected, options) {
		return false
	}
	r.selected = slices.Clone(options)
	r.update()
	r.stateChanged(tree.Paint)
	return true
}

// fireChanged tells the handler and then the listeners. Each gets a copy.
func (r *CheckGroup) fireChanged() {
	if r.onChanged != nil {
		r.onChanged(slices.Clone(r.selected))
	}
	r.changedListeners.Each(func(changed func([]string)) { changed(slices.Clone(r.selected)) })
}

// Options is the options, one check box for each. It is a copy.
//
// Since: 2.0
func (r *CheckGroup) Options() []string {
	own.Check()
	return slices.Clone(r.options)
}

// SetOptions sets the options, one check box for each. One that is there twice
// counts once. It leaves [CheckGroup.Selected] alone.
//
// Since: 2.0
func (r *CheckGroup) SetOptions(options []string) {
	own.Check()
	options = removeDuplicates(options)
	if slices.Equal(r.options, options) {
		return
	}
	r.options = options
	r.update()
	r.stateChanged(tree.Layout)
}

// Horizontal is whether the check boxes are in a row and not in a column.
//
// Since: 2.0
func (r *CheckGroup) Horizontal() bool {
	own.Check()
	return r.horizontal
}

// SetHorizontal puts the check boxes in a row, or in a column, as they are at
// first.
//
// Since: 2.0
func (r *CheckGroup) SetHorizontal(horizontal bool) {
	own.Check()
	if r.horizontal == horizontal {
		return
	}
	r.horizontal = horizontal
	r.stateChanged(tree.Layout)
}

// Required is whether the user can't uncheck the last option that is checked.
//
// Since: 2.0
func (r *CheckGroup) Required() bool {
	own.Check()
	return r.required
}

// SetRequired keeps the user from unchecking the last option that is checked. It
// checks none itself.
//
// Since: 2.0
func (r *CheckGroup) SetRequired(required bool) {
	own.Check()
	if r.required == required {
		return
	}
	r.required = required
}

// OnChanged is the handler [CheckGroup.SetOnChanged] set, or nil.
//
// Since: 2.0
func (r *CheckGroup) OnChanged() func([]string) {
	own.Check()
	return r.onChanged
}

// SetOnChanged sets the one function to call with the checked options when they
// change, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [CheckGroup.AddChangedListener].
//
// Since: 2.0
func (r *CheckGroup) SetOnChanged(changed func([]string)) {
	own.Check()
	r.onChanged = changed
}

// AddChangedListener adds a function to call with the checked options when they
// change, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (r *CheckGroup) AddChangedListener(changed func([]string)) (remove func()) {
	own.Check()
	return r.changedListeners.Add(changed)
}

func (r *CheckGroup) itemTapped(item *Check) {
	if r.Disabled() {
		return
	}

	selected := slices.Clone(r.selected)
	if i := slices.Index(selected, item.text); i < 0 {
		selected = append(selected, item.text)
	} else if r.required && len(selected) == 1 {
		item.SetCheckedSilently(true)
		return
	} else {
		selected = slices.Delete(selected, i, i+1)
	}
	r.SetSelected(selected)
}

// update makes the items match the options, the selection and the disabled state.
// Drawing them again is up to the caller.
func (r *CheckGroup) update() {
	for len(r.items) < len(r.options) {
		var item *Check
		item = NewCheck("", nil)
		item.onChangedInternal = func(bool) { r.itemTapped(item) }
		r.items = append(r.items, item)
	}
	r.items = r.items[:len(r.options)]
	for i, item := range r.items {
		item.text = r.options[i]
		item.checked = slices.Contains(r.selected, item.text)
		item.disabled = r.Disabled()
	}
}

func (r *CheckGroup) itemObjects() []core.CanvasObject {
	objects := make([]core.CanvasObject, len(r.items))
	for i, item := range r.items {
		objects[i] = item
	}
	return objects
}

type checkGroupRenderer struct {
	widget.BaseRenderer
	checks *CheckGroup
}

// Layout the components of the checks widget
func (r *checkGroupRenderer) Layout(size geo.Size) {
	count := 1
	if len(r.Objects()) > 0 {
		count = len(r.Objects())
	}
	var itemHeight, itemWidth float32
	minSize := r.checks.MinSize()
	if r.checks.horizontal {
		itemHeight = minSize.Height
		itemWidth = minSize.Width / float32(count)
	} else {
		itemHeight = minSize.Height / float32(count)
		itemWidth = minSize.Width
	}

	itemSize := geo.NewSize(itemWidth, itemHeight)
	x, y := float32(0), float32(0)
	for _, item := range r.Objects() {
		item.Resize(itemSize)
		item.Move(geo.NewPos(x, y))
		if r.checks.horizontal {
			x += itemWidth
		} else {
			y += itemHeight
		}
	}
	// Under RTL the items run from the right edge, the first rightmost
	// (#1392).
	mirrorIfRTL(r.Objects(), size.Width)
}

// MinSize calculates the minimum size of a checks item.
// This is based on the contained text, the checks icon and a standard amount of padding
// between each item.
func (r *checkGroupRenderer) MinSize() geo.Size {
	width := float32(0)
	height := float32(0)
	for _, item := range r.Objects() {
		itemMin := item.MinSize()

		width = geo.Max(width, itemMin.Width)
		height = geo.Max(height, itemMin.Height)
	}

	if r.checks.horizontal {
		width = width * float32(len(r.Objects()))
	} else {
		height = height * float32(len(r.Objects()))
	}

	return geo.NewSize(width, height)
}

func (r *checkGroupRenderer) Refresh() {
	r.checks.update()
	r.SetObjects(r.checks.itemObjects())
	for _, item := range r.checks.items {
		item.Refresh()
	}
	r.Layout(r.checks.Size())
	canvas.Refresh(r.checks.super())
}

func removeDuplicates(options []string) []string {
	var result []string
	found := make(map[string]bool)

	for _, option := range options {
		if _, ok := found[option]; !ok {
			found[option] = true
			result = append(result, option)
		}
	}

	return result
}
