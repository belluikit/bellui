package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget     = (*Menu)(nil)
	_ event.Tappable  = (*Menu)(nil)
	_ core.Accessible = (*Menu)(nil)
)

// AccessibleRole returns [core.RoleMenu].
func (m *Menu) AccessibleRole() core.AccessibleRole { return core.RoleMenu }

// AccessibleLabel returns an empty string; menus have no intrinsic label.
func (m *Menu) AccessibleLabel() string { return "" }

// Menu is a widget for displaying a bellui.Menu.
type Menu struct {
	BaseWidget
	alignment     bellui.TextAlign
	items         []core.CanvasObject
	activeItem    *menuItem
	customSized   bool
	containsCheck bool

	onDismiss        func()
	dismissListeners listen.List[func()]
	// dismissHook is what Bellui does when the menu is dismissed, before the
	// app's handler: a pop-up menu hides, a submenu dismisses its parent.
	dismissHook func()
	dismissing  bool
	// keyed is set while the active item was reached with a key. A touch
	// device draws the active item only then: a tap shows its own feedback,
	// but a hardware keyboard's arrows would move an unseen selection (#1935).
	keyed bool
}

// NewMenu creates a new Menu.
func NewMenu(menu *bellui.Menu) *Menu {
	m := &Menu{}
	m.ExtendBaseWidget(m)
	m.setMenu(menu)
	return m
}

// Items are the objects the menu shows, one for each item and separator of its
// [bellui.Menu]. The list is a copy.
//
// Since: 2.0
func (m *Menu) Items() []core.CanvasObject {
	own.Check()
	return slices.Clone(m.items)
}

// SetItems sets the objects the menu shows. The active item is deactivated when
// it isn't one of them.
//
// Since: 2.0
func (m *Menu) SetItems(items []core.CanvasObject) {
	own.Check()
	if slices.EqualFunc(m.items, items, sameObject) {
		return
	}
	m.items = slices.Clone(items)
	m.containsCheck = m.getContainsCheck()
	if a := m.activeItem; a != nil && !slices.ContainsFunc(items, func(o core.CanvasObject) bool { return sameObject(o, a) }) {
		m.DeactivateChild()
	}
	m.stateChanged(tree.Layout)
}

// OnDismiss is the handler [Menu.SetOnDismiss] set, or nil.
//
// Since: 2.0
func (m *Menu) OnDismiss() func() {
	own.Check()
	return m.onDismiss
}

// SetOnDismiss sets the one function to call when the menu is dismissed: an item
// was chosen, or the user backed out of it, in place of the one it had. It
// belongs to whoever makes the widget; other code uses [Menu.AddDismissListener].
// A [PopUpMenu] has hidden itself by then.
//
// Since: 2.0
func (m *Menu) SetOnDismiss(dismiss func()) {
	own.Check()
	m.onDismiss = dismiss
}

// AddDismissListener adds a function to call when the menu is dismissed: an item
// was chosen, or the user backed out of it, after the handler and the listeners
// added before. The function it returns removes it.
//
// Since: 2.0
func (m *Menu) AddDismissListener(dismiss func()) (remove func()) {
	own.Check()
	return m.dismissListeners.Add(dismiss)
}

// ActivateLastSubmenu finds the last active menu item traversing through the open submenus
// and activates its submenu if any.
// It returns `true` if there was a submenu and it was activated and `false` elsewhere.
// Activating a submenu does show it and activate its first item.
func (m *Menu) ActivateLastSubmenu() bool {
	if m.activeItem == nil {
		return false
	}
	if !m.activeItem.activateLastSubmenu() {
		return false
	}
	m.Refresh()
	return true
}

// ActivateNext activates the menu item following the currently active menu item.
// If there is no menu item active, it activates the first menu item.
// If there is no menu item after the current active one, it does nothing.
// If a submenu is open, it delegates the activation to this submenu.
func (m *Menu) ActivateNext() {
	if m.activeItem != nil && m.activeItem.isSubmenuOpen() {
		m.activeItem.Child().ActivateNext()
		return
	}

	found := m.activeItem == nil
	for _, item := range m.items {
		if mItem, ok := item.(*menuItem); ok {
			if found {
				m.keyed = true
				m.activateItem(mItem)
				return
			}
			if mItem == m.activeItem {
				found = true
			}
		}
	}
}

// ActivatePrevious activates the menu item preceding the currently active menu item.
// If there is no menu item active, it activates the last menu item.
// If there is no menu item before the current active one, it does nothing.
// If a submenu is open, it delegates the activation to this submenu.
func (m *Menu) ActivatePrevious() {
	if m.activeItem != nil && m.activeItem.isSubmenuOpen() {
		m.activeItem.Child().ActivatePrevious()
		return
	}

	found := m.activeItem == nil
	for i := len(m.items) - 1; i >= 0; i-- {
		item := m.items[i]
		if mItem, ok := item.(*menuItem); ok {
			if found {
				m.keyed = true
				m.activateItem(mItem)
				return
			}
			if mItem == m.activeItem {
				found = true
			}
		}
	}
}

// CreateRenderer returns a new renderer for the menu.
func (m *Menu) CreateRenderer() core.WidgetRenderer {
	m.ExtendBaseWidget(m)
	box := newMenuBox()
	// Scroll in both directions so a menu larger than the canvas (too tall or
	// too wide) stays reachable instead of being clipped (pre-rebrand tracker #293). Bars overlay
	// rather than reserve space, so a tall menu doesn't gain a spurious
	// horizontal bar from the vertical bar shrinking the content width.
	scroll := widget.NewScroll(box)
	scroll.SetReserveBarSpace(false)
	r := &menuRenderer{
		ShadowingRenderer: widget.NewShadowingRenderer(nil, widget.MenuLevel),
		box:               box,
		m:                 m,
		scroll:            scroll,
	}
	r.syncItems()
	return r
}

// DeactivateChild deactivates the active menu item and hides its submenu if any.
func (m *Menu) DeactivateChild() {
	if m.activeItem != nil {
		defer m.activeItem.Refresh()
		if c := m.activeItem.Child(); c != nil {
			c.Hide()
		}
		m.activeItem = nil
	}
}

// DeactivateLastSubmenu finds the last open submenu traversing through the open submenus,
// deactivates its active item and hides it.
// This also deactivates any submenus of the deactivated submenu.
// It returns `true` if there was a submenu open and closed and `false` elsewhere.
func (m *Menu) DeactivateLastSubmenu() bool {
	if m.activeItem == nil {
		return false
	}
	return m.activeItem.deactivateLastSubmenu()
}

// MinSize returns the minimal size of the menu.
func (m *Menu) MinSize() geo.Size {
	m.ExtendBaseWidget(m)
	return m.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (m *Menu) HeightForWidth(width float32) float32 {
	m.ExtendBaseWidget(m)
	return m.BaseWidget.HeightForWidth(width)
}

// Refresh updates the menu to reflect changes in the data.
func (m *Menu) Refresh() {
	for _, item := range m.items {
		item.Refresh()
	}
	m.BaseWidget.Refresh()
}

func (m *Menu) getContainsCheck() bool {
	for _, item := range m.items {
		if mi, ok := item.(*menuItem); ok && mi.Item.Checked {
			return true
		}
	}
	return false
}

// Tapped catches taps on separators and the menu background. It doesn't perform any action.
func (m *Menu) Tapped(*event.PointEvent) {
	// Hit a separator or padding -> do nothing.
}

// TriggerLast finds the last active menu item traversing through the open submenus and triggers it.
func (m *Menu) TriggerLast() {
	if m.activeItem == nil {
		m.Dismiss()
		return
	}
	m.activeItem.triggerLast()
}

// Dismiss dismisses the menu: it deactivates the active item, dismisses its
// submenu, and calls what [Menu.SetOnDismiss] and [Menu.AddDismissListener] set.
func (m *Menu) Dismiss() {
	if m.dismissing {
		return // a submenu being dismissed with this menu, which it dismisses too
	}
	m.dismissing = true
	defer func() { m.dismissing = false }()

	if m.activeItem != nil {
		if m.activeItem.Child() != nil {
			defer m.activeItem.Child().Dismiss()
		}
		m.DeactivateChild()
	}
	if m.dismissHook != nil {
		m.dismissHook()
	}
	if m.onDismiss != nil {
		m.onDismiss()
	}
	m.dismissListeners.Each(func(dismiss func()) { dismiss() })
}

func (m *Menu) activateItem(item *menuItem) {
	if item.Child() != nil {
		item.Child().DeactivateChild()
	}
	if m.activeItem == item {
		return
	}

	m.DeactivateChild()
	m.activeItem = item
	m.activeItem.Refresh()
	if m.activeItem.child != nil {
		m.Refresh()
	}
}

func (m *Menu) setMenu(menu *bellui.Menu) {
	m.items = make([]core.CanvasObject, len(menu.Items))
	for i, item := range menu.Items {
		if item.IsSeparator {
			m.items[i] = NewSeparator()
		} else {
			m.items[i] = newMenuItem(item, m)
		}
	}
	m.containsCheck = m.getContainsCheck()
}

type menuRenderer struct {
	*widget.ShadowingRenderer
	box    *menuBox
	m      *Menu
	scroll *widget.Scroll
	shown  []core.CanvasObject // the menu's items when they were last taken over
}

// syncItems takes the menu's items over, with their submenus, and reports whether
// they are others.
func (r *menuRenderer) syncItems() bool {
	if r.shown != nil && slices.EqualFunc(r.shown, r.m.items, sameObject) {
		return false
	}
	r.shown = append([]core.CanvasObject{}, r.m.items...)
	r.box.setItems(r.shown)
	r.scroll.SetMinSize(r.box.MinSize())
	objects := []core.CanvasObject{r.scroll}
	for _, i := range r.shown {
		if item, ok := i.(*menuItem); ok && item.Child() != nil {
			objects = append(objects, item.Child())
		}
	}
	r.SetObjects(objects)
	return true
}

func (r *menuRenderer) Layout(s geo.Size) {
	minSize := r.MinSize()
	var boxSize geo.Size
	if r.m.customSized {
		boxSize = minSize.Max(s)
	} else {
		boxSize = minSize
	}
	scrollSize := boxSize

	driver := bellui.CurrentApp().Driver()
	if c := driver.CanvasForObject(r.m.super()); c != nil {
		// The menu ends at the interactive area's bottom edge, both counted
		// from the canvas's top-left (#1555).
		ap := driver.AbsolutePositionForObject(r.m.super())
		areaPos, areaSize := c.InteractiveArea()
		if ah := areaPos.Y + areaSize.Height - ap.Y; ah < scrollSize.Height {
			scrollSize.Height = ah
		}
		// Only clamp width for the top-level popup (customSized). Submenus
		// resolve horizontal overflow by flipping to the other side of their
		// parent, so clamping them would shrink a flipped submenu into a tiny
		// horizontally-scrolling strip instead of showing it at full width.
		if r.m.customSized {
			if aw := areaPos.X + areaSize.Width - ap.X; aw < scrollSize.Width {
				scrollSize.Width = aw
			}
		}
	}
	if scrollSize != r.m.Size() {
		r.m.Resize(scrollSize)
		return
	}

	r.LayoutShadow(scrollSize, geo.NewPos(0, 0))
	r.scroll.Resize(scrollSize)
	r.box.Resize(boxSize)
	r.layoutActiveChild()
}

func (r *menuRenderer) MinSize() geo.Size {
	return r.box.MinSize()
}

func (r *menuRenderer) Refresh() {
	if r.syncItems() {
		w := r.m.super()
		if size := r.MinSize(); r.m.customSized {
			w.Resize(geo.NewSize(max(r.m.Size().Width, size.Width), size.Height))
		}
		r.box.Refresh() // the new items have no place yet
	}
	r.layoutActiveChild()
	r.ShadowingRenderer.RefreshShadow()

	for _, i := range r.m.items {
		if txt, ok := i.(*menuItem); ok {
			txt.alignment = r.m.alignment
			txt.Refresh()
		}
	}

	canvas.Refresh(r.m.super())
}

func (r *menuRenderer) layoutActiveChild() {
	item := r.m.activeItem
	if item == nil || item.Child() == nil {
		return
	}

	if item.Child().Size().IsZero() {
		item.Child().Resize(item.Child().MinSize())
	}

	itemSize := item.Size()
	childSize := item.Child().Size()
	// A submenu opens on the trailing side of its item: to the right, or to
	// the left under a right-to-left layout (#769). It flips to the other side
	// when it does not fit, and is pinned to the canvas edge when neither does.
	rtl := isRTLAt(r.m.super())
	cp := geo.NewPos(itemSize.Width, item.Position().Y)
	if rtl {
		cp.X = -childSize.Width
	}
	d := bellui.CurrentApp().Driver()
	c := d.CanvasForObject(item)
	if c != nil {
		absPos := d.AbsolutePositionForObject(item)
		room := intdriver.PopUpRoom(c)
		left, right := room.Pos.X, room.Pos.X+room.Size.Width
		fitsRight := absPos.X+itemSize.Width+childSize.Width <= right
		fitsLeft := absPos.X-childSize.Width >= left
		switch {
		case rtl && !fitsLeft && fitsRight:
			cp.X = itemSize.Width
		case rtl && !fitsLeft:
			cp.X = left - absPos.X
		case !rtl && !fitsRight && fitsLeft:
			cp.X = -childSize.Width
		case !rtl && !fitsRight:
			cp.X = right - absPos.X - childSize.Width
		}
		requiredHeight := childSize.Height - r.m.Theme().Size(theme.SizeNamePadding)
		availableHeight := room.Pos.Y + room.Size.Height - absPos.Y
		missingHeight := requiredHeight - availableHeight
		if missingHeight > 0 {
			cp.Y -= missingHeight
		}
	}
	item.Child().Move(cp)
}

type menuBox struct {
	BaseWidget
	cont *bellui.Container
}

var _ core.Widget = (*menuBox)(nil)

func newMenuBox() *menuBox {
	b := &menuBox{cont: bellui.NewContainer(layout.NewVBoxLayout())}
	b.ExtendBaseWidget(b)
	return b
}

func (b *menuBox) setItems(items []core.CanvasObject) {
	kids.Set(b.cont, items)
}

func (b *menuBox) CreateRenderer() core.WidgetRenderer {
	th := b.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerHigh, v))
	background.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	return &menuBoxRenderer{
		BaseRenderer: widget.NewBaseRenderer([]core.CanvasObject{background, b.cont}),
		b:            b,
		background:   background,
		cont:         b.cont,
	}
}

type menuBoxRenderer struct {
	widget.BaseRenderer
	b          *menuBox
	background *canvas.Rectangle
	cont       *bellui.Container
}

var _ core.WidgetRenderer = (*menuBoxRenderer)(nil)

func (r *menuBoxRenderer) Layout(size geo.Size) {
	s := geo.NewSize(size.Width, size.Height)
	r.background.Resize(s)
	r.cont.Resize(s)
}

func (r *menuBoxRenderer) MinSize() geo.Size {
	return r.cont.MinSize()
}

func (r *menuBoxRenderer) Refresh() {
	th := r.b.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.background.SetFillColor(th.Color(theme.ColorNameSurfaceContainerHigh, v))
	r.background.SetCornerRadius(th.Size(theme.SizeNameShapeExtraSmall))
	r.background.Refresh()
	r.cont.Refresh() // lays the items out
	canvas.Refresh(r.b)
}
