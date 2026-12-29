package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
)

var (
	_ core.Widget             = (*ContextMenu)(nil)
	_ event.SecondaryTappable = (*ContextMenu)(nil)
	_ event.Tappable          = (*ContextMenu)(nil)
	_ event.Hoverable         = (*ContextMenu)(nil)
)

// ContextMenu is a decorator widget that wraps any CanvasObject and shows
// a right-click (secondary tap) popup menu. The wrapped content receives
// all normal interactions (tap, hover, drag, etc.) except the right-click
// is intercepted to display the menu.
//
// Since: 1.0
type ContextMenu struct {
	BaseWidget

	content core.CanvasObject
	menu    *bellui.Menu
	items   []*bellui.MenuItem // shown when menu is nil

	popUp *PopUpMenu
}

// NewContextMenu creates a context menu wrapper around the given content.
// The provided items will be shown as a popup menu on right-click.
//
// Since: 1.0
func NewContextMenu(content core.CanvasObject, items ...*bellui.MenuItem) *ContextMenu {
	cm := &ContextMenu{
		content: content,
		items:   slices.Clone(items),
	}
	cm.ExtendBaseWidget(cm)
	return cm
}

// NewContextMenuWithMenu creates a context menu wrapper using a pre-built bellui.Menu.
//
// Since: 1.0
func NewContextMenuWithMenu(content core.CanvasObject, menu *bellui.Menu) *ContextMenu {
	cm := &ContextMenu{
		content: content,
		menu:    menu,
	}
	cm.ExtendBaseWidget(cm)
	return cm
}

// Content is the wrapped object.
//
// Since: 2.0
func (cm *ContextMenu) Content() core.CanvasObject {
	own.Check()
	return cm.content
}

// SetContent sets the wrapped object.
//
// Since: 2.0
func (cm *ContextMenu) SetContent(content core.CanvasObject) {
	own.Check()
	if sameObject(cm.content, content) {
		return
	}
	cm.content = content
	cm.stateChanged(tree.Layout)
}

// Menu is the menu [ContextMenu.SetMenu] or [NewContextMenuWithMenu] set, or nil
// when the items are shown.
//
// Since: 2.0
func (cm *ContextMenu) Menu() *bellui.Menu {
	own.Check()
	return cm.menu
}

// SetMenu sets the menu to show on a right-click, in place of the items. Nil shows
// the items again. One that is open stays as it is: the change shows the next time.
//
// Since: 2.0
func (cm *ContextMenu) SetMenu(menu *bellui.Menu) {
	own.Check()
	cm.menu = menu
}

// Items are the menu items to show on a right-click when there is no
// [ContextMenu.Menu]. The list is a copy.
//
// Since: 2.0
func (cm *ContextMenu) Items() []*bellui.MenuItem {
	own.Check()
	return slices.Clone(cm.items)
}

// SetItems sets the menu items to show on a right-click when there is no
// [ContextMenu.Menu]. A menu that is open stays as it is: the change shows the next
// time.
//
// Since: 2.0
func (cm *ContextMenu) SetItems(items []*bellui.MenuItem) {
	own.Check()
	cm.items = slices.Clone(items)
}

// CreateRenderer returns the renderer for the context menu.
func (cm *ContextMenu) CreateRenderer() core.WidgetRenderer {
	cm.ExtendBaseWidget(cm)
	return &contextMenuRenderer{cm: cm}
}

// Tapped delegates the tap to the wrapped content.
func (cm *ContextMenu) Tapped(e *event.PointEvent) {
	if tappable, ok := cm.content.(event.Tappable); ok {
		tappable.Tapped(e)
	}
}

// TappedSecondary shows the context menu at the tap position.
func (cm *ContextMenu) TappedSecondary(pe *event.PointEvent) {
	menu := cm.buildMenu()
	if menu == nil || len(menu.Items) == 0 {
		return
	}

	c := bellui.CurrentApp().Driver().CanvasForObject(cm.super())
	if c == nil {
		return
	}

	popUpPos := bellui.AbsolutePositionForPoint(cm.super(), pe.Position)
	cm.popUp = NewPopUpMenu(menu, c)
	InheritDirection(cm.popUp, cm.super()) // #749
	cm.popUp.ShowAtPosition(popUpPos)
}

// HoverIn delegates hover to the wrapped content.
func (cm *ContextMenu) HoverIn(e *event.HoverEvent) {
	if h, ok := cm.content.(event.Hoverable); ok {
		h.HoverIn(e)
	}
}

// HoverMoved delegates hover to the wrapped content.
func (cm *ContextMenu) HoverMoved(e *event.HoverEvent) {
	if h, ok := cm.content.(event.Hoverable); ok {
		h.HoverMoved(e)
	}
}

// HoverOut delegates hover to the wrapped content.
func (cm *ContextMenu) HoverOut() {
	if h, ok := cm.content.(event.Hoverable); ok {
		h.HoverOut()
	}
}

// Hide hides the widget and any visible popup.
func (cm *ContextMenu) Hide() {
	if cm.popUp != nil {
		cm.popUp.Hide()
	}
	cm.BaseWidget.Hide()
}

func (cm *ContextMenu) buildMenu() *bellui.Menu {
	if cm.menu != nil {
		return cm.menu
	}
	if len(cm.items) == 0 {
		return nil
	}
	return bellui.NewMenu("", cm.items...)
}

// --- contextMenuRenderer ---

type contextMenuRenderer struct {
	cm *ContextMenu
}

// Destroy has nothing to release: the renderer owns no resource, and the
// right-click popup is owned by the ContextMenu widget and dismissed in Hide.
func (r *contextMenuRenderer) Destroy() {}

func (r *contextMenuRenderer) Layout(size geo.Size) {
	if r.cm.content != nil {
		r.cm.content.Resize(size)
		r.cm.content.Move(geo.NewPos(0, 0))
	}
}

func (r *contextMenuRenderer) MinSize() geo.Size {
	if r.cm.content != nil {
		return r.cm.content.MinSize()
	}
	return geo.NewSize(0, 0)
}

func (r *contextMenuRenderer) HeightForWidth(width float32) float32 {
	if r.cm.content != nil {
		return r.cm.content.HeightForWidth(width)
	}
	return 0
}

func (r *contextMenuRenderer) Objects() []core.CanvasObject {
	if r.cm.content != nil {
		return []core.CanvasObject{r.cm.content}
	}
	return nil
}

func (r *contextMenuRenderer) SetObjects(_ []core.CanvasObject) {}

func (r *contextMenuRenderer) Refresh() {
	r.Layout(r.cm.Size()) // another content has no place yet
	if r.cm.content != nil {
		r.cm.content.Refresh()
	}
	canvas.Refresh(r.cm.super())
}
