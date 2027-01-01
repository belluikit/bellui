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
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// IconButtonStyle determines the visual variant of an icon button.
type IconButtonStyle int

const (
	// IconButtonStyleStandard has an OnSurfaceVariant icon. Unlike MD3's
	// transparent container, it is filled with [theme.ColorNameButton], which
	// keeps the button visible against light surfaces; a disabled one has no fill.
	IconButtonStyleStandard IconButtonStyle = iota
	// IconButtonStyleFilled has Primary background, OnPrimary icon.
	IconButtonStyleFilled
	// IconButtonStyleFilledTonal has SecondaryContainer background.
	IconButtonStyleFilledTonal
	// IconButtonStyleOutlined has border, no fill, OnSurfaceVariant icon.
	IconButtonStyleOutlined
)

// IconButtonSize selects one of the Material 3 Expressive icon button sizes.
// The zero value, [IconButtonSizeDefault], takes both the container and the
// icon size from the theme, so dense themes stay dense. The other sizes are
// fixed by the spec, in dp: container / icon.
type IconButtonSize int

const (
	// IconButtonSizeDefault uses the theme's [theme.SizeNameIconButtonSize]
	// container and [theme.SizeNameIconSize] icon (40 / 24 in the default theme).
	IconButtonSizeDefault IconButtonSize = iota
	// IconButtonSizeExtraSmall is 32 / 20.
	IconButtonSizeExtraSmall
	// IconButtonSizeSmall is 40 / 24.
	IconButtonSizeSmall
	// IconButtonSizeMedium is 56 / 24.
	IconButtonSizeMedium
	// IconButtonSizeLarge is 96 / 32.
	IconButtonSizeLarge
	// IconButtonSizeExtraLarge is 136 / 40.
	IconButtonSizeExtraLarge
)

// dims returns the container and icon size for s; the default size reads th.
func (s IconButtonSize) dims(th bellui.Theme) (container, icon float32) {
	switch s {
	case IconButtonSizeExtraSmall:
		return 32, 20
	case IconButtonSizeSmall:
		return 40, 24
	case IconButtonSizeMedium:
		return 56, 24
	case IconButtonSizeLarge:
		return 96, 32
	case IconButtonSizeExtraLarge:
		return 136, 40
	default:
		return th.Size(theme.SizeNameIconButtonSize), th.Size(theme.SizeNameIconSize)
	}
}

var (
	_ event.Tappable          = (*IconButton)(nil)
	_ event.Focusable         = (*IconButton)(nil)
	_ event.Activatable       = (*IconButton)(nil)
	_ event.Hoverable         = (*IconButton)(nil)
	_ mobile.Touchable        = (*IconButton)(nil)
	_ desktop.Mouseable       = (*IconButton)(nil)
	_ core.Accessible         = (*IconButton)(nil)
	_ core.AccessibleActioner = (*IconButton)(nil)
)

// AccessibleRole returns [core.RoleButton].
func (b *IconButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns an empty string; icon buttons have no intrinsic text label.
// Use [AccessibleDescriber] to provide a description for screen readers.
func (b *IconButton) AccessibleLabel() string { return "" }

// AccessibleActions returns the "press" action.
func (b *IconButton) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
}

// PerformAccessibleAction invokes the button's tap handler.
func (b *IconButton) PerformAccessibleAction(name string) {
	if name == core.ActionPress && !b.Disabled() {
		b.fireTapped()
	}
}

// IconButton is an icon-only button with MD3 visual variants.
type IconButton struct {
	DisableableWidget
	icon       bellui.Resource
	style      IconButtonStyle
	buttonSize IconButtonSize
	importance Importance

	onTapped        func()
	tappedListeners listen.List[func()]

	hovered, focused bool

	// notFocusable keeps a button that is a part of another widget from taking
	// the keyboard focus.
	notFocusable bool

	// row is the row of buttons of a bar this one is in, or nil.
	row *buttonRow
}

// NewIconButton creates a standard icon button.
func NewIconButton(icon bellui.Resource, tapped func()) *IconButton {
	b := &IconButton{icon: icon, onTapped: tapped}
	b.ExtendBaseWidget(b)
	return b
}

// newPartIconButton creates an icon button that is a part of another widget and
// takes no keyboard focus.
func newPartIconButton(icon bellui.Resource, tapped func()) *IconButton {
	b := NewIconButton(icon, tapped)
	b.notFocusable = true
	return b
}

// Icon is the icon of the button, or nil if there is none.
//
// Since: 2.0
func (b *IconButton) Icon() bellui.Resource {
	own.Check()
	return b.icon
}

// SetIcon sets the icon, or none with nil.
//
// Since: 2.0
func (b *IconButton) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(b.icon, icon) {
		return
	}
	b.icon = icon
	b.stateChanged(tree.Paint)
}

// Style is the MD3 visual variant of the button.
//
// Since: 2.0
func (b *IconButton) Style() IconButtonStyle {
	own.Check()
	return b.style
}

// SetStyle sets the MD3 visual variant.
//
// Since: 2.0
func (b *IconButton) SetStyle(style IconButtonStyle) {
	own.Check()
	if b.style == style {
		return
	}
	b.style = style
	b.stateChanged(tree.Paint)
}

// ButtonSize is the size variant of the button. Size is its size now.
//
// Since: 2.0
func (b *IconButton) ButtonSize() IconButtonSize {
	own.Check()
	return b.buttonSize
}

// SetButtonSize sets the size variant.
//
// Since: 2.0
func (b *IconButton) SetButtonSize(size IconButtonSize) {
	own.Check()
	if b.buttonSize == size {
		return
	}
	b.buttonSize = size
	b.stateChanged(tree.Layout)
}

// Importance is the status the button is colored with. See
// [IconButton.SetImportance].
//
// Since: 2.0
func (b *IconButton) Importance() Importance {
	own.Check()
	return b.importance
}

// SetImportance colors the button with a status, such as Danger for a destructive
// action (#1327): Standard and Outlined draw the icon (and Outlined its outline)
// in the status color, Filled fills with it and FilledTonal with its container
// (Success and Warning have none, so the color itself). Medium, High and Low draw
// the button as its style says.
//
// Since: 2.0
func (b *IconButton) SetImportance(importance Importance) {
	own.Check()
	if b.importance == importance {
		return
	}
	b.importance = importance
	b.stateChanged(tree.Paint)
}

// OnTapped is the handler [IconButton.SetOnTapped] set, or nil.
//
// Since: 2.0
func (b *IconButton) OnTapped() func() {
	own.Check()
	return b.onTapped
}

// SetOnTapped sets the one function to call when the button is tapped, in place
// of the one it had. It belongs to whoever makes the widget; other code uses
// [IconButton.AddTappedListener].
//
// Since: 2.0
func (b *IconButton) SetOnTapped(tapped func()) {
	own.Check()
	b.onTapped = tapped
}

// AddTappedListener adds a function to call when the button is tapped, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (b *IconButton) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return b.tappedListeners.Add(tapped)
}

// fireTapped tells the handler and then the listeners.
func (b *IconButton) fireTapped() {
	if f := b.onTapped; f != nil {
		f()
	}
	b.tappedListeners.Each(func(tapped func()) { tapped() })
}

// Tapped is called when the button is tapped, and calls the handler and the
// listeners.
func (b *IconButton) Tapped(ev *event.PointEvent) {
	if !b.notFocusable {
		// The desktop driver leaves the focus alone for a click on a focusable.
		if c := bellui.CurrentApp().Driver().CanvasForObject(b.super()); c != nil {
			c.Focus(nil)
		}
	}
	b.activate(ev)
}

// activate shows a press and calls the handler and the listeners, unless the
// button is disabled. ev is nil for a press of a key.
func (b *IconButton) activate(ev *event.PointEvent) {
	if b.Disabled() {
		return
	}
	// A pointer tap's press showed already; Tap shows one for a tap from code.
	if r := b.renderer(); r != nil {
		at := geo.NewPos(b.Size().Width/2, b.Size().Height/2)
		if ev != nil {
			at = ev.Position
		}
		r.press.Tap(at, b.Size(), r.bg.CornerRadius(), r.contentColor())
	}
	b.fireTapped()
}

// FocusGained is called when the button gains the keyboard focus.
//
// Since: 2.0
func (b *IconButton) FocusGained() {
	if b.row != nil {
		b.row.last = b
	}
	b.focused = true
	b.Refresh()
}

// FocusLost is called when the button loses the keyboard focus.
//
// Since: 2.0
func (b *IconButton) FocusLost() {
	b.focused = false
	b.Refresh()
}

// TypedRune does nothing: the button takes no text.
//
// Since: 2.0
func (b *IconButton) TypedRune(rune) {}

// TypedKey presses the button on Space. The button keeps the focus, so Space can
// press it again. In an app bar the arrow keys, Home and End move the focus between
// the buttons.
//
// Since: 2.0
func (b *IconButton) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		b.activate(nil)
	} else if b.row != nil {
		b.row.typedKey(b, ev.Name)
	}
}

// ActivatedByKey reports that Space activates the button.
//
// Since: 2.0
func (b *IconButton) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

// NoSoftKeyboard reports true: the button takes keys but never text, so a phone
// shows no on-screen keyboard for it.
//
// Since: 2.0
func (b *IconButton) NoSoftKeyboard() bool { return true }

// NotFocusable reports whether the button is a part of another widget, such as a
// tree's row, and takes no keyboard focus.
//
// Since: 2.0
func (b *IconButton) NotFocusable() bool { return b.notFocusable }

// SkippedByTab reports whether Tab passes the button although it can have the
// keyboard focus: an app bar is one stop, and the arrow keys move the focus to its
// other buttons.
//
// Since: 2.0
func (b *IconButton) SkippedByTab() bool { return b.row != nil && b.row.stop() != b }

func (b *IconButton) HoverIn(*event.HoverEvent)    { b.hovered = true; b.Refresh() }
func (b *IconButton) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took with it: the button gets no MouseUp
// for a release elsewhere.
func (b *IconButton) HoverOut() {
	b.hovered = false
	if r := b.renderer(); r != nil {
		r.press.Cancel()
	}
	b.Refresh()
}

// MouseDown shows the pressed state from where the primary button went down
// (#1085).
func (b *IconButton) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary {
		b.press(ev.Position)
	}
}

// MouseUp ends the pressed state.
func (b *IconButton) MouseUp(*desktop.MouseEvent) {
	if r := b.renderer(); r != nil {
		r.press.Release()
	}
}

// TouchDown shows the pressed state from where the finger went down (#1085).
// The icon button had no tap feedback at all, and touch screens have no
// hover.
func (b *IconButton) TouchDown(ev *mobile.TouchEvent) {
	b.press(ev.Position)
}

// TouchUp ends the pressed state.
func (b *IconButton) TouchUp(*mobile.TouchEvent) {
	if r := b.renderer(); r != nil {
		r.press.Release()
	}
}

// TouchCancel ends the pressed state with no feedback left: the finger left
// the button, or the touch became a scroll.
func (b *IconButton) TouchCancel(*mobile.TouchEvent) {
	if r := b.renderer(); r != nil {
		r.press.Cancel()
	}
}

func (b *IconButton) press(at geo.Position) {
	if b.Disabled() {
		return
	}
	if r := b.renderer(); r != nil {
		r.press.Press(at, b.Size(), r.bg.CornerRadius(), r.contentColor())
	}
}

func (b *IconButton) renderer() *iconButtonRenderer {
	r, _ := cache.Renderer(b.super()).(*iconButtonRenderer)
	return r
}

func (b *IconButton) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (b *IconButton) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

func (b *IconButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	bg := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(b.icon)
	icon.SetFillMode(canvas.ImageFillContain)
	press := internalWidget.NewPressFeedback()

	r := &iconButtonRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{bg, press.Ripple, icon}),
		bg:           bg,
		press:        press,
		icon:         icon,
		btn:          b,
	}
	r.Refresh()
	return r
}

type iconButtonRenderer struct {
	internalWidget.BaseRenderer
	bg    *canvas.Rectangle
	press *internalWidget.PressFeedback
	icon  *canvas.Image
	btn   *IconButton
	// fg is the icon's colour, which the pressed state is made of.
	fg bellui.ThemeColorName
}

// contentColor is the colour of the icon: OnPrimary on a filled button,
// OnSurfaceVariant on a standard one, and so on.
func (r *iconButtonRenderer) contentColor() color.Color {
	return r.btn.Theme().Color(r.fg, bellui.CurrentApp().Settings().ThemeVariant())
}

func (r *iconButtonRenderer) MinSize() geo.Size {
	s, _ := r.btn.buttonSize.dims(r.btn.Theme())
	return geo.NewSize(s, s)
}

func (r *iconButtonRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	r.press.Resize(size)
	_, iconSize := r.btn.buttonSize.dims(r.btn.Theme())
	r.icon.Resize(geo.NewSize(iconSize, iconSize))
	r.icon.Move(geo.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
}

func (r *iconButtonRenderer) Refresh() {
	th := r.btn.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	container, _ := r.btn.buttonSize.dims(th)
	r.bg.SetCornerRadius(container / 2)

	bgColorName, fgColorName, outlineColorName := r.colorNames()
	if r.btn.style == IconButtonStyleOutlined {
		r.bg.SetFillColor(color.Transparent)
		r.bg.SetStrokeWidth(1)
		r.bg.SetStrokeColor(th.Color(outlineColorName, v))
	} else {
		r.bg.SetStrokeWidth(0)
		r.bg.SetStrokeColor(nil)
	}

	var layer color.Color
	if r.btn.focused {
		layer = theme.StateLayerFocus(th.Color(fgColorName, v))
	} else if r.btn.hovered {
		layer = theme.StateLayerHover(th.Color(fgColorName, v))
	}
	if bgColorName != "" {
		bg := th.Color(bgColorName, v)
		if layer != nil {
			bg = blendColor(bg, layer)
		}
		r.bg.SetFillColor(bg)
	} else if layer != nil {
		r.bg.SetFillColor(layer)
	}

	if r.btn.Disabled() {
		fgColorName = theme.ColorNameDisabled
		r.bg.SetFillColor(color.Transparent)
		if r.btn.style == IconButtonStyleOutlined {
			r.bg.SetStrokeColor(th.Color(theme.ColorNameOutlineVariant, v))
		}
	}

	r.bg.Refresh()
	r.fg = fgColorName

	setColoredIcon(r.icon, r.btn.icon, fgColorName)

	r.Layout(r.btn.Size())
	canvas.Refresh(r.btn.super())
}

// colorNames are the button's background, icon and outline colours for its
// style and importance; the background is empty for an outlined button and
// the outline for every other style.
func (r *iconButtonRenderer) colorNames() (bg, fg, outline bellui.ThemeColorName) {
	col, on, container, onContainer, status := statusRoles(r.btn.importance)
	switch r.btn.style {
	case IconButtonStyleFilled:
		if status {
			return col, on, ""
		}
		return theme.ColorNamePrimary, theme.ColorNameForegroundOnPrimary, ""
	case IconButtonStyleFilledTonal:
		if status {
			return container, onContainer, ""
		}
		return theme.ColorNameSecondaryContainer, theme.ColorNameOnSecondaryContainer, ""
	case IconButtonStyleOutlined:
		if status {
			return "", col, col
		}
		return "", theme.ColorNameOnSurfaceVariant, theme.ColorNameOutlineVariant
	default: // Standard — visible background for contrast on light surfaces.
		if status {
			return theme.ColorNameButton, col, ""
		}
		return theme.ColorNameButton, theme.ColorNameOnSurfaceVariant, ""
	}
}
