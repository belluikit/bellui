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
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ desktop.Cursorable = (*passwordRevealer)(nil)
	_ event.Tappable     = (*passwordRevealer)(nil)
	_ core.Widget        = (*passwordRevealer)(nil)
)

type passwordRevealer struct {
	BaseWidget
	pressTarget
	spaceKey

	icon  *canvas.Image
	entry *Entry
	// shown is true while the password shows because of this button, and not
	// because the app cleared Entry.Password.
	shown bool
}

func newPasswordRevealer(e *Entry) *passwordRevealer {
	th := e.Theme()
	pr := &passwordRevealer{
		icon:  canvas.NewImageFromResource(th.Icon(theme.IconNameVisibilityOff)),
		entry: e,
	}
	pr.ExtendBaseWidget(pr)
	return pr
}

func (r *passwordRevealer) CreateRenderer() core.WidgetRenderer {
	ripple := internalwidget.AttachPress(&r.pressTarget, r.pressShape)
	focus := canvas.NewRectangle(color.Transparent)
	focus.Hide()
	return &passwordRevealerRenderer{
		BaseRenderer: internalwidget.NewBaseRenderer([]core.CanvasObject{focus, ripple, r.icon}),
		button:       r,
		focus:        focus,
		icon:         r.icon,
		entry:        r.entry,
	}
}

func (r *passwordRevealer) Cursor() desktop.Cursor {
	return desktop.DefaultCursor
}

// AccessibleRole returns [core.RoleButton].
func (r *passwordRevealer) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns a localized "Show password" / "Hide password"
// depending on which action a press would perform.
func (r *passwordRevealer) AccessibleLabel() string {
	if r.entry.password {
		return lang.L("Show password")
	}
	return lang.L("Hide password")
}

// AccessibleState reports the disabled state of the owning entry.
func (r *passwordRevealer) AccessibleState() core.AccessibleState {
	if r.entry.Disabled() {
		return core.StateDisabled
	}
	return 0
}

// AccessibleActions returns the "press" action.
func (r *passwordRevealer) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Toggle password visibility"}}
}

// PerformAccessibleAction toggles password visibility like a tap would.
func (r *passwordRevealer) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		r.Tapped(nil)
	}
}

func (r *passwordRevealer) Tapped(ev *event.PointEvent) {
	if r.entry.Disabled() {
		return
	}
	r.toggle(ev)
	if c := bellui.CurrentApp().Driver().CanvasForObject(r); c != nil {
		c.Focus(r.entry.super().(event.Focusable))
	}
}

// toggle shows or hides the password. ev is nil for a press that is not a tap.
func (r *passwordRevealer) toggle(ev *event.PointEvent) {
	internalwidget.TapPress(&r.pressTarget, ev)

	r.entry.setFieldsAndRefresh(func() {
		r.entry.password = !r.entry.password
	})
	r.setShown(!r.entry.password)
}

// FocusGained shows the focus layer.
func (r *passwordRevealer) FocusGained() {
	r.focused = true
	r.Refresh()
}

// FocusLost hides the focus layer, and the password too unless the focus goes to the
// field.
func (r *passwordRevealer) FocusLost() {
	r.focused = false
	if !focusIsOn(r, r.entry.super()) {
		r.entry.setFieldsAndRefresh(r.entry.hidePassword)
	}
	r.Refresh()
}

// TypedKey shows or hides the password on Space. The button keeps the focus.
func (r *passwordRevealer) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace && !r.entry.Disabled() {
		r.toggle(nil)
	}
}

// focusIsOn reports whether to has the focus on the canvas that from is on. In a
// FocusLost it tells where the focus goes.
func focusIsOn(from, to core.CanvasObject) bool {
	c := bellui.CurrentApp().Driver().CanvasForObject(from)
	if c == nil {
		return false
	}
	o, ok := c.Focused().(core.CanvasObject)
	return ok && o == to
}

// RetainsFocus keeps a press on the button from unfocusing the field, which
// would hide the password just before the press shows it again (#1952).
func (r *passwordRevealer) RetainsFocus() bool { return true }

func (r *passwordRevealer) setShown(shown bool) {
	r.shown = shown
	if field := r.entry.super(); shown {
		internalwidget.SetRevealed(field, func() { r.entry.setFieldsAndRefresh(r.entry.hidePassword) })
	} else {
		internalwidget.ClearRevealed(field)
	}
}

// hidePassword hides the password again if the button showed it. The caller
// refreshes.
func (e *Entry) hidePassword() {
	if r, ok := e.actionItem.(*passwordRevealer); ok && r.shown {
		e.password = true
		r.setShown(false)
	}
}

// HoverIn does nothing: the button is Hoverable for HoverOut.
func (r *passwordRevealer) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (r *passwordRevealer) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the button: it gets no MouseUp
// for a release elsewhere.
func (r *passwordRevealer) HoverOut() {
	internalwidget.CancelPress(&r.pressTarget)
}

// pressShape is a circle around the eye icon, in its colour, as for an icon
// button (#1091).
func (r *passwordRevealer) pressShape() (internalwidget.PressShape, bool) {
	if r.entry.Disabled() {
		return internalwidget.PressShape{}, false
	}
	size := r.Size()
	d := geo.Min(size.Width, size.Height)
	th := r.entry.Theme()
	return internalwidget.PressShape{
		Pos:          geo.NewPos((size.Width-d)/2, (size.Height-d)/2),
		Size:         geo.NewSquareSize(d),
		CornerRadius: d / 2,
		Content:      th.Color(theme.ColorNameOnSurfaceVariant, bellui.CurrentApp().Settings().ThemeVariant()),
		FromCenter:   true,
	}, true
}

var _ core.WidgetRenderer = (*passwordRevealerRenderer)(nil)

type passwordRevealerRenderer struct {
	internalwidget.BaseRenderer
	button *passwordRevealer
	entry  *Entry
	icon   *canvas.Image
	focus  *canvas.Rectangle
}

func (r *passwordRevealerRenderer) Layout(size geo.Size) {
	iconSize := r.entry.Theme().Size(theme.SizeNameInlineIcon)
	r.icon.Resize(geo.NewSquareSize(iconSize))
	r.icon.Move(geo.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))

	d := geo.Min(size.Width, size.Height)
	r.focus.Resize(geo.NewSquareSize(d))
	r.focus.Move(geo.NewPos((size.Width-d)/2, (size.Height-d)/2))
	r.focus.SetCornerRadius(d / 2)
}

func (r *passwordRevealerRenderer) MinSize() geo.Size {
	iconSize := r.entry.Theme().Size(theme.SizeNameInlineIcon)
	return geo.NewSquareSize(iconSize + r.entry.Theme().Size(theme.SizeNameInnerPadding)*2)
}

func (r *passwordRevealerRenderer) Refresh() {
	th := r.entry.Theme()
	if !r.entry.password {
		r.icon.SetResource(th.Icon(theme.IconNameVisibility))
	} else {
		r.icon.SetResource(th.Icon(theme.IconNameVisibilityOff))
	}

	if r.entry.Disabled() {
		r.icon.SetResource(theme.NewDisabledResource(r.icon.Resource()))
	}
	r.icon.Refresh()

	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.focus.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNameOnSurfaceVariant, v)))
	internalwidget.ShowIf(r.focus, r.button.focused && !r.entry.Disabled())
}
