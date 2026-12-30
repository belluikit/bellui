package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget     = (*radioItem)(nil)
	_ event.Hoverable = (*radioItem)(nil)
	_ event.Tappable  = (*radioItem)(nil)
	_ event.Focusable = (*radioItem)(nil)
)

func newRadioItem(label string, onTap func(*radioItem)) *radioItem {
	i := &radioItem{Label: label, onTap: onTap}
	i.ExtendBaseWidget(i)
	return i
}

// radioItem is a single radio item to be used by RadioGroup.
type radioItem struct {
	DisableableWidget
	pressTarget

	Label    string
	Selected bool

	focused bool
	hovered bool
	onTap   func(item *radioItem)
}

// AccessibleRole returns [core.RoleRadioButton].
func (i *radioItem) AccessibleRole() core.AccessibleRole { return core.RoleRadioButton }

// AccessibleLabel returns the item's text.
func (i *radioItem) AccessibleLabel() string { return i.Label }

// AccessibleState reports the selected, disabled and focused states.
func (i *radioItem) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if i.Selected {
		state |= core.StateChecked
	}
	if i.Disabled() {
		state |= core.StateDisabled
	}
	if i.focused {
		state |= core.StateFocused
	}
	return state
}

// AccessibleActions returns the "select" action.
func (i *radioItem) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this option"}}
}

// PerformAccessibleAction toggles the item like a tap would.
func (i *radioItem) PerformAccessibleAction(name string) {
	if name == core.ActionSelect && !i.Disabled() {
		i.toggle()
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (i *radioItem) CreateRenderer() core.WidgetRenderer {
	txt := canvas.Text{}
	txt.SetAlignment(bellui.TextAlignLeading)
	txt.SetTextSize(i.Theme().Size(theme.SizeNameText))
	r := &radioItemRenderer{item: i, label: &txt}
	ripple := widget.AttachPress(&i.pressTarget, i.pressShape)
	r.SetObjects([]core.CanvasObject{&r.focusIndicator, ripple, &r.icon, &r.over, &txt})
	r.update()
	return r
}

// FocusGained is called when this item gained the focus.
func (i *radioItem) FocusGained() {
	i.focused = true
	i.Refresh()
}

// FocusLost is called when this item lost the focus.
func (i *radioItem) FocusLost() {
	i.focused = false
	i.Refresh()
}

// HoverIn is called when a desktop pointer enters the widget.
func (i *radioItem) HoverIn(_ *event.HoverEvent) {
	if i.Disabled() {
		return
	}

	i.hovered = true
	i.Refresh()
}

// HoverMoved is called when a desktop pointer hovers over the widget.
func (i *radioItem) HoverMoved(_ *event.HoverEvent) {
}

// HoverOut is called when a desktop pointer exits the widget
func (i *radioItem) HoverOut() {
	widget.CancelPress(&i.pressTarget)
	if i.Disabled() {
		return
	}

	i.hovered = false
	i.Refresh()
}

// SetSelected sets whether this radio item is selected or not.
func (i *radioItem) SetSelected(selected bool) {
	if i.Disabled() || i.Selected == selected {
		return
	}

	i.Selected = selected
	i.Refresh()
}

// Tapped is called when a pointer tapped event is captured and triggers any change handler
func (i *radioItem) Tapped(ev *event.PointEvent) {
	widget.TapPress(&i.pressTarget, ev)
	if !i.focused {
		focusIfNotMobile(i.super())
	}
	i.toggle()
}

// TypedKey is called when this item receives a key event.
func (i *radioItem) TypedKey(_ *event.KeyEvent) {
}

// TypedRune is called when this item receives a char event.
func (i *radioItem) TypedRune(r rune) {
	if r == ' ' {
		widget.TapPress(&i.pressTarget, nil)
		i.toggle()
	}
}

// pressShape is the circle around the radio button, unless the item is
// disabled or does nothing on a tap (#1091).
func (i *radioItem) pressShape() (widget.PressShape, bool) {
	r, ok := cache.Renderer(i.super()).(*radioItemRenderer)
	if !ok || i.Disabled() || i.onTap == nil {
		return widget.PressShape{}, false
	}
	return controlPressShape(i.Theme(), &r.focusIndicator, i.Selected), true
}

func (i *radioItem) toggle() {
	if i.Disabled() || i.onTap == nil {
		return
	}

	i.onTap(i)
}

type radioItemRenderer struct {
	widget.BaseRenderer
	item *radioItem

	focusIndicator canvas.Circle
	icon, over     canvas.Image
	label          *canvas.Text
}

func (r *radioItemRenderer) Layout(size geo.Size) {
	th := r.item.Theme()
	innerPadding := th.Size(theme.SizeNameInnerPadding)
	borderSize := th.Size(theme.SizeNameInputBorder)
	iconInlineSize := th.Size(theme.SizeNameInlineIcon)

	focusIndicatorSize := geo.NewSquareSize(iconInlineSize + innerPadding)
	r.focusIndicator.Resize(focusIndicatorSize)
	r.focusIndicator.Move(geo.NewPos(borderSize, (size.Height-focusIndicatorSize.Height)/2))

	// The label is as wide as its text, beside the circle, within the width
	// left there. It took the whole item's width, which ran past the item:
	// unseen while the text reads from the left, but right-to-left it put
	// the text on the next item (#1392). As wide as the width left, a label
	// whose text runs right to left in a left-to-right layout, as in a
	// first-strong direction scope, was drawn at the far edge, away from its
	// circle (#1735).
	xOff := focusIndicatorSize.Width + th.Size(theme.SizeNamePadding)
	r.label.Resize(geo.NewSize(min(r.label.MinSize().Width, size.Width-xOff), size.Height))
	r.label.Move(geo.NewPos(xOff, 0))

	iconPos := geo.NewPos(innerPadding/2+borderSize, (size.Height-iconInlineSize)/2)
	iconSize := geo.NewSquareSize(iconInlineSize)
	r.icon.Resize(iconSize)
	r.icon.Move(iconPos)
	r.over.Resize(iconSize)
	r.over.Move(iconPos)

	// Under RTL reflect, as a Check does, so the circle sits on the right and
	// the label on its left (#1392).
	mirrorIfRTL([]core.CanvasObject{&r.focusIndicator, &r.icon, &r.over, r.label}, size.Width)
}

func (r *radioItemRenderer) MinSize() geo.Size {
	th := r.item.Theme()
	inPad := th.Size(theme.SizeNameInnerPadding) * 2

	return r.label.MinSize().
		AddWidthHeight(inPad+th.Size(theme.SizeNameInlineIcon)+th.Size(theme.SizeNamePadding), inPad)
}

func (r *radioItemRenderer) Refresh() {
	r.update()
	canvas.Refresh(r.item.super())
}

func (r *radioItemRenderer) update() {
	th := r.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.label.SetText(r.item.Label)
	r.label.SetTextSize(th.Size(theme.SizeNameText))
	if r.item.Disabled() {
		r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	} else {
		r.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
	}

	// MD3: an unselected radio is an empty ring; a selected one is a Primary
	// ring around a Primary dot (#494).
	out := theme.NewThemedResource(th.Icon(theme.IconNameRadioButton))
	out.ColorName = theme.ColorNameOnSurfaceVariant
	in := theme.NewThemedResource(th.Icon(theme.IconNameRadioButtonFill))
	in.ColorName = theme.ColorNamePrimary
	if r.item.Selected {
		out.ColorName = theme.ColorNamePrimary
	}
	if r.item.Disabled() {
		in.ColorName = theme.ColorNameDisabled
		out.ColorName = theme.ColorNameDisabled
	}
	r.icon.SetResource(in)
	if r.item.Selected {
		r.icon.Show()
	} else {
		r.icon.Hide()
	}
	r.icon.Refresh()
	r.over.SetResource(out)
	r.over.Refresh()

	if r.item.Disabled() {
		r.focusIndicator.SetFillColor(color.Transparent)
	} else if r.item.focused {
		r.focusIndicator.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNamePrimary, v)))
	} else if r.item.hovered {
		r.focusIndicator.SetFillColor(theme.StateLayerHover(th.Color(theme.ColorNameOnSurface, v)))
	} else {
		r.focusIndicator.SetFillColor(color.Transparent)
	}
}
