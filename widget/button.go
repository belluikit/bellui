package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	col "github.com/belluikit/bellui/v2/internal/color"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// ButtonAlign represents the horizontal alignment of a button.
type ButtonAlign int

// ButtonIconPlacement represents the ordering of icon & text within a button.
type ButtonIconPlacement int

// ButtonStyle determines the visual variant of a button per MD3 spec.
type ButtonStyle int

const (
	// ButtonStyleDefault follows the Importance field for color scheme.
	ButtonStyleDefault ButtonStyle = iota
	// ButtonStyleFilled uses Primary background with OnPrimary text (MD3 Filled).
	ButtonStyleFilled
	// ButtonStyleFilledTonal uses SecondaryContainer background (MD3 Filled Tonal).
	ButtonStyleFilledTonal
	// ButtonStyleElevated uses surface color with shadow and Primary text (MD3 Elevated).
	ButtonStyleElevated
	// ButtonStyleOutlined uses a border and Primary text (MD3 Outlined). Unlike
	// MD3's transparent container, it is filled with [theme.ColorNameButton]
	// (or [theme.ColorNameDisabledButton] when disabled, unless it has
	// LowImportance), which keeps the button visible against light surfaces.
	ButtonStyleOutlined
	// ButtonStyleText uses transparent background with Primary text (MD3 Text).
	ButtonStyleText
)

const (
	// ButtonAlignCenter aligns the icon and the text centrally.
	ButtonAlignCenter ButtonAlign = iota
	// ButtonAlignLeading aligns the icon and the text with the leading edge.
	ButtonAlignLeading
	// ButtonAlignTrailing aligns the icon and the text with the trailing edge.
	ButtonAlignTrailing
)

const (
	// ButtonIconLeadingText aligns the icon on the leading edge of the text.
	ButtonIconLeadingText ButtonIconPlacement = iota
	// ButtonIconTrailingText aligns the icon on the trailing edge of the text.
	ButtonIconTrailingText
)

var (
	_ event.Focusable         = (*Button)(nil)
	_ mobile.Touchable        = (*Button)(nil)
	_ desktop.Mouseable       = (*Button)(nil)
	_ event.Activatable       = (*Button)(nil)
	_ core.Accessible         = (*Button)(nil)
	_ core.AccessibleActioner = (*Button)(nil)
)

// Button widget has a text label and triggers an event func when clicked
type Button struct {
	DisableableWidget
	text          string
	icon          bellui.Resource
	importance    Importance
	style         ButtonStyle
	alignment     ButtonAlign
	iconPlacement ButtonIconPlacement

	onTapped        func()
	tappedListeners listen.List[func()]

	hovered, focused bool
}

// NewButton creates a new button widget with the set label and tap handler
func NewButton(label string, tapped func()) *Button {
	button := &Button{
		text:     label,
		onTapped: tapped,
	}

	button.ExtendBaseWidget(button)
	return button
}

// NewButtonWithIcon creates a new button widget with the specified label, themed icon and tap handler
func NewButtonWithIcon(label string, icon bellui.Resource, tapped func()) *Button {
	button := &Button{
		text:     label,
		icon:     icon,
		onTapped: tapped,
	}

	button.ExtendBaseWidget(button)
	return button
}

// Text is the label of the button.
//
// Since: 2.0
func (b *Button) Text() string {
	own.Check()
	return b.text
}

// SetText allows the button label to be changed.
func (b *Button) SetText(text string) {
	own.Check()
	if b.text == text {
		return
	}
	b.text = text
	b.stateChanged(tree.Layout)
}

// Icon is the icon beside the label, or nil if there is none.
//
// Since: 2.0
func (b *Button) Icon() bellui.Resource {
	own.Check()
	return b.icon
}

// SetIcon updates the icon on a label - pass nil to hide an icon.
func (b *Button) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(b.icon, icon) {
		return
	}
	b.icon = icon
	b.stateChanged(tree.Layout)
}

// Importance is how prominent the button is. See [Button.SetImportance].
//
// Since: 2.0
func (b *Button) Importance() Importance {
	own.Check()
	return b.importance
}

// SetImportance specifies how prominent the button should be. While its style is
// ButtonStyleDefault: High draws the button Filled; Danger, Success and Warning
// fill it with that status colour; Medium and Low both draw it FilledTonal.
// Low differs from Medium only when disabled, where it draws no disabled
// background. For a low-emphasis button, set the style to ButtonStyleText.
//
// Danger, Success and Warning also apply in the other styles, so a
// destructive action can be any emphasis (#1327): Filled fills with the
// status colour, FilledTonal with its container (Success and Warning have
// none, so the colour itself), and Elevated, Outlined and Text draw their
// label and icon (and Outlined its outline) in the status colour. High and
// Low apply only to ButtonStyleDefault.
//
// Since: 2.0
func (b *Button) SetImportance(importance Importance) {
	own.Check()
	if b.importance == importance {
		return
	}
	b.importance = importance
	b.stateChanged(tree.Paint)
}

// Style is the MD3 visual variant of the button.
//
// Since: 2.0
func (b *Button) Style() ButtonStyle {
	own.Check()
	return b.style
}

// SetStyle sets the MD3 visual variant. With ButtonStyleDefault the importance
// decides the colors. Other styles override the importance for color
// selection, except Danger, Success and Warning (see [Button.SetImportance]).
//
// Since: 2.0
func (b *Button) SetStyle(style ButtonStyle) {
	own.Check()
	if b.style == style {
		return
	}
	b.style = style
	b.stateChanged(tree.Paint)
}

// Alignment is where the icon and label sit in a button wider than they are.
//
// Since: 2.0
func (b *Button) Alignment() ButtonAlign {
	own.Check()
	return b.alignment
}

// SetAlignment sets where the icon and label sit in a button wider than they are.
//
// Since: 2.0
func (b *Button) SetAlignment(alignment ButtonAlign) {
	own.Check()
	if b.alignment == alignment {
		return
	}
	b.alignment = alignment
	b.stateChanged(tree.Paint)
}

// IconPlacement is the side of the label the icon is on.
//
// Since: 2.0
func (b *Button) IconPlacement() ButtonIconPlacement {
	own.Check()
	return b.iconPlacement
}

// SetIconPlacement sets the side of the label the icon is on.
//
// Since: 2.0
func (b *Button) SetIconPlacement(placement ButtonIconPlacement) {
	own.Check()
	if b.iconPlacement == placement {
		return
	}
	b.iconPlacement = placement
	b.stateChanged(tree.Paint)
}

// OnTapped is the handler [Button.SetOnTapped] set, or nil.
//
// Since: 2.0
func (b *Button) OnTapped() func() {
	own.Check()
	return b.onTapped
}

// SetOnTapped sets the one function to call when the button is tapped, in place
// of the one it had. It belongs to whoever makes the button. Other code that
// wants to know of a tap uses [Button.AddTappedListener].
//
// Since: 2.0
func (b *Button) SetOnTapped(tapped func()) {
	own.Check()
	b.onTapped = tapped
}

// AddTappedListener adds a function to call when the button is tapped, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (b *Button) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return b.tappedListeners.Add(tapped)
}

// fireTapped tells the handler and then the listeners of a tap.
func (b *Button) fireTapped() {
	if b.onTapped != nil {
		b.onTapped()
	}
	b.tappedListeners.Each(func(tapped func()) { tapped() })
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (b *Button) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	th := b.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	seg := &TextSegment{Text: b.text, Style: RichTextStyleStrong}
	seg.Style.Alignment = bellui.TextAlignCenter
	text := NewRichText(seg)
	text.inset = geo.NewSquareSize(th.Size(theme.SizeNameInnerPadding))
	text.drawnDisabled = true // the button colours its label (#1393)

	background := canvas.NewRectangle(th.Color(theme.ColorNameButton, v))
	background.SetCornerRadius(buttonRadius(th))

	press := widget.NewPressFeedback()

	// Always create the gradient overlay; show/hide based on render style.
	grad := canvas.NewLinearGradient(color.Transparent, color.Transparent, 90)
	grad.Hide()

	// Only an Elevated button shows its shadow (#609).
	shadow := canvas.NewBoxShadow(color.Transparent, 0)
	shadow.Hide()

	r := &buttonRenderer{
		BaseRenderer: widget.NewBaseRenderer([]core.CanvasObject{shadow, background, grad, press.Ripple, text}),
		shadow:       shadow,
		background:   background,
		gradientBG:   grad,
		press:        press,
		button:       b,
		label:        text,
		layout:       layout.NewHBoxLayout(),
	}
	r.updateIconAndText()
	r.applyTheme()
	return r
}

// AccessibleRole returns [core.RoleButton].
func (b *Button) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the button text.
func (b *Button) AccessibleLabel() string { return b.text }

// AccessibleActions returns the "press" action.
func (b *Button) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
}

// PerformAccessibleAction invokes the button's tap handler.
func (b *Button) PerformAccessibleAction(name string) {
	if name == core.ActionPress && !b.Disabled() {
		b.fireTapped()
	}
}

// Cursor returns the cursor type of this widget
func (b *Button) Cursor() desktop.Cursor {
	return desktop.DefaultCursor
}

// FocusGained is a hook called by the focus handling logic after this object gained the focus.
func (b *Button) FocusGained() {
	b.focused = true
	b.Refresh()
}

// FocusLost is a hook called by the focus handling logic after this object lost the focus.
func (b *Button) FocusLost() {
	b.focused = false
	b.Refresh()
}

// MinSize returns the size that this widget should not shrink below
func (b *Button) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (b *Button) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

// HoverIn is called when a desktop pointer enters the widget
func (b *Button) HoverIn(*event.HoverEvent) {
	b.hovered = true
	b.Refresh()
}

// HoverMoved is called when a desktop pointer hovers over the widget
func (b *Button) HoverMoved(*event.HoverEvent) {
}

// HoverOut is called when a desktop pointer exits the widget. A press the
// pointer took with it ends: the button gets no MouseUp for a release
// elsewhere.
func (b *Button) HoverOut() {
	b.hovered = false
	if r := b.renderer(); r != nil {
		r.press.Cancel()
	}
	b.Refresh()
}

// MouseDown shows the pressed state from where the primary button went down
// (#1085).
func (b *Button) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary {
		b.press(ev.Position)
	}
}

// MouseUp ends the pressed state.
func (b *Button) MouseUp(*desktop.MouseEvent) {
	if r := b.renderer(); r != nil {
		r.press.Release()
	}
}

// TouchDown shows the pressed state from where the finger went down (#1085).
func (b *Button) TouchDown(ev *mobile.TouchEvent) {
	b.press(ev.Position)
}

// TouchUp ends the pressed state.
func (b *Button) TouchUp(*mobile.TouchEvent) {
	if r := b.renderer(); r != nil {
		r.press.Release()
	}
}

// TouchCancel ends the pressed state with no feedback left: the finger left
// the button, or the touch became a scroll.
func (b *Button) TouchCancel(*mobile.TouchEvent) {
	if r := b.renderer(); r != nil {
		r.press.Cancel()
	}
}

// Tapped is called when a pointer tapped event is captured and triggers any tap handler
func (b *Button) Tapped(ev *event.PointEvent) {
	impl := b.super()
	if c := bellui.CurrentApp().Driver().CanvasForObject(impl); c != nil {
		// The desktop driver leaves the focus alone for a click on a focusable.
		c.Focus(nil)
	}
	b.activate(ev)
}

// activate shows a press and calls the handler and the listeners, unless the
// button is disabled. ev is nil for a press of a key.
func (b *Button) activate(ev *event.PointEvent) {
	if b.Disabled() {
		return
	}

	b.tapFeedback(ev)

	b.fireTapped()
}

// TypedRune is a hook called by the input handling logic on text input events if this object is focused.
func (b *Button) TypedRune(rune) {
}

// TypedKey presses the button on Space. The button keeps the focus, so Space can
// press it again.
func (b *Button) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		b.activate(nil)
	}
}

// NoSoftKeyboard reports true: the button takes keys but never text, so a phone
// shows no on-screen keyboard for it.
//
// Since: 2.0
func (b *Button) NoSoftKeyboard() bool { return true }

// ActivatedByKey reports that Space activates the button, so the driver fires the
// keyboard-activation signal in parity with a pointer tap (pre-rebrand tracker #700).
func (b *Button) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

// press shows the pressed state from at, unless the button is disabled.
func (b *Button) press(at geo.Position) {
	if b.Disabled() {
		return
	}
	if r := b.renderer(); r != nil {
		r.press.Press(at, b.Size(), r.background.CornerRadius(), r.contentColor())
	}
}

// tapFeedback shows a press and its release for a tap the button saw no press
// of: Space, or a tap from code or a test. A pointer tap's press showed
// already.
func (b *Button) tapFeedback(ev *event.PointEvent) {
	r := b.renderer()
	if r == nil {
		return
	}
	at := geo.NewPos(b.Size().Width/2, b.Size().Height/2)
	if ev != nil {
		at = ev.Position
	}
	r.press.Tap(at, b.Size(), r.background.CornerRadius(), r.contentColor())
}

func (b *Button) renderer() *buttonRenderer {
	r, _ := cache.Renderer(b.super()).(*buttonRenderer)
	return r
}

type buttonRenderer struct {
	widget.BaseRenderer

	icon       *canvas.Image
	label      *RichText
	shadow     *canvas.BoxShadow // shown for ButtonStyleElevated
	background *canvas.Rectangle
	gradientBG *canvas.LinearGradient // non-nil for modern render style
	press      *widget.PressFeedback
	button     *Button
	layout     core.Layout
}

// Layout the components of the button widget
func (r *buttonRenderer) Layout(size geo.Size) {
	r.shadow.Resize(size)
	r.background.Resize(size)
	if r.gradientBG != nil {
		r.gradientBG.Resize(size)
	}
	r.press.Resize(size)

	th := r.button.Theme()
	radius := pillRadius(th, size.Height)
	r.background.SetCornerRadius(radius)
	r.shadow.SetCornerRadius(radius)
	padding := r.padding(th)
	hasIcon := r.icon != nil
	hasLabel := r.label.segments[0].(*TextSegment).Text != ""
	if !hasIcon && !hasLabel {
		// Nothing to layout
		return
	}
	iconSize := geo.NewSquareSize(th.Size(theme.SizeNameInlineIcon))
	labelSize := r.label.MinSize()

	if hasLabel {
		if hasIcon {
			// Both
			var objects []core.CanvasObject
			if r.button.iconPlacement == ButtonIconLeadingText {
				objects = append(objects, r.icon, r.label)
			} else {
				objects = append(objects, r.label, r.icon)
			}
			r.icon.SetMinSize(iconSize)
			min := r.layout.MinSize(objects)
			r.layout.Layout(objects, min)
			pos := alignedPosition(r.button.alignment, padding, min, size)
			labelOff := (min.Height - labelSize.Height) / 2
			r.label.Move(r.label.Position().Add(pos).AddXY(0, labelOff))
			r.icon.Move(r.icon.Position().Add(pos))
		} else {
			// Label Only
			r.label.Move(alignedPosition(r.button.alignment, padding, labelSize, size))
			r.label.Resize(labelSize)
		}
	} else {
		// Icon Only
		r.icon.Move(alignedPosition(r.button.alignment, padding, iconSize, size))
		r.icon.Resize(iconSize)
	}
}

// MinSize calculates the minimum size of a button.
// This is based on the contained text, any icon that is set and a standard
// amount of padding added.
func (r *buttonRenderer) MinSize() (size geo.Size) {
	th := r.button.Theme()
	hasIcon := r.icon != nil
	hasLabel := r.label.segments[0].(*TextSegment).Text != ""
	iconSize := geo.NewSquareSize(th.Size(theme.SizeNameInlineIcon))
	labelSize := r.label.MinSize()
	if hasLabel {
		size.Width = labelSize.Width
	}
	if hasIcon {
		if hasLabel {
			size.Width += th.Size(theme.SizeNamePadding)
		}
		size.Width += iconSize.Width
	}
	size.Height = geo.Max(labelSize.Height, iconSize.Height)
	size = size.Add(r.padding(th))
	// MD3 buttons have a minimum height per theme token.
	minH := th.Size(theme.SizeNameButtonMinHeight)
	if size.Height < minH {
		size.Height = minH
	}
	return size
}

func (r *buttonRenderer) Refresh() {
	th := r.button.Theme()
	r.label.inset = geo.NewSquareSize(th.Size(theme.SizeNameInnerPadding))

	r.label.segments[0].(*TextSegment).Text = r.button.text
	r.updateIconAndText()
	r.applyTheme()

	r.background.Refresh()
	r.Layout(r.button.Size())
	canvas.Refresh(r.button.super())
}

// pillRadius is the corner radius of a button this tall: half its height, or of
// the smallest height if that is more.
func pillRadius(th bellui.Theme, height float32) float32 {
	return geo.Max(height, th.Size(theme.SizeNameButtonMinHeight)) / 2
}

// applyTheme updates this button to match the current theme
// must be called with the button propertyLock RLocked
func (r *buttonRenderer) applyTheme() {
	th := r.button.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	fgColorName, bgColorName, bgBlendName := r.buttonColorNames()

	bgColor := color.Color(color.Transparent)
	if bgColorName != "" {
		bgColor = th.Color(bgColorName, v)
	}

	// MD3 state layers: compute from content color, not fixed theme color.
	if bgBlendName != "" {
		fgColor := th.Color(fgColorName, v)
		var stateColor color.Color
		if bgBlendName == theme.ColorNameFocus {
			stateColor = theme.StateLayerFocus(fgColor)
		} else {
			stateColor = theme.StateLayerHover(fgColor)
		}
		bgColor = blendColor(bgColor, stateColor)
	}

	if bg := r.background; bg != nil {
		bg.SetFillColor(bgColor)

		bg.SetCornerRadius(pillRadius(th, r.button.Size().Height))

		// MD3 button style-specific border handling.
		switch r.button.style {
		case ButtonStyleOutlined:
			bg.SetStrokeWidth(1)
			bg.SetStrokeColor(th.Color(r.outlineColorName(), v))
		case ButtonStyleText:
			bg.SetStrokeWidth(0)
			bg.SetStrokeColor(color.Transparent)
		case ButtonStyleElevated:
			bg.SetStrokeWidth(0)
			bg.SetStrokeColor(color.Transparent)
		default:
			bg.SetStrokeWidth(0)
			bg.SetStrokeColor(color.Transparent)
		}
		bg.Refresh()
		r.applyElevation(th, v, bg.CornerRadius())
	}

	// Hide gradient overlay — all styles now use MD3 flat fill.
	if r.gradientBG != nil {
		r.gradientBG.Hide()
	}

	r.label.segments[0].(*TextSegment).Style.ColorName = fgColorName
	r.label.Refresh()
	if r.icon != nil && r.icon.Resource() != nil {
		icon := r.icon.Resource()
		if r.button.importance != MediumImportance && r.button.importance != LowImportance {
			if thRes, ok := icon.(bellui.ThemedResource); ok {
				if thRes.ThemeColorName() != fgColorName {
					icon = theme.NewColoredResource(icon, fgColorName)
				}
			}
		}
		r.icon.SetResource(icon)
		r.icon.Refresh()
	}
}

// applyElevation shows the shadow of an Elevated button: MD3 level 1 at rest
// and 2 under the pointer, and none when disabled (#609). Other styles sit
// flat.
func (r *buttonRenderer) applyElevation(th bellui.Theme, v bellui.ThemeVariant, cornerRadius float32) {
	b := r.button
	if b.style != ButtonStyleElevated || b.Disabled() {
		r.shadow.Hide()
		return
	}
	level := widget.CardLevel
	if b.hovered {
		level = widget.ButtonLevel
	}
	blur, offset := widget.ShadowGeometry(level)
	r.shadow.SetBlurRadius(blur)
	r.shadow.SetOffsetY(offset)
	r.shadow.SetColor(th.Color(theme.ColorNameShadow, v))
	r.shadow.SetCornerRadius(cornerRadius)
	r.shadow.Show()
	r.shadow.Refresh()
}

func (r *buttonRenderer) buttonColorNames() (foreground, background, backgroundBlend bellui.ThemeColorName) {
	foreground = theme.ColorNameForeground
	b := r.button

	if b.Disabled() {
		foreground = theme.ColorNameDisabled
		if b.importance != LowImportance && b.style != ButtonStyleText {
			background = theme.ColorNameDisabledButton
		}
		return
	}

	if b.focused {
		backgroundBlend = theme.ColorNameFocus
	} else if b.hovered {
		backgroundBlend = theme.ColorNameHover
	}

	// MD3 Style color selection. Default uses FilledTonal (no legacy Importance-based colors).
	style := b.style
	if style == ButtonStyleDefault {
		// Map Importance to MD3 styles for backwards compatibility.
		switch b.importance {
		case DangerImportance:
			foreground = theme.ColorNameForegroundOnError
			background = theme.ColorNameError
			return
		case HighImportance:
			style = ButtonStyleFilled
		case SuccessImportance:
			foreground = theme.ColorNameForegroundOnSuccess
			background = theme.ColorNameSuccess
			return
		case WarningImportance:
			foreground = theme.ColorNameForegroundOnWarning
			background = theme.ColorNameWarning
			return
		default:
			style = ButtonStyleFilledTonal
		}
	}
	if _, _, _, _, ok := statusRoles(b.importance); ok {
		return statusColorNames(style, b.importance, backgroundBlend)
	}
	switch style {
	case ButtonStyleFilled:
		foreground = theme.ColorNameForegroundOnPrimary
		background = theme.ColorNamePrimary
	case ButtonStyleFilledTonal:
		foreground = theme.ColorNameOnSecondaryContainer
		background = theme.ColorNameSecondaryContainer
	case ButtonStyleElevated:
		foreground = theme.ColorNamePrimary
		background = theme.ColorNameSurfaceContainerLow
	case ButtonStyleOutlined:
		foreground = theme.ColorNamePrimary
		background = theme.ColorNameButton
	case ButtonStyleText:
		foreground = theme.ColorNamePrimary
		if backgroundBlend != "" {
			background = theme.ColorNameSurface
		}
	}
	return foreground, background, backgroundBlend
}

// statusRoles are the colour roles of a status importance: the colour, its
// contrast colour, and the tonal container pair. Success and Warning have no
// container roles, so their tonal pair is the colour pair. ok is false for an
// importance that is not a status.
func statusRoles(imp Importance) (col, on, container, onContainer bellui.ThemeColorName, ok bool) {
	switch imp {
	case DangerImportance:
		return theme.ColorNameError, theme.ColorNameForegroundOnError,
			theme.ColorNameErrorContainer, theme.ColorNameOnErrorContainer, true
	case SuccessImportance:
		return theme.ColorNameSuccess, theme.ColorNameForegroundOnSuccess,
			theme.ColorNameSuccess, theme.ColorNameForegroundOnSuccess, true
	case WarningImportance:
		return theme.ColorNameWarning, theme.ColorNameForegroundOnWarning,
			theme.ColorNameWarning, theme.ColorNameForegroundOnWarning, true
	}
	return "", "", "", "", false
}

// statusColorNames are the colours of a Danger, Success or Warning button in
// a style other than ButtonStyleDefault: the style's own roles, with the
// status colours in place of the primary and secondary ones.
func statusColorNames(style ButtonStyle, imp Importance, blend bellui.ThemeColorName) (foreground, background, backgroundBlend bellui.ThemeColorName) {
	col, on, container, onContainer, _ := statusRoles(imp)
	backgroundBlend = blend
	switch style {
	case ButtonStyleFilled:
		foreground, background = on, col
	case ButtonStyleFilledTonal:
		foreground, background = onContainer, container
	case ButtonStyleElevated:
		foreground = col
		background = theme.ColorNameSurfaceContainerLow
	case ButtonStyleOutlined:
		foreground = col
		background = theme.ColorNameButton
	default: // ButtonStyleText
		foreground = col
		if blend != "" {
			background = theme.ColorNameSurface
		}
	}
	return foreground, background, backgroundBlend
}

// outlineColorName is the colour of an Outlined button's outline: the status
// colour for a status importance button that is not disabled.
func (r *buttonRenderer) outlineColorName() bellui.ThemeColorName {
	if col, _, _, _, ok := statusRoles(r.button.importance); ok && !r.button.Disabled() {
		return col
	}
	return theme.ColorNameOutline
}

// contentColor is the colour of the button's text and icon, which its state
// layers are made of: OnPrimary on a filled button, Primary on a text or
// outlined one, and so on.
func (r *buttonRenderer) contentColor() color.Color {
	fg, _, _ := r.buttonColorNames()
	return r.button.Theme().Color(fg, bellui.CurrentApp().Settings().ThemeVariant())
}

func (r *buttonRenderer) padding(th bellui.Theme) geo.Size {
	return geo.NewSquareSize(th.Size(theme.SizeNameInnerPadding) * 2)
}

// must be called with r.button.propertyLock RLocked
func (r *buttonRenderer) updateIconAndText() {
	if r.button.icon != nil && !r.button.hidden {
		icon := r.button.icon
		if r.icon == nil {
			r.icon = canvas.NewImageFromResource(icon)
			r.icon.SetFillMode(canvas.ImageFillContain)
			r.SetObjects([]core.CanvasObject{r.shadow, r.background, r.gradientBG, r.press.Ripple, r.label, r.icon})
		}
		if r.button.Disabled() {
			icon = theme.NewDisabledResource(icon)
		}
		r.icon.SetResource(icon)
		r.icon.Refresh()
		r.icon.Show()
	} else if r.icon != nil {
		r.icon.Hide()
	}
	if r.button.text == "" {
		r.label.Hide()
	} else {
		r.label.Show()
	}
	r.label.Refresh()
}

func alignedPosition(align ButtonAlign, padding, objectSize, layoutSize geo.Size) (pos geo.Position) {
	pos.Y = (layoutSize.Height - objectSize.Height) / 2
	// Leading and trailing are the reading direction's start and end, so
	// right-to-left the leading edge is the right one (#779).
	if lang.IsRTLDirection() {
		switch align {
		case ButtonAlignLeading:
			align = ButtonAlignTrailing
		case ButtonAlignTrailing:
			align = ButtonAlignLeading
		}
	}
	switch align {
	case ButtonAlignCenter:
		pos.X = (layoutSize.Width - objectSize.Width) / 2
	case ButtonAlignLeading:
		pos.X = padding.Width / 2
	case ButtonAlignTrailing:
		pos.X = layoutSize.Width - objectSize.Width - padding.Width/2
	}
	return pos
}

func blendColor(under, over color.Color) color.Color {
	// This alpha blends with the over operator, and accounts for RGBA() returning alpha-premultiplied values
	dstR, dstG, dstB, dstA := under.RGBA()
	srcR, srcG, srcB, srcA := over.RGBA()

	srcAlpha := float32(srcA) / 0xFFFF
	dstAlpha := float32(dstA) / 0xFFFF

	outAlpha := srcAlpha + dstAlpha*(1-srcAlpha)
	outR := srcR + uint32(float32(dstR)*(1-srcAlpha))
	outG := srcG + uint32(float32(dstG)*(1-srcAlpha))
	outB := srcB + uint32(float32(dstB)*(1-srcAlpha))
	// We create an RGBA64 here because the color components are already alpha-premultiplied 16-bit values (they're just stored in uint32s).
	return color.RGBA64{R: uint16(outR), G: uint16(outG), B: uint16(outB), A: uint16(outAlpha * 0xFFFF)}
}

// buttonRadius returns the corner radius for buttons. It uses the dedicated
// SizeNameButtonRadius if non-zero, otherwise falls back to SizeNameInputRadius.
func buttonRadius(th bellui.Theme) float32 {
	if r := th.Size(theme.SizeNameButtonRadius); r > 0 {
		return r
	}
	return th.Size(theme.SizeNameInputRadius)
}

// lightenColor returns a color that is brightened by the given factor (0.0–1.0).
// Each RGB channel is moved toward 255 by factor * (255 - channel).
func lightenColor(c color.Color, factor float64) color.Color {
	r, g, b, a := col.ToNRGBA(c)
	return &color.NRGBA{
		R: uint8(float64(r) + factor*(255-float64(r))),
		G: uint8(float64(g) + factor*(255-float64(g))),
		B: uint8(float64(b) + factor*(255-float64(b))),
		A: uint8(a),
	}
}
