package widget

import (
	"image/color"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/svg"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget     = (*menuItem)(nil)
	_ event.Hoverable = (*menuItem)(nil)
	_ event.Tappable  = (*menuItem)(nil)
)

// menuItem is a widget for displaying a bellui.menuItem.
type menuItem struct {
	widget.Base
	pressTarget
	Item *bellui.MenuItem

	alignment     bellui.TextAlign
	child, parent *Menu
}

// newMenuItem creates a new menuItem.
func newMenuItem(item *bellui.MenuItem, parent *Menu) *menuItem {
	i := &menuItem{Item: item, parent: parent}
	i.alignment = parent.alignment
	i.ExtendBaseWidget(i)
	return i
}

// AccessibleRole returns [core.RoleMenuItem].
func (i *menuItem) AccessibleRole() core.AccessibleRole { return core.RoleMenuItem }

// AccessibleLabel returns the menu item's text.
func (i *menuItem) AccessibleLabel() string { return i.Item.Label }

// AccessibleState reports the disabled and checked states.
func (i *menuItem) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if i.Item.Disabled {
		state |= core.StateDisabled
	}
	if i.Item.Checked {
		state |= core.StateChecked
	}
	return state
}

// AccessibleActions returns the "press" action.
func (i *menuItem) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the menu item"}}
}

// PerformAccessibleAction triggers the item's action; items with a submenu
// open it instead, mirroring Tapped.
func (i *menuItem) PerformAccessibleAction(name string) {
	if name != core.ActionPress || i.Item.Disabled {
		return
	}
	if i.Item.Action == nil || i.Item.ChildMenu != nil {
		i.activate()
		return
	}
	i.trigger()
}

func (i *menuItem) Child() *Menu {
	if i.Item.ChildMenu != nil && i.child == nil {
		child := NewMenu(i.Item.ChildMenu)
		child.Hide()
		child.dismissHook = i.parent.Dismiss
		i.child = child
	}
	return i.child
}

// CreateRenderer returns a new renderer for the menu item.
func (i *menuItem) CreateRenderer() core.WidgetRenderer {
	th := i.parent.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	background.Hide()
	text := canvas.NewText(i.Item.Label, th.Color(theme.ColorNameForeground, v))
	text.SetAlignment(i.alignment)
	ripple := widget.AttachPress(&i.pressTarget, i.pressShape)
	objects := []core.CanvasObject{background, ripple, text}
	var expandIcon *canvas.Image
	if i.Item.ChildMenu != nil {
		expandIcon = canvas.NewImageFromResource(th.Icon(theme.IconNameMenuExpand))
		objects = append(objects, expandIcon)
	}
	checkIcon := canvas.NewImageFromResource(th.Icon(theme.IconNameConfirm))
	if !i.Item.Checked {
		checkIcon.Hide()
	}
	var icon *canvas.Image
	if i.Item.Icon != nil {
		icon = canvas.NewImageFromResource(i.Item.Icon)
		objects = append(objects, icon)
	}
	var shortcutTexts []*canvas.Text
	if s, ok := i.Item.Shortcut.(bellui.KeyboardShortcut); ok {
		shortcutTexts = textsForShortcut(s, th)
		for _, t := range shortcutTexts {
			objects = append(objects, t)
		}
	}

	objects = append(objects, checkIcon)
	r := &menuItemRenderer{
		BaseRenderer:  widget.NewBaseRenderer(objects),
		i:             i,
		expandIcon:    expandIcon,
		checkIcon:     checkIcon,
		icon:          icon,
		shortcutTexts: shortcutTexts,
		text:          text,
		background:    background,
	}
	r.updateVisuals()
	return r
}

// HoverIn activates the item which shows the submenu if the item has one.
// The submenu of any sibling of the item will be hidden.
func (i *menuItem) HoverIn(*event.HoverEvent) {
	i.activate()
}

// HoverMoved does nothing.
func (i *menuItem) HoverMoved(*event.HoverEvent) {
}

// HoverOut deactivates the item unless it has an open submenu.
func (i *menuItem) HoverOut() {
	widget.CancelPress(&i.pressTarget)
	if !i.isSubmenuOpen() {
		i.deactivate()
	}
}

// Tapped performs the action of the item and dismisses the menu.
// It does nothing if the item doesn’t have an action.
func (i *menuItem) Tapped(ev *event.PointEvent) {
	if i.Item.Disabled {
		return
	}
	widget.TapPress(&i.pressTarget, ev)
	if i.Item.Action == nil {
		if bellui.CurrentDevice().IsMobile() {
			i.activate()
		}

		return
	} else if i.Item.ChildMenu != nil {
		if bellui.CurrentDevice().IsMobile() {
			i.activate()
		}

		return
	}

	i.trigger()
}

// pressShape is the whole item, unless it is disabled.
func (i *menuItem) pressShape() (widget.PressShape, bool) {
	if i.Item.Disabled {
		return widget.PressShape{}, false
	}
	return rowPressShape(i.parent.Theme(), i.Size()), true
}

func (i *menuItem) activate() {
	if i.Item.Disabled {
		return
	}
	if i.Child() != nil {
		i.Child().Show()
	}
	if i.parent.keyed {
		// A tap or a pointer now has it: a touch device stops drawing it.
		i.parent.keyed = false
		defer i.Refresh()
	}
	i.parent.activateItem(i)
}

func (i *menuItem) activateLastSubmenu() bool {
	if i.Child() == nil {
		return false
	}
	if i.isSubmenuOpen() {
		return i.Child().ActivateLastSubmenu()
	}
	i.Child().Show()
	i.Child().ActivateNext()
	return true
}

func (i *menuItem) deactivate() {
	if i.Child() != nil {
		i.Child().Hide()
	}
	i.parent.DeactivateChild()
}

func (i *menuItem) deactivateLastSubmenu() bool {
	if !i.isSubmenuOpen() {
		return false
	}
	if !i.Child().DeactivateLastSubmenu() {
		i.Child().DeactivateChild()
		i.Child().Hide()
	}
	return true
}

func (i *menuItem) isActive() bool {
	return i.parent.activeItem == i
}

func (i *menuItem) isSubmenuOpen() bool {
	return i.Child() != nil && i.Child().Visible()
}

func (i *menuItem) trigger() {
	i.parent.Dismiss()
	if i.Item.Action != nil {
		i.Item.Action()
	}
}

func (i *menuItem) triggerLast() {
	if i.isSubmenuOpen() {
		i.Child().TriggerLast()
		return
	}
	// Keyboard activation (Enter) reaches the item through the menu's own key
	// routing, not the driver's tap dispatch, so emit the central activation
	// signal here to match the pointer path (menuItem.Tapped is covered by the
	// driver) (pre-rebrand tracker #834, pre-rebrand tracker #700).
	core.NotifyActivation(i, true)
	i.trigger()
}

type menuItemRenderer struct {
	widget.BaseRenderer
	i                *menuItem
	background       *canvas.Rectangle
	checkIcon        *canvas.Image
	expandIcon       *canvas.Image
	icon             *canvas.Image
	lastThemePadding float32
	laidOutRTL       bool // the direction Layout last placed the parts in
	minSize          geo.Size
	shortcutTexts    []*canvas.Text
	text             *canvas.Text
}

func (r *menuItemRenderer) Layout(size geo.Size) {
	th := r.i.parent.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)
	inlineIcon := th.Size(theme.SizeNameInlineIcon)

	// Positions are worked out from the left edge, as in a left-to-right
	// layout; place mirrors them under a right-to-left one, so the check, the
	// icon and the label start at the right and the shortcut and the submenu
	// arrow sit on the left (#769). It mirrors hidden parts too: the check
	// mark is shown by a Refresh, which does not lay the item out again. The
	// item's own direction is read, not the ambient one: a pop-up lays its
	// items out when shown, outside a layout walk, where only the global
	// direction would be seen.
	rtl := isRTLAt(r.i)
	r.laidOutRTL = rtl
	place := func(o core.CanvasObject, x, y float32) {
		if rtl {
			x = size.Width - x - o.Size().Width
		}
		o.Move(geo.NewPos(x, y))
	}

	leftOffset := innerPad + r.checkSpace()
	rightOffset := size.Width
	iconSize := geo.NewSquareSize(inlineIcon)
	iconTopOffset := (size.Height - inlineIcon) / 2

	if r.expandIcon != nil {
		rightOffset -= inlineIcon
		r.expandIcon.Resize(iconSize)
		place(r.expandIcon, rightOffset, iconTopOffset)
	}

	rightOffset -= innerPad
	textHeight := r.text.MinSize().Height
	// The shortcut moves as one block, keeping its modifiers before its key
	// in either direction.
	shortcutEnd := rightOffset
	for i := len(r.shortcutTexts) - 1; i >= 0; i-- {
		rightOffset -= r.shortcutTexts[i].MinSize().Width
	}
	shortcutStart := rightOffset
	if rtl {
		shortcutStart = size.Width - shortcutEnd
	}
	for _, text := range r.shortcutTexts {
		text.Resize(text.MinSize())
		text.Move(geo.NewPos(shortcutStart, innerPad+(textHeight-text.Size().Height)))
		shortcutStart += text.Size().Width
	}
	if len(r.shortcutTexts) > 0 {
		rightOffset -= innerPad
	}

	r.checkIcon.Resize(iconSize)
	place(r.checkIcon, innerPad, iconTopOffset)

	if r.icon != nil {
		r.icon.Resize(iconSize)
		place(r.icon, leftOffset, iconTopOffset)
		leftOffset += inlineIcon
		leftOffset += innerPad
	}

	r.text.Resize(geo.NewSize(rightOffset-leftOffset, textHeight))
	place(r.text, leftOffset, innerPad)

	r.background.Resize(size)
}

func (r *menuItemRenderer) MinSize() geo.Size {
	if r.minSizeUnchanged() {
		return r.minSize
	}

	th := r.i.parent.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)
	inlineIcon := th.Size(theme.SizeNameInlineIcon)
	innerPad2 := innerPad * 2

	minSize := r.text.MinSize().AddWidthHeight(innerPad2+r.checkSpace(), innerPad2)
	if r.expandIcon != nil {
		minSize = minSize.AddWidthHeight(inlineIcon, 0)
	}
	if r.icon != nil {
		minSize = minSize.AddWidthHeight(inlineIcon+innerPad, 0)
	}
	if r.shortcutTexts != nil {
		var textWidth float32
		for _, text := range r.shortcutTexts {
			textWidth += text.MinSize().Width
		}
		minSize = minSize.AddWidthHeight(textWidth+innerPad, 0)
	}
	r.minSize = minSize
	return r.minSize
}

func (r *menuItemRenderer) updateVisuals() {
	th := r.i.parent.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.background.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	if bellui.CurrentDevice().IsMobile() && !r.i.parent.keyed {
		r.background.Hide()
	} else if r.i.isActive() {
		r.background.SetFillColor(theme.StateLayerFocus(th.Color(theme.ColorNameOnSurface, v)))
		r.background.Show()
	} else {
		r.background.Hide()
	}
	r.background.Refresh()
	r.text.SetAlignment(r.i.alignment)
	r.refreshText(r.text, false)
	for _, text := range r.shortcutTexts {
		r.refreshText(text, true)
	}

	if r.i.Item.Checked {
		r.checkIcon.Show()
	} else {
		r.checkIcon.Hide()
	}
	r.updateIcon(r.checkIcon, th.Icon(theme.IconNameConfirm))
	r.updateIcon(r.expandIcon, th.Icon(theme.IconNameMenuExpand))
	r.updateIcon(r.icon, r.i.Item.Icon)
}

func (r *menuItemRenderer) Refresh() {
	r.updateVisuals()
	// A pop-up's items are laid out when it is made, before it is on a
	// canvas, so their direction may only be known once it is shown; and a
	// direction can change at run time. Neither resizes the item (#769).
	if size := r.i.Size(); !size.IsZero() && isRTLAt(r.i) != r.laidOutRTL {
		r.Layout(size)
	}
	canvas.Refresh(r.i)
}

func (r *menuItemRenderer) checkSpace() float32 {
	if r.i.parent.containsCheck {
		return theme.IconInlineSize() + theme.InnerPadding()
	}
	return 0
}

func (r *menuItemRenderer) minSizeUnchanged() bool {
	th := r.i.parent.Theme()

	return !r.minSize.IsZero() &&
		r.text.TextSize() == th.Size(theme.SizeNameText) &&
		(r.expandIcon == nil || r.expandIcon.Size().Width == th.Size(theme.SizeNameInlineIcon)) &&
		r.lastThemePadding == th.Size(theme.SizeNameInnerPadding)
}

func (r *menuItemRenderer) updateIcon(img *canvas.Image, rsc bellui.Resource) {
	if img == nil {
		return
	}
	if r.i.Item.Disabled && svg.IsResourceSVG(rsc) {
		img.SetResource(theme.NewDisabledResource(rsc))
	} else {
		img.SetResource(rsc)
	}
}

func (r *menuItemRenderer) refreshText(text *canvas.Text, shortcut bool) {
	th := r.i.parent.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	text.SetTextSize(th.Size(theme.SizeNameText))
	if r.i.Item.Disabled {
		text.SetColor(th.Color(theme.ColorNameDisabled, v))
	} else {
		if shortcut {
			text.SetColor(shortcutColor(th))
		} else {
			text.SetColor(th.Color(theme.ColorNameOnSurface, v))
		}
	}
	text.Refresh()
}

func shortcutColor(th bellui.Theme) color.Color {
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r, g, b, a := th.Color(theme.ColorNameForeground, v).RGBA()
	a = uint32(float32(a) * 0.95)
	return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

func textsForShortcut(sc bellui.KeyboardShortcut, th bellui.Theme) (texts []*canvas.Text) {
	// add modifier
	b := strings.Builder{}
	mods := sc.Mod()
	if mods&event.KeyModifierControl != 0 {
		b.WriteString(textModifierControl)
	}
	if mods&event.KeyModifierAlt != 0 {
		b.WriteString(textModifierAlt)
	}
	if mods&event.KeyModifierShift != 0 {
		b.WriteString(textModifierShift)
	}
	if mods&event.KeyModifierSuper != 0 {
		b.WriteString(textModifierSuper)
	}
	shortColor := shortcutColor(th)
	if b.Len() > 0 {
		t := canvas.NewText(b.String(), shortColor)
		t.SetTextStyle(styleModifiers)
		texts = append(texts, t)
	}
	// add key
	style := defaultStyleKeys
	s, ok := keyTexts[sc.Key()]
	if !ok {
		s = string(sc.Key())
	} else if len(s) == 1 {
		style = bellui.TextStyle{Symbol: true}
	}
	t := canvas.NewText(s, shortColor)
	t.SetTextStyle(style)
	texts = append(texts, t)
	return texts
}
