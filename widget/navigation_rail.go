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

// NavigationRailItem represents a destination in a NavigationRail.
type NavigationRailItem struct {
	Label string
	Icon  bellui.Resource
}

var _ core.Accessible = (*NavigationRail)(nil)

// AccessibleRole returns [core.RoleNavigation].
func (n *NavigationRail) AccessibleRole() core.AccessibleRole { return core.RoleNavigation }

// AccessibleLabel returns an empty string.
func (n *NavigationRail) AccessibleLabel() string { return "" }

// NavigationRail is an MD3 side navigation rail with 3-7 destinations.
//
// A disabled rail keeps showing the selected destination, in the disabled
// colours, and refuses every tap and press on its destinations.
type NavigationRail struct {
	DisableableWidget
	items      []*NavigationRailItem
	selected   int
	showLabels bool

	onChanged        func(int)
	changedListeners listen.List[func(int)]
}

// NewNavigationRail creates a side navigation rail.
func NewNavigationRail(items []*NavigationRailItem, changed func(int)) *NavigationRail {
	n := &NavigationRail{items: slices.Clone(items), showLabels: true, onChanged: changed}
	n.ExtendBaseWidget(n)
	return n
}

// Items is the list of the destinations. It is a copy.
//
// Since: 2.0
func (n *NavigationRail) Items() []*NavigationRailItem {
	own.Check()
	return slices.Clone(n.items)
}

// SetItems replaces the destinations. The index of the selected one stays. The
// items stay the app's own: after changing one in place, call Refresh.
//
// Since: 2.0
func (n *NavigationRail) SetItems(items []*NavigationRailItem) {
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
func (n *NavigationRail) Selected() int {
	own.Check()
	return n.selected
}

// SetSelected selects the destination at index, or none when it is out of range.
// It reports the change as the user's own does. [NavigationRail.SetSelectedSilently]
// doesn't.
//
// Since: 2.0
func (n *NavigationRail) SetSelected(index int) {
	if n.setSelected(index) {
		n.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (n *NavigationRail) SetSelectedSilently(index int) {
	n.setSelected(index)
}

func (n *NavigationRail) setSelected(index int) (changed bool) {
	own.Check()
	if n.selected == index {
		return false
	}
	n.selected = index
	n.stateChanged(tree.Paint)
	return true
}

// ShowLabels is whether the labels are shown below the icons.
//
// Since: 2.0
func (n *NavigationRail) ShowLabels() bool {
	own.Check()
	return n.showLabels
}

// SetShowLabels shows the labels below the icons, as they are at first, or hides
// them.
//
// Since: 2.0
func (n *NavigationRail) SetShowLabels(show bool) {
	own.Check()
	if n.showLabels == show {
		return
	}
	n.showLabels = show
	n.stateChanged(tree.Layout)
}

// OnChanged is the handler [NavigationRail.SetOnChanged] set, or nil.
//
// Since: 2.0
func (n *NavigationRail) OnChanged() func(int) {
	own.Check()
	return n.onChanged
}

// SetOnChanged sets the one function to call with the index of the destination
// the user picked, also when it was selected already, in place of the one it had.
// It belongs to whoever makes the widget; other code uses
// [NavigationRail.AddChangedListener].
//
// Since: 2.0
func (n *NavigationRail) SetOnChanged(changed func(int)) {
	own.Check()
	n.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the destination
// the user picked, also when it was selected already, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (n *NavigationRail) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return n.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (n *NavigationRail) fireChanged() {
	if f := n.onChanged; f != nil {
		f(n.selected)
	}
	n.changedListeners.Each(func(changed func(int)) { changed(n.selected) })
}

func (n *NavigationRail) MinSize() geo.Size {
	n.ExtendBaseWidget(n)
	return n.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (n *NavigationRail) HeightForWidth(width float32) float32 {
	n.ExtendBaseWidget(n)
	return n.BaseWidget.HeightForWidth(width)
}

func (n *NavigationRail) CreateRenderer() core.WidgetRenderer {
	n.ExtendBaseWidget(n)
	bg := canvas.NewRectangle(color.Transparent)

	r := &navRailRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{bg}),
		bg:           bg,
		rail:         n,
	}
	r.row.Shown = func() []*navRailItemWidget { return r.items }
	r.row.Chosen = func() (*navRailItemWidget, bool) { return itemAt(r.items, n.selected) }
	r.Refresh() // populates the item widgets from Items
	return r
}

type navRailItemWidget struct {
	DisableableWidget
	pressTarget
	internalWidget.RowFocus[*navRailItemWidget]
	item      *NavigationRailItem
	selected  bool
	showLabel bool
	onTap     func()
}

func (w *navRailItemWidget) Tapped(ev *event.PointEvent) {
	dropFocus(w)
	w.pick(ev)
}

// pick selects the destination. ev is nil for a press that is not a tap.
func (w *navRailItemWidget) pick(ev *event.PointEvent) {
	if w.onTap != nil && !w.Disabled() {
		internalWidget.TapPress(&w.pressTarget, ev)
		w.onTap()
	}
}

// HoverIn does nothing: the item is Hoverable for HoverOut.
func (w *navRailItemWidget) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (w *navRailItemWidget) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the item: it gets no MouseUp
// for a release elsewhere.
func (w *navRailItemWidget) HoverOut() {
	internalWidget.CancelPress(&w.pressTarget)
}

// pressShape is the indicator pill, in the colour of the icon it holds.
func (w *navRailItemWidget) pressShape() (internalWidget.PressShape, bool) {
	r, ok := cache.Renderer(w).(*navRailItemRenderer)
	if !ok || w.onTap == nil || w.Disabled() {
		return internalWidget.PressShape{}, false
	}
	return navIndicatorPressShape(w.Theme(), r.indicator, w.selected), true
}

// AccessibleRole returns [core.RoleTab]; the rail hosts one selected destination of N.
func (w *navRailItemWidget) AccessibleRole() core.AccessibleRole { return core.RoleTab }

// AccessibleLabel returns the destination's label.
func (w *navRailItemWidget) AccessibleLabel() string { return w.item.Label }

// AccessibleState reports whether the destination is selected.
func (w *navRailItemWidget) AccessibleState() core.AccessibleState {
	if w.selected {
		return core.StateSelected
	}
	return 0
}

// AccessibleActions returns the "select" action.
func (w *navRailItemWidget) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this destination"}}
}

// PerformAccessibleAction selects the destination like a tap would.
func (w *navRailItemWidget) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		w.pick(nil)
	}
}

func (w *navRailItemWidget) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	indicator := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(w.item.Icon)
	icon.SetFillMode(canvas.ImageFillContain)
	label := canvas.NewText(w.item.Label, color.White)
	label.SetAlignment(bellui.TextAlignCenter)

	r := &navRailItemRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{indicator, internalWidget.AttachPress(&w.pressTarget, w.pressShape), icon, label}),
		indicator:    indicator,
		icon:         icon,
		label:        label,
		item:         w,
	}
	r.Refresh()
	return r
}

type navRailItemRenderer struct {
	internalWidget.BaseRenderer
	indicator *canvas.Rectangle
	icon      *canvas.Image
	label     *canvas.Text
	item      *navRailItemWidget
}

func (r *navRailItemRenderer) MinSize() geo.Size {
	th := r.item.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	if r.item.showLabel {
		return geo.NewSize(railW, railW*0.7)
	}
	return geo.NewSize(railW, railW*0.6)
}

func (r *navRailItemRenderer) Layout(size geo.Size) {
	th := r.item.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	iconSize := th.Size(theme.SizeNameIconSize)
	indicatorW := railW * 0.7
	indicatorH := railW * 0.4
	cx := size.Width / 2

	r.indicator.SetCornerRadius(indicatorH / 2)
	r.indicator.Resize(geo.NewSize(indicatorW, indicatorH))
	r.indicator.Move(geo.NewPos(cx-indicatorW/2, railW*0.05))

	r.icon.Resize(geo.NewSize(iconSize, iconSize))
	r.icon.Move(geo.NewPos(cx-iconSize/2, railW*0.1))

	r.label.SetTextSize(th.Size(theme.SizeNameLabelMedium))
	if r.item.showLabel {
		labelH := r.label.MinSize().Height
		r.label.Resize(geo.NewSize(size.Width, labelH))
		r.label.Move(geo.NewPos(0, railW*0.475))
		r.label.Show()
	} else {
		r.label.Hide()
	}
}

func (r *navRailItemRenderer) Refresh() {
	th := r.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// The widget may have been re-pointed at a different item by
	// navRailRenderer.updateItems, so the label text re-syncs like the icon.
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
		// A disabled rail keeps showing which destination is selected, in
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

type navRailRenderer struct {
	internalWidget.BaseRenderer
	bg    *canvas.Rectangle
	items []*navRailItemWidget
	row   focusRow[*navRailItemWidget]
	rail  *NavigationRail
}

func (r *navRailRenderer) MinSize() geo.Size {
	th := r.rail.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	itemH := railW * 0.7
	if !r.rail.showLabels {
		itemH = railW * 0.6
	}
	return geo.NewSize(railW, float32(len(r.items))*itemH+railW*0.2)
}

func (r *navRailRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	th := r.rail.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	itemH := railW * 0.7
	if !r.rail.showLabels {
		itemH = railW * 0.6
	}
	y := railW * 0.15
	for _, item := range r.items {
		item.Move(geo.NewPos(0, y))
		item.Resize(geo.NewSize(size.Width, itemH))
		y += itemH
	}
}

func (r *navRailRenderer) Refresh() {
	r.updateItems()
	th := r.rail.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerMedium, v))
	r.bg.Refresh()

	for i, item := range r.items {
		item.selected = i == r.rail.selected
		// The items are the rail's own parts: they are disabled with it, so a
		// tap, a press and the accessible select action are refused (#1214).
		item.disabled = r.rail.Disabled()
		item.showLabel = r.rail.showLabels
		item.Refresh()
	}
	r.Layout(r.rail.Size())
	canvas.Refresh(r.rail.super())
}

// updateItems re-syncs the drawn item widgets with the rail's current items (#203,
// #234). Surviving widgets are re-pointed at the live item; the tap closures capture
// their index, so a widget never has to move within the row.
func (r *navRailRenderer) updateItems() {
	if len(r.items) > len(r.rail.items) {
		clear(r.items[len(r.rail.items):]) // drop the tail's references too
		r.items = r.items[:len(r.rail.items)]
	}
	for i, item := range r.rail.items {
		if i == len(r.items) {
			rail, idx := r.rail, i
			w := &navRailItemWidget{
				item: item,
				onTap: func() {
					if rail.Disabled() {
						return
					}
					rail.selected = idx
					rail.fireChanged()
					rail.Refresh()
				},
			}
			w.RowFocus = navFocus(&r.row, w, func() { w.pick(nil) })
			w.ExtendBaseWidget(w)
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
	r.row.ItemsChanged(r.rail.super())
}
