package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget        = (*entryActionButton)(nil)
	_ core.Disableable   = (*entryActionButton)(nil)
	_ event.Tappable     = (*entryActionButton)(nil)
	_ event.Focusable    = (*entryActionButton)(nil)
	_ event.Hoverable    = (*entryActionButton)(nil)
	_ desktop.Cursorable = (*entryActionButton)(nil)
)

// entryActionButton is the trailing button of a field: the calendar of a
// DateEntry or DateTimeEntry, the drop-down of a SelectEntry, the clear button
// of a SearchField. It is an icon with no container, and its hover, focus and
// press layers are a circle around the icon, as Material 3 draws a text
// field's trailing icon and as the password eye is drawn. A Button filled its
// whole height and covered the filled field's underline (#2024).
//
// It does what the Button it replaces did: Space activates it, it can take the
// keyboard focus, a tap takes the focus from the field, and a screen reader
// names it by its accessibility label.
type entryActionButton struct {
	DisableableWidget
	pressTarget

	icon     bellui.Resource
	onTapped func()

	hovered, focused bool
}

func newEntryActionButton(icon bellui.Resource, label string, tapped func()) *entryActionButton {
	b := &entryActionButton{icon: icon, onTapped: tapped}
	b.ExtendBaseWidget(b)
	b.SetAccessibilityLabel(label)
	return b
}

func (b *entryActionButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	layer := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(nil)
	icon.SetFillMode(canvas.ImageFillContain)
	ripple := internalwidget.AttachPress(&b.pressTarget, b.pressShape)
	r := &entryActionButtonRenderer{
		BaseRenderer: internalwidget.NewBaseRenderer([]core.CanvasObject{layer, ripple, icon}),
		layer:        layer,
		icon:         icon,
		button:       b,
	}
	r.Refresh()
	return r
}

// AccessibleRole returns [core.RoleButton].
func (b *entryActionButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel is empty: the button is an icon, named by the label its
// field sets (#1956).
func (b *entryActionButton) AccessibleLabel() string { return "" }

// AccessibleActions returns the "press" action.
func (b *entryActionButton) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
}

// PerformAccessibleAction presses the button like a tap would.
func (b *entryActionButton) PerformAccessibleAction(name string) {
	if name == core.ActionPress && !b.Disabled() && b.onTapped != nil {
		b.onTapped()
	}
}

// Cursor returns the default cursor, as a Button has.
func (b *entryActionButton) Cursor() desktop.Cursor { return desktop.DefaultCursor }

// FocusGained shows the focus layer.
func (b *entryActionButton) FocusGained() {
	b.focused = true
	b.Refresh()
}

// FocusLost hides the focus layer.
func (b *entryActionButton) FocusLost() {
	b.focused = false
	b.Refresh()
}

// HoverIn shows the hover layer.
func (b *entryActionButton) HoverIn(*event.HoverEvent) {
	b.hovered = true
	b.Refresh()
}

// HoverMoved does nothing.
func (b *entryActionButton) HoverMoved(*event.HoverEvent) {}

// HoverOut hides the hover layer and ends a press the pointer took with it:
// the button gets no MouseUp for a release elsewhere.
func (b *entryActionButton) HoverOut() {
	b.hovered = false
	internalwidget.CancelPress(&b.pressTarget)
	b.Refresh()
}

// Tapped takes the focus from the field, as a Button's tap does, and runs the
// button's action unless it is disabled.
func (b *entryActionButton) Tapped(ev *event.PointEvent) {
	if c := bellui.CurrentApp().Driver().CanvasForObject(b.super()); c != nil {
		c.Focus(nil)
	}
	if b.Disabled() {
		return
	}
	internalwidget.TapPress(&b.pressTarget, ev)
	if b.onTapped != nil {
		b.onTapped()
	}
}

// TypedRune does nothing.
func (b *entryActionButton) TypedRune(rune) {}

// TypedKey presses the button on Space.
func (b *entryActionButton) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		b.Tapped(nil)
	}
}

// ActivatedByKey reports that Space activates the button, as for a Button.
func (b *entryActionButton) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

// SetIcon changes the icon.
func (b *entryActionButton) SetIcon(icon bellui.Resource) {
	b.icon = icon
	b.Refresh()
}

// circle is the state layers' circle around the icon for a button of size:
// as wide as its smaller side, centred in it.
func circleIn(size geo.Size) (geo.Position, geo.Size) {
	d := geo.Min(size.Width, size.Height)
	return geo.NewPos((size.Width-d)/2, (size.Height-d)/2), geo.NewSquareSize(d)
}

// contentColor is the icon's colour, which the state layers are made of.
func (b *entryActionButton) contentColor() color.Color {
	return b.Theme().Color(theme.ColorNameOnSurfaceVariant, bellui.CurrentApp().Settings().ThemeVariant())
}

// pressShape is the circle around the icon (#1091), and no press while the
// button is disabled.
func (b *entryActionButton) pressShape() (internalwidget.PressShape, bool) {
	if b.Disabled() {
		return internalwidget.PressShape{}, false
	}
	pos, size := circleIn(b.Size())
	return internalwidget.PressShape{
		Pos:          pos,
		Size:         size,
		CornerRadius: size.Width / 2,
		Content:      b.contentColor(),
		FromCenter:   true,
	}, true
}

type entryActionButtonRenderer struct {
	internalwidget.BaseRenderer
	layer  *canvas.Rectangle // the hover and focus layer
	icon   *canvas.Image
	button *entryActionButton
}

func (r *entryActionButtonRenderer) Layout(size geo.Size) {
	pos, circle := circleIn(size)
	r.layer.Move(pos)
	r.layer.Resize(circle)
	r.layer.SetCornerRadius(circle.Width / 2)
	iconSize := r.button.Theme().Size(theme.SizeNameInlineIcon)
	r.icon.Resize(geo.NewSquareSize(iconSize))
	r.icon.Move(geo.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
}

// MinSize is the icon with the inner padding around it, as the password eye.
func (r *entryActionButtonRenderer) MinSize() geo.Size {
	th := r.button.Theme()
	return geo.NewSquareSize(th.Size(theme.SizeNameInlineIcon) + th.Size(theme.SizeNameInnerPadding)*2)
}

func (r *entryActionButtonRenderer) Refresh() {
	b := r.button
	r.layer.SetFillColor(color.Transparent)
	if !b.Disabled() {
		switch {
		case b.focused:
			r.layer.SetFillColor(theme.StateLayerFocus(b.contentColor()))
		case b.hovered:
			r.layer.SetFillColor(theme.StateLayerHover(b.contentColor()))
		}
	}
	r.layer.Refresh()

	r.icon.SetResource(nil)
	if b.icon != nil {
		name := theme.ColorNameOnSurfaceVariant
		if b.Disabled() {
			name = theme.ColorNameDisabled
		}
		r.icon.SetResource(theme.NewColoredResource(b.icon, name))
	}
	r.icon.Refresh()
	r.Layout(b.Size())
	canvas.Refresh(b.super())
}
