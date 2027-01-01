package widget

import (
	"image/color"
	"slices"
	"strings"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget             = (*SearchSelect)(nil)
	_ core.Disableable        = (*SearchSelect)(nil)
	_ event.Focusable         = (*SearchSelect)(nil)
	_ core.Accessible         = (*SearchSelect)(nil)
	_ core.AccessibleStateful = (*SearchSelect)(nil)
)

// SearchSelect is a dropdown widget with text search filtering and support for
// preferred options shown at the top with a divider.
type SearchSelect struct {
	DisableableWidget
	pressTarget

	options     []string
	preferred   []string // shown first, above a divider
	selected    string
	placeHolder string
	readOnly    bool

	onChanged        func(string)
	changedListeners listen.List[func(string)]

	entry   *Entry
	list    *List
	popUp   *PopUp
	filter  string
	focused bool
	hovered bool
}

// NewSearchSelect creates a new SearchSelect with the given options and change handler.
func NewSearchSelect(options []string, changed func(string)) *SearchSelect {
	s := &SearchSelect{
		options:     slices.Clone(options),
		onChanged:   changed,
		placeHolder: defaultPlaceHolder,
	}
	s.ExtendBaseWidget(s)
	return s
}

// AccessibleRole returns [core.RoleComboBox].
func (s *SearchSelect) AccessibleRole() core.AccessibleRole { return core.RoleComboBox }

// AccessibleLabel returns the placeholder text. The default one is no name for a
// selected value, so it is left out then.
func (s *SearchSelect) AccessibleLabel() string { return selectLabel(s.selected, s.placeHolder) }

// AccessibleValue returns the selected value.
//
// Since: 2.0
func (s *SearchSelect) AccessibleValue() string { return s.selected }

// AccessibleRange is not applicable to a select; it returns zeros.
//
// Since: 2.0
func (s *SearchSelect) AccessibleRange() (min, max, current float64) { return 0, 0, 0 }

// AccessibleState returns the disabled and read-only states.
func (s *SearchSelect) AccessibleState() core.AccessibleState {
	var st core.AccessibleState
	if s.Disabled() {
		st |= core.StateDisabled
	}
	if s.readOnly {
		st |= core.StateReadOnly
	}
	return st
}

// shownText is what the field shows: the selected value, or the placeholder.
func (s *SearchSelect) shownText() string {
	if s.selected != "" {
		return s.selected
	}
	if s.placeHolder != "" {
		return s.placeHolder
	}
	return defaultPlaceHolder
}

// Selected is the current value, or "".
//
// Since: 2.0
func (s *SearchSelect) Selected() string {
	own.Check()
	return s.selected
}

// SetSelected sets the current value, and reports it as a choice of the user's is.
// It need not be one of [SearchSelect.Options].
// [SearchSelect.SetSelectedSilently] doesn't report.
func (s *SearchSelect) SetSelected(text string) {
	if s.setSelected(text) {
		s.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (s *SearchSelect) SetSelectedSilently(text string) {
	s.setSelected(text)
}

func (s *SearchSelect) setSelected(text string) (changed bool) {
	own.Check()
	if s.selected == text {
		return false
	}
	s.selected = text
	s.stateChanged(tree.Layout)
	return true
}

// fireChanged tells the handler and then the listeners.
func (s *SearchSelect) fireChanged() {
	if s.onChanged != nil {
		s.onChanged(s.selected)
	}
	s.changedListeners.Each(func(changed func(string)) { changed(s.selected) })
}

// ClearSelected sets the value to "", so that the placeholder shows. It is not
// reported.
func (s *SearchSelect) ClearSelected() {
	s.setSelected("")
}

// Options is the options to choose from. It is a copy.
//
// Since: 2.0
func (s *SearchSelect) Options() []string {
	own.Check()
	return slices.Clone(s.options)
}

// SetOptions sets the options to choose from. It leaves [SearchSelect.Selected]
// alone.
func (s *SearchSelect) SetOptions(options []string) {
	own.Check()
	if slices.Equal(s.options, options) {
		return
	}
	s.options = slices.Clone(options)
	s.optionsChanged()
}

// Preferred is the options the list shows first, above a divider. It is a copy.
//
// Since: 2.0
func (s *SearchSelect) Preferred() []string {
	own.Check()
	return slices.Clone(s.preferred)
}

// SetPreferred sets the options the list shows first, above a divider.
func (s *SearchSelect) SetPreferred(preferred []string) {
	own.Check()
	if slices.Equal(s.preferred, preferred) {
		return
	}
	s.preferred = slices.Clone(preferred)
	s.optionsChanged()
}

// optionsChanged shows the options in the list, if that is open. The field itself
// doesn't show them.
func (s *SearchSelect) optionsChanged() {
	if s.popUp != nil && s.popUp.Visible() {
		s.list.Refresh()
	}
}

// PlaceHolder is the text that shows while the value is "".
//
// Since: 2.0
func (s *SearchSelect) PlaceHolder() string {
	own.Check()
	return s.placeHolder
}

// SetPlaceHolder sets the text that shows while the value is "", or for "" the
// default one. The widget is as wide as this text needs.
//
// Since: 2.0
func (s *SearchSelect) SetPlaceHolder(placeHolder string) {
	own.Check()
	if s.placeHolder == placeHolder {
		return
	}
	s.placeHolder = placeHolder
	s.stateChanged(tree.Layout)
}

// ReadOnly is whether the user can't change the value.
//
// Since: 2.0
func (s *SearchSelect) ReadOnly() bool {
	own.Check()
	return s.readOnly
}

// SetReadOnly keeps the user from changing the value. The field looks as it does
// otherwise and takes the focus, but neither a tap nor a key opens the list.
// Disable says that the value is unavailable; this says that it is fixed.
//
// The setters still change it.
//
// Since: 2.0
func (s *SearchSelect) SetReadOnly(readOnly bool) {
	own.Check()
	if s.readOnly == readOnly {
		return
	}
	s.readOnly = readOnly
	s.stateChanged(tree.Paint) // a screen reader reads it after a frame
}

// OnChanged is the handler [SearchSelect.SetOnChanged] set, or nil.
//
// Since: 2.0
func (s *SearchSelect) OnChanged() func(string) {
	own.Check()
	return s.onChanged
}

// SetOnChanged sets the one function to call with the value when the user chooses
// one or it changes, in place of the one it had. It belongs to whoever makes the
// widget; other code uses [SearchSelect.AddChangedListener].
//
// Since: 2.0
func (s *SearchSelect) SetOnChanged(changed func(string)) {
	own.Check()
	s.onChanged = changed
}

// AddChangedListener adds a function to call with the value when the user chooses
// one or it changes, after the handler and the listeners added before. The
// function it returns removes it.
//
// Since: 2.0
func (s *SearchSelect) AddChangedListener(changed func(string)) (remove func()) {
	own.Check()
	return s.changedListeners.Add(changed)
}

// isReadOnly reports whether the user cannot change the value, being disabled
// or [SearchSelect.SetReadOnly].
func (s *SearchSelect) isReadOnly() bool {
	return s.Disabled() || s.readOnly
}

// Tapped focuses the field, except on mobile, and opens the search popup. A
// read-only field only takes the focus. A disabled one does nothing: a canvas
// gives it no focus.
func (s *SearchSelect) Tapped(ev *event.PointEvent) {
	if !s.focused {
		focusIfNotMobile(s.super())
	}
	s.open(ev)
}

// open presses the field, at ev or from a key when it is nil, and opens the
// search popup, unless the user cannot change the value.
func (s *SearchSelect) open(ev *event.PointEvent) {
	if s.isReadOnly() {
		return
	}
	internalWidget.TapPress(&s.pressTarget, ev)
	s.showPopUp()
}

// FocusGained is called when the field has gained the focus.
func (s *SearchSelect) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost is called when the field has lost the focus.
func (s *SearchSelect) FocusLost() {
	s.focused = false
	s.Refresh()
}

// TypedKey opens the search popup on the keys that open a [Select]: Space, Up
// and Down.
func (s *SearchSelect) TypedKey(ev *event.KeyEvent) {
	switch ev.Name {
	case event.KeySpace, event.KeyUp, event.KeyDown:
		s.open(nil)
	}
}

// TypedRune does nothing: the field takes no text, only its popup does.
func (s *SearchSelect) TypedRune(rune) {}

// HoverIn highlights the field.
func (s *SearchSelect) HoverIn(*event.HoverEvent) {
	s.hovered = true
	s.Refresh()
}

// HoverMoved does nothing.
func (s *SearchSelect) HoverMoved(*event.HoverEvent) {}

// HoverOut ends the highlight, and a press the pointer took off the field: it
// gets no MouseUp for a release elsewhere.
func (s *SearchSelect) HoverOut() {
	internalWidget.CancelPress(&s.pressTarget)
	s.hovered = false
	s.Refresh()
}

// pressShape is the whole field, in OnSurface, unless a press does nothing: it
// is disabled (#1091) or read-only (#1274).
func (s *SearchSelect) pressShape() (internalWidget.PressShape, bool) {
	if s.isReadOnly() {
		return internalWidget.PressShape{}, false
	}
	return selectPressShape(s.Theme(), s.Size()), true
}

// CreateRenderer returns the renderer for SearchSelect.
// It reuses Select's visual appearance: background, label, dropdown icon.
func (s *SearchSelect) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)

	label := NewRichTextWithText("")
	label.inset = geo.NewSquareSize(0)
	label.truncation = bellui.TextTruncateEllipsis
	icon := NewIcon(s.Theme().Icon(theme.IconNameArrowDropDown))
	bg := newSelectBackground(s)

	objects := []core.CanvasObject{bg, internalWidget.AttachPress(&s.pressTarget, s.pressShape), label, icon}
	r := &searchSelectRenderer{
		label:   label,
		icon:    icon,
		bg:      bg,
		objects: objects,
		combo:   s,
	}
	r.updateLabel()
	return r
}

// MinSize returns the minimum size.
func (s *SearchSelect) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *SearchSelect) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

type displayItem struct {
	text    string
	divider bool
}

// displayItems returns the display list: preferred (filtered) + divider label + all options (filtered).
func (s *SearchSelect) displayItems() []displayItem {
	filter := strings.ToLower(s.filter)

	var preferred []displayItem
	prefSet := make(map[string]bool, len(s.preferred))
	for _, p := range s.preferred {
		prefSet[p] = true
		if filter == "" || strings.Contains(strings.ToLower(p), filter) {
			preferred = append(preferred, displayItem{text: p})
		}
	}

	var others []displayItem
	for _, opt := range s.options {
		if prefSet[opt] {
			continue
		}
		if filter == "" || strings.Contains(strings.ToLower(opt), filter) {
			others = append(others, displayItem{text: opt})
		}
	}

	if len(preferred) == 0 {
		return others
	}
	if len(others) == 0 {
		return preferred
	}
	result := make([]displayItem, 0, len(preferred)+1+len(others))
	result = append(result, preferred...)
	result = append(result, displayItem{text: "────────", divider: true})
	result = append(result, others...)
	return result
}

// filteredItems returns just the text values for external use (tests, item count).
func (s *SearchSelect) filteredItems() []string {
	items := s.displayItems()
	result := make([]string, 0, len(items))
	for _, di := range items {
		if di.divider {
			result = append(result, "")
		} else {
			result = append(result, di.text)
		}
	}
	return result
}

func (s *SearchSelect) showPopUp() {
	c := bellui.CurrentApp().Driver().CanvasForObject(s.super())
	if c == nil {
		return
	}

	s.filter = ""
	items := s.filteredItems()

	// Search entry at top.
	s.entry = NewEntry()
	s.entry.placeHolder = "Search..."
	s.entry.onChanged = func(text string) {
		s.filter = text
		s.list.Refresh()
		s.list.moveFocus(s.firstRow())
	}
	s.entry.keyHook = s.typedListKey

	// Build display items.
	popWidth := geo.Max(s.Size().Width, float32(250))

	// Find the longest option name to size the template appropriately.
	longestOpt := ""
	for _, opt := range s.options {
		if len(opt) > len(longestOpt) {
			longestOpt = opt
		}
	}
	// Cap at a reasonable length to avoid overly wide popups.
	if len(longestOpt) > 40 {
		longestOpt = longestOpt[:40]
	}

	s.list = NewList(
		func() int {
			return len(s.displayItems())
		},
		func() core.CanvasObject {
			l := NewLabel(longestOpt)
			l.truncation = bellui.TextTruncateEllipsis
			return l
		},
		func(id ListItemID, obj core.CanvasObject) {
			items := s.displayItems()
			if id >= len(items) {
				return
			}
			obj.(*Label).SetText(items[id].text)
		},
	)
	s.list.hideSeparators = true
	s.list.keyHook = s.typedListKey
	s.list.onSelected = func(id ListItemID) {
		items := s.displayItems()
		if id >= len(items) {
			return
		}
		di := items[id]
		if di.divider {
			s.list.UnselectAll()
			return
		}
		if !s.isReadOnly() { // it may have become read-only under the open list
			s.setSelected(di.text)
			s.fireChanged() // for the value it had too, as the user chose it
		}
		if s.popUp != nil {
			s.popUp.Hide()
			s.popUp = nil
		}
	}

	_ = items // initial build

	// Ensure popup is wide enough for the longest item.
	listMinW := s.list.MinSize().Width + theme.Padding()*4
	popWidth = geo.Max(popWidth, listMinW)

	// Popup content: search entry + list.
	listHeight := geo.Min(float32(300), float32(len(s.displayItems()))*s.Theme().Size(theme.SizeNameText)*2.5)
	if listHeight < 100 {
		listHeight = 100
	}
	listBox := bellui.NewContainer(&fixedSizeLayout{width: popWidth, height: listHeight}, s.list)

	content := bellui.NewContainer(layout.NewVBoxLayout(), s.entry, listBox)

	th := s.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	bgColor := th.Color(theme.ColorNameSurfaceContainerHigh, v)

	s.popUp = NewModalPopUp(content, c)
	s.popUp.bgColor = bgColor
	InheritDirection(s.popUp, s.super()) // a scope around the SearchSelect applies to its list (#749, #1744)
	s.popUp.Show()

	// Focus the search entry. It sends the keys that choose to the list, which
	// shows where they are.
	c.Focus(s.entry)
	s.list.remoteFocus = true
	s.list.moveFocus(s.firstRow())
}

// firstRow is the row the keys start on: the first match of a search, and
// without one the current value, so that Return alone changes nothing.
func (s *SearchSelect) firstRow() ListItemID {
	if s.filter == "" && s.selected != "" {
		for i, item := range s.displayItems() {
			if !item.divider && item.text == s.selected {
				return i
			}
		}
	}
	return 0
}

// typedListKey handles the keys that choose in the open list, whether the
// search entry or the list has the focus, and reports whether ev was one.
func (s *SearchSelect) typedListKey(ev *event.KeyEvent) bool {
	step := 1
	switch ev.Name {
	case event.KeyReturn, event.KeyEnter:
		s.list.selectFocused()
		return true
	case event.KeyUp:
		step = -1
	case event.KeyDown:
	default:
		return false
	}
	items := s.displayItems()
	row := min(s.list.currentFocus+step, len(items)-1) // the options may have changed under the list
	if row >= 0 && items[row].divider {
		row += step // there is an option on either side of it
	}
	if row >= 0 {
		s.list.moveFocus(row)
	}
	return true
}

// --- renderer ---

type searchSelectRenderer struct {
	label   *RichText
	icon    *Icon
	bg      *canvas.Rectangle
	objects []core.CanvasObject
	combo   *SearchSelect
}

func (r *searchSelectRenderer) Objects() []core.CanvasObject { return r.objects }

// Destroy has nothing to release: the renderer's objects are torn down by the
// framework's destroy walk, and the dropdown popup is owned by the SearchSelect
// widget and dismissed when a choice is made or the popup loses focus.
func (r *searchSelectRenderer) Destroy() {}

func (r *searchSelectRenderer) Layout(size geo.Size) {
	th := r.combo.Theme()
	pad := th.Size(theme.SizeNamePadding)
	iconSize := th.Size(theme.SizeNameInlineIcon)
	innerPad := th.Size(theme.SizeNameInnerPadding)

	r.bg.Resize(size)
	r.bg.Move(geo.NewPos(0, 0))

	r.label.inset = geo.NewSquareSize(pad)
	iconPos := geo.NewPos(size.Width-iconSize-innerPad, (size.Height-iconSize)/2)
	labelSize := geo.NewSize(iconPos.X-pad, r.label.MinSize().Height)
	r.label.Resize(labelSize)
	r.label.Move(geo.NewPos(pad, (size.Height-labelSize.Height)/2))

	r.icon.Resize(geo.NewSquareSize(iconSize))
	r.icon.Move(iconPos)
}

func (r *searchSelectRenderer) MinSize() geo.Size {
	th := r.combo.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)

	placeholder := r.combo.placeHolder
	if placeholder == "" {
		placeholder = defaultPlaceHolder
	}
	minW := measureText(r.combo, placeholder, th.Size(theme.SizeNameText), bellui.TextStyle{}).Width
	min := r.label.MinSize()
	min.Width = minW
	min = min.Add(geo.NewSize(innerPad*3, innerPad))
	return min.Add(geo.NewSize(th.Size(theme.SizeNameInlineIcon)+innerPad, 0))
}

func (r *searchSelectRenderer) Refresh() {
	r.updateLabel()
	r.updateIcon()
	th := r.combo.Theme()
	r.bg.SetFillColor(r.combo.bgColor(th))
	r.bg.SetCornerRadius(buttonRadius(th))
	r.bg.Refresh()
	r.Layout(r.combo.Size())
}

func (r *searchSelectRenderer) updateLabel() {
	seg := r.label.segments[0].(*TextSegment)
	oldText, oldStyle := seg.Text, seg.Style
	if r.combo.Disabled() {
		seg.Style.ColorName = theme.ColorNameDisabled
	} else {
		seg.Style.ColorName = theme.ColorNameForeground
	}
	seg.Text = r.combo.shownText()
	r.label.segmentEdited(seg, oldText, oldStyle)
	r.label.Refresh()
}

func (r *searchSelectRenderer) updateIcon() {
	th := r.combo.Theme()
	icon := th.Icon(theme.IconNameArrowDropDown)
	if r.combo.Disabled() {
		r.icon.resource = theme.NewDisabledResource(icon)
	} else {
		r.icon.resource = icon
	}
	r.icon.Refresh()
}

// newSelectBackground creates a themed background rectangle matching Select's appearance.
func newSelectBackground(s *SearchSelect) *canvas.Rectangle {
	th := s.Theme()
	bg := canvas.NewRectangle(s.bgColor(th))
	bg.SetCornerRadius(buttonRadius(th))
	return bg
}

func (s *SearchSelect) bgColor(th bellui.Theme) color.Color {
	return selectBgColor(th, bellui.CurrentApp().Settings().ThemeVariant(), s.Disabled(), s.focused, s.hovered)
}

// fixedSizeLayout constrains children to a fixed width and height.
type fixedSizeLayout struct {
	width, height float32
}

func (l *fixedSizeLayout) Layout(objects []core.CanvasObject, _ geo.Size) {
	for _, o := range objects {
		o.Resize(geo.NewSize(l.width, l.height))
		o.Move(geo.NewPos(0, 0))
	}
}

func (l *fixedSizeLayout) MinSize(_ []core.CanvasObject) geo.Size {
	return geo.NewSize(l.width, l.height)
}

func (l *fixedSizeLayout) HeightForWidth([]core.CanvasObject, float32) float32 { return l.height }

var _ core.Layout = (*fixedSizeLayout)(nil)
