package widget

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// NavigationBarItem represents a destination in a NavigationBar.
type NavigationBarItem struct {
	Label string
	Icon  bellui.Resource
}

var _ core.Accessible = (*NavigationBar)(nil)

// AccessibleRole returns [core.RoleNavigation].
func (n *NavigationBar) AccessibleRole() core.AccessibleRole { return core.RoleNavigation }

// AccessibleLabel returns an empty string.
func (n *NavigationBar) AccessibleLabel() string { return "" }

// NavigationBar is an MD3 bottom navigation bar with 3-5 destinations.
//
// A disabled bar keeps showing the selected destination, in the disabled
// colours, and refuses every tap and press on its destinations.
type NavigationBar struct {
	DisableableWidget
	items    []*NavigationBarItem
	selected int

	onChanged        func(int)
	changedListeners listen.List[func(int)]
}

// NewNavigationBar creates a bottom navigation bar.
func NewNavigationBar(items []*NavigationBarItem, changed func(int)) *NavigationBar {
	n := &NavigationBar{items: slices.Clone(items), onChanged: changed}
	n.ExtendBaseWidget(n)
	return n
}

// Items is the list of the destinations. It is a copy.
//
// Since: 2.0
func (n *NavigationBar) Items() []*NavigationBarItem {
	own.Check()
	return slices.Clone(n.items)
}

// SetItems replaces the destinations. The index of the selected one stays. The
// items stay the app's own: after changing one in place, call Refresh.
//
// Since: 2.0
func (n *NavigationBar) SetItems(items []*NavigationBarItem) {
	own.Check()
	if slices.Equal(n.items, items) {
		return
	}
	n.items = slices.Clone(items)
	n.stateChanged(tree.Layout)
}

// Selected is the index of the selected destination. One out of range selects
// nothing.
//
// Since: 2.0
func (n *NavigationBar) Selected() int {
	own.Check()
	return n.selected
}

// SetSelected selects the destination at index, or none when it is out of range.
// It reports the change as the user's own does. [NavigationBar.SetSelectedSilently]
// doesn't.
//
// Since: 2.0
func (n *NavigationBar) SetSelected(index int) {
	if n.setSelected(index) {
		n.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (n *NavigationBar) SetSelectedSilently(index int) {
	n.setSelected(index)
}

func (n *NavigationBar) setSelected(index int) (changed bool) {
	own.Check()
	if n.selected == index {
		return false
	}
	n.selected = index
	n.stateChanged(tree.Paint)
	return true
}

// OnChanged is the handler [NavigationBar.SetOnChanged] set, or nil.
//
// Since: 2.0
func (n *NavigationBar) OnChanged() func(int) {
	own.Check()
	return n.onChanged
}

// SetOnChanged sets the one function to call with the index of the destination
// the user picked, also when it was selected already, in place of the one it had.
// It belongs to whoever makes the widget; other code uses
// [NavigationBar.AddChangedListener].
//
// Since: 2.0
func (n *NavigationBar) SetOnChanged(changed func(int)) {
	own.Check()
	n.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the destination
// the user picked, also when it was selected already, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (n *NavigationBar) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return n.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (n *NavigationBar) fireChanged() {
	if f := n.onChanged; f != nil {
		f(n.selected)
	}
	n.changedListeners.Each(func(changed func(int)) { changed(n.selected) })
}

func (n *NavigationBar) MinSize() geo.Size {
	n.ExtendBaseWidget(n)
	return n.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (n *NavigationBar) HeightForWidth(width float32) float32 {
	n.ExtendBaseWidget(n)
	return n.BaseWidget.HeightForWidth(width)
}

func (n *NavigationBar) CreateRenderer() core.WidgetRenderer {
	n.ExtendBaseWidget(n)
	bg := canvas.NewRectangle(color.Transparent)

	r := &navBarRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{bg}),
		bg:           bg,
		bar:          n,
	}
	r.row.Shown = func() []*navBarItemWidget { return r.items }
	r.row.Chosen = func() (*navBarItemWidget, bool) { return itemAt(r.items, n.selected) }
	r.Refresh() // populates the item widgets from Items
	return r
}

// --- internal item widget ---

type navBarItemWidget struct {
	DisableableWidget
	pressTarget
	internalWidget.RowFocus[*navBarItemWidget]
	item     *NavigationBarItem
	selected bool
	onTap    func()
}

func newNavBarItem(item *NavigationBarItem, selected bool, onTap func()) *navBarItemWidget {
	w := &navBarItemWidget{item: item, selected: selected, onTap: onTap}
	w.ExtendBaseWidget(w)
	return w
}

func (w *navBarItemWidget) Tapped(ev *event.PointEvent) {
	dropFocus(w)
	w.pick(ev)
}

// pick selects the destination. ev is nil for a press that is not a tap.
func (w *navBarItemWidget) pick(ev *event.PointEvent) {
	if w.onTap != nil && !w.Disabled() {
		internalWidget.TapPress(&w.pressTarget, ev)
		w.onTap()
	}
}

// HoverIn does nothing: the item is Hoverable for HoverOut.
func (w *navBarItemWidget) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (w *navBarItemWidget) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the item: it gets no MouseUp
// for a release elsewhere.
func (w *navBarItemWidget) HoverOut() {
	internalWidget.CancelPress(&w.pressTarget)
}

// pressShape is the indicator pill, in the colour of the icon it holds.
func (w *navBarItemWidget) pressShape() (internalWidget.PressShape, bool) {
	r, ok := cache.Renderer(w).(*navBarItemRenderer)
	if !ok || w.onTap == nil || w.Disabled() {
		return internalWidget.PressShape{}, false
	}
	return navIndicatorPressShape(w.Theme(), r.indicator, w.selected), true
}

// AccessibleRole returns [core.RoleTab]; the bar hosts one selected destination of N.
func (w *navBarItemWidget) AccessibleRole() core.AccessibleRole { return core.RoleTab }

// AccessibleLabel returns the destination's label.
func (w *navBarItemWidget) AccessibleLabel() string { return w.item.Label }

// AccessibleState reports whether the destination is selected.
func (w *navBarItemWidget) AccessibleState() core.AccessibleState {
	if w.selected {
		return core.StateSelected
	}
	return 0
}

// AccessibleActions returns the "select" action.
func (w *navBarItemWidget) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this destination"}}
}

// PerformAccessibleAction selects the destination like a tap would.
func (w *navBarItemWidget) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		w.pick(nil)
	}
}

func (w *navBarItemWidget) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	indicator := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(w.item.Icon)
	icon.SetFillMode(canvas.ImageFillContain)
	label := canvas.NewText(w.item.Label, color.White)
	label.SetAlignment(bellui.TextAlignCenter)

	r := &navBarItemRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{indicator, internalWidget.AttachPress(&w.pressTarget, w.pressShape), icon, label}),
		indicator:    indicator,
		icon:         icon,
		label:        label,
		item:         w,
	}
	r.Refresh()
	return r
}

type navBarItemRenderer struct {
	internalWidget.BaseRenderer
	indicator *canvas.Rectangle
	icon      *canvas.Image
	label     *canvas.Text
	item      *navBarItemWidget
}

func (r *navBarItemRenderer) MinSize() geo.Size {
	th := r.item.Theme()
	barH := th.Size(theme.SizeNameNavBarHeight)
	return geo.NewSize(barH*0.8, barH)
}

func (r *navBarItemRenderer) Layout(size geo.Size) {
	th := r.item.Theme()
	barH := th.Size(theme.SizeNameNavBarHeight)
	iconSize := th.Size(theme.SizeNameIconSize)
	indicatorW := barH * 0.8
	indicatorH := barH * 0.4
	cx := size.Width / 2

	r.indicator.SetCornerRadius(indicatorH / 2)
	r.indicator.Resize(geo.NewSize(indicatorW, indicatorH))
	r.indicator.Move(geo.NewPos(cx-indicatorW/2, barH*0.15))

	r.icon.Resize(geo.NewSize(iconSize, iconSize))
	r.icon.Move(geo.NewPos(cx-iconSize/2, barH*0.2))

	r.label.SetTextSize(th.Size(theme.SizeNameLabelMedium))
	// Give label full width and let TextAlignCenter handle centering.
	labelH := r.label.MinSize().Height
	r.label.Resize(geo.NewSize(size.Width, labelH))
	r.label.Move(geo.NewPos(0, barH*0.625))
}

func (r *navBarItemRenderer) Refresh() {
	th := r.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// The widget may have been re-pointed at a different item by
	// navBarRenderer.updateItems, so the label text re-syncs like the icon.
	r.label.SetText(r.item.item.Label)

	var iconColor bellui.ThemeColorName
	if r.item.selected {
		r.indicator.SetFillColor(th.Color(theme.ColorNameSecondaryContainer, v))
		iconColor = theme.ColorNameOnSecondaryContainer
		r.label.SetColor(th.Color(theme.ColorNameOnSurface, v))
		style := r.label.TextStyle()
		style.Bold = true
		r.label.SetTextStyle(style)
	} else {
		r.indicator.SetFillColor(color.Transparent)
		iconColor = theme.ColorNameOnSurfaceVariant
		r.label.SetColor(th.Color(theme.ColorNameOnSurfaceVariant, v))
		style := r.label.TextStyle()
		style.Bold = false
		r.label.SetTextStyle(style)
	}
	if r.item.Disabled() {
		// A disabled bar keeps showing which destination is selected, in
		// the disabled colours (#1214).
		if r.item.selected {
			r.indicator.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
		}
		iconColor = theme.ColorNameDisabled
		r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	}

	if r.item.HasFocus {
		r.indicator.SetFillColor(blendColor(r.indicator.FillColor(), theme.StateLayerFocus(th.Color(iconColor, v))))
	}

	r.indicator.Refresh()
	setColoredIcon(r.icon, r.item.item.Icon, iconColor)
	r.label.Refresh()
	r.Layout(r.item.Size())
	canvas.Refresh(r.item.super())
}

// --- bar renderer ---

type navBarRenderer struct {
	internalWidget.BaseRenderer
	bg    *canvas.Rectangle
	items []*navBarItemWidget
	row   focusRow[*navBarItemWidget]
	bar   *NavigationBar
}

func (r *navBarRenderer) MinSize() geo.Size {
	th := r.bar.Theme()
	barH := th.Size(theme.SizeNameNavBarHeight)
	w := float32(0)
	for _, item := range r.items {
		w += item.MinSize().Width
	}
	return geo.NewSize(w, barH)
}

func (r *navBarRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	if len(r.items) == 0 {
		return
	}
	itemWidth := size.Width / float32(len(r.items))
	for i, item := range r.items {
		item.Move(geo.NewPos(float32(i)*itemWidth, 0))
		item.Resize(geo.NewSize(itemWidth, size.Height))
	}

	// Under RTL reflect the item row so the first item sits on the right; each
	// item centres its own icon/label so its internals need no mirroring.
	mirrorIfRTL(r.Objects(), size.Width)
}

func (r *navBarRenderer) Refresh() {
	r.updateItems()
	th := r.bar.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerMedium, v))
	r.bg.Refresh()

	for i, item := range r.items {
		item.selected = i == r.bar.selected
		// The items are the bar's own parts: they are disabled with it, so a
		// tap, a press and the accessible select action are refused (#1214).
		item.disabled = r.bar.Disabled()
		item.Refresh()
	}
	r.Layout(r.bar.Size())
	canvas.Refresh(r.bar.super())
}

// updateItems re-syncs the drawn item widgets with the bar's current items (#203,
// #234). Surviving widgets are re-pointed at the live item; the tap closures capture
// their index, so a widget never has to move within the row.
func (r *navBarRenderer) updateItems() {
	if len(r.items) > len(r.bar.items) {
		clear(r.items[len(r.bar.items):]) // drop the tail's references too
		r.items = r.items[:len(r.bar.items)]
	}
	for i, item := range r.bar.items {
		if i == len(r.items) {
			bar, idx := r.bar, i
			w := newNavBarItem(item, idx == bar.selected, func() {
				if bar.Disabled() {
					return
				}
				bar.selected = idx
				bar.fireChanged()
				bar.Refresh()
			})
			w.RowFocus = navFocus(&r.row, w, func() { w.pick(nil) })
			r.items = append(r.items, w)
			continue
		}
		r.items[i].item = item
	}

	objects := make([]core.CanvasObject, 0, len(r.items)+1)
	objects = append(objects, r.bg)
	for _, item := range r.items {
		objects = append(objects, item)
	}
	r.SetObjects(objects)
	r.row.ItemsChanged(r.bar.super())
}

// itemAt returns the item at index, and whether there is one.
func itemAt[T any](items []T, index int) (item T, ok bool) {
	if index < 0 || index >= len(items) {
		return item, false
	}
	return items[index], true
}

// navFocus is the part of a destination of row that takes the keyboard focus: one
// Tab stop for the row, where Space does what pick does (#2352).
func navFocus[T internalWidget.RowItem](row *focusRow[T], item T, pick func()) internalWidget.RowFocus[T] {
	return internalWidget.RowFocus[T]{Row: row, Item: item, Press: pick}
}
