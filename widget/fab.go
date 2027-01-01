package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// FABStyle determines the color scheme of a FAB.
type FABStyle int

const (
	FABStylePrimary   FABStyle = iota // PrimaryContainer bg (default)
	FABStyleSurface                   // SurfaceContainerHigh bg
	FABStyleSecondary                 // SecondaryContainer bg
	FABStyleTertiary                  // TertiaryContainer bg
)

const (
	fabExtendedPadLeading  float32 = 16 // MD3 extended FAB leading padding
	fabExtendedIconTextGap float32 = 8  // gap between icon and label
	fabExtendedPadTrailing float32 = 20 // MD3 extended FAB trailing padding
)

var (
	_ event.Tappable          = (*FAB)(nil)
	_ event.Hoverable         = (*FAB)(nil)
	_ event.Activatable       = (*FAB)(nil)
	_ core.Accessible         = (*FAB)(nil)
	_ core.AccessibleActioner = (*FAB)(nil)
)

// AccessibleRole returns [core.RoleButton].
func (f *FAB) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the FAB text (empty for icon-only FABs).
func (f *FAB) AccessibleLabel() string { return f.text }

// AccessibleActions returns the "press" action.
func (f *FAB) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
}

// PerformAccessibleAction invokes the FAB's tap handler.
func (f *FAB) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		f.activate(nil)
	}
}

// FAB is a Material Design 3 Floating Action Button.
// With a text it is an Extended FAB (icon + label), without one a standard FAB (icon only).
//
// Tab reaches it and Space presses it, unless a press would do nothing.
type FAB struct {
	DisableableWidget
	pressTarget
	spaceKey
	icon  bellui.Resource
	text  string // empty = regular FAB, non-empty = Extended FAB
	style FABStyle

	onTapped        func()
	tappedListeners listen.List[func()]

	hovered bool
}

// NewFAB creates a standard (icon-only) FAB.
func NewFAB(icon bellui.Resource, tapped func()) *FAB {
	f := &FAB{icon: icon, onTapped: tapped}
	f.ExtendBaseWidget(f)
	return f
}

// NewExtendedFAB creates an extended FAB with icon and label.
func NewExtendedFAB(text string, icon bellui.Resource, tapped func()) *FAB {
	f := &FAB{text: text, icon: icon, onTapped: tapped}
	f.ExtendBaseWidget(f)
	return f
}

// Icon is the icon of the FAB, or nil if there is none.
//
// Since: 2.0
func (f *FAB) Icon() bellui.Resource {
	own.Check()
	return f.icon
}

// SetIcon sets the icon, or none with nil.
//
// Since: 2.0
func (f *FAB) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(f.icon, icon) {
		return
	}
	f.icon = icon
	f.stateChanged(tree.Paint)
}

// Text is the label of an extended FAB, or empty for a standard one.
//
// Since: 2.0
func (f *FAB) Text() string {
	own.Check()
	return f.text
}

// SetText sets the label. With one, the FAB is an extended FAB. Without, it is a
// standard one that shows only the icon.
//
// Since: 2.0
func (f *FAB) SetText(text string) {
	own.Check()
	if f.text == text {
		return
	}
	f.text = text
	f.stateChanged(tree.Layout)
}

// Style is the color scheme of the FAB.
//
// Since: 2.0
func (f *FAB) Style() FABStyle {
	own.Check()
	return f.style
}

// SetStyle sets the color scheme.
//
// Since: 2.0
func (f *FAB) SetStyle(style FABStyle) {
	own.Check()
	if f.style == style {
		return
	}
	f.style = style
	f.stateChanged(tree.Paint)
}

// OnTapped is the handler [FAB.SetOnTapped] set, or nil.
//
// Since: 2.0
func (f *FAB) OnTapped() func() {
	own.Check()
	return f.onTapped
}

// SetOnTapped sets the one function to call when the FAB is tapped, in place of
// the one it had. It belongs to whoever makes the widget; other code uses
// [FAB.AddTappedListener].
//
// Since: 2.0
func (f *FAB) SetOnTapped(tapped func()) {
	own.Check()
	f.onTapped = tapped
}

// AddTappedListener adds a function to call when the FAB is tapped, after the
// handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (f *FAB) AddTappedListener(tapped func()) (remove func()) {
	own.Check()
	return f.tappedListeners.Add(tapped)
}

// fireTapped tells the handler and then the listeners.
func (f *FAB) fireTapped() {
	if f := f.onTapped; f != nil {
		f()
	}
	f.tappedListeners.Each(func(tapped func()) { tapped() })
}

// hears reports whether a tap does anything.
func (f *FAB) hears() bool {
	return f.onTapped != nil || !f.tappedListeners.Empty()
}

// Tapped is called when the FAB is tapped, and calls the handler and the listeners.
func (f *FAB) Tapped(ev *event.PointEvent) {
	if !f.NotFocusable() {
		dropFocus(f.super())
	}
	f.activate(ev)
}

// activate shows a press and calls the handler and the listeners, unless the FAB is
// disabled. ev is nil for a press that is not a pointer's.
func (f *FAB) activate(ev *event.PointEvent) {
	if f.Disabled() || !f.hears() {
		return
	}
	internalWidget.TapPress(&f.pressTarget, ev)
	f.fireTapped()
}

// FocusGained is called when the FAB gains the keyboard focus.
//
// Since: 2.0
func (f *FAB) FocusGained() {
	f.focused = true
	f.Refresh()
}

// FocusLost is called when the FAB loses the keyboard focus.
//
// Since: 2.0
func (f *FAB) FocusLost() {
	f.focused = false
	f.Refresh()
}

// TypedKey presses the FAB on Space. It keeps the focus, so Space can press it
// again.
//
// Since: 2.0
func (f *FAB) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		f.activate(nil)
	}
}

// NotFocusable reports whether the FAB takes no keyboard focus, as one without a
// handler or listener.
//
// Since: 2.0
func (f *FAB) NotFocusable() bool { return !f.hears() }

func (f *FAB) HoverIn(*event.HoverEvent)    { f.hovered = true; f.Refresh() }
func (f *FAB) HoverMoved(*event.HoverEvent) {}

func (f *FAB) HoverOut() {
	internalWidget.CancelPress(&f.pressTarget)
	f.hovered = false
	f.Refresh()
}

// pressShape is the whole FAB, in its icon's colour (#1091).
func (f *FAB) pressShape() (internalWidget.PressShape, bool) {
	if f.Disabled() || !f.hears() {
		return internalWidget.PressShape{}, false
	}
	th := f.Theme()
	return internalWidget.PressShape{
		Size:         f.Size(),
		CornerRadius: th.Size(theme.SizeNameShapeLarge),
		Content:      th.Color(f.contentColorName(), bellui.CurrentApp().Settings().ThemeVariant()),
	}, true
}

// contentColorName is the colour of the FAB's icon and label for its style.
func (f *FAB) contentColorName() bellui.ThemeColorName {
	switch f.style {
	case FABStyleSurface:
		return theme.ColorNamePrimary
	case FABStyleSecondary:
		return theme.ColorNameOnSecondaryContainer
	case FABStyleTertiary:
		return theme.ColorNameOnTertiaryContainer
	default:
		return theme.ColorNameOnPrimaryContainer
	}
}

func (f *FAB) MinSize() geo.Size {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (f *FAB) HeightForWidth(width float32) float32 {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.HeightForWidth(width)
}

func (f *FAB) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	bg := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(f.icon)
	icon.SetFillMode(canvas.ImageFillContain)

	ripple := internalWidget.AttachPress(&f.pressTarget, f.pressShape)
	objects := []core.CanvasObject{bg, ripple, icon}
	var label *canvas.Text
	if f.text != "" {
		th := f.Theme()
		v := bellui.CurrentApp().Settings().ThemeVariant()
		label = canvas.NewText(f.text, th.Color(theme.ColorNameOnPrimaryContainer, v))
		style := label.TextStyle()
		style.Bold = true
		label.SetTextStyle(style)
		objects = append(objects, label)
	}

	r := &fabRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(objects),
		bg:           bg,
		ripple:       ripple,
		icon:         icon,
		label:        label,
		fab:          f,
	}
	r.Refresh()
	return r
}

type fabRenderer struct {
	internalWidget.BaseRenderer
	bg     *canvas.Rectangle
	ripple *canvas.Ripple
	icon   *canvas.Image
	label  *canvas.Text
	fab    *FAB
}

func (r *fabRenderer) MinSize() geo.Size {
	th := r.fab.Theme()
	fabSize := th.Size(theme.SizeNameFABSize)
	iconSize := th.Size(theme.SizeNameIconSize)
	if r.fab.text != "" {
		// Extended FAB: icon + padding + text + padding
		labelSize := th.Size(theme.SizeNameLabelLarge)
		textWidth := measureText(r.fab, r.fab.text, labelSize, bellui.TextStyle{Bold: true}).Width
		return geo.NewSize(fabExtendedPadLeading+iconSize+fabExtendedIconTextGap+textWidth+fabExtendedPadTrailing, fabSize)
	}
	return geo.NewSize(fabSize, fabSize) // Standard FAB
}

func (r *fabRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	th := r.fab.Theme()
	iconSize := th.Size(theme.SizeNameIconSize)

	if r.fab.text != "" {
		// Extended: icon leading, label after it
		r.icon.Resize(geo.NewSize(iconSize, iconSize))
		r.icon.Move(geo.NewPos(fabExtendedPadLeading, (size.Height-iconSize)/2))
		if r.label != nil {
			labelSize := r.label.MinSize()
			r.label.Move(geo.NewPos(fabExtendedPadLeading+iconSize+fabExtendedIconTextGap, (size.Height-labelSize.Height)/2))
			r.label.Resize(labelSize) // tight box so the RTL reflection lands correctly
		}
		// Under RTL the icon leads from the right and the label follows to its
		// left; the full-width bg maps onto itself (#945). The press ripple is
		// left out: a press places it.
		mirrored := []core.CanvasObject{r.bg, r.icon}
		if r.label != nil {
			mirrored = append(mirrored, r.label)
		}
		mirrorIfRTL(mirrored, size.Width)
	} else {
		// Standard: centered icon
		r.icon.Resize(geo.NewSize(iconSize, iconSize))
		r.icon.Move(geo.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
	}
}

func (r *fabRenderer) Refresh() {
	th := r.fab.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	var bgColor, fgColor bellui.ThemeColorName
	switch r.fab.style {
	case FABStyleSurface:
		bgColor, fgColor = theme.ColorNameSurfaceContainerHigh, theme.ColorNamePrimary
	case FABStyleSecondary:
		bgColor, fgColor = theme.ColorNameSecondaryContainer, theme.ColorNameOnSecondaryContainer
	case FABStyleTertiary:
		bgColor, fgColor = theme.ColorNameTertiaryContainer, theme.ColorNameOnTertiaryContainer
	default:
		bgColor, fgColor = theme.ColorNamePrimaryContainer, theme.ColorNameOnPrimaryContainer
	}

	disabled := r.fab.Disabled()
	if disabled {
		// MD3's disabled look, as Button draws it: no hover state layer.
		bgColor, fgColor = theme.ColorNameDisabledButton, theme.ColorNameDisabled
	}

	bg := th.Color(bgColor, v)
	if r.fab.focused && !disabled {
		bg = blendColor(bg, theme.StateLayerFocus(th.Color(fgColor, v)))
	} else if r.fab.hovered && !disabled {
		bg = blendColor(bg, theme.StateLayerHover(th.Color(fgColor, v)))
	}

	r.bg.SetCornerRadius(th.Size(theme.SizeNameShapeLarge))

	r.bg.SetFillColor(bg)
	r.bg.Refresh()

	setColoredIcon(r.icon, r.fab.icon, fgColor)

	if r.fab.text != "" && r.label == nil {
		// Text was set after creation; create the label now.
		r.label = canvas.NewText(r.fab.text, th.Color(fgColor, v))
		style := r.label.TextStyle()
		style.Bold = true
		r.label.SetTextStyle(style)
		r.SetObjects(append(r.Objects(), r.label))
	} else if r.fab.text == "" && r.label != nil {
		// Text was cleared; remove the label, keeping the press ripple (#1225).
		r.label = nil
		r.SetObjects([]core.CanvasObject{r.bg, r.ripple, r.icon})
	}
	if r.label != nil {
		r.label.SetText(r.fab.text)
		r.label.SetColor(th.Color(fgColor, v))
		r.label.SetTextSize(th.Size(theme.SizeNameLabelLarge))
		r.label.Refresh()
	}

	r.Layout(r.fab.Size())
	canvas.Refresh(r.fab.super())
}
