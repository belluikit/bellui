package widget

import (
	"fmt"
	"image/color"
	"math"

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
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Draggable         = (*Slider)(nil)
	_ event.Focusable         = (*Slider)(nil)
	_ event.Hoverable         = (*Slider)(nil)
	_ event.Tappable          = (*Slider)(nil)
	_ core.Disableable        = (*Slider)(nil)
	_ core.Accessible         = (*Slider)(nil)
	_ core.AccessibleValuer   = (*Slider)(nil)
	_ core.AccessibleActioner = (*Slider)(nil)
)

// Slider is a widget that can slide between two fixed values.
type Slider struct {
	BaseWidget

	value float64
	min   float64
	max   float64
	step  float64

	orientation        Orientation
	showValueIndicator bool
	showTickMarks      bool

	onChanged            func(float64)
	changedListeners     listen.List[func(float64)]
	onChangeEnded        func(float64)
	changeEndedListeners listen.List[func(float64)]
	onHover              func(float64)
	hoverListeners       listen.List[func(float64)]
	onHoverEnd           func()
	hoverEndListeners    listen.List[func()]

	binder basicBinder
	// onChangedInternal and bound are the write-backs of Bind and BindSlider.
	// They are not the app's handler, so that a binding and a handler don't
	// replace each other.
	onChangedInternal func(float64)
	bound             listen.List[func(float64)]

	hovered        bool
	focused        bool
	disabled       bool // don't use DisableableWidget so we can put Since comments on funcs
	pendingChange  bool // true if value changed since the change-ended handler was called
	dragging       bool // true between Dragged and DragEnd
	valueIndicator *PopUp
	// The indicator's label and content, kept so a drag updates them in place.
	valueIndicatorText    *canvas.Text
	valueIndicatorContent *bellui.Container
}

// NewSlider returns a slider from min to max that moves in steps of 1.
func NewSlider(min, max float64) *Slider {
	slider := &Slider{
		value:       0,
		min:         min,
		max:         max,
		step:        1,
		orientation: Horizontal,
	}
	slider.clampValueToRange()
	slider.ExtendBaseWidget(slider)
	return slider
}

// NewSliderWithData returns a slider connected with the specified data source.
//
// Since: 1.0
func NewSliderWithData(min, max float64, data binding.Float) *Slider {
	slider := NewSlider(min, max)
	slider.Bind(data)

	return slider
}

// Min is the lowest value.
//
// Since: 2.0
func (s *Slider) Min() float64 {
	own.Check()
	return s.min
}

// SetMin sets the lowest value. A value below it becomes it, which is not
// reported, so set the range before the value.
//
// Since: 2.0
func (s *Slider) SetMin(min float64) {
	own.Check()
	if s.min == min {
		return
	}
	s.min = min
	s.clampValueToRange()
	s.stateChanged(tree.Paint)
}

// Max is the highest value.
//
// Since: 2.0
func (s *Slider) Max() float64 {
	own.Check()
	return s.max
}

// SetMax sets the highest value. A value above it becomes it, which is not
// reported, so set the range before the value.
//
// Since: 2.0
func (s *Slider) SetMax(max float64) {
	own.Check()
	if s.max == max {
		return
	}
	s.max = max
	s.clampValueToRange()
	s.stateChanged(tree.Paint)
}

// Step is how far apart the values are that the slider can have, at first 1. With
// 0 it can have any.
//
// Since: 2.0
func (s *Slider) Step() float64 {
	own.Check()
	return s.step
}

// SetStep sets how far apart the values are that the slider can have: whole
// multiples of step, and both ends of the range. With 0 it can have any. The
// value becomes the nearest one, which is not reported, so set the step before
// the value.
//
// Since: 2.0
func (s *Slider) SetStep(step float64) {
	own.Check()
	if s.step == step {
		return
	}
	s.step = step
	s.clampValueToRange()
	s.stateChanged(tree.Paint)
}

// Orientation is whether the slider is [Horizontal] or [Vertical].
//
// Since: 2.0
func (s *Slider) Orientation() Orientation {
	own.Check()
	return s.orientation
}

// SetOrientation makes the slider [Horizontal], as it is at first, or [Vertical].
//
// Since: 2.0
func (s *Slider) SetOrientation(orientation Orientation) {
	own.Check()
	if s.orientation == orientation {
		return
	}
	s.orientation = orientation
	s.stateChanged(tree.Layout)
}

// ShowValueIndicator is whether the value shows above the thumb during a drag.
//
// Since: 2.0
func (s *Slider) ShowValueIndicator() bool {
	own.Check()
	return s.showValueIndicator
}

// SetShowValueIndicator shows the value above the thumb during a drag, or
// doesn't.
//
// Since: 2.0
func (s *Slider) SetShowValueIndicator(show bool) {
	own.Check()
	if s.showValueIndicator == show {
		return
	}
	s.showValueIndicator = show
	if !show {
		s.hideValueIndicator()
	}
}

// ShowTickMarks is whether there are small marks along the track, one for each
// step.
//
// Since: 2.0
func (s *Slider) ShowTickMarks() bool {
	own.Check()
	return s.showTickMarks
}

// SetShowTickMarks shows small marks along the track, one for each step, or
// doesn't. There are none while the step is 0, nor when there would be more than
// 100.
//
// Since: 2.0
func (s *Slider) SetShowTickMarks(show bool) {
	own.Check()
	if s.showTickMarks == show {
		return
	}
	s.showTickMarks = show
	s.stateChanged(tree.Paint)
}

// OnChanged is the handler [Slider.SetOnChanged] set, or nil.
//
// Since: 2.0
func (s *Slider) OnChanged() func(float64) {
	own.Check()
	return s.onChanged
}

// SetOnChanged sets the one function to call with the value when it changes, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [Slider.AddChangedListener].
//
// Since: 2.0
func (s *Slider) SetOnChanged(changed func(float64)) {
	own.Check()
	s.onChanged = changed
}

// AddChangedListener adds a function to call with the value when it changes,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (s *Slider) AddChangedListener(changed func(float64)) (remove func()) {
	own.Check()
	return s.changedListeners.Add(changed)
}

// OnChangeEnded is the handler [Slider.SetOnChangeEnded] set, or nil.
//
// Since: 2.0
func (s *Slider) OnChangeEnded() func(float64) {
	own.Check()
	return s.onChangeEnded
}

// SetOnChangeEnded sets the one function to call with the value once a change is
// complete: at the end of a drag, and after a tap, a key or [Slider.SetValue], in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [Slider.AddChangeEndedListener].
//
// Since: 2.0
func (s *Slider) SetOnChangeEnded(changeEnded func(float64)) {
	own.Check()
	s.onChangeEnded = changeEnded
}

// AddChangeEndedListener adds a function to call with the value once a change is
// complete: at the end of a drag, and after a tap, a key or [Slider.SetValue],
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (s *Slider) AddChangeEndedListener(changeEnded func(float64)) (remove func()) {
	own.Check()
	return s.changeEndedListeners.Add(changeEnded)
}

// OnHover is the handler [Slider.SetOnHover] set, or nil.
//
// Since: 2.0
func (s *Slider) OnHover() func(float64) {
	own.Check()
	return s.onHover
}

// SetOnHover sets the one function to call with the value under the pointer as
// that moves across the slider, in place of the one it had. It belongs to whoever
// makes the widget; other code uses [Slider.AddHoverListener]. The slider's own
// value stays as it is. A media player shows the frame at that position this way,
// before the user seeks to it.
//
// The value is where the pointer is, not the nearest step: rounding it is up to
// the caller. A disabled slider doesn't call it.
//
// Since: 2.0
func (s *Slider) SetOnHover(hover func(float64)) {
	own.Check()
	s.onHover = hover
}

// AddHoverListener adds a function to call with the value under the pointer as
// that moves across the slider, after the handler and the listeners added before.
// The function it returns removes it.
//
// Since: 2.0
func (s *Slider) AddHoverListener(hover func(float64)) (remove func()) {
	own.Check()
	return s.hoverListeners.Add(hover)
}

// OnHoverEnd is the handler [Slider.SetOnHoverEnd] set, or nil.
//
// Since: 2.0
func (s *Slider) OnHoverEnd() func() {
	own.Check()
	return s.onHoverEnd
}

// SetOnHoverEnd sets the one function to call when the pointer leaves the slider,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Slider.AddHoverEndListener]. It takes down what a hover showed. A slider
// that was disabled under the pointer calls it too.
//
// Since: 2.0
func (s *Slider) SetOnHoverEnd(hoverEnd func()) {
	own.Check()
	s.onHoverEnd = hoverEnd
}

// AddHoverEndListener adds a function to call when the pointer leaves the slider,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (s *Slider) AddHoverEndListener(hoverEnd func()) (remove func()) {
	own.Check()
	return s.hoverEndListeners.Add(hoverEnd)
}

// AccessibleRole returns [core.RoleSlider].
func (s *Slider) AccessibleRole() core.AccessibleRole { return core.RoleSlider }

// AccessibleLabel returns an empty string; sliders have no intrinsic text label.
func (s *Slider) AccessibleLabel() string { return "" }

// AccessibleValue returns a human-readable representation of the current value.
func (s *Slider) AccessibleValue() string {
	if s.step >= 1 {
		return fmt.Sprintf("%d", int64(s.value))
	}
	return fmt.Sprintf("%.1f", s.value)
}

// AccessibleRange returns the minimum, maximum, and current slider values.
func (s *Slider) AccessibleRange() (min, max, current float64) {
	return s.min, s.max, s.value
}

// AccessibleActions returns the "increment" and "decrement" actions.
func (s *Slider) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{
		{Name: core.ActionIncrement, Description: "Increase the slider value"},
		{Name: core.ActionDecrement, Description: "Decrease the slider value"},
	}
}

// PerformAccessibleAction adjusts the slider value by one step.
func (s *Slider) PerformAccessibleAction(name string) {
	if s.Disabled() {
		return
	}
	switch name {
	case core.ActionIncrement:
		s.SetValue(s.value + s.step)
	case core.ActionDecrement:
		s.SetValue(s.value - s.step)
	}
}

// Bind connects the specified data source to this Slider.
// The current value will be displayed and any changes in the data will cause the widget to update.
// User interactions with this Slider will set the value into the data source.
//
// It leaves the handler of [Slider.SetOnChanged] alone: both are called, whichever
// was set first.
//
// Since: 1.0
func (s *Slider) Bind(data binding.Float) {
	s.binder.SetCallback(s.updateFromData)
	s.binder.Bind(data)

	s.onChangedInternal = func(_ float64) {
		s.binder.CallWithData(s.writeData)
	}
}

// DragEnd is called when the drag ends.
func (s *Slider) DragEnd() {
	// Cleared unconditionally, and before the callback: a drag that never moved
	// the value past one step reports no end of a change (fireChangeEnded returns
	// early without pendingChange), so a consumer inferring drag state from the
	// callback pair would latch on forever. Dragging() must not have that hole.
	s.dragging = false
	if !s.disabled {
		s.fireChangeEnded()
	}
	s.hideValueIndicator()
}

// Dragging reports whether the user is currently dragging the slider's thumb,
// between the first Dragged event and DragEnd.
//
// This is the authoritative signal a media scrubber needs in order to suppress
// its own periodic position updates while the user is scrubbing — otherwise the
// thumb jumps back under the pointer on every tick. Inferring it from
// the two events instead is unreliable: a press and release that does
// not move the value fires neither callback.
//
// Since: 1.0
func (s *Slider) Dragging() bool {
	return s.dragging
}

// ClaimsDrag takes a touch drag along the slider and leaves one across it to
// the scroll around the slider, as a disabled slider leaves every drag
// (event.DragClaimer, #662).
func (s *Slider) ClaimsDrag(d geo.Delta) bool {
	return !s.disabled && claimsAlong(s.orientation, d)
}

// claimsAlong reports whether a drag starting with d runs mostly along an
// object laid out with orientation o.
func claimsAlong(o Orientation, d geo.Delta) bool {
	dx, dy := abs32(d.DX), abs32(d.DY)
	if o == Vertical {
		return dy > dx
	}
	return dx > dy
}

// Dragged is called when a drag event occurs.
func (s *Slider) Dragged(e *event.DragEvent) {
	if s.disabled {
		return
	}
	s.dragging = true
	ratio := s.getRatio(&e.PointEvent)
	lastValue := s.value

	s.updateValue(ratio)
	s.positionChanged(lastValue, s.value)
	s.presentValueIndicator()
}

// presentValueIndicator shows the value popup above the thumb, or updates it.
// The popup is built once per drag and then updated in place: rebuilding it
// for every drag event replaced the overlay and restarted its fade-in each
// time, so the indicator trailed behind the thumb while dragging.
func (s *Slider) presentValueIndicator() {
	if !s.showValueIndicator {
		return
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(s)
	if c == nil {
		return
	}

	th := s.Theme()
	text := s.AccessibleValue()
	created := false
	if s.valueIndicator == nil || s.valueIndicator.canvas != c {
		s.hideValueIndicator()
		v := bellui.CurrentApp().Settings().ThemeVariant()
		fgColor := th.Color(theme.ColorNameForeground, v)
		bgColor := th.Color(theme.ColorNameBackground, v)

		label := canvas.NewText(text, bgColor)
		label.SetTextSize(th.Size(theme.SizeNameCaptionText))
		bg := canvas.NewRectangle(fgColor)
		bg.SetCornerRadius(th.Size(theme.SizeNameInputRadius))
		content := bellui.NewContainer(&tooltipContentLayout{padding: th.Size(theme.SizeNamePadding)}, bg, label)
		s.valueIndicator = newPopUpWithBgColor(content, c, fgColor)
		s.valueIndicatorText, s.valueIndicatorContent = label, content
		created = true
	} else if s.valueIndicatorText.Text() != text {
		s.valueIndicatorText.SetText(text)
		s.valueIndicatorText.Refresh()
	}

	// Position above the thumb, wherever a transform draws it (#1003).
	thumb := bellui.AbsolutePositionForPoint(s, s.CursorPosition())
	indicatorSize := s.valueIndicatorContent.MinSize()
	pos := geo.NewPos(
		thumb.X-indicatorSize.Width/2,
		thumb.Y-indicatorSize.Height-th.Size(theme.SizeNamePadding)*2,
	)
	if created {
		s.valueIndicator.ShowAtPosition(pos)
	} else {
		s.valueIndicator.Move(pos)
	}
}

func (s *Slider) hideValueIndicator() {
	if s.valueIndicator != nil {
		s.valueIndicator.Hide()
		s.valueIndicator = nil
		s.valueIndicatorText, s.valueIndicatorContent = nil, nil
	}
}

// CursorPosition returns the position of the slider thumb relative to the widget.
func (s *Slider) CursorPosition() geo.Position {
	th := s.Theme()
	inlineIconSize := th.Size(theme.SizeNameInlineIcon)
	innerPadding := th.Size(theme.SizeNameInnerPadding)
	inputBorderSize := th.Size(theme.SizeNameInputBorder)
	endPad := s.endOffset(inlineIconSize, innerPadding)
	trackWidth := inputBorderSize * 2

	size := s.Size()
	if s.orientation == Vertical {
		ratio := float32(0)
		if s.max > s.min {
			ratio = float32((s.value - s.min) / (s.max - s.min))
		}
		y := size.Height - endPad - ratio*(size.Height-endPad*2)
		return geo.NewPos(size.Width/2, y)
	}
	ratio := float32(0)
	if s.max > s.min {
		ratio = float32((s.value - s.min) / (s.max - s.min))
	}
	x := endPad + ratio*(size.Width-endPad*2)
	if isRTLAt(s) {
		x = size.Width - x // the thumb mirrors with the track (#779)
	}
	return geo.NewPos(x, size.Height/2-trackWidth)
}

// Tapped is called when a pointer tapped event is captured.
//
// Since: 1.0
func (s *Slider) Tapped(e *event.PointEvent) {
	if s.disabled {
		return
	}

	if !s.focused {
		focusIfNotMobile(s.super())
	}

	ratio := s.getRatio(e)
	lastValue := s.value

	s.updateValue(ratio)
	s.positionChanged(lastValue, s.value)
	s.fireChangeEnded()
}

func (s *Slider) positionChanged(lastValue, currentValue float64) {
	if lastValue != currentValue {
		s.stateChanged(tree.Paint)
	}
	if s.almostEqual(lastValue, currentValue) {
		return
	}

	s.pendingChange = true
	// The bound data sources are written first, so a handler that reads one does
	// not see a stale value.
	if s.onChangedInternal != nil {
		s.onChangedInternal(s.value)
	}
	s.bound.Each(func(changed func(float64)) { changed(s.value) })
	if s.onChanged != nil {
		s.onChanged(s.value)
	}
	s.changedListeners.Each(func(changed func(float64)) { changed(s.value) })
}

func (s *Slider) fireChangeEnded() {
	if !s.pendingChange {
		return
	}
	s.pendingChange = false
	if s.onChangeEnded != nil {
		s.onChangeEnded(s.value)
	}
	s.changeEndedListeners.Each(func(changeEnded func(float64)) { changeEnded(s.value) })
}

// FocusGained is called when this item gained the focus.
//
// Since: 1.0
func (s *Slider) FocusGained() {
	s.focused = true
	if !s.disabled {
		s.Refresh()
	}
}

// FocusLost is called when this item lost the focus.
//
// Since: 1.0
func (s *Slider) FocusLost() {
	s.focused = false
	if !s.disabled {
		s.Refresh()
	}
}

// HoverIn is called when a desktop pointer enters the widget.
//
// Since: 1.0
func (s *Slider) HoverIn(e *event.HoverEvent) {
	s.hovered = true
	if !s.disabled {
		s.Refresh()
		s.fireHover(e)
	}
}

// HoverMoved is called when a desktop pointer hovers over the widget.
//
// Since: 1.0
func (s *Slider) HoverMoved(e *event.HoverEvent) {
	if s.disabled {
		return
	}
	s.fireHover(e)
}

// HoverOut is called when a desktop pointer exits the widget
//
// Since: 1.0
func (s *Slider) HoverOut() {
	s.hovered = false
	if !s.disabled {
		s.Refresh()
	}
	// Fired even when disabled: a slider disabled mid-hover must not leave the
	// consumer showing a preview it can never take down.
	if s.onHoverEnd != nil {
		s.onHoverEnd()
	}
	s.hoverEndListeners.Each(func(hoverEnd func()) { hoverEnd() })
}

// TypedKey is called when this item receives a key event.
//
// Since: 1.0
func (s *Slider) TypedKey(key *event.KeyEvent) {
	if s.disabled {
		return
	}
	if s.orientation == Vertical {
		switch key.Name {
		case event.KeyUp:
			s.SetValue(s.value + s.step)
		case event.KeyDown:
			s.SetValue(s.value - s.step)
		}
	} else {
		// The arrows move the thumb the way they point, so right-to-left,
		// where the minimum is on the right, Left raises the value (#779), as
		// Android's Slider does.
		step := s.step
		if isRTLAt(s) {
			step = -step
		}
		switch key.Name {
		case event.KeyLeft:
			s.SetValue(s.value - step)
		case event.KeyRight:
			s.SetValue(s.value + step)
		}
	}
}

// TypedRune is called when this item receives a char event.
//
// Since: 1.0
func (s *Slider) TypedRune(_ rune) {
}

func (s *Slider) buttonDiameter(inlineIconSize float32) float32 {
	return inlineIconSize - 4 // match radio icons
}

func (s *Slider) endOffset(inlineIconSize, innerPadding float32) float32 {
	return s.buttonDiameter(inlineIconSize)/2 + innerPadding - 1.5 // align with radio icons
}

func (s *Slider) getRatio(e *event.PointEvent) float64 {
	th := s.Theme()
	pad := s.endOffset(th.Size(theme.SizeNameInlineIcon), th.Size(theme.SizeNameInnerPadding))

	x := e.Position.X
	y := e.Position.Y
	size := s.Size()

	switch s.orientation {
	case Vertical:
		if y > size.Height-pad {
			return 0.0
		} else if y < pad {
			return 1.0
		} else {
			return 1 - float64(y-pad)/float64(size.Height-pad*2)
		}
	case Horizontal:
		if isRTLAt(s) {
			x = size.Width - x // the minimum is on the right (#779)
		}
		if x > size.Width-pad {
			return 1.0
		} else if x < pad {
			return 0.0
		} else {
			return float64(x-pad) / float64(size.Width-pad*2)
		}
	}
	return 0.0
}

func (s *Slider) clampValueToRange() { s.value = s.clamp(s.value) }

// clamp is the value the slider has when it is set to value: a multiple of the
// step within the range, or an end of the range.
func (s *Slider) clamp(value float64) float64 {
	if value >= s.max {
		return s.max
	}
	if value <= s.min {
		return s.min
	}
	if s.step == 0 { // extended Slider may not have this set - assume value is not adjusted
		return value
	}

	// only work with positive mods so the maths holds up
	abs := math.Abs(value)
	rem := math.Mod(abs, s.step)
	if rem == 0 {
		return value
	}
	nearest := abs - rem
	if rem > s.step/2 {
		nearest += s.step
	}
	// The nearest multiple may be outside a range that doesn't end on one.
	return math.Max(s.min, math.Min(s.max, math.Copysign(nearest, value)))
}

func (s *Slider) updateValue(ratio float64) {
	s.value = s.min + ratio*(s.max-s.min)

	s.clampValueToRange()
}

// Value is the current value.
//
// Since: 2.0
func (s *Slider) Value() float64 {
	own.Check()
	return s.value
}

// SetValue sets the value: the nearest one the range and the step allow.
//
// It is reported as a drag is: the handlers and listeners of both events, a change
// and the end of one, are called. The arrow keys and a screen reader's actions come
// through here. [Slider.SetValueSilently] doesn't report, for what the user did not
// do, such as a media player moving its position bar.
func (s *Slider) SetValue(value float64) {
	own.Check()
	lastValue := s.value
	if value = s.clamp(value); value == lastValue {
		return
	}
	s.value = value
	s.positionChanged(lastValue, value)
	s.fireChangeEnded()
}

// SetValueSilently is SetValue without a report: no handler or listener is called.
//
// This is for updates the user did not cause. A player that moves its position bar
// many times a second can't use [Slider.SetValue]: each call would look like the
// user seeking.
//
// A bound data source is not written either (see [Slider.Bind]). Use
// [Slider.SetValue] to move a bound slider.
//
// Since: 1.0
func (s *Slider) SetValueSilently(value float64) {
	own.Check()
	if value = s.clamp(value); value == s.value {
		return
	}
	s.value = value
	s.stateChanged(tree.Paint)
}

// valueAt maps a pointer position to the value at that point, without snapping
// to the step. Used for hover reporting, which wants the true pointer position.
func (s *Slider) valueAt(e *event.PointEvent) float64 {
	return s.min + s.getRatio(e)*(s.max-s.min)
}

func (s *Slider) fireHover(e *event.HoverEvent) {
	if s.onHover == nil && s.hoverListeners.Empty() {
		return
	}
	value := s.valueAt(&e.PointEvent)
	if s.onHover != nil {
		s.onHover(value)
	}
	s.hoverListeners.Each(func(hover func(float64)) { hover(value) })
}

// MinSize returns the size that this widget should not shrink below
func (s *Slider) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *Slider) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

// Disable disables the slider
//
// Since: 1.0
func (s *Slider) Disable() {
	if !s.disabled {
		defer s.Refresh()
	}
	s.disabled = true
	unfocusInside(s.super(), s.super())
}

// Enable enables the slider
//
// Since: 1.0
func (s *Slider) Enable() {
	if s.disabled {
		defer s.Refresh()
	}
	s.disabled = false
}

// Disabled returns true if the slider is currently disabled
//
// Since: 1.0
func (s *Slider) Disabled() bool {
	return s.disabled
}

// CreateRenderer links this widget to its renderer.
func (s *Slider) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	th := s.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	track := canvas.NewRectangle(th.Color(theme.ColorNameInputBackground, v))
	active := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	thumb := canvas.NewCircle(th.Color(theme.ColorNameForeground, v))
	focusIndicator := canvas.NewCircle(color.Transparent)

	objects := []core.CanvasObject{track, active, thumb, focusIndicator}

	slide := &sliderRenderer{widget.NewBaseRenderer(objects), track, active, thumb, focusIndicator, nil, s}
	slide.Refresh() // prepare for first draw
	return slide
}

func (s *Slider) almostEqual(a, b float64) bool {
	delta := math.Abs(a - b)
	return delta <= s.step/2
}

func (s *Slider) updateFromData(data binding.DataItem) {
	if data == nil {
		return
	}
	floatSource, ok := data.(binding.Float)
	if !ok {
		return
	}

	val, err := floatSource.Get()
	if err != nil {
		bellui.LogError("Error getting current data value", err)
		return
	}
	s.SetValue(val) // if val != s.value, this will call updateFromData again, but only once
}

func (s *Slider) writeData(data binding.DataItem) {
	if data == nil {
		return
	}
	floatTarget, ok := data.(binding.Float)
	if !ok {
		return
	}
	currentValue, err := floatTarget.Get()
	if err != nil {
		return
	}
	if s.value != currentValue {
		err := floatTarget.Set(s.value)
		if err != nil {
			bellui.LogError(fmt.Sprintf("Failed to set binding value to %f", s.value), err)
		}
	}
}

// Unbind disconnects any configured data source from this Slider.
// The current value will remain at the last value of the data source.
//
// It leaves the handler of [Slider.SetOnChanged] alone.
//
// Since: 1.0
func (s *Slider) Unbind() {
	s.onChangedInternal = nil
	s.binder.Unbind()
}

const minLongSide = float32(34) // added to button diameter

type sliderRenderer struct {
	widget.BaseRenderer
	track          *canvas.Rectangle
	active         *canvas.Rectangle
	thumb          *canvas.Circle
	focusIndicator *canvas.Circle
	ticks          []*canvas.Circle
	slider         *Slider
}

// tickCount is how many tick marks the slider has now.
func (s *sliderRenderer) tickCount() int {
	w := s.slider
	if !w.showTickMarks || w.step <= 0 || w.max <= w.min {
		return 0
	}
	steps := (w.max-w.min)/w.step + 1e-9 // 0.3/0.1 is a little less than 3
	if steps >= 100 {
		return 0 // too many to tell apart
	}
	return int(steps) + 1
}

// syncTicks makes the tick marks match the slider's fields.
func (s *sliderRenderer) syncTicks(fill color.Color) {
	if n := s.tickCount(); n != len(s.ticks) {
		s.ticks = make([]*canvas.Circle, n)
		objects := []core.CanvasObject{s.track, s.active, s.thumb, s.focusIndicator}
		for i := range s.ticks {
			s.ticks[i] = &canvas.Circle{}
			objects = append(objects, s.ticks[i])
		}
		s.SetObjects(objects)
	}
	for _, tick := range s.ticks {
		tick.SetFillColor(fill)
		tick.Refresh()
	}
}

// Refresh updates the widget state for drawing.
func (s *sliderRenderer) Refresh() {
	th := s.slider.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	style := internaltheme.RenderStyleForWidget(s.slider)

	s.track.SetFillColor(th.Color(theme.ColorNameInputBackground, v))
	if s.slider.disabled {
		s.thumb.SetFillColor(th.Color(theme.ColorNameDisabled, v))
		s.active.SetFillColor(s.thumb.FillColor())
	} else {
		s.thumb.SetFillColor(th.Color(theme.ColorNameForeground, v))
		if style == internaltheme.RenderStyleModern {
			s.active.SetFillColor(th.Color(theme.ColorNamePrimary, v))
		} else {
			s.active.SetFillColor(s.thumb.FillColor())
		}
	}

	if style == internaltheme.RenderStyleModern {
		radius := th.Size(theme.SizeNameInputBorder) * 2
		s.track.SetCornerRadius(radius)
		s.active.SetCornerRadius(radius)
	} else {
		s.track.SetCornerRadius(0)
		s.active.SetCornerRadius(0)
	}

	if s.slider.focused && !s.slider.disabled {
		s.focusIndicator.SetFillColor(th.Color(theme.ColorNameFocus, v))
	} else if s.slider.hovered && !s.slider.disabled {
		s.focusIndicator.SetFillColor(th.Color(theme.ColorNameHover, v))
	} else {
		s.focusIndicator.SetFillColor(color.Transparent)
	}

	s.focusIndicator.Refresh()

	s.syncTicks(th.Color(theme.ColorNameInputBorder, v))
	s.Layout(s.slider.Size())
	canvas.Refresh(s.slider.super())
}

// Layout the components of the widget.
func (s *sliderRenderer) Layout(size geo.Size) {
	th := s.slider.Theme()

	inputBorderSize := th.Size(theme.SizeNameInputBorder)
	trackWidth := inputBorderSize * 2
	inlineIconSize := th.Size(theme.SizeNameInlineIcon)
	innerPadding := th.Size(theme.SizeNameInnerPadding)
	diameter := s.slider.buttonDiameter(inlineIconSize)
	endPad := s.slider.endOffset(inlineIconSize, innerPadding)

	var trackPos, activePos, thumbPos geo.Position
	var trackSize, activeSize geo.Size

	// some calculations are relative to trackSize, so we must update that first
	switch s.slider.orientation {
	case Vertical:
		trackPos = geo.NewPos(size.Width/2-inputBorderSize, endPad)
		trackSize = geo.NewSize(trackWidth, size.Height-endPad*2)

	case Horizontal:
		trackPos = geo.NewPos(endPad, size.Height/2-inputBorderSize)
		trackSize = geo.NewSize(size.Width-endPad*2, trackWidth)
	}
	s.track.Move(trackPos)
	s.track.Resize(trackSize)

	// Pass the freshly-computed trackSize rather than re-reading s.track.Size(),
	// which lags a layout behind while the slider is being resized (pre-rebrand tracker #293).
	activeOffset := s.getOffset(trackSize, inlineIconSize, innerPadding)
	switch s.slider.orientation {
	case Vertical:
		activePos = geo.NewPos(trackPos.X, activeOffset)
		activeSize = geo.NewSize(trackWidth, trackSize.Height-activeOffset+endPad)

		thumbPos = geo.NewPos(
			trackPos.X-(diameter-trackSize.Width)/2, activeOffset-(diameter/2),
		)
	case Horizontal:
		activePos = trackPos
		activeSize = geo.NewSize(activeOffset-endPad, trackWidth)

		thumbPos = geo.NewPos(
			activeOffset-(diameter/2), trackPos.Y-(diameter-trackSize.Height)/2,
		)
	}

	s.active.Move(activePos)
	s.active.Resize(activeSize)

	s.thumb.Move(thumbPos)
	s.thumb.Resize(geo.NewSize(diameter, diameter))

	focusIndicatorSize := geo.NewSquareSize(inlineIconSize + innerPadding)
	delta := (focusIndicatorSize.Width - diameter) / 2
	s.focusIndicator.Resize(focusIndicatorSize)
	s.focusIndicator.Move(thumbPos.SubtractXY(delta, delta))

	// Position tick marks.
	tickSize := float32(3)
	for i, tick := range s.ticks {
		ratio := float32(float64(i) * s.slider.step / (s.slider.max - s.slider.min))
		tick.Resize(geo.NewSize(tickSize, tickSize))
		switch s.slider.orientation {
		case Horizontal:
			x := endPad + ratio*(size.Width-endPad*2) - tickSize/2
			y := size.Height/2 - tickSize/2
			tick.Move(geo.NewPos(x, y))
		case Vertical:
			x := size.Width/2 - tickSize/2
			y := endPad + (1-ratio)*(size.Height-endPad*2) - tickSize/2
			tick.Move(geo.NewPos(x, y))
		}
	}

	// Right-to-left, a horizontal slider runs from the right: the minimum is
	// at the right end and the active track grows leftwards (#779).
	if s.slider.orientation == Horizontal {
		objs := []core.CanvasObject{s.track, s.active, s.thumb, s.focusIndicator}
		for _, tick := range s.ticks {
			objs = append(objs, tick)
		}
		mirrorIfRTL(objs, size.Width)
	}
}

// MinSize calculates the minimum size of a widget.
func (s *sliderRenderer) MinSize() geo.Size {
	th := s.slider.Theme()
	pad := th.Size(theme.SizeNameInnerPadding)
	tap := th.Size(theme.SizeNameInlineIcon)
	dia := s.slider.buttonDiameter(tap)
	s1, s2 := minLongSide+dia, tap+pad*2

	switch s.slider.orientation {
	case Vertical:
		return geo.NewSize(s2, s1)
	default:
		return geo.NewSize(s1, s2)
	}
}

func (s *sliderRenderer) getOffset(trackSize geo.Size, iconInlineSize, innerPadding float32) float32 {
	endPad := s.slider.endOffset(iconInlineSize, innerPadding)
	w := s.slider
	size := trackSize
	if w.value == w.min || w.min == w.max {
		switch w.orientation {
		case Vertical:
			return size.Height + endPad
		case Horizontal:
			return endPad
		}
	}
	ratio := float32((w.value - w.min) / (w.max - w.min))

	switch w.orientation {
	case Vertical:
		y := size.Height - ratio*size.Height + endPad
		return y
	case Horizontal:
		x := ratio*size.Width + endPad
		return x
	}

	return endPad
}
