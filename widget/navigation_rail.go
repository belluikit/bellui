package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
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
	Items      []*NavigationRailItem
	Selected   int       // index of the selected destination; out of range selects nothing
	ShowLabels bool      // show labels below icons
	OnChanged  func(int) `json:"-"`
}

// NewNavigationRail creates a side navigation rail.
func NewNavigationRail(items []*NavigationRailItem, changed func(int)) *NavigationRail {
	n := &NavigationRail{Items: items, ShowLabels: true, OnChanged: changed}
	n.ExtendBaseWidget(n)
	return n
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
	r.Refresh() // populates the item widgets from Items
	return r
}

type navRailItemWidget struct {
	DisableableWidget
	pressTarget
	item      *NavigationRailItem
	selected  bool
	showLabel bool
	onTap     func()
}

func (w *navRailItemWidget) Tapped(ev *event.PointEvent) {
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
		w.Tapped(nil)
	}
}

func (w *navRailItemWidget) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	indicator := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(w.item.Icon)
	icon.FillMode = canvas.ImageFillContain
	label := canvas.NewText(w.item.Label, color.White)
	label.Alignment = bellui.TextAlignCenter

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

	r.indicator.CornerRadius = indicatorH / 2
	r.indicator.Resize(geo.NewSize(indicatorW, indicatorH))
	r.indicator.Move(geo.NewPos(cx-indicatorW/2, railW*0.05))

	r.icon.Resize(geo.NewSize(iconSize, iconSize))
	r.icon.Move(geo.NewPos(cx-iconSize/2, railW*0.1))

	r.label.TextSize = th.Size(theme.SizeNameLabelMedium)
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
	r.label.Text = r.item.item.Label

	if r.item.selected {
		r.indicator.FillColor = th.Color(theme.ColorNameSecondaryContainer, v)
		r.icon.Resource = theme.NewColoredResource(r.item.item.Icon, theme.ColorNameOnSecondaryContainer)
		r.label.Color = th.Color(theme.ColorNameOnSurface, v)
		r.label.TextStyle.Bold = true
	} else {
		r.indicator.FillColor = color.Transparent
		r.icon.Resource = theme.NewColoredResource(r.item.item.Icon, theme.ColorNameOnSurfaceVariant)
		r.label.Color = th.Color(theme.ColorNameOnSurfaceVariant, v)
		r.label.TextStyle.Bold = false
	}
	if r.item.Disabled() {
		// A disabled rail keeps showing which destination is selected, in
		// the disabled colours (#1214).
		if r.item.selected {
			r.indicator.FillColor = th.Color(theme.ColorNameDisabledButton, v)
		}
		r.icon.Resource = theme.NewColoredResource(r.item.item.Icon, theme.ColorNameDisabled)
		r.label.Color = th.Color(theme.ColorNameDisabled, v)
	}

	r.indicator.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
	r.Layout(r.item.Size())
	canvas.Refresh(r.item.super())
}

type navRailRenderer struct {
	internalWidget.BaseRenderer
	bg    *canvas.Rectangle
	items []*navRailItemWidget
	rail  *NavigationRail
}

func (r *navRailRenderer) MinSize() geo.Size {
	th := r.rail.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	itemH := railW * 0.7
	if !r.rail.ShowLabels {
		itemH = railW * 0.6
	}
	return geo.NewSize(railW, float32(len(r.items))*itemH+railW*0.2)
}

func (r *navRailRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	th := r.rail.Theme()
	railW := th.Size(theme.SizeNameNavRailWidth)
	itemH := railW * 0.7
	if !r.rail.ShowLabels {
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
	r.bg.FillColor = th.Color(theme.ColorNameSurfaceContainerMedium, v)
	r.bg.Refresh()

	for i, item := range r.items {
		item.selected = i == r.rail.Selected
		// The items are the rail's own parts: they are disabled with it, so a
		// tap, a press and the accessible select action are refused (#1214).
		item.disabled = r.rail.Disabled()
		item.showLabel = r.rail.ShowLabels
		item.Refresh()
	}
	r.Layout(r.rail.Size())
	canvas.Refresh(r.rail.super())
}

// updateItems re-syncs the drawn item widgets with the rail's current Items,
// the radioGroupRenderer.updateItems pattern (#203, #234): Items is a public
// slice, so it can be appended to, replaced or truncated at any time.
// Surviving widgets are re-pointed at the live item; the tap closures capture
// their index, so a widget never has to move within the row.
func (r *navRailRenderer) updateItems() {
	if len(r.items) > len(r.rail.Items) {
		clear(r.items[len(r.rail.Items):]) // drop the tail's references too
		r.items = r.items[:len(r.rail.Items)]
	}
	for i, item := range r.rail.Items {
		if i == len(r.items) {
			rail, idx := r.rail, i
			w := &navRailItemWidget{
				item: item,
				onTap: func() {
					if rail.Disabled() {
						return
					}
					rail.Selected = idx
					if rail.OnChanged != nil {
						rail.OnChanged(idx)
					}
					rail.Refresh()
				},
			}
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
}
