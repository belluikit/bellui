package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
)

var (
	_ core.Widget     = (*PopUpMenu)(nil)
	_ event.Focusable = (*PopUpMenu)(nil)
	_ core.Accessible = (*PopUpMenu)(nil)
)

// AccessibleRole returns [core.RoleMenu].
func (p *PopUpMenu) AccessibleRole() core.AccessibleRole { return core.RoleMenu }

// AccessibleLabel returns an empty string.
func (p *PopUpMenu) AccessibleLabel() string { return "" }

// PopUpMenu is a Menu which displays itself in an OverlayContainer.
type PopUpMenu struct {
	*Menu
	canvas  core.Canvas
	overlay *widget.OverlayContainer
}

// NewPopUpMenu creates a new, reusable popup menu. You can show it using ShowAtPosition.
//
// Since: 1.0
func NewPopUpMenu(menu *bellui.Menu, c core.Canvas) *PopUpMenu {
	m := &Menu{}
	m.setMenu(menu)
	p := &PopUpMenu{Menu: m, canvas: c}
	p.ExtendBaseWidget(p)
	p.Menu.Resize(p.Menu.MinSize())
	p.Menu.customSized = true
	o := widget.NewOverlayContainer(p, c, p.Dismiss)
	o.Resize(o.MinSize())
	p.overlay = o
	p.OnDismiss = func() {
		p.Hide()
	}
	return p
}

// ShowPopUpMenuAtPosition creates a PopUp menu populated with items from the passed menu structure.
// It will automatically be positioned at the provided location and shown as an overlay on the specified canvas.
func ShowPopUpMenuAtPosition(menu *bellui.Menu, c core.Canvas, pos geo.Position) {
	m := NewPopUpMenu(menu, c)
	m.ShowAtPosition(pos)
}

// ShowPopUpMenuAtRelativePosition creates a PopUp menu populated with menu items from the passed menu structure.
// It will automatically be positioned at the given position relative to stated object and shown as an overlay on the specified canvas.
//
// Since: 1.0
func ShowPopUpMenuAtRelativePosition(menu *bellui.Menu, c core.Canvas, rel geo.Position, to core.CanvasObject) {
	withRelativePosition(rel, to, func(pos geo.Position) {
		ShowPopUpMenuAtPosition(menu, c, pos)
	})
}

// FocusGained is triggered when the object gained focus. For the pop-up menu it does nothing.
func (p *PopUpMenu) FocusGained() {}

// FocusLost is triggered when the object lost focus. For the pop-up menu it does nothing.
func (p *PopUpMenu) FocusLost() {}

// Hide hides the pop-up menu.
func (p *PopUpMenu) Hide() {
	p.overlay.Hide()
	p.Menu.Hide()
}

// Move moves the pop-up menu.
// The position counts from the canvas's top-left corner, as an event's
// AbsolutePosition and Driver.AbsolutePositionForObject do: pop-up menus are
// shown in an overlay that covers the whole canvas. The menu is kept inside the
// canvas's interactive area.
func (p *PopUpMenu) Move(pos geo.Position) {
	p.BaseWidget.Move(p.adjustedPosition(pos, p.Size()))
}

// Resize changes the size of the pop-up menu.
func (p *PopUpMenu) Resize(size geo.Size) {
	p.BaseWidget.Move(p.adjustedPosition(p.Position(), size))
	p.Menu.Resize(size)
}

// Show makes the pop-up menu visible.
func (p *PopUpMenu) Show() {
	p.Menu.alignment = p.alignment
	p.overlay.Show()
	// It was sized on no canvas, and has to end inside this one.
	cache.Renderer(p).Layout(p.Size())
	// Refreshed once on its canvas, so the items take its direction (#769).
	p.Menu.Refresh()
	p.Menu.Show()
	if !bellui.CurrentDevice().IsMobile() {
		p.canvas.Focus(p)
	}
}

// ShowAtPosition shows the pop-up menu at the specified position.
func (p *PopUpMenu) ShowAtPosition(pos geo.Position) {
	p.Move(pos)
	p.Show()
}

// ShowAtRelativePosition shows the pop-up menu at the position relative to given object.
//
// Since: 1.0
func (p *PopUpMenu) ShowAtRelativePosition(rel geo.Position, to core.CanvasObject) {
	withRelativePosition(rel, to, p.ShowAtPosition)
}

// TypedKey handles key events. It allows keyboard control of the pop-up menu.
func (p *PopUpMenu) TypedKey(e *event.KeyEvent) {
	switch e.Name {
	case event.KeyDown:
		p.ActivateNext()
	case event.KeyEnter, event.KeyReturn, event.KeySpace:
		p.TriggerLast()
	case event.KeyEscape:
		p.Dismiss()
	case event.KeyLeft, event.KeyRight:
		// The key toward the side submenus open on opens one, the other
		// closes it: Right and Left, swapped under right-to-left (#769).
		if (e.Name == event.KeyRight) != isRTLAt(p) {
			p.ActivateLastSubmenu()
		} else {
			p.DeactivateLastSubmenu()
		}
	case event.KeyUp:
		p.ActivatePrevious()
	}
}

// TypedRune handles text events. For pop-up menus this does nothing.
func (p *PopUpMenu) TypedRune(rune) {}

func (p *PopUpMenu) adjustedPosition(pos geo.Position, size geo.Size) geo.Position {
	return fitInArea(p.canvas, pos, size)
}
