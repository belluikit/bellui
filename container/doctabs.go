package container

import (
	"image/color"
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
	_ core.Widget     = (*DocTabs)(nil)
	_ core.Accessible = (*DocTabs)(nil)
)

// AccessibleRole returns [core.RoleTabList].
func (t *DocTabs) AccessibleRole() core.AccessibleRole { return core.RoleTabList }

// AccessibleLabel returns an empty string; tab containers have no intrinsic label.
func (t *DocTabs) AccessibleLabel() string { return "" }

// DocTabs container is used to display various pieces of content identified by tabs.
// The tabs contain text and/or an icon and allow the user to switch between the content specified in each TabItem.
// Each item is represented by a button at the edge of the container.
//
// Disabling it disables the tab bar (no tab is selected, closed or created
// by the user, and the bar does not scroll) and, like HTML's
// <fieldset disabled>, every widget inside the tabs' content that can be
// disabled. Enabling it enables again only the widgets it disabled. Calls
// from code (Select, SetItems, Remove) keep working while it is disabled.
//
// Since: 1.0
type DocTabs struct {
	widget.DisableableWidget

	items []*TabItem

	createTab      func() *TabItem
	closeIntercept func(*TabItem)

	onClosed, onSelected, onUnselected                      func(*TabItem)
	closedListeners, selectedListeners, unselectedListeners listen.List[func(*TabItem)]

	current         int
	location        TabLocation
	isTransitioning bool

	popUpMenu *widget.PopUpMenu
	cascade   intWidget.DisableCascade
	row       intWidget.FocusRow[*tabButton] // the tabs in the bar
}

// NewDocTabs creates a new tab container that allows the user to choose between various pieces of content.
//
// Since: 1.0
func NewDocTabs(items ...*TabItem) *DocTabs {
	tabs := &DocTabs{items: slices.Clone(items)}
	tabs.ExtendBaseWidget(tabs)
	return tabs
}

// Append adds a new TabItem to the end of the tab bar.
func (t *DocTabs) Append(item *TabItem) {
	t.SetItems(append(t.Items(), item))
}

// Items returns the tabs, in order. The list is a copy, the items are not: after
// a change of one's Text, Icon or Content call Refresh.
//
// Since: 2.0
func (t *DocTabs) Items() []*TabItem {
	own.Check()
	return slices.Clone(t.items)
}

// OnSelected returns the handler [DocTabs.SetOnSelected] set, or nil.
//
// Since: 2.0
func (t *DocTabs) OnSelected() func(*TabItem) {
	own.Check()
	return t.onSelected
}

// SetOnSelected sets the handler of a tab being selected.
//
// Since: 2.0
func (t *DocTabs) SetOnSelected(f func(*TabItem)) {
	own.Check()
	t.onSelected = f
}

// AddSelectedListener adds a listener for a tab being selected. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (t *DocTabs) AddSelectedListener(f func(*TabItem)) (remove func()) {
	own.Check()
	return t.selectedListeners.Add(f)
}

// OnUnselected returns the handler [DocTabs.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (t *DocTabs) OnUnselected() func(*TabItem) {
	own.Check()
	return t.onUnselected
}

// SetOnUnselected sets the handler of the selected tab being left. It runs
// before the one [DocTabs.SetOnSelected] sets.
//
// Since: 2.0
func (t *DocTabs) SetOnUnselected(f func(*TabItem)) {
	own.Check()
	t.onUnselected = f
}

// AddUnselectedListener adds a listener for the selected tab being left. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (t *DocTabs) AddUnselectedListener(f func(*TabItem)) (remove func()) {
	own.Check()
	return t.unselectedListeners.Add(f)
}

// OnClosed returns the handler [DocTabs.SetOnClosed] set, or nil.
//
// Since: 2.0
func (t *DocTabs) OnClosed() func(*TabItem) {
	own.Check()
	return t.onClosed
}

// SetOnClosed sets the handler of a tab the user closed. It is not called for a
// tab that the function from [DocTabs.SetCloseIntercept] took over.
//
// Since: 2.0
func (t *DocTabs) SetOnClosed(f func(*TabItem)) {
	own.Check()
	t.onClosed = f
}

// AddClosedListener adds a listener for a tab the user closed. It
// runs after the handler. remove takes it away again.
//
// Since: 2.0
func (t *DocTabs) AddClosedListener(f func(*TabItem)) (remove func()) {
	own.Check()
	return t.closedListeners.Add(f)
}

// CreateTab returns the function [DocTabs.SetCreateTab] set, or nil.
//
// Since: 2.0
func (t *DocTabs) CreateTab() func() *TabItem {
	own.Check()
	return t.createTab
}

// SetCreateTab sets what makes a tab when the user asks for a new one. It can
// return nil for none. The button for it shows only while there is such a
// function.
//
// Since: 2.0
func (t *DocTabs) SetCreateTab(f func() *TabItem) {
	own.Check()
	had := t.createTab != nil
	t.createTab = f
	if had != (f != nil) {
		intWidget.StateChanged(t, tree.Layout)
	}
}

// CloseIntercept returns the function [DocTabs.SetCloseIntercept] set, or nil.
//
// Since: 2.0
func (t *DocTabs) CloseIntercept() func(*TabItem) {
	own.Check()
	return t.closeIntercept
}

// SetCloseIntercept sets what happens when the user closes a tab, instead of
// removing it. With nil the tab is removed.
//
// Since: 2.0
func (t *DocTabs) SetCloseIntercept(f func(*TabItem)) {
	own.Check()
	t.closeIntercept = f
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *DocTabs) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	th := t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r := &docTabsRenderer{
		baseTabsRenderer: baseTabsRenderer{
			bar:       &bellui.Container{},
			divider:   canvas.NewRectangle(th.Color(theme.ColorNameShadow, v)),
			indicator: canvas.NewRectangle(th.Color(theme.ColorNamePrimary, v)),
		},
		docTabs:  t,
		scroller: NewScroll(&bellui.Container{}),
	}
	r.scroller.SetInert(t.Disabled)
	r.action = r.buildAllTabsButton()
	r.create = r.buildCreateTabsButton()
	r.tabs = t
	setUpTabRow(t, &t.row)
	t.row.Reveal = func(b *tabButton) { intWidget.ScrollToShow(r.scroller, b) }

	r.box = NewHBox(r.create, r.action)
	r.scroller.SetOnScrolled(func(offset geo.Position) {
		r.updateIndicator(false)
	})
	r.updateAllTabs()
	r.updateCreateTab()
	r.updateTabs()
	r.updateIndicator(false)
	r.applyTheme(t)
	r.syncDisabled()
	return r
}

// Disable disables the tabs: no tab can be selected, closed or created by
// the user, the all-tabs menu closes and the bar does not scroll. Every
// widget inside the tabs' content that can be disabled is disabled too,
// including one added while the tabs are disabled.
//
// Since: 1.3
func (t *DocTabs) Disable() {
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
func (t *DocTabs) Enable() {
	t.DisableableWidget.Enable()
	t.syncDisabled()
}

// DisableIndex disables the TabItem at the specified index.
//
// Since: 1.0
func (t *DocTabs) DisableIndex(i int) {
	disableIndex(t, i)
}

// DisableItem disables the specified TabItem.
//
// Since: 1.0
func (t *DocTabs) DisableItem(item *TabItem) {
	disableItem(t, item)
}

// EnableIndex enables the TabItem at the specified index.
//
// Since: 1.0
func (t *DocTabs) EnableIndex(i int) {
	enableIndex(t, i)
}

// EnableItem enables the specified TabItem.
//
// Since: 1.0
func (t *DocTabs) EnableItem(item *TabItem) {
	enableItem(t, item)
}

// Hide hides the widget.
func (t *DocTabs) Hide() {
	if t.popUpMenu != nil {
		t.popUpMenu.Hide()
		t.popUpMenu = nil
	}
	t.BaseWidget.Hide()
}

// MinSize returns the size that this widget should not shrink below
func (t *DocTabs) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *DocTabs) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// Remove tab by value.
// Removing the selected tab selects the tab after it, or the one before when
// it was last, and reports both through OnUnselected and OnSelected.
func (t *DocTabs) Remove(item *TabItem) {
	removeItem(t, item)
	t.Refresh()
	t.syncDisabled()
}

// RemoveIndex removes tab by index.
// Removing the selected tab selects the tab after it, or the one before when
// it was last, and reports both through OnUnselected and OnSelected.
func (t *DocTabs) RemoveIndex(index int) {
	removeIndex(t, index)
	t.Refresh()
	t.syncDisabled()
}

// Select sets the specified TabItem to be selected and its content visible.
func (t *DocTabs) Select(item *TabItem) {
	selectItem(t, item)
	t.Refresh()
}

// SelectIndex sets the TabItem at the specific index to be selected and its content visible.
func (t *DocTabs) SelectIndex(index int) {
	selectIndex(t, index)
}

// Selected returns the currently selected TabItem.
func (t *DocTabs) Selected() *TabItem {
	return selected(t)
}

// SelectedIndex returns the index of the currently selected TabItem.
func (t *DocTabs) SelectedIndex() int {
	return t.selected()
}

// SetItems replaces the tabs. The list the tabs have already does nothing.
func (t *DocTabs) SetItems(items []*TabItem) {
	own.Check()
	if slices.Equal(t.items, items) {
		return
	}
	setItems(t, slices.Clone(items))
	intWidget.StateChanged(t, tree.Layout)
	t.syncDisabled()
}

// SetTabLocation sets the location of the tab bar
func (t *DocTabs) SetTabLocation(l TabLocation) {
	own.Check()
	l = tabsAdjustedLocation(l, t)
	if t.location == l {
		return
	}
	t.location = l
	intWidget.StateChanged(t, tree.Layout)
}

// Show this widget, if it was previously hidden
func (t *DocTabs) Show() {
	t.BaseWidget.Show()
	t.SelectIndex(t.current)
}

func (t *DocTabs) close(item *TabItem) {
	if t.Disabled() {
		return
	}
	if f := t.closeIntercept; f != nil {
		f(item)
	} else {
		t.Remove(item)
		t.fireClosed(item)
	}
}

// syncDisabled brings the widgets inside the tabs' content to the tabs'
// state (intWidget.DisableCascade).
func (t *DocTabs) syncDisabled() {
	t.cascade.Sync(t.Disabled(), tabsContent(t)...)
}

// fireClosed tells the handler and then the listeners that the user closed item.
func (t *DocTabs) fireClosed(item *TabItem) {
	if f := t.onClosed; f != nil {
		f(item)
	}
	t.closedListeners.Each(func(f func(*TabItem)) { f(item) })
}

// fireSelected tells the handler and then the listeners that item was selected.
func (t *DocTabs) fireSelected(item *TabItem) {
	if f := t.onSelected; f != nil {
		f(item)
	}
	t.selectedListeners.Each(func(f func(*TabItem)) { f(item) })
}

// fireUnselected tells the handler and then the listeners that item is not selected any more.
func (t *DocTabs) fireUnselected(item *TabItem) {
	if f := t.onUnselected; f != nil {
		f(item)
	}
	t.unselectedListeners.Each(func(f func(*TabItem)) { f(item) })
}

func (t *DocTabs) tabItems() []*TabItem {
	return t.items
}

func (t *DocTabs) selected() int {
	if len(t.items) == 0 {
		return -1
	}
	return t.current
}

func (t *DocTabs) setItems(items []*TabItem) {
	t.items = items
}

func (t *DocTabs) setSelected(selected int) {
	t.current = selected
}

func (t *DocTabs) setTransitioning(transitioning bool) {
	t.isTransitioning = transitioning
}

func (t *DocTabs) tabLocation() TabLocation {
	return t.location
}

func (t *DocTabs) transitioning() bool {
	return t.isTransitioning
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*docTabsRenderer)(nil)

type docTabsRenderer struct {
	baseTabsRenderer
	docTabs      *DocTabs
	scroller     *Scroll
	box          *bellui.Container
	create       *widget.Button
	lastSelected int

	// barLocation is the location the bar was last built for, and barBuilt
	// whether it has been. The bar is refreshed only when it or the buttons
	// shown change, so a Layout with the same tabs refreshes nothing (#1059).
	barLocation TabLocation
	barBuilt    bool
	// buttonsChanged records that a button's text, icon or state changed
	// since the bar was last laid out.
	buttonsChanged bool
}

func (r *docTabsRenderer) Layout(size geo.Size) {
	defer r.docTabs.row.ItemsChanged(r.docTabs)
	r.updateAllTabs()
	r.updateCreateTab()
	r.updateTabs()
	r.layout(r.docTabs, size)

	// lay out buttons before updating indicator, which is relative to their position
	buttons := r.scroller.Content().(*bellui.Container)
	buttons.Layout().Layout(kids.Of(buttons), buttons.Size())
	r.updateIndicator(r.docTabs.transitioning())

	if r.docTabs.transitioning() {
		r.docTabs.setTransitioning(false)
	}
}

func (r *docTabsRenderer) MinSize() geo.Size {
	return r.minSize(r.docTabs)
}

func (r *docTabsRenderer) HeightForWidth(width float32) float32 {
	if len(r.docTabs.items) == 0 {
		return r.MinSize().Height
	}
	return r.heightForWidth(r.docTabs, width, r.bar.MinSize())
}

func (r *docTabsRenderer) Objects() []core.CanvasObject {
	return r.objects(r.docTabs)
}

func (r *docTabsRenderer) Refresh() {
	r.syncDisabled()
	r.Layout(r.docTabs.Size())

	if c := r.docTabs.current; c != r.lastSelected {
		if c >= 0 && c < len(r.docTabs.items) {
			r.scrollToSelected()
		}
		r.lastSelected = c
	}

	r.refresh(r.docTabs)

	canvas.Refresh(r.docTabs)
}

// syncDisabled brings the bar's own buttons (all tabs, new tab) and the
// content to the tabs' state.
func (r *docTabsRenderer) syncDisabled() {
	off := r.docTabs.Disabled()
	setDisabled(r.action, off)
	setDisabled(r.create, off)
	r.docTabs.syncDisabled()
}

func (r *docTabsRenderer) buildAllTabsButton() (all *widget.Button) {
	all = bellui.With(widget.NewButton("", func() {
		// Show pop up containing all tabs

		items := make([]*bellui.MenuItem, len(r.docTabs.items))
		for i := 0; i < len(r.docTabs.items); i++ {
			index := i // capture
			// FIXME MenuItem doesn't support icons (pre-rebrand tracker #1752)
			items[i] = bellui.NewMenuItem(r.docTabs.items[i].Text, func() {
				r.docTabs.SelectIndex(index)
				if r.docTabs.popUpMenu != nil {
					r.docTabs.popUpMenu.Hide()
					r.docTabs.popUpMenu = nil
				}
			})
			items[i].Checked = index == r.docTabs.current
		}

		r.docTabs.popUpMenu = buildPopUpMenu(r.docTabs, all, items)
	}), func(b *widget.Button) {
		b.SetImportance(widget.LowImportance)
	})

	// Extend before the renderer Hide()/Show()/Refresh()/SetIcon()s it during setup —
	// otherwise those calls hit BaseWidget.super() with a nil impl and log a spurious
	// "ExtendBaseWidget not called" warning (pre-rebrand tracker #388). Mirrors the tab/close buttons.
	return all
}

func (r *docTabsRenderer) buildCreateTabsButton() *widget.Button {
	create := widget.NewButton("", func() {
		if r.docTabs.Disabled() {
			return
		}
		if f := r.docTabs.createTab; f != nil {
			if tab := f(); tab != nil {
				r.docTabs.Append(tab)
				r.docTabs.SelectIndex(len(r.docTabs.items) - 1)
			}
		}
	})
	create.SetImportance(widget.LowImportance)
	return create
}

// buildTabButtons brings the first count tab buttons up to date with their
// items, refreshing only the buttons that changed. It reports whether the
// buttons shown, or their layout, changed.
func (r *docTabsRenderer) buildTabButtons(count int, buttons *bellui.Container) (structural bool) {
	vertical := r.docTabs.location == TabLocationLeading || r.docTabs.location == TabLocationTrailing
	iconPos := buttonIconInline
	if vertical {
		iconPos = buttonIconTop
	}
	if !r.barBuilt || r.barLocation != r.docTabs.location {
		if vertical {
			kids.SetLayout(buttons, layout.NewVBoxLayout())
		} else {
			kids.SetLayout(buttons, layout.NewHBoxLayout())
		}
		structural = true
	}
	structural = structural || len(kids.Of(buttons)) != count

	for i := 0; i < count; i++ {
		item := r.docTabs.items[i]
		changed := false
		if !item.button.belongsTo(r.tabs) {
			item.button = newTabButton(r.tabs, &r.docTabs.row, func() { r.docTabs.Select(item) }, func() { r.docTabs.close(item) })
			if item.disabled {
				item.button.Disable()
			}
			changed = true
		}
		button := item.button
		importance := widget.MediumImportance
		if i == r.docTabs.current {
			importance = widget.HighImportance
		}
		if button.icon != item.Icon || button.iconPosition != iconPos || button.importance != importance ||
			button.text != item.Text || button.textAlignment != bellui.TextAlignLeading {
			button.icon = item.Icon
			button.iconPosition = iconPos
			button.importance = importance
			button.text = item.Text
			button.textAlignment = bellui.TextAlignLeading
			changed = true
		}
		if changed {
			button.Refresh()
			r.buttonsChanged = true
		}
		structural = structural || kids.Of(buttons)[i] != button
	}

	if structural {
		kids.Set(buttons, make([]core.CanvasObject, 0, count))
		for _, item := range r.docTabs.items[:count] {
			kids.Set(buttons, append(kids.Of(buttons), item.button))
		}
	}
	return structural
}

func (r *docTabsRenderer) scrollToSelected() {
	buttons := r.scroller.Content().(*bellui.Container)

	// https://github.com/fyne-io/fyne/issues/3909
	// very dirty temporary fix to this crash!
	if r.docTabs.current < 0 || r.docTabs.current >= len(kids.Of(buttons)) {
		return
	}

	button := kids.Of(buttons)[r.docTabs.current]
	pos := button.Position()
	size := button.Size()
	offset := r.scroller.Offset()
	viewport := r.scroller.Size()
	if r.docTabs.location == TabLocationLeading || r.docTabs.location == TabLocationTrailing {
		if pos.Y < offset.Y {
			offset.Y = pos.Y
		} else if pos.Y+size.Height > offset.Y+viewport.Height {
			offset.Y = pos.Y + size.Height - viewport.Height
		}
	} else {
		if pos.X < offset.X {
			offset.X = pos.X
		} else if pos.X+size.Width > offset.X+viewport.Width {
			offset.X = pos.X + size.Width - viewport.Width
		}
	}
	intWidget.StoreScrollOffset(r.scroller, offset)
	r.updateIndicator(false)
}

func (r *docTabsRenderer) updateIndicator(animate bool) {
	th := r.docTabs.Theme()
	if r.docTabs.current < 0 {
		r.indicator.SetFillColor(color.Transparent)
		r.moveIndicator(geo.NewPos(0, 0), geo.NewSize(0, 0), th, animate)
		return
	}

	vertical := r.docTabs.location == TabLocationLeading || r.docTabs.location == TabLocationTrailing
	along := func(p geo.Position) float32 {
		if vertical {
			return p.Y
		}
		return p.X
	}
	alongSize := func(s geo.Size) float32 {
		if vertical {
			return s.Height
		}
		return s.Width
	}

	// Measured along the bar, in the renderer's coordinates. The tab buttons
	// scroll in a viewport that starts where the scroller sits in the bar:
	// in a right-to-left layout that is after the create and overflow
	// buttons, which are mirrored to the leading edge (#1078).
	var start, length float32
	buttons := kids.Of(r.scroller.Content().(*bellui.Container))
	if r.docTabs.current >= len(buttons) {
		a := r.action
		if a == nil {
			return
		}
		start = along(r.bar.Position().Add(r.box.Position()).Add(a.Position()))
		size := a.Size()
		if minSize := a.MinSize(); minSize.Width > size.Width {
			size = minSize
		}
		length = alongSize(size)
	} else {
		selected := buttons[r.docTabs.current]
		viewStart := along(r.bar.Position().Add(r.scroller.Position()))
		viewEnd := viewStart + alongSize(r.scroller.Size())
		start = viewStart + along(selected.Position()) - along(r.scroller.Offset())
		size := selected.Size()
		if minSize := selected.MinSize(); minSize.Width > size.Width {
			size = minSize
		}
		end := geo.Min(start+alongSize(size), viewEnd)
		start = geo.Max(start, viewStart)
		length = end - start
	}
	if length < 0 { // the selected tab is scrolled out of view
		r.indicator.SetFillColor(color.Transparent)
		r.indicator.Refresh()
		return
	}

	pad := th.Size(theme.SizeNamePadding)
	var indicatorPos geo.Position
	var indicatorSize geo.Size
	switch r.docTabs.location {
	case TabLocationLeading:
		indicatorPos = geo.NewPos(r.bar.MinSize().Width, start)
		indicatorSize = geo.NewSize(pad, length)
	case TabLocationBottom:
		indicatorPos = geo.NewPos(start, r.bar.Position().Y-pad)
		indicatorSize = geo.NewSize(length, pad)
	case TabLocationTrailing:
		indicatorPos = geo.NewPos(r.bar.Position().X-pad, start)
		indicatorSize = geo.NewSize(pad, length)
	default: // TabLocationTop
		indicatorPos = geo.NewPos(start, r.bar.MinSize().Height)
		indicatorSize = geo.NewSize(length, pad)
	}

	r.moveIndicator(indicatorPos, indicatorSize, th, animate)
}

func (r *docTabsRenderer) updateAllTabs() {
	if len(r.docTabs.items) > 0 {
		r.action.Show()
	} else {
		r.action.Hide()
	}
}

func (r *docTabsRenderer) updateCreateTab() {
	if r.docTabs.createTab != nil {
		if icon := theme.ContentAddIcon(); r.create.Icon() != icon {
			r.create.SetIcon(icon) // SetIcon refreshes even when the icon is the same
		}
		r.create.Show()
	} else {
		r.create.Hide()
	}
}

func (r *docTabsRenderer) updateTabs() {
	tabCount := len(r.docTabs.items)
	structural := r.buildTabButtons(tabCount, r.scroller.Content().(*bellui.Container))
	if !structural {
		if r.buttonsChanged {
			// The scroller re-measures and resizes the buttons without
			// refreshing them.
			r.buttonsChanged = false
			r.scroller.Refresh()
		}
		return
	}
	r.barBuilt = true
	r.barLocation = r.docTabs.location
	r.buttonsChanged = false

	// Set layout of tab bar containing tab buttons and overflow action
	if r.docTabs.location == TabLocationLeading || r.docTabs.location == TabLocationTrailing {
		kids.SetLayout(r.bar, layout.NewBorderLayout(nil, r.box, nil, nil))
		intWidget.StoreScrollDirection(r.scroller, ScrollVerticalOnly)
	} else {
		kids.SetLayout(r.bar, layout.NewBorderLayout(nil, nil, nil, r.box))
		intWidget.StoreScrollDirection(r.scroller, ScrollHorizontalOnly)
	}

	kids.Set(r.bar, []core.CanvasObject{r.scroller, r.box})
	r.bar.Refresh()
}
