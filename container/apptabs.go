package container

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with Widget interface.
var (
	_ core.Widget     = (*AppTabs)(nil)
	_ core.Accessible = (*AppTabs)(nil)
)

// AccessibleRole returns [core.RoleTabList], or [core.RoleNone] while
// the tab bar is hidden: with no tabs shown, the widget is only its page.
func (t *AppTabs) AccessibleRole() core.AccessibleRole {
	if t.hideTabBar {
		return core.RoleNone
	}
	return core.RoleTabList
}

// AccessibleLabel returns an empty string; tab containers have no intrinsic label.
func (t *AppTabs) AccessibleLabel() string { return "" }

// AppTabs container is used to split your application into various different areas identified by tabs.
// The tabs contain text and/or an icon and allow the user to switch between the content specified in each TabItem.
// Each item is represented by a button at the edge of the container.
//
// Disabling it disables the tab bar and, like HTML's <fieldset disabled>,
// every widget inside the tabs' content that can be disabled. Enabling it
// enables again only the widgets it disabled. Calls from code (Select,
// SetItems, Remove) keep working while it is disabled.
//
// Since: 1.0
type AppTabs struct {
	widget.DisableableWidget

	items []*TabItem

	onSelected, onUnselected               func(*TabItem)
	selectedListeners, unselectedListeners listen.List[func(*TabItem)]

	dragToSelect bool // see SetDragToSelect
	hideTabBar   bool // see SetHideTabBar

	current         int
	location        TabLocation
	isTransitioning bool

	popUpMenu *widget.PopUpMenu
	cascade   intWidget.DisableCascade
	row       intWidget.FocusRow[*tabButton] // the tabs in the bar
}

// NewAppTabs creates a new tab container that allows the user to choose between different areas of an app.
//
// Since: 1.0
func NewAppTabs(items ...*TabItem) *AppTabs {
	tabs := &AppTabs{items: slices.Clone(items)}
	tabs.BaseWidget.ExtendBaseWidget(tabs)
	return tabs
}

// Items returns the tabs, in order. The list is a copy, the items are not: after
// a change of one's Text, Icon or Content call Refresh.
//
// Since: 2.0
func (t *AppTabs) Items() []*TabItem {
	own.Check()
	return slices.Clone(t.items)
}

// OnSelected returns the handler [AppTabs.SetOnSelected] set, or nil.
//
// Since: 2.0
func (t *AppTabs) OnSelected() func(*TabItem) {
	own.Check()
	return t.onSelected
}

// SetOnSelected sets the handler of a tab being selected.
//
// Since: 2.0
func (t *AppTabs) SetOnSelected(f func(*TabItem)) {
	own.Check()
	t.onSelected = f
}

// AddSelectedListener adds a listener for a tab being selected. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (t *AppTabs) AddSelectedListener(f func(*TabItem)) (remove func()) {
	own.Check()
	return t.selectedListeners.Add(f)
}

// OnUnselected returns the handler [AppTabs.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (t *AppTabs) OnUnselected() func(*TabItem) {
	own.Check()
	return t.onUnselected
}

// SetOnUnselected sets the handler of the selected tab being left. It runs
// before the one [AppTabs.SetOnSelected] sets.
//
// Since: 2.0
func (t *AppTabs) SetOnUnselected(f func(*TabItem)) {
	own.Check()
	t.onUnselected = f
}

// AddUnselectedListener adds a listener for the selected tab being left. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (t *AppTabs) AddUnselectedListener(f func(*TabItem)) (remove func()) {
	own.Check()
	return t.unselectedListeners.Add(f)
}

// DragToSelect reports whether a drag along the tab titles selects a tab: see
// [AppTabs.SetDragToSelect].
//
// Since: 2.0
func (t *AppTabs) DragToSelect() bool {
	own.Check()
	return t.dragToSelect
}

// SetDragToSelect lets the user drag along the tab titles to move the
// selection indicator. The indicator follows the pointer, and on release
// the nearest enabled tab is selected. Tapping a title still selects it.
//
// Since: 2.0
func (t *AppTabs) SetDragToSelect(drag bool) {
	own.Check()
	if t.dragToSelect == drag {
		return
	}
	t.dragToSelect = drag
	intWidget.StateChanged(t, tree.Paint)
}

// HideTabBar reports whether the tab bar is hidden: see [AppTabs.SetHideTabBar].
//
// Since: 2.0
func (t *AppTabs) HideTabBar() bool {
	own.Check()
	return t.hideTabBar
}

// SetHideTabBar hides the tab bar, its divider and the selection
// indicator, so the selected item's content fills the whole widget.
// The items and the selection stay as they are; turning it off puts
// the bar back.
//
// Since: 2.0
func (t *AppTabs) SetHideTabBar(hide bool) {
	own.Check()
	if t.hideTabBar == hide {
		return
	}
	t.hideTabBar = hide
	intWidget.StateChanged(t, tree.Layout)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *AppTabs) CreateRenderer() core.WidgetRenderer {
	t.BaseWidget.ExtendBaseWidget(t)
	th := t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r := &appTabsRenderer{
		baseTabsRenderer: baseTabsRenderer{
			bar:       &bellui.Container{},
			divider:   canvas.NewRectangle(th.Color(theme.ColorNameShadow, v)),
			indicator: canvas.NewRectangle(th.Color(theme.ColorNamePrimary, v)),
		},
		appTabs: t,
	}
	r.action = r.buildOverflowTabsButton()
	r.dragSurface = newTabDragSurface(r)
	tree.Keep(r.action, t) // neither is always listed
	tree.Keep(r.dragSurface, t)
	r.tabs = t
	setUpTabRow(t, &t.row)

	// Initially setup the tab bar to only show one tab, all others will be in overflow.
	// When the widget is laid out, and we know the size, the tab bar will be updated to show as many as can fit.
	r.updateTabs(1)
	r.updateIndicator(false)
	r.applyTheme(t)
	r.syncDisabled()
	return r
}

// Append adds a new TabItem to the end of the tab bar.
func (t *AppTabs) Append(item *TabItem) {
	t.SetItems(append(t.Items(), item))
}

// Disable disables the tabs: no tab can be selected, dragged to or picked
// from the overflow menu, which closes. Every widget inside the tabs'
// content that can be disabled is disabled too, including one added while
// the tabs are disabled.
//
// Since: 1.3
func (t *AppTabs) Disable() {
	t.DisableableWidget.Disable()
	if t.popUpMenu != nil {
		t.popUpMenu.Hide()
		t.popUpMenu = nil
	}
	t.syncDisabled()
}

// Enable enables the tabs and the widgets their Disable switched off. A
// widget the app disabled itself stays disabled.
//
// Since: 1.3
func (t *AppTabs) Enable() {
	t.DisableableWidget.Enable()
	t.syncDisabled()
}

// DisableIndex disables the TabItem at the specified index.
//
// Since: 1.0
func (t *AppTabs) DisableIndex(i int) {
	disableIndex(t, i)
}

// DisableItem disables the specified TabItem.
//
// Since: 1.0
func (t *AppTabs) DisableItem(item *TabItem) {
	disableItem(t, item)
}

// EnableIndex enables the TabItem at the specified index.
//
// Since: 1.0
func (t *AppTabs) EnableIndex(i int) {
	enableIndex(t, i)
}

// EnableItem enables the specified TabItem.
//
// Since: 1.0
func (t *AppTabs) EnableItem(item *TabItem) {
	enableItem(t, item)
}

// Hide hides the widget.
func (t *AppTabs) Hide() {
	if t.popUpMenu != nil {
		t.popUpMenu.Hide()
		t.popUpMenu = nil
	}
	t.BaseWidget.Hide()
}

// MinSize returns the size that this widget should not shrink below
func (t *AppTabs) MinSize() geo.Size {
	t.BaseWidget.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *AppTabs) HeightForWidth(width float32) float32 {
	t.BaseWidget.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// Remove tab by value.
// Removing the selected tab selects the tab after it, or the one before when
// it was last, and reports both through OnUnselected and OnSelected.
func (t *AppTabs) Remove(item *TabItem) {
	removeItem(t, item)
	t.Refresh()
	t.syncDisabled()
}

// RemoveIndex removes tab by index.
// Removing the selected tab selects the tab after it, or the one before when
// it was last, and reports both through OnUnselected and OnSelected.
func (t *AppTabs) RemoveIndex(index int) {
	removeIndex(t, index)
	t.Refresh()
	t.syncDisabled()
}

// Select sets the specified TabItem to be selected and its content visible.
func (t *AppTabs) Select(item *TabItem) {
	selectItem(t, item)
}

// SelectIndex sets the TabItem at the specific index to be selected and its content visible.
func (t *AppTabs) SelectIndex(index int) {
	selectIndex(t, index)
}

// Selected returns the currently selected TabItem.
func (t *AppTabs) Selected() *TabItem {
	return selected(t)
}

// SelectedIndex returns the index of the currently selected TabItem.
func (t *AppTabs) SelectedIndex() int {
	return t.selected()
}

// SetItems replaces the tabs. The list the tabs have already does nothing.
func (t *AppTabs) SetItems(items []*TabItem) {
	own.Check()
	if slices.Equal(t.items, items) {
		return
	}
	setItems(t, slices.Clone(items))
	intWidget.StateChanged(t, tree.Layout)
	t.syncDisabled()
}

// SetTabLocation sets the location of the tab bar
func (t *AppTabs) SetTabLocation(l TabLocation) {
	own.Check()
	l = tabsAdjustedLocation(l, t)
	if t.location == l {
		return
	}
	t.location = l
	intWidget.StateChanged(t, tree.Layout)
}

// Show this widget, if it was previously hidden
func (t *AppTabs) Show() {
	t.BaseWidget.Show()
	t.SelectIndex(t.current)
}

// syncDisabled brings the widgets inside the tabs' content to the tabs'
// state (intWidget.DisableCascade).
func (t *AppTabs) syncDisabled() {
	t.cascade.Sync(t.Disabled(), tabsContent(t)...)
}

// fireSelected tells the handler and then the listeners that item was selected.
func (t *AppTabs) fireSelected(item *TabItem) {
	if f := t.onSelected; f != nil {
		f(item)
	}
	t.selectedListeners.Each(func(f func(*TabItem)) { f(item) })
}

// fireUnselected tells the handler and then the listeners that item is not selected any more.
func (t *AppTabs) fireUnselected(item *TabItem) {
	if f := t.onUnselected; f != nil {
		f(item)
	}
	t.unselectedListeners.Each(func(f func(*TabItem)) { f(item) })
}

func (t *AppTabs) tabItems() []*TabItem {
	return t.items
}

func (t *AppTabs) selected() int {
	if len(t.items) == 0 {
		return -1
	}
	return t.current
}

func (t *AppTabs) setItems(items []*TabItem) {
	t.items = items
}

func (t *AppTabs) setSelected(selected int) {
	t.current = selected
}

func (t *AppTabs) setTransitioning(transitioning bool) {
	t.isTransitioning = transitioning
}

func (t *AppTabs) tabLocation() TabLocation {
	return t.location
}

func (t *AppTabs) transitioning() bool {
	return t.isTransitioning
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*appTabsRenderer)(nil)

type appTabsRenderer struct {
	baseTabsRenderer
	appTabs *AppTabs

	dragSurface *tabDragSurface
	drag        tabDrag

	// buttons lists every tab's button, those in the overflow menu hidden:
	// they are still in the window, and the object tree has to know (#2154).
	// The first barState.shown are the ones in the bar. The container is kept
	// across updates, and the bar is refreshed only when barState or the tabs
	// change, so a Layout or Refresh with the same tabs adds nothing to the
	// render tree (#1059).
	buttons  *bellui.Container
	barState tabBarState
	// buttonsChanged records that a button's text, icon or state changed
	// since the bar was last laid out.
	buttonsChanged bool
}

// tabBarState is what decides the tab bar's layouts and objects.
type tabBarState struct {
	shown    int // tab buttons in the bar; the rest are in the overflow menu
	overflow bool
	mobile   bool
	location TabLocation
}

func (r *appTabsRenderer) Layout(size geo.Size) {
	defer r.appTabs.row.ItemsChanged(r.appTabs)
	if r.appTabs.hideTabBar {
		r.layoutBarless(size)
		return
	}
	// Try render as many tabs as will fit, others will appear in the overflow
	r.updateTabs(r.fittingTabs(size))

	r.layout(r.appTabs, size)
	r.layoutDragSurface()
	if r.drag.active {
		r.placeDragIndicator()
	} else {
		r.updateIndicator(r.appTabs.transitioning())
	}
	if r.appTabs.transitioning() {
		r.appTabs.setTransitioning(false)
	}
}

func (r *appTabsRenderer) MinSize() geo.Size {
	if r.appTabs.hideTabBar {
		min := geo.NewSize(0, 0)
		for _, ti := range r.appTabs.items {
			min = min.Max(ti.Content.MinSize())
		}
		return min
	}
	return r.minSize(r.appTabs)
}

func (r *appTabsRenderer) HeightForWidth(width float32) float32 {
	if r.appTabs.hideTabBar {
		return pagesHeight(r.appTabs, width)
	}
	count := len(r.appTabs.items)
	if count == 0 {
		return r.MinSize().Height
	}
	// Not the bar as it is: the overflow button, which it has until the first
	// layout and whenever a tab does not fit, makes it taller.
	barMin := r.barMinSizes()
	bar := barMin(count)
	if r.verticalBar() {
		// The pages decide the height, and tabs beyond it overflow.
		bar.Height = geo.Min(bar.Height, barMin(1).Height)
	} else {
		bar = barMin(r.fittingTabs(geo.NewSize(width, 0)))
	}
	return r.heightForWidth(r.appTabs, width, bar)
}

func (r *appTabsRenderer) layoutBarless(size geo.Size) {
	selected := r.appTabs.selected()
	for i, ti := range r.appTabs.items {
		if i == selected {
			ti.Content.Move(geo.NewPos(0, 0))
			ti.Content.Resize(size)
			ti.Content.Show()
		} else {
			ti.Content.Hide()
		}
	}
	if r.appTabs.transitioning() {
		r.appTabs.setTransitioning(false)
	}
}

func (r *appTabsRenderer) Objects() []core.CanvasObject {
	if r.appTabs.hideTabBar {
		// Only the content: the bar, divider and indicator are neither drawn
		// nor tappable.
		return tabPages(r.appTabs)
	}
	objects := r.objects(r.appTabs)
	if r.appTabs.dragToSelect {
		// First, so it is under the tab buttons: a tap passes it to the button.
		objects = append([]core.CanvasObject{r.dragSurface}, objects...)
	}
	return objects
}

func (r *appTabsRenderer) Refresh() {
	r.syncDisabled()
	r.Layout(r.appTabs.Size())

	r.refresh(r.appTabs)

	canvas.Refresh(r.appTabs)
}

// syncDisabled brings the bar's own parts and the content to the tabs'
// state: the overflow button is disabled with them, and a drag along the
// tabs in progress is dropped.
func (r *appTabsRenderer) syncDisabled() {
	off := r.appTabs.Disabled()
	setDisabled(r.action, off)
	if off && r.drag.active {
		r.drag.active = false
	}
	r.appTabs.syncDisabled()
}

func (r *appTabsRenderer) buildOverflowTabsButton() (overflow *widget.Button) {
	overflow = bellui.With(widget.NewButtonWithIcon("", moreIcon(r.appTabs), func() {
		// Show pop up containing all tabs which did not fit in the tab bar

		itemLen, shown := len(r.appTabs.items), r.barState.shown
		items := make([]*bellui.MenuItem, 0, itemLen-shown)
		for i := shown; i < itemLen; i++ {
			index := i // capture
			// FIXME MenuItem doesn't support icons (pre-rebrand tracker #1752)
			// FIXME MenuItem can't show if it is the currently selected tab (pre-rebrand tracker #1753)
			ti := r.appTabs.items[i]
			mi := bellui.NewMenuItem(ti.Text, func() {
				r.appTabs.SelectIndex(index)
				if r.appTabs.popUpMenu != nil {
					r.appTabs.popUpMenu.Hide()
					r.appTabs.popUpMenu = nil
				}
			})
			if ti.Disabled() {
				mi.Disabled = true
			}
			items = append(items, mi)
		}

		r.appTabs.popUpMenu = buildPopUpMenu(r.appTabs, overflow, items)
	}), func(b *widget.Button) {
		b.SetImportance(widget.LowImportance)
	})

	// Extend before the renderer Hide()/Show()/Refresh()/SetIcon()s it during setup —
	// otherwise those calls hit BaseWidget.super() with a nil impl and log a spurious
	// "ExtendBaseWidget not called" warning (pre-rebrand tracker #388). Mirrors the tab/close buttons.
	return overflow
}

// buttonsLayout lays out count tab buttons.
func (r *appTabsRenderer) buttonsLayout(count int, mobile bool) core.Layout {
	if mobile {
		cells := count
		if cells == 0 {
			cells = 1
		}
		if r.appTabs.location == TabLocationTop || r.appTabs.location == TabLocationBottom {
			return layout.NewGridLayoutWithColumns(cells)
		}
		return layout.NewGridLayoutWithRows(cells)
	} else if r.verticalBar() {
		return layout.NewVBoxLayout()
	}
	return layout.NewHBoxLayout()
}

// barLayout lays out the bar: the tab buttons alone, or with the overflow
// button after them.
func (r *appTabsRenderer) barLayout(overflow bool, action core.CanvasObject) core.Layout {
	if !overflow {
		return layout.NewStackLayout()
	} else if r.verticalBar() {
		return layout.NewBorderLayout(nil, action, nil, nil)
	}
	return layout.NewBorderLayout(nil, nil, nil, action)
}

// updateTabButtons brings every tab's button up to date with its item, and
// refreshes only the buttons that changed.
func (r *appTabsRenderer) updateTabButtons(mobile bool) {
	iconPos := buttonIconInline
	if mobile || r.verticalBar() {
		iconPos = buttonIconTop
	}

	for i, item := range r.appTabs.items {
		changed := false
		if !item.button.belongsTo(r.tabs) {
			item.button = newTabButton(r.tabs, &r.appTabs.row, func() { r.appTabs.Select(item) }, nil)
			if item.disabled {
				item.button.Disable()
			}
			changed = true
		}
		button := item.button
		importance := widget.MediumImportance
		if i == r.appTabs.current {
			importance = widget.HighImportance
		}
		if button.icon != item.Icon || button.iconPosition != iconPos || button.importance != importance ||
			button.text != item.Text || button.textAlignment != bellui.TextAlignCenter {
			button.icon = item.Icon
			button.iconPosition = iconPos
			button.importance = importance
			button.text = item.Text
			button.textAlignment = bellui.TextAlignCenter
			changed = true
		}
		if changed {
			button.Refresh()
			r.buttonsChanged = true
		}
	}
}

// minSizeStandIn measures as min in a layout, whether or not the object it
// stands in for is hidden: a layout skips hidden ones. Unlike a rectangle's
// SetMinSize, setting min does not count as a layout change.
type minSizeStandIn struct {
	core.CanvasObject
	min geo.Size
}

func (s *minSizeStandIn) MinSize() geo.Size { return s.min }

func (s *minSizeStandIn) HeightForWidth(float32) float32 {
	return s.MinSize().Height
}
func (s *minSizeStandIn) Visible() bool { return true }

// fittingTabs returns how many tab buttons fit in the bar at size, the others
// going to the overflow menu, and at least one when there are tabs. It
// measures with the bar's own layouts and stand-ins, leaving the bar and the
// overflow button as they are: showing or hiding a widget costs a full layout
// walk (#1059).
func (r *appTabsRenderer) fittingTabs(size geo.Size) int {
	count := len(r.appTabs.items)
	if count == 0 {
		return 0
	}
	barMin := r.barMinSizes()
	for i := count; i > 1; i-- {
		if r.verticalBar() {
			if barMin(i).Height <= size.Height {
				return i // Tab bar is short enough to fit
			}
		} else if barMin(i).Width <= size.Width {
			return i // Tab bar is thin enough to fit
		}
	}
	return 1
}

// barMinSizes returns a function that answers the smallest size of the bar when
// it shows its first shown tabs, with the overflow button unless that is all.
func (r *appTabsRenderer) barMinSizes() func(shown int) geo.Size {
	mobile := isMobile(r.tabs)
	r.updateTabButtons(mobile)

	count := len(r.appTabs.items)
	all := make([]core.CanvasObject, count)
	for i, item := range r.appTabs.items {
		all[i] = &minSizeStandIn{CanvasObject: item.button, min: item.button.MinSize()}
	}
	tabs := &minSizeStandIn{CanvasObject: canvas.NewRectangle(nil)}
	action := &minSizeStandIn{CanvasObject: canvas.NewRectangle(nil)}
	if r.action != nil {
		action.min = r.action.MinSize()
	}
	return func(shown int) geo.Size {
		tabs.min = r.buttonsLayout(shown, mobile).MinSize(all[:shown])
		if shown == count {
			return tabs.min
		}
		return r.barLayout(true, action).MinSize([]core.CanvasObject{tabs, action})
	}
}

func (r *appTabsRenderer) updateIndicator(animate bool) {
	if len(r.appTabs.items) == 0 || r.appTabs.current < 0 {
		r.indicator.Hide()
		return
	}
	r.indicator.Show()

	var selectedPos geo.Position
	var selectedSize geo.Size

	// Positions are taken through the bar and the buttons' container: in a
	// right-to-left layout the overflow button comes before the tab buttons.
	buttons := kids.Of(r.bar)[0].(*bellui.Container)
	if r.appTabs.current >= r.barState.shown {
		if a := r.action; a != nil {
			selectedPos = r.bar.Position().Add(a.Position())
			selectedSize = a.Size()
		}
	} else {
		selected := kids.Of(buttons)[r.appTabs.current]
		selectedPos = r.bar.Position().Add(buttons.Position()).Add(selected.Position())
		selectedSize = selected.Size()
	}

	start, length := selectedPos.X, selectedSize.Width
	if r.verticalBar() {
		start, length = selectedPos.Y, selectedSize.Height
	}
	indicatorPos, indicatorSize := r.indicatorRect(start, length)
	r.moveIndicator(indicatorPos, indicatorSize, r.appTabs.Theme(), animate)
}

// indicatorRect places the indicator along the tab bar: start and length are
// measured along the bar's axis, and the indicator sits on the content side.
func (r *appTabsRenderer) indicatorRect(start, length float32) (geo.Position, geo.Size) {
	pad := r.appTabs.Theme().Size(theme.SizeNamePadding)
	switch r.appTabs.location {
	case TabLocationLeading:
		return geo.NewPos(r.bar.MinSize().Width, start), geo.NewSize(pad, length)
	case TabLocationBottom:
		return geo.NewPos(start, r.bar.Position().Y-pad), geo.NewSize(length, pad)
	case TabLocationTrailing:
		return geo.NewPos(r.bar.Position().X-pad, start), geo.NewSize(pad, length)
	default: // TabLocationTop
		return geo.NewPos(start, r.bar.MinSize().Height), geo.NewSize(length, pad)
	}
}

func (r *appTabsRenderer) verticalBar() bool {
	return r.appTabs.location == TabLocationLeading || r.appTabs.location == TabLocationTrailing
}

// updateTabs shows the first max tab buttons in the bar and hides the others,
// which are in the overflow menu. The bar is refreshed only when what it holds changes, and
// otherwise laid out again only when a button changed.
func (r *appTabsRenderer) updateTabs(max int) {
	mobile := isMobile(r.tabs)
	r.updateTabButtons(mobile)

	state := tabBarState{
		shown:    min(max, len(r.appTabs.items)),
		overflow: max < len(r.appTabs.items),
		mobile:   mobile,
		location: r.appTabs.location,
	}

	// Set overflow action
	if state.overflow {
		r.action.Show()
	} else {
		r.action.Hide()
	}

	structural := r.buttons == nil || state != r.barState
	if r.buttons == nil {
		r.buttons = &bellui.Container{}
		kids.Set(r.bar, []core.CanvasObject{r.buttons})
		if a := r.action; a != nil {
			kids.Set(r.bar, append(kids.Of(r.bar), a))
		}
	}
	if r.listButtons() {
		structural = true
	}

	if structural {
		r.barState = state
		kids.SetLayout(r.buttons, r.buttonsLayout(state.shown, mobile))
		kids.SetLayout(r.bar, r.barLayout(state.overflow, r.action))
		for i, item := range r.appTabs.items {
			if i < state.shown {
				item.button.Show()
			} else {
				item.button.Hide()
			}
		}
		r.buttonsChanged = false
		r.bar.Refresh()
	} else if r.buttonsChanged {
		r.buttonsChanged = false
		r.bar.Layout().Layout(kids.Of(r.bar), r.bar.Size())
		r.buttons.Layout().Layout(kids.Of(r.buttons), r.buttons.Size())
	}
}

// listButtons makes the bar's list the buttons of the tabs, and reports
// whether it changed.
func (r *appTabsRenderer) listButtons() bool {
	items, listed := r.appTabs.items, kids.Of(r.buttons)
	same := len(listed) == len(items)
	for i := 0; same && i < len(items); i++ {
		same = listed[i] == items[i].button
	}
	if same {
		return false
	}
	buttons := make([]core.CanvasObject, len(items))
	for i, item := range items {
		buttons[i] = item.button
	}
	kids.Set(r.buttons, buttons)
	return true
}
