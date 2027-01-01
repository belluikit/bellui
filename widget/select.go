package widget

import (
	"fmt"
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

const defaultPlaceHolder string = "(Select one)"

var (
	_ core.Widget             = (*Select)(nil)
	_ event.Hoverable         = (*Select)(nil)
	_ event.Tappable          = (*Select)(nil)
	_ event.Focusable         = (*Select)(nil)
	_ core.Disableable        = (*Select)(nil)
	_ core.Accessible         = (*Select)(nil)
	_ core.AccessibleStateful = (*Select)(nil)
	_ core.AccessibleValuer   = (*Select)(nil)
)

// Select widget has a list of options, with the current one shown, and triggers an event func when clicked
type Select struct {
	DisableableWidget
	pressTarget

	alignment   bellui.TextAlign
	selected    string
	options     []string
	placeHolder string

	onChanged        func(string)
	changedListeners listen.List[func(string)]

	// onChangedInternal is the write-back of Bind. It is not the app's handler,
	// which a binding must not replace, and runs before it, so that it never reads
	// a stale value from the source.
	onChangedInternal func(string)

	binder basicBinder

	focused bool
	hovered bool
	popUp   *PopUpMenu
}

// NewSelect creates a new select widget with the set list of options and changes handler
func NewSelect(options []string, changed func(string)) *Select {
	s := &Select{
		onChanged:   changed,
		options:     slices.Clone(options),
		placeHolder: defaultPlaceHolder,
	}
	s.ExtendBaseWidget(s)
	return s
}

// NewSelectWithData returns a new select widget connected to the specified data source.
//
// Since: 1.0
func NewSelectWithData(options []string, data binding.String) *Select {
	sel := NewSelect(options, nil)
	sel.Bind(data)

	return sel
}

// AccessibleRole returns [core.RoleComboBox].
func (s *Select) AccessibleRole() core.AccessibleRole { return core.RoleComboBox }

// AccessibleLabel returns the placeholder text. The default one is no name for a
// selected value, so it is left out then.
func (s *Select) AccessibleLabel() string {
	return selectLabel(s.selected, s.placeHolder)
}

// AccessibleValue returns the selected value.
//
// Since: 2.0
func (s *Select) AccessibleValue() string { return s.selected }

// AccessibleRange is not applicable to a select; it returns zeros.
//
// Since: 2.0
func (s *Select) AccessibleRange() (min, max, current float64) { return 0, 0, 0 }

// selectLabel is the accessible name of a [Select] or [SearchSelect].
func selectLabel(selected, placeHolder string) string {
	if placeHolder != "" && placeHolder != defaultPlaceHolder {
		return placeHolder
	}
	if selected != "" {
		return ""
	}
	return defaultPlaceHolder
}

// shownPlaceHolder is what shows while no option is selected.
func (s *Select) shownPlaceHolder() string {
	if s.placeHolder == "" {
		return defaultPlaceHolder
	}
	return s.placeHolder
}

// AccessibleState returns the disabled state.
func (s *Select) AccessibleState() core.AccessibleState {
	var st core.AccessibleState
	if s.Disabled() {
		st |= core.StateDisabled
	}
	return st
}

// Bind connects the specified data source to this select.
// The current value will be displayed and any changes in the data will cause the widget
// to update.
//
// It leaves the handler of [Select.SetOnChanged] alone: both are called, whichever
// was set first.
//
// Since: 1.0
func (s *Select) Bind(data binding.String) {
	s.binder.SetCallback(s.updateFromData)
	s.binder.Bind(data)

	s.onChangedInternal = func(_ string) {
		s.binder.CallWithData(s.writeData)
	}
}

// ClearSelected selects no option, so that the placeholder shows, and reports it as
// a choice of the user's is. [Select.SetSelectedSilently] with "" doesn't report.
func (s *Select) ClearSelected() {
	if s.setSelected("") {
		s.fireChanged()
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (s *Select) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	th := s.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	icon := NewIcon(th.Icon(theme.IconNameArrowDropDown))
	txtProv := NewRichTextWithText(s.selected)
	txtProv.inset = geo.NewSquareSize(th.Size(theme.SizeNamePadding))
	txtProv.ExtendBaseWidget(txtProv)
	txtProv.truncation = bellui.TextTruncateEllipsis
	if s.Disabled() {
		txtProv.segments[0].(*TextSegment).Style.ColorName = theme.ColorNameDisabled
	}

	background := &canvas.Rectangle{}
	ripple := internalWidget.AttachPress(&s.pressTarget, s.pressShape)
	objects := []core.CanvasObject{background, ripple, txtProv, icon}
	r := &selectRenderer{icon, txtProv, background, objects, s}
	r.updateBackground(th, v)
	r.updateIcon(th)
	r.updateLabel()
	return r
}

// FocusGained is called after this Select has gained focus.
func (s *Select) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost is called after this Select has lost focus.
func (s *Select) FocusLost() {
	s.focused = false
	s.Refresh()
}

// Hide hides the select.
func (s *Select) Hide() {
	if s.popUp != nil {
		s.popUp.Hide()
		s.popUp = nil
	}
	s.BaseWidget.Hide()
}

// MinSize returns the size that this widget should not shrink below
func (s *Select) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *Select) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

// HoverIn is called when a desktop pointer enters the widget
func (s *Select) HoverIn(*event.HoverEvent) {
	s.hovered = true
	s.Refresh()
}

// HoverMoved is called when a desktop pointer hovers over the widget
func (s *Select) HoverMoved(*event.HoverEvent) {
}

// HoverOut is called when a desktop pointer exits the widget
func (s *Select) HoverOut() {
	internalWidget.CancelPress(&s.pressTarget)
	s.hovered = false
	s.Refresh()
}

// Move changes the relative position of the select.
func (s *Select) Move(pos geo.Position) {
	s.BaseWidget.Move(pos)

	if s.popUp != nil {
		s.popUp.Move(s.popUpPos())
	}
}

// Resize sets a new size for a widget.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (s *Select) Resize(size geo.Size) {
	s.BaseWidget.Resize(size)

	if s.popUp != nil {
		s.popUp.Resize(geo.NewSize(size.Width, s.popUp.MinSize().Height))
	}
}

// SelectedIndex returns the index value of the currently selected item in Options list.
// It will return -1 if there is no selection.
func (s *Select) SelectedIndex() int {
	for i, option := range s.options {
		if s.selected == option {
			return i
		}
	}
	return -1 // not selected/found
}

// Options is the options to choose from. It is a copy.
//
// Since: 2.0
func (s *Select) Options() []string {
	own.Check()
	return slices.Clone(s.options)
}

// SetOptions sets the options to choose from. It leaves [Select.Selected] alone,
// and a menu that is open keeps the ones it has.
//
// Since: 1.0
func (s *Select) SetOptions(options []string) {
	own.Check()
	if slices.Equal(s.options, options) {
		return
	}
	s.options = slices.Clone(options)
}

// PlaceHolder is the text that shows while no option is selected.
//
// Since: 2.0
func (s *Select) PlaceHolder() string {
	own.Check()
	return s.placeHolder
}

// SetPlaceHolder sets the text that shows while no option is selected, or for ""
// the default one. The widget is as wide as this text needs.
//
// Since: 2.0
func (s *Select) SetPlaceHolder(placeHolder string) {
	own.Check()
	if s.placeHolder == placeHolder {
		return
	}
	s.placeHolder = placeHolder
	s.stateChanged(tree.Layout)
}

// Alignment is where the text sits in the widget and in its menu.
//
// Since: 2.0
func (s *Select) Alignment() bellui.TextAlign {
	own.Check()
	return s.alignment
}

// SetAlignment sets where the text sits in the widget and in its menu.
//
// Since: 2.0
func (s *Select) SetAlignment(alignment bellui.TextAlign) {
	own.Check()
	if s.alignment == alignment {
		return
	}
	s.alignment = alignment
	s.stateChanged(tree.Paint)
}

// OnChanged is the handler [Select.SetOnChanged] set, or nil.
//
// Since: 2.0
func (s *Select) OnChanged() func(string) {
	own.Check()
	return s.onChanged
}

// SetOnChanged sets the one function to call with the selected option, or "",
// when the user chooses one or the selection changes, in place of the one it had.
// It belongs to whoever makes the widget; other code uses
// [Select.AddChangedListener].
//
// Since: 2.0
func (s *Select) SetOnChanged(changed func(string)) {
	own.Check()
	s.onChanged = changed
}

// AddChangedListener adds a function to call with the selected option, or "",
// when the user chooses one or the selection changes, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (s *Select) AddChangedListener(changed func(string)) (remove func()) {
	own.Check()
	return s.changedListeners.Add(changed)
}

// Selected is the selected option, or "".
//
// Since: 2.0
func (s *Select) Selected() string {
	own.Check()
	return s.selected
}

// SetSelected selects the option, and reports it as a choice of the user's is. It
// does nothing for a text that is not one of [Select.Options].
// [Select.SetSelectedSilently] doesn't report.
func (s *Select) SetSelected(text string) {
	own.Check()
	if slices.Contains(s.options, text) && s.setSelected(text) {
		s.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called, and a bound data source is not written. With "" no option is selected.
//
// Since: 2.0
func (s *Select) SetSelectedSilently(text string) {
	own.Check()
	if text == "" || slices.Contains(s.options, text) {
		s.setSelected(text)
	}
}

func (s *Select) setSelected(text string) (changed bool) {
	own.Check()
	if s.selected == text {
		return false
	}
	s.selected = text
	s.stateChanged(tree.Layout)
	return true
}

// fireChanged tells the bound source, the handler and then the listeners.
func (s *Select) fireChanged() {
	if s.onChangedInternal != nil {
		s.onChangedInternal(s.selected)
	}
	if s.onChanged != nil {
		s.onChanged(s.selected)
	}
	s.changedListeners.Each(func(changed func(string)) { changed(s.selected) })
}

// SetSelectedIndex is [Select.SetSelected] for the option at index. It does nothing
// for one that is not there.
func (s *Select) SetSelectedIndex(index int) {
	own.Check()
	if index >= 0 && index < len(s.options) {
		s.SetSelected(s.options[index])
	}
}

// Tapped is called when a pointer tapped event is captured and triggers any tap handler
func (s *Select) Tapped(ev *event.PointEvent) {
	if s.Disabled() {
		return
	}

	if !s.focused {
		focusIfNotMobile(s.super())
	}

	internalWidget.TapPress(&s.pressTarget, ev)
	s.Refresh()

	s.showPopUp()
}

// TypedKey is called if a key event happens while this Select is focused.
func (s *Select) TypedKey(ev *event.KeyEvent) {
	switch ev.Name {
	case event.KeySpace, event.KeyUp, event.KeyDown:
		internalWidget.TapPress(&s.pressTarget, nil)
		s.showPopUp()
	case event.KeyRight:
		// Under a right-to-left layout the visual reading order is reversed, so
		// the right arrow steps to the previous option rather than the next.
		if isRTLAt(s.super()) {
			s.cycleSelection(-1)
		} else {
			s.cycleSelection(1)
		}
	case event.KeyLeft:
		if isRTLAt(s.super()) {
			s.cycleSelection(1)
		} else {
			s.cycleSelection(-1)
		}
	}
}

// cycleSelection advances the selected option by step (+1 next, -1 previous),
// wrapping around the ends.
func (s *Select) cycleSelection(step int) {
	count := len(s.options)
	if count == 0 {
		return
	}
	i := s.SelectedIndex() + step
	if i >= count {
		i = 0
	} else if i < 0 {
		i = count - 1
	}
	s.SetSelectedIndex(i)
}

// TypedRune is called if a text event happens while this Select is focused.
func (s *Select) TypedRune(_ rune) {
	// intentionally left blank
}

// Unbind disconnects any configured data source from this Select.
// The current value will remain at the last value of the data source.
//
// It leaves the handler of [Select.SetOnChanged] alone.
//
// Since: 1.0
func (s *Select) Unbind() {
	s.onChangedInternal = nil
	s.binder.Unbind()
}

func (s *Select) popUpPos() geo.Position {
	return bellui.AbsolutePositionForPoint(s.super(), geo.NewPos(0, s.Size().Height-s.Theme().Size(theme.SizeNameInputBorder)))
}

func (s *Select) showPopUp() {
	items := make([]*bellui.MenuItem, len(s.options))
	for i := range s.options {
		text := s.options[i] // capture
		items[i] = bellui.NewMenuItem(text, func() {
			s.setSelected(text)
			s.popUp = nil
			s.fireChanged() // for the option it had too, as the user chose it
		})
	}

	c := bellui.CurrentApp().Driver().CanvasForObject(s.super())
	if c == nil {
		return // widget not yet attached to a canvas (e.g., hidden tab)
	}
	pop := NewPopUpMenu(bellui.NewMenu("", items...), c)
	pop.alignment = s.alignment
	InheritDirection(pop, s.super()) // a scope around the Select applies to its menu (#749)
	pop.ShowAtPosition(s.popUpPos())
	pop.Resize(geo.NewSize(s.Size().Width, pop.MinSize().Height))
	pop.dismissHook = func() {
		pop.Hide()
		if s.popUp == pop {
			s.popUp = nil
		}
	}
	s.popUp = pop
}

// pressShape is the whole field, in OnSurface, unless it is disabled. It
// replaces a ripple that ran only after the release (#1091).
func (s *Select) pressShape() (internalWidget.PressShape, bool) {
	if s.Disabled() {
		return internalWidget.PressShape{}, false
	}
	return selectPressShape(s.Theme(), s.Size()), true
}

// selectPressShape is the pressed state of a select field: the whole field,
// with the input's corners, in OnSurface.
func selectPressShape(th bellui.Theme, size geo.Size) internalWidget.PressShape {
	return internalWidget.PressShape{
		Size:         size,
		CornerRadius: th.Size(theme.SizeNameInputRadius),
		Content:      th.Color(theme.ColorNameOnSurface, bellui.CurrentApp().Settings().ThemeVariant()),
	}
}

func (s *Select) updateFromData(data binding.DataItem) {
	if data == nil {
		return
	}
	stringSource, ok := data.(binding.String)
	if !ok {
		return
	}

	val, err := stringSource.Get()
	if err != nil {
		return
	}
	s.SetSelected(val)
}

func (s *Select) writeData(data binding.DataItem) {
	if data == nil {
		return
	}
	stringTarget, ok := data.(binding.String)
	if !ok {
		return
	}
	currentValue, err := stringTarget.Get()
	if err != nil {
		return
	}
	if currentValue != s.selected {
		err := stringTarget.Set(s.selected)
		if err != nil {
			bellui.LogError(fmt.Sprintf("Failed to set binding value to %s", s.selected), err)
		}
	}
}

type selectRenderer struct {
	icon       *Icon
	label      *RichText
	background *canvas.Rectangle

	objects []core.CanvasObject
	combo   *Select
}

func (s *selectRenderer) Objects() []core.CanvasObject {
	return s.objects
}

// Destroy has nothing to release: the renderer's objects are torn down by the
// framework's destroy walk, the dropdown popup is owned by the Select widget and
// dismissed in Hide, and the press feedback's animations are one-shot ones
// that unregister when they complete, as for Button.
func (s *selectRenderer) Destroy() {}

// Layout the components of the button widget
func (s *selectRenderer) Layout(size geo.Size) {
	th := s.combo.Theme()
	pad := th.Size(theme.SizeNamePadding)
	iconSize := th.Size(theme.SizeNameInlineIcon)
	innerPad := th.Size(theme.SizeNameInnerPadding)
	s.background.Resize(geo.NewSize(size.Width, size.Height))
	s.label.inset = geo.NewSquareSize(pad)

	iconPos := geo.NewPos(size.Width-iconSize-innerPad, (size.Height-iconSize)/2)
	labelSize := geo.NewSize(iconPos.X-pad, s.label.MinSize().Height)

	s.label.Resize(labelSize)
	s.label.Move(geo.NewPos(pad, (size.Height-labelSize.Height)/2))

	s.icon.Resize(geo.NewSquareSize(iconSize))
	s.icon.Move(iconPos)
}

// MinSize calculates the minimum size of a select button.
// This is based on the selected text, the drop icon and a standard amount of padding added.
func (s *selectRenderer) MinSize() geo.Size {
	th := s.combo.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)

	minPlaceholderWidth := measureText(s.combo, s.combo.shownPlaceHolder(), th.Size(theme.SizeNameText), bellui.TextStyle{}).Width
	min := s.label.MinSize()
	min.Width = minPlaceholderWidth
	min = min.Add(geo.NewSize(innerPad*3, innerPad))
	return min.Add(geo.NewSize(th.Size(theme.SizeNameInlineIcon)+innerPad, 0))
}

// updateBackground gives the background the colors, outline and corners of the
// theme's render style.
func (s *selectRenderer) updateBackground(th bellui.Theme, v bellui.ThemeVariant) {
	bgColor := s.bgColor(th, v)
	s.background.SetFillColor(bgColor)
	s.background.SetCornerRadius(buttonRadius(th))

	if internaltheme.RenderStyleForWidget(s.combo) == internaltheme.RenderStyleModern {
		s.background.SetStrokeWidth(1)
		s.background.SetStrokeColor(lightenColor(bgColor, 0.15))
	} else {
		s.background.SetStrokeWidth(0)
		s.background.SetStrokeColor(color.Transparent)
	}
}

func (s *selectRenderer) Refresh() {
	th := s.combo.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	s.updateLabel()
	s.updateIcon(th)
	s.updateBackground(th, v)

	s.Layout(s.combo.Size())
	if s.combo.popUp != nil {
		s.combo.popUp.alignment = s.combo.alignment
		s.combo.popUp.Move(s.combo.popUpPos())
		s.combo.popUp.Resize(geo.NewSize(s.combo.Size().Width, s.combo.popUp.MinSize().Height))
		s.combo.popUp.Refresh()
	}
	s.background.Refresh()
	canvas.Refresh(s.combo.super())
}

func (s *selectRenderer) bgColor(th bellui.Theme, v bellui.ThemeVariant) color.Color {
	return selectBgColor(th, v, s.combo.Disabled(), s.combo.focused, s.combo.hovered)
}

// selectBgColor is the fill of a select field, [Select] or [SearchSelect], in
// the given state.
func selectBgColor(th bellui.Theme, v bellui.ThemeVariant, disabled, focused, hovered bool) color.Color {
	base := th.Color(theme.ColorNameInputBackground, v)
	if disabled {
		return th.Color(theme.ColorNameDisabledButton, v)
	}
	onSurface := th.Color(theme.ColorNameOnSurface, v)
	if focused {
		return blendColor(base, theme.StateLayerFocus(onSurface))
	}
	if hovered {
		return blendColor(base, theme.StateLayerHover(onSurface))
	}
	return base
}

func (s *selectRenderer) updateIcon(th bellui.Theme) {
	icon := th.Icon(theme.IconNameArrowDropDown)
	if s.combo.Disabled() {
		s.icon.resource = theme.NewDisabledResource(icon)
	} else {
		s.icon.resource = icon
	}
	s.icon.Refresh()
}

func (s *selectRenderer) updateLabel() {
	segment := s.label.segments[0].(*TextSegment)
	oldText, oldStyle := segment.Text, segment.Style
	segment.Style.Alignment = s.combo.alignment
	if s.combo.Disabled() {
		segment.Style.ColorName = theme.ColorNameDisabled
	} else {
		segment.Style.ColorName = theme.ColorNameForeground
	}
	if s.combo.selected == "" {
		segment.Text = s.combo.shownPlaceHolder()
	} else {
		segment.Text = s.combo.selected
	}
	s.label.segmentEdited(segment, oldText, oldStyle)
	s.label.Refresh()
}
