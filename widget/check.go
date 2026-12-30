package widget

import (
	"fmt"
	"image/color"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Accessible         = (*Check)(nil)
	_ core.AccessibleStateful = (*Check)(nil)
	_ core.AccessibleActioner = (*Check)(nil)
)

// Check widget has a text label and a checked (or unchecked) icon and triggers an event func when toggled
type Check struct {
	DisableableWidget
	pressTarget
	text    string
	checked bool
	partial bool

	onChanged        func(bool)
	changedListeners listen.List[func(bool)]

	// onChangedInternal and bound are the write-backs of Bind and BindCheck.
	// They are not the app's handler, which a binding must not replace, and run
	// before it, so that it never reads a stale value from the source.
	onChangedInternal func(bool)
	bound             listen.List[func(bool)]

	focused bool
	hovered bool

	binder basicBinder

	minSize geo.Size // cached for hover/tap position calculations
}

// NewCheck creates a new check widget with the set label and change handler
func NewCheck(label string, changed func(bool)) *Check {
	c := &Check{
		text:      label,
		onChanged: changed,
	}

	c.ExtendBaseWidget(c)
	return c
}

// NewCheckWithData returns a check widget connected with the specified data source.
//
// Since: 1.0
func NewCheckWithData(label string, data binding.Bool) *Check {
	check := NewCheck(label, nil)
	check.Bind(data)

	return check
}

// Text is the label beside the box.
//
// Since: 2.0
func (c *Check) Text() string {
	own.Check()
	return c.text
}

// Checked is whether the box is checked. While [Check.Partial] is set, that is
// what shows.
//
// Since: 2.0
func (c *Check) Checked() bool {
	own.Check()
	return c.checked
}

// SetChecked checks or unchecks the box, and reports it as a tap does. It ends
// the partial state. [Check.SetCheckedSilently] doesn't report.
func (c *Check) SetChecked(checked bool) {
	if c.setChecked(checked) {
		c.fireChanged()
	}
}

// SetCheckedSilently is SetChecked without a report: no handler or listener is
// called, and a bound data source is not written.
//
// Since: 2.0
func (c *Check) SetCheckedSilently(checked bool) {
	c.setChecked(checked)
}

func (c *Check) setChecked(checked bool) (changed bool) {
	own.Check()
	if checked == c.checked && !c.partial {
		return false
	}
	c.partial = false
	c.checked = checked
	c.stateChanged(tree.Paint)
	return true
}

// fireChanged tells the bound sources, the handler and then the listeners.
func (c *Check) fireChanged() {
	if c.onChangedInternal != nil {
		c.onChangedInternal(c.checked)
	}
	c.bound.Each(func(changed func(bool)) { changed(c.checked) })
	if c.onChanged != nil {
		c.onChanged(c.checked)
	}
	c.changedListeners.Each(func(changed func(bool)) { changed(c.checked) })
}

// Partial is whether the box shows the indeterminate state, usually because only
// some of what is under it is checked.
//
// Since: 2.0
func (c *Check) Partial() bool {
	own.Check()
	return c.partial
}

// SetPartial shows a dash in the box, neither checked nor unchecked, or takes it
// away. It is not reported. The user can't set this state: a tap on a partial box
// ends it.
//
// Since: 2.0
func (c *Check) SetPartial(partial bool) {
	own.Check()
	if c.partial == partial {
		return
	}
	c.partial = partial
	c.stateChanged(tree.Paint)
}

// OnChanged is the handler [Check.SetOnChanged] set, or nil.
//
// Since: 2.0
func (c *Check) OnChanged() func(bool) {
	own.Check()
	return c.onChanged
}

// SetOnChanged sets the one function to call when the box is checked or
// unchecked, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [Check.AddChangedListener].
//
// Since: 2.0
func (c *Check) SetOnChanged(changed func(bool)) {
	own.Check()
	c.onChanged = changed
}

// AddChangedListener adds a function to call when the box is checked or
// unchecked, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (c *Check) AddChangedListener(changed func(bool)) (remove func()) {
	own.Check()
	return c.changedListeners.Add(changed)
}

// Bind connects the specified data source to this Check.
// The current value will be displayed and any changes in the data will cause the widget to update.
// User interactions with this Check will set the value into the data source.
//
// It leaves the handler of [Check.SetOnChanged] alone: both are called, whichever
// was set first.
//
// Since: 1.0
func (c *Check) Bind(data binding.Bool) {
	c.binder.SetCallback(c.updateFromData)
	c.binder.Bind(data)

	c.onChangedInternal = func(_ bool) {
		c.binder.CallWithData(c.writeData)
	}
}

// AccessibleRole returns [core.RoleCheckbox].
func (c *Check) AccessibleRole() core.AccessibleRole { return core.RoleCheckbox }

// AccessibleLabel returns the check label text.
func (c *Check) AccessibleLabel() string { return c.text }

// AccessibleState returns the checked, partial, and disabled state.
func (c *Check) AccessibleState() core.AccessibleState {
	var s core.AccessibleState
	if c.checked {
		s |= core.StateChecked
	}
	if c.partial {
		s |= core.StatePartial
	}
	if c.Disabled() {
		s |= core.StateDisabled
	}
	return s
}

// AccessibleActions returns the "toggle" action.
func (c *Check) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionToggle, Description: "Toggle the checkbox"}}
}

// PerformAccessibleAction toggles the check state.
func (c *Check) PerformAccessibleAction(name string) {
	if name == core.ActionToggle && !c.Disabled() {
		c.SetChecked(!c.checked)
	}
}

// Hide this widget, if it was previously visible
func (c *Check) Hide() {
	if c.focused {
		c.FocusLost()
		impl := c.super()

		if c := bellui.CurrentApp().Driver().CanvasForObject(impl); c != nil {
			c.Focus(nil)
		}
	}

	c.BaseWidget.Hide()
}

// HoverIn is called when a desktop pointer enters the widget
func (c *Check) HoverIn(me *event.HoverEvent) {
	c.HoverMoved(me)
}

// HoverOut is called when a desktop pointer exits the widget
func (c *Check) HoverOut() {
	widget.CancelPress(&c.pressTarget)
	if c.hovered {
		c.hovered = false
		c.Refresh()
	}
}

// HoverMoved is called when a desktop pointer hovers over the widget
func (c *Check) HoverMoved(me *event.HoverEvent) {
	if c.Disabled() {
		return
	}

	oldHovered := c.hovered

	// only hovered if cached minSize has not been initialized (test code)
	// or the pointer is within the "active" area of the widget (its minSize)
	c.hovered = c.minSize.IsZero() ||
		(me.Position.X <= c.minSize.Width && me.Position.Y <= c.minSize.Height)

	if oldHovered != c.hovered {
		c.Refresh()
	}
}

// Tapped is called when a pointer tapped event is captured and triggers any change handler
func (c *Check) Tapped(pe *event.PointEvent) {
	if c.Disabled() {
		return
	}

	if !c.inActiveArea(pe.Position) {
		// tapped outside the active area of the widget
		return
	}

	widget.TapPress(&c.pressTarget, pe)
	if !c.focused {
		focusIfNotMobile(c.super())
	}
	c.SetChecked(!c.checked)
}

// inActiveArea reports whether pos, in the check's coordinates, is on its
// box or label rather than in the space beyond them.
func (c *Check) inActiveArea(pos geo.Position) bool {
	minHeight := c.minSize.Height
	minY := (c.Size().Height - minHeight) / 2
	return c.minSize.IsZero() ||
		(pos.X <= c.minSize.Width && pos.Y >= minY && pos.Y <= minY+minHeight)
}

// TouchDown shows the pressed state around the box, for a touch on the box
// or its label (#1091).
func (c *Check) TouchDown(ev *mobile.TouchEvent) {
	if c.inActiveArea(ev.Position) {
		c.pressTarget.TouchDown(ev)
	}
}

// MouseDown shows the pressed state around the box, for a press on the box
// or its label.
func (c *Check) MouseDown(ev *desktop.MouseEvent) {
	if c.inActiveArea(ev.Position) {
		c.pressTarget.MouseDown(ev)
	}
}

// pressShape is the circle around the box, unless the check is disabled.
func (c *Check) pressShape() (widget.PressShape, bool) {
	r, ok := cache.Renderer(c.super()).(*checkRenderer)
	if !ok || c.Disabled() {
		return widget.PressShape{}, false
	}
	return controlPressShape(c.Theme(), r.focusIndicator, c.checked || c.partial), true
}

// MinSize returns the size that this widget should not shrink below
func (c *Check) MinSize() geo.Size {
	c.ExtendBaseWidget(c)
	c.minSize = c.BaseWidget.MinSize()
	return c.minSize
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (c *Check) HeightForWidth(width float32) float32 {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (c *Check) CreateRenderer() core.WidgetRenderer {
	th := c.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	c.ExtendBaseWidget(c)
	bg := canvas.NewImageFromResource(th.Icon(theme.IconNameCheckButtonFill))
	icon := canvas.NewImageFromResource(th.Icon(theme.IconNameCheckButton))

	text := canvas.NewText(c.text, th.Color(theme.ColorNameForeground, v))
	text.SetAlignment(bellui.TextAlignLeading)

	focusIndicator := canvas.NewCircle(th.Color(theme.ColorNameBackground, v))
	ripple := widget.AttachPress(&c.pressTarget, c.pressShape)
	r := &checkRenderer{
		widget.NewBaseRenderer([]core.CanvasObject{focusIndicator, ripple, bg, icon, text}),
		bg,
		icon,
		text,
		focusIndicator,
		c,
	}
	r.applyTheme(th, v)
	r.updateLabel()
	r.updateResource(th)
	r.updateFocusIndicator(th, v)
	return r
}

// FocusGained is called when the Check has been given focus.
func (c *Check) FocusGained() {
	if c.Disabled() {
		return
	}
	c.focused = true

	c.Refresh()
}

// FocusLost is called when the Check has had focus removed.
func (c *Check) FocusLost() {
	c.focused = false

	c.Refresh()
}

// TypedRune receives text input events when the Check is focused.
func (c *Check) TypedRune(r rune) {
	if c.Disabled() {
		return
	}
	if r == ' ' {
		widget.TapPress(&c.pressTarget, nil)
		c.SetChecked(!c.checked)
		// Check activates via a rune (space), not TypedKey, so the driver's
		// event.Activatable hook (on the key path) does not cover it — emit the
		// central activation signal here so keyboard toggles reach autocapture,
		// matching the pointer path (pre-rebrand tracker #834, pre-rebrand tracker #700).
		core.NotifyActivation(c, true)
	}
}

// TypedKey receives key input events when the Check is focused.
func (c *Check) TypedKey(key *event.KeyEvent) {}

// SetText sets the text of the Check
//
// Since: 1.0
func (c *Check) SetText(text string) {
	own.Check()
	if c.text == text {
		return
	}
	c.text = text
	c.stateChanged(tree.Layout)
}

// Unbind disconnects any configured data source from this Check.
// The current value will remain at the last value of the data source.
//
// It leaves the handler of [Check.SetOnChanged] alone.
//
// Since: 1.0
func (c *Check) Unbind() {
	c.onChangedInternal = nil
	c.binder.Unbind()
}

func (c *Check) updateFromData(data binding.DataItem) {
	if data == nil {
		return
	}
	boolSource, ok := data.(binding.Bool)
	if !ok {
		return
	}
	val, err := boolSource.Get()
	if err != nil {
		bellui.LogError("Error getting current data value", err)
		return
	}
	c.SetChecked(val) // if val != c.checked, this will call updateFromData again, but only once
}

func (c *Check) writeData(data binding.DataItem) {
	if data == nil {
		return
	}
	boolTarget, ok := data.(binding.Bool)
	if !ok {
		return
	}
	currentValue, err := boolTarget.Get()
	if err != nil {
		return
	}
	if currentValue != c.checked {
		err := boolTarget.Set(c.checked)
		if err != nil {
			bellui.LogError(fmt.Sprintf("Failed to set binding value to %t", c.checked), err)
		}
	}
}

type checkRenderer struct {
	widget.BaseRenderer
	bg, icon       *canvas.Image
	label          *canvas.Text
	focusIndicator *canvas.Circle
	check          *Check
}

// MinSize calculates the minimum size of a check.
// This is based on the contained text, the check icon and a standard amount of padding added.
func (c *checkRenderer) MinSize() geo.Size {
	th := c.check.Theme()

	pad4 := th.Size(theme.SizeNameInnerPadding) * 2
	min := c.label.MinSize().Add(geo.NewSize(th.Size(theme.SizeNameInlineIcon)+pad4, pad4))

	if c.check.text != "" {
		min.Add(geo.NewSize(th.Size(theme.SizeNamePadding), 0))
	}

	return min
}

// Layout the components of the check widget
func (c *checkRenderer) Layout(size geo.Size) {
	th := c.check.Theme()
	innerPadding := th.Size(theme.SizeNameInnerPadding)
	borderSize := th.Size(theme.SizeNameInputBorder)
	iconInlineSize := th.Size(theme.SizeNameInlineIcon)

	focusIndicatorSize := geo.NewSquareSize(iconInlineSize + innerPadding)
	c.focusIndicator.Resize(focusIndicatorSize)
	c.focusIndicator.Move(geo.NewPos(borderSize, (size.Height-focusIndicatorSize.Height)/2))

	// The label is as wide as its text, beside the box. As wide as the
	// rest of the check, a label whose text runs right to left in a
	// left-to-right layout, as in a first-strong direction scope, was drawn
	// at the far edge, away from its box (#1735).
	xOff := focusIndicatorSize.Width + borderSize*2
	c.label.Resize(geo.NewSize(min(c.label.MinSize().Width, size.Width-xOff), size.Height))
	c.label.Move(geo.NewPos(xOff, 0))

	iconPos := geo.NewPos(innerPadding/2+borderSize, (size.Height-iconInlineSize)/2)
	iconSize := geo.NewSquareSize(iconInlineSize)
	c.bg.Move(iconPos)
	c.bg.Resize(iconSize)
	c.icon.Move(iconPos)
	c.icon.Resize(iconSize)

	// Under RTL reflect so the check icon sits on the right and the label on the
	// left; the label keeps its remaining-width box and the painter flips its
	// leading alignment to trailing, so the text reads from the inner edge. The
	// press ripple is left out: a press places it on the mirrored indicator.
	mirrorIfRTL([]core.CanvasObject{c.focusIndicator, c.bg, c.icon, c.label}, size.Width)
}

// applyTheme updates this Check to the current theme
func (c *checkRenderer) applyTheme(th bellui.Theme, v bellui.ThemeVariant) {
	c.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
	c.label.SetTextSize(th.Size(theme.SizeNameText))
	if c.check.Disabled() {
		c.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	}
}

func (c *checkRenderer) Refresh() {
	th := c.check.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	c.applyTheme(th, v)
	c.updateLabel()
	c.updateResource(th)
	c.updateFocusIndicator(th, v)
	canvas.Refresh(c.check.super())
}

// must be called while holding c.check.propertyLock for reading
func (c *checkRenderer) updateLabel() {
	c.label.SetText(c.check.text)
}

// must be called while holding c.check.propertyLock for reading
func (c *checkRenderer) updateResource(th bellui.Theme) {
	// MD3: an unchecked box is an empty outline; a checked or partial one is
	// filled, its mark cut out to show the fill below in ForegroundOnPrimary (#494).
	res := theme.NewThemedResource(th.Icon(theme.IconNameCheckButton))
	res.ColorName = theme.ColorNameOnSurfaceVariant
	bgRes := theme.NewThemedResource(th.Icon(theme.IconNameCheckButtonFill))
	bgRes.ColorName = theme.ColorNameForegroundOnPrimary
	marked := c.check.partial || c.check.checked

	if c.check.partial {
		res = theme.NewThemedResource(th.Icon(theme.IconNameCheckButtonPartial))
		res.ColorName = theme.ColorNamePrimary
	} else if c.check.checked {
		res = theme.NewThemedResource(th.Icon(theme.IconNameCheckButtonChecked))
		res.ColorName = theme.ColorNamePrimary
	}
	if c.check.Disabled() {
		if c.check.checked {
			res = theme.NewThemedResource(theme.CheckButtonCheckedIcon())
		}
		res.ColorName = theme.ColorNameDisabled
		bgRes.ColorName = theme.ColorNameBackground
	}
	c.icon.SetResource(res)
	c.icon.Refresh()
	c.bg.SetResource(bgRes)
	if marked {
		c.bg.Show()
	} else {
		c.bg.Hide()
	}
	c.bg.Refresh()
}

// must be called while holding c.check.propertyLock for reading
func (c *checkRenderer) updateFocusIndicator(th bellui.Theme, v bellui.ThemeVariant) {
	if c.check.Disabled() {
		c.focusIndicator.SetFillColor(color.Transparent)
	} else if c.check.focused {
		c.focusIndicator.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNamePrimary, v)))
	} else if c.check.hovered {
		c.focusIndicator.SetFillColor(theme.StateLayerHover(th.Color(theme.ColorNameOnSurface, v)))
	} else {
		c.focusIndicator.SetFillColor(color.Transparent)
	}
}

func focusIfNotMobile(w core.Widget) {
	if w == nil {
		return
	}

	if !bellui.CurrentDevice().IsMobile() {
		if c := bellui.CurrentApp().Driver().CanvasForObject(w); c != nil {
			c.Focus(w.(event.Focusable))
		}
	}
}
