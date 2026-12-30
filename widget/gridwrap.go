package widget

import (
	"fmt"
	"math"
	"sort"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with interfaces.
var (
	_ core.Widget     = (*GridWrap)(nil)
	_ event.Focusable = (*GridWrap)(nil)
)

// GridWrapItemID is the ID of an individual item in the GridWrap widget.
//
// Since: 1.0
type GridWrapItemID = int

// GridWrap is a widget with an API very similar to widget.List,
// that lays out items in a scrollable wrapping grid similar to container.NewGridWrap.
// It caches and reuses widgets for performance.
//
// Since: 1.0
type GridWrap struct {
	BaseWidget

	length     func() int
	createItem func() core.CanvasObject
	updateItem func(id GridWrapItemID, item core.CanvasObject)

	onSelected          func(id GridWrapItemID)
	selectedListeners   listen.List[func(id GridWrapItemID)]
	onUnselected        func(id GridWrapItemID)
	unselectedListeners listen.List[func(id GridWrapItemID)]

	currentFocus  ListItemID
	focused       bool
	scroller      *widget.Scroll
	selected      []GridWrapItemID
	itemMin       geo.Size
	offsetY       float32
	offsetUpdated func(geo.Position)
	colCountCache int
	minSizeCache  geo.Size
}

// NewGridWrap creates and returns a GridWrap widget for displaying items in
// a wrapping grid layout with scrolling and caching for performance.
//
// Since: 1.0
func NewGridWrap(length func() int, createItem func() core.CanvasObject, updateItem func(GridWrapItemID, core.CanvasObject)) *GridWrap {
	gwList := &GridWrap{length: length, createItem: createItem, updateItem: updateItem}
	gwList.ExtendBaseWidget(gwList)
	return gwList
}

// Length is the function that says how many items there are, or nil.
//
// Since: 2.0
func (l *GridWrap) Length() func() int {
	own.Check()
	return l.length
}

// SetLength sets the function that says how many items there are. Call Refresh
// when it would answer something else than before.
//
// Since: 2.0
func (l *GridWrap) SetLength(length func() int) {
	own.Check()
	if l.length == nil && length == nil {
		return
	}
	l.length = length
	l.minSizeCache = geo.Size{}
	l.stateChanged(tree.Layout)
}

// CreateItem is the function that makes the object an item is shown with, or nil.
//
// Since: 2.0
func (l *GridWrap) CreateItem() func() core.CanvasObject {
	own.Check()
	return l.createItem
}

// SetCreateItem sets the function that makes the object an item is shown with.
// The GridWrap makes only as many as it shows, and uses them again for other
// items. Setting it lets go of those made before. When UpdateItem has to change
// with it, set both one after the other: the new objects are made for the next
// frame.
//
// Since: 2.0
func (l *GridWrap) SetCreateItem(createItem func() core.CanvasObject) {
	own.Check()
	if l.createItem == nil && createItem == nil {
		return
	}
	l.createItem = createItem
	l.dropItems()
	l.stateChanged(tree.Layout)
}

// UpdateItem is the function that fills in an object of CreateItem, or nil.
//
// Since: 2.0
func (l *GridWrap) UpdateItem() func(id GridWrapItemID, item core.CanvasObject) {
	own.Check()
	return l.updateItem
}

// SetUpdateItem sets the function that fills in an object of CreateItem for the
// item it is to show. It should change that object only, and nothing else of the
// GridWrap.
//
// Since: 2.0
func (l *GridWrap) SetUpdateItem(updateItem func(id GridWrapItemID, item core.CanvasObject)) {
	own.Check()
	if l.updateItem == nil && updateItem == nil {
		return
	}
	l.updateItem = updateItem
	l.stateChanged(tree.Paint)
}

// OnSelected is the handler [GridWrap.SetOnSelected] set, or nil.
//
// Since: 2.0
func (l *GridWrap) OnSelected() func(id GridWrapItemID) {
	own.Check()
	return l.onSelected
}

// SetOnSelected sets the one function to call with an item that was selected, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [GridWrap.AddSelectedListener].
//
// Since: 2.0
func (l *GridWrap) SetOnSelected(selected func(id GridWrapItemID)) {
	own.Check()
	l.onSelected = selected
}

// AddSelectedListener adds a function to call with an item that was selected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (l *GridWrap) AddSelectedListener(selected func(id GridWrapItemID)) (remove func()) {
	own.Check()
	return l.selectedListeners.Add(selected)
}

// OnUnselected is the handler [GridWrap.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (l *GridWrap) OnUnselected() func(id GridWrapItemID) {
	own.Check()
	return l.onUnselected
}

// SetOnUnselected sets the one function to call with an item that was unselected,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [GridWrap.AddUnselectedListener].
//
// Since: 2.0
func (l *GridWrap) SetOnUnselected(unselected func(id GridWrapItemID)) {
	own.Check()
	l.onUnselected = unselected
}

// AddUnselectedListener adds a function to call with an item that was unselected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (l *GridWrap) AddUnselectedListener(unselected func(id GridWrapItemID)) (remove func()) {
	own.Check()
	return l.unselectedListeners.Add(unselected)
}

// fireSelected tells the handler and then the listeners.
func (l *GridWrap) fireSelected(id GridWrapItemID) {
	if f := l.onSelected; f != nil {
		f(id)
	}
	l.selectedListeners.Each(func(selected func(id GridWrapItemID)) { selected(id) })
}

// fireUnselected tells the handler and then the listeners.
func (l *GridWrap) fireUnselected(id GridWrapItemID) {
	if f := l.onUnselected; f != nil {
		f(id)
	}
	l.unselectedListeners.Each(func(unselected func(id GridWrapItemID)) { unselected(id) })
}

// dropItems lets go of the objects CreateItem made, shown or kept for later.
func (l *GridWrap) dropItems() {
	if l.scroller == nil {
		return
	}
	lo := l.scroller.Content().(*bellui.Container).Layout().(*gridWrapLayout)
	for _, shown := range lo.visible {
		unfocusInside(l.super(), shown.item)
	}
	clear(lo.visible)
	lo.visible = lo.visible[:0]
	lo.itemPool.drain()
}

// AccessibleRole returns [core.RoleList].
func (l *GridWrap) AccessibleRole() core.AccessibleRole { return core.RoleList }

// AccessibleLabel returns an empty string; realized items provide their own semantics.
func (l *GridWrap) AccessibleLabel() string { return "" }

// NewGridWrapWithData creates a new GridWrap widget that will display the contents of the provided data.
//
// Since: 1.0
func NewGridWrapWithData(data binding.DataList, createItem func() core.CanvasObject, updateItem func(binding.DataItem, core.CanvasObject)) *GridWrap {
	gwList := NewGridWrap(
		data.Length,
		createItem,
		func(i GridWrapItemID, o core.CanvasObject) {
			item, err := data.GetItem(i)
			if err != nil {
				bellui.LogError(fmt.Sprintf("Error getting data item %d", i), err)
				return
			}
			updateItem(item, o)
		},
	)

	data.AddListener(binding.NewDataListener(gwList.Refresh))
	return gwList
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (l *GridWrap) CreateRenderer() core.WidgetRenderer {
	l.ExtendBaseWidget(l)

	if f := l.createItem; f != nil && l.itemMin.IsZero() {
		l.itemMin = measureTemplate(createItemAndApplyThemeScope(f, l))
	}

	layout := bellui.NewContainer(newGridWrapLayout(l))
	l.scroller = widget.NewVScroll(layout)
	layout.Resize(layout.MinSize())

	return newGridWrapRenderer([]core.CanvasObject{l.scroller}, l, l.scroller, layout)
}

// FocusGained is called after this GridWrap has gained focus.
func (l *GridWrap) FocusGained() {
	l.focused = true
	l.RefreshItem(l.currentFocus)
}

// FocusLost is called after this GridWrap has lost focus.
func (l *GridWrap) FocusLost() {
	l.focused = false
	l.RefreshItem(l.currentFocus)
}

// MinSize returns the size that this widget should not shrink below.
func (l *GridWrap) MinSize() geo.Size {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (l *GridWrap) HeightForWidth(width float32) float32 {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.HeightForWidth(width)
}

func (l *GridWrap) scrollTo(id GridWrapItemID) {
	if l.scroller == nil {
		return
	}

	pad := l.Theme().Size(theme.SizeNamePadding)
	row := math.Floor(float64(id) / float64(l.ColumnCount()))
	y := float32(row)*l.itemMin.Height + float32(row)*pad
	if y < l.scroller.Offset().Y {
		widget.StoreScrollOffset(l.scroller, geo.NewPos(l.scroller.Offset().X, y))
	} else if size := l.scroller.Size(); y+l.itemMin.Height > l.scroller.Offset().Y+size.Height {
		widget.StoreScrollOffset(l.scroller, geo.NewPos(l.scroller.Offset().X, y+l.itemMin.Height-size.Height))
	}
	l.offsetUpdated(l.scroller.Offset())
}

// RefreshItem refreshes a single item, specified by the item ID passed in.
//
// Since: 1.0
func (l *GridWrap) RefreshItem(id GridWrapItemID) {
	l.minSizeCache = geo.Size{}
	if l.scroller == nil {
		return
	}
	l.BaseWidget.Refresh()
	lo := l.scroller.Content().(*bellui.Container).Layout().(*gridWrapLayout)
	item, ok := lo.searchVisible(lo.visible, id)
	if ok {
		lo.setupGridItem(item, id, l.focused && l.currentFocus == id)
	}
}

// focusedItemObject returns the realized gridWrapItem for the currently focused
// cell, or nil when it is not currently laid out. It lets keyboard activation
// report the same item object the pointer path hit-tests (pre-rebrand tracker #834).
func (l *GridWrap) focusedItemObject() core.CanvasObject {
	if l.scroller == nil {
		return nil
	}
	cont, ok := l.scroller.Content().(*bellui.Container)
	if !ok {
		return nil
	}
	lo, ok := cont.Layout().(*gridWrapLayout)
	if !ok {
		return nil
	}
	if item, ok := lo.searchVisible(lo.visible, l.currentFocus); ok {
		return item
	}
	return nil
}

// Resize is called when this GridWrap should change size. We refresh to ensure invisible items are drawn.
func (l *GridWrap) Resize(s geo.Size) {
	// Resized by hand, outside a layout walk, the items are placed in the
	// grid's own direction (#749). Inside a walk the direction is already
	// ambient and this costs no lookup.
	if !dirhook.InUse() {
		l.resize(s)
		return
	}
	inDirectionOf(l.super(), func() { l.resize(s) })
}

func (l *GridWrap) resize(s geo.Size) {
	oldColCount := l.ColumnCount()
	oldHeight := l.size.Height
	l.colCountCache = 0
	l.BaseWidget.Resize(s)
	newColCount := l.ColumnCount()

	if oldColCount == newColCount && oldHeight == s.Height {
		// no content update needed if resizing only horizontally and col count is unchanged
		return
	}

	if l.scroller != nil {
		l.offsetUpdated(l.scroller.Offset())
		l.scroller.Content().(*bellui.Container).Layout().(*gridWrapLayout).updateGrid(true)
	}
}

// Select adds the item identified by the given ID to the selection.
func (l *GridWrap) Select(id GridWrapItemID) {
	if len(l.selected) > 0 && id == l.selected[0] {
		return
	}
	length := 0
	if f := l.length; f != nil {
		length = f()
	}
	if id < 0 || id >= length {
		return
	}
	old := l.selected
	l.selected = []GridWrapItemID{id}
	defer func() {
		if len(old) > 0 {
			l.fireUnselected(old[0])
		}
		l.fireSelected(id)
	}()
	l.scrollTo(id)
	l.Refresh()
}

// ScrollTo scrolls to the item represented by id
func (l *GridWrap) ScrollTo(id GridWrapItemID) {
	length := 0
	if f := l.length; f != nil {
		length = f()
	}
	if id < 0 || id >= length {
		return
	}
	l.scrollTo(id)
	l.Refresh()
}

// ScrollToBottom scrolls to the end of the list
func (l *GridWrap) ScrollToBottom() {
	l.scroller.ScrollToBottom()
	l.offsetUpdated(l.scroller.Offset())
}

// ScrollToTop scrolls to the start of the list
func (l *GridWrap) ScrollToTop() {
	l.scroller.ScrollToTop()
	l.offsetUpdated(l.scroller.Offset())
}

// ScrollToOffset scrolls the list to the given offset position
func (l *GridWrap) ScrollToOffset(offset float32) {
	if l.scroller == nil {
		return
	}
	if offset < 0 {
		offset = 0
	}
	contentHeight := l.contentMinSize().Height
	if l.Size().Height >= contentHeight {
		return // content fully visible - no need to scroll
	}
	if offset > contentHeight {
		offset = contentHeight
	}
	l.scroller.ScrollToOffset(geo.NewPos(0, offset))
	l.offsetUpdated(l.scroller.Offset())
}

// TypedKey is called if a key event happens while this GridWrap is focused.
func (l *GridWrap) TypedKey(ev *event.KeyEvent) {
	switch ev.Name {
	case event.KeySpace:
		l.Select(l.currentFocus)
		// Report the realized item object (RoleListItem) so keyboard activation
		// matches the pointer path for autocapture (pre-rebrand tracker #834, pre-rebrand tracker #700).
		if item := l.focusedItemObject(); item != nil {
			core.NotifyActivation(item, true)
		}
	case event.KeyDown:
		count := 0
		if f := l.length; f != nil {
			count = f()
		}
		l.RefreshItem(l.currentFocus)
		l.currentFocus += l.ColumnCount()
		if l.currentFocus >= count-1 {
			l.currentFocus = count - 1
		}
		l.scrollTo(l.currentFocus)
		l.RefreshItem(l.currentFocus)
	case event.KeyLeft:
		// Under RTL the visual reading order is reversed, so the left arrow
		// advances to the next item rather than the previous one.
		if isRTLAt(l.super()) {
			l.focusNextItem()
		} else {
			l.focusPrevItem()
		}
	case event.KeyRight:
		if isRTLAt(l.super()) {
			l.focusPrevItem()
		} else {
			l.focusNextItem()
		}
	case event.KeyUp:
		if l.currentFocus <= 0 {
			return
		}
		l.RefreshItem(l.currentFocus)
		l.currentFocus -= l.ColumnCount()
		if l.currentFocus < 0 {
			l.currentFocus = 0
		}
		l.scrollTo(l.currentFocus)
		l.RefreshItem(l.currentFocus)
	}
}

// focusPrevItem moves keyboard focus to the preceding item (the visual left
// neighbour under LTR), clamped at the first item.
func (l *GridWrap) focusPrevItem() {
	if l.currentFocus <= 0 {
		return
	}
	l.RefreshItem(l.currentFocus)
	l.currentFocus--
	l.scrollTo(l.currentFocus)
	l.RefreshItem(l.currentFocus)
}

// focusNextItem moves keyboard focus to the following item (the visual right
// neighbour under LTR), clamped at the last item.
func (l *GridWrap) focusNextItem() {
	if f := l.length; f != nil && l.currentFocus >= f()-1 {
		return
	}
	l.RefreshItem(l.currentFocus)
	l.currentFocus++
	l.scrollTo(l.currentFocus)
	l.RefreshItem(l.currentFocus)
}

// TypedRune is called if a text event happens while this GridWrap is focused.
func (l *GridWrap) TypedRune(_ rune) {
	// intentionally left blank
}

// GetScrollOffset returns the current scroll offset position
func (l *GridWrap) GetScrollOffset() float32 {
	return l.offsetY
}

// Unselect removes the item identified by the given ID from the selection.
func (l *GridWrap) Unselect(id GridWrapItemID) {
	if len(l.selected) == 0 || l.selected[0] != id {
		return
	}

	l.selected = nil
	l.Refresh()
	l.fireUnselected(id)
}

// UnselectAll removes all items from the selection.
func (l *GridWrap) UnselectAll() {
	if len(l.selected) == 0 {
		return
	}

	selected := l.selected
	l.selected = nil
	l.Refresh()
	for _, id := range selected {
		l.fireUnselected(id)
	}
}

// Refresh causes this GridWrap to be redrawn in its current state.
func (l *GridWrap) Refresh() {
	l.minSizeCache = geo.Size{}
	l.BaseWidget.Refresh()
}

func (l *GridWrap) contentMinSize() geo.Size {
	if !l.minSizeCache.IsZero() {
		return l.minSizeCache
	}

	if l.length == nil {
		return geo.NewSize(0, 0)
	}

	size := geo.NewSize(l.itemMin.Width, l.rowsHeight(l.ColumnCount()))
	l.minSizeCache = size
	return size
}

// rowsHeight is the height of all rows when they have cols columns.
func (l *GridWrap) rowsHeight(cols int) float32 {
	padding := l.Theme().Size(theme.SizeNamePadding)
	rows := float32(math.Ceil(float64(l.length()) / float64(cols)))
	return (l.itemMin.Height+padding)*rows - padding
}

// columnsIn is how many columns fit in width, at least one.
func (l *GridWrap) columnsIn(width float32) int {
	if width <= l.itemMin.Width {
		return 1
	}
	padding := l.Theme().Size(theme.SizeNamePadding)
	return int(math.Floor(float64(width+padding) / float64(l.itemMin.Width+padding)))
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*gridWrapRenderer)(nil)

type gridWrapRenderer struct {
	objects []core.CanvasObject

	list     *GridWrap
	scroller *widget.Scroll
	layout   *bellui.Container
}

func newGridWrapRenderer(objects []core.CanvasObject, l *GridWrap, scroller *widget.Scroll, layout *bellui.Container) *gridWrapRenderer {
	lr := &gridWrapRenderer{objects: objects, list: l, scroller: scroller, layout: layout}
	lr.scroller.SetOnScrolled(l.offsetUpdated)
	return lr
}

func (l *gridWrapRenderer) Layout(size geo.Size) {
	l.scroller.Resize(size)
}

func (l *gridWrapRenderer) MinSize() geo.Size {
	return l.scroller.MinSize().Max(l.list.itemMin)
}

func (l *gridWrapRenderer) Refresh() {
	itemMin := geo.Size{}
	if f := l.list.createItem; f != nil {
		itemMin = measureTemplate(createItemAndApplyThemeScope(f, l.list))
	}
	if itemMin != l.list.itemMin {
		l.list.itemMin = itemMin
		l.list.colCountCache = 0
	}
	l.list.minSizeCache = geo.Size{}
	// Outside a layout walk (a data change, an arrow key), so lay out in the
	// grid's own direction (#696).
	inDirectionOf(l.list.super(), func() {
		l.Layout(l.list.Size())
		l.scroller.Refresh()
		l.layout.Layout().(*gridWrapLayout).updateGrid(false)
	})
	canvas.Refresh(l.list)
}

func (l *gridWrapRenderer) Destroy() {
}

func (l *gridWrapRenderer) Objects() []core.CanvasObject {
	return l.objects
}

// Declare conformity with interfaces.
var (
	_ core.Widget     = (*gridWrapItem)(nil)
	_ event.Tappable  = (*gridWrapItem)(nil)
	_ event.Hoverable = (*gridWrapItem)(nil)
)

type gridWrapItem struct {
	BaseWidget
	pressTarget

	onTapped          func()
	background        *canvas.Rectangle
	child             core.CanvasObject
	hovered, selected bool
}

func newGridWrapItem(child core.CanvasObject, tapped func()) *gridWrapItem {
	gw := &gridWrapItem{
		child:    child,
		onTapped: tapped,
	}

	gw.ExtendBaseWidget(gw)
	return gw
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (gw *gridWrapItem) CreateRenderer() core.WidgetRenderer {
	gw.ExtendBaseWidget(gw)
	th := gw.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	gw.background = canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	gw.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	gw.background.Hide()

	ripple := widget.AttachPress(&gw.pressTarget, gw.pressShape)
	objects := []core.CanvasObject{gw.background, ripple, gw.child}

	return &gridWrapItemRenderer{widget.NewBaseRenderer(objects), gw}
}

// MinSize returns the size that this widget should not shrink below.
func (gw *gridWrapItem) MinSize() geo.Size {
	gw.ExtendBaseWidget(gw)
	return gw.BaseWidget.MinSize()
}

func (gw *gridWrapItem) HeightForWidth(width float32) float32 {
	gw.ExtendBaseWidget(gw)
	return gw.BaseWidget.HeightForWidth(width)
}

// HoverIn is called when a desktop pointer enters the widget.
func (gw *gridWrapItem) HoverIn(*event.HoverEvent) {
	gw.hovered = true
	gw.Refresh()
}

// HoverMoved is called when a desktop pointer hovers over the widget.
func (gw *gridWrapItem) HoverMoved(*event.HoverEvent) {
}

// HoverOut is called when a desktop pointer exits the widget.
func (gw *gridWrapItem) HoverOut() {
	gw.hovered = false
	widget.CancelPress(&gw.pressTarget)
	gw.Refresh()
}

// Tapped is called when a pointer tapped event is captured and triggers any tap handler.
func (gw *gridWrapItem) Tapped(ev *event.PointEvent) {
	if gw.onTapped != nil {
		widget.TapPress(&gw.pressTarget, ev)
		gw.selected = true
		gw.Refresh()
		gw.onTapped()
	}
}

// pressShape is the whole cell, while it has a tap handler.
func (gw *gridWrapItem) pressShape() (widget.PressShape, bool) {
	if gw.onTapped == nil {
		return widget.PressShape{}, false
	}
	return rowPressShape(gw.Theme(), gw.Size()), true
}

// AccessibleRole returns [core.RoleListItem].
func (gw *gridWrapItem) AccessibleRole() core.AccessibleRole { return core.RoleListItem }

// AccessibleLabel returns an empty string; the item's template content
// provides its own semantics as child nodes.
func (gw *gridWrapItem) AccessibleLabel() string { return "" }

// AccessibleState reports whether the cell is selected.
func (gw *gridWrapItem) AccessibleState() core.AccessibleState {
	if gw.selected {
		return core.StateSelected
	}
	return 0
}

// AccessibleActions returns the "select" action.
func (gw *gridWrapItem) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this item"}}
}

// PerformAccessibleAction selects the cell like a tap would.
func (gw *gridWrapItem) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		gw.Tapped(nil)
	}
}

// Declare conformity with the WidgetRenderer interface.
var _ core.WidgetRenderer = (*gridWrapItemRenderer)(nil)

type gridWrapItemRenderer struct {
	widget.BaseRenderer

	item *gridWrapItem
}

// MinSize calculates the minimum size of a listItem.
// This is based on the size of the status indicator and the size of the child object.
func (gw *gridWrapItemRenderer) MinSize() geo.Size {
	return gw.item.child.MinSize()
}

// Layout the components of the listItem widget.
func (gw *gridWrapItemRenderer) Layout(size geo.Size) {
	gw.item.background.Resize(size)
	gw.item.child.Resize(size)
}

func (gw *gridWrapItemRenderer) Refresh() {
	th := gw.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	gw.item.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	if gw.item.selected {
		gw.item.background.SetFillColor(th.Color(theme.ColorNameSelection, v))
		gw.item.background.Show()
	} else if gw.item.hovered {
		gw.item.background.SetFillColor(th.Color(theme.ColorNameHover, v))
		gw.item.background.Show()
	} else {
		gw.item.background.Hide()
	}
	gw.item.background.Refresh()
	canvas.Refresh(gw.item.super())
}

// Declare conformity with Layout interface.
var _ core.Layout = (*gridWrapLayout)(nil)

type gridItemAndID struct {
	item *gridWrapItem
	id   GridWrapItemID
}

type gridWrapLayout struct {
	gw *GridWrap

	itemPool   rowPool[*gridWrapItem]
	visible    []gridItemAndID
	wasVisible []gridItemAndID

	// dir is the direction updateGrid last placed the items in: the grid's
	// own, read under the layout walk or a Refresh's lookup. DirectionAuto
	// until the first placement.
	dir bellui.Direction
}

func newGridWrapLayout(gw *GridWrap) core.Layout {
	gwl := &gridWrapLayout{gw: gw}
	gw.offsetUpdated = gwl.offsetUpdated
	return gwl
}

func (l *gridWrapLayout) Layout(_ []core.CanvasObject, _ geo.Size) {
	l.updateGrid(true)
}

func (l *gridWrapLayout) MinSize(_ []core.CanvasObject) geo.Size {
	return l.gw.contentMinSize()
}

func (l *gridWrapLayout) HeightForWidth(_ []core.CanvasObject, width float32) float32 {
	if l.gw.length == nil {
		return 0
	}
	return l.gw.rowsHeight(l.gw.columnsIn(width))
}

func (l *gridWrapLayout) getItem() *gridWrapItem {
	item, ok := l.itemPool.get()
	if !ok {
		f := l.gw.createItem
		if f == nil {
			return nil
		}
		item = newGridWrapItem(createItemAndApplyThemeScope(f, l.gw), nil)
	}
	return matchThemeScope(item, l.gw)
}

func (l *gridWrapLayout) offsetUpdated(pos geo.Position) {
	if l.gw.offsetY == pos.Y {
		return
	}
	l.gw.offsetY = pos.Y
	// A scroll event, outside a layout walk, and up to once a frame: place the
	// items in the direction of their last placement rather than looking the
	// grid up in the tree each time (#696). Push it only when it differs from
	// the ambient one, to keep uidir's no-scope fast path.
	if d := l.dir; d != bellui.DirectionAuto && (d == bellui.DirectionRTL) != lang.IsRTLDirection() {
		uidir.Push(d)
		defer uidir.Pop(d)
	}
	l.updateGrid(true)
}

func (l *gridWrapLayout) setupGridItem(li *gridWrapItem, id GridWrapItemID, focus bool) {
	previousIndicator := li.selected
	li.selected = false
	for _, s := range l.gw.selected {
		if id == s {
			li.selected = true
			break
		}
	}
	if focus {
		li.hovered = true
		li.Refresh()
	} else if previousIndicator != li.selected || li.hovered {
		li.hovered = false
		li.Refresh()
	}
	if f := l.gw.updateItem; f != nil {
		f(id, li.child)
	}
	li.onTapped = func() {
		if !bellui.CurrentDevice().IsMobile() {
			l.gw.RefreshItem(l.gw.currentFocus)
			canvas := bellui.CurrentApp().Driver().CanvasForObject(l.gw.super())
			if canvas != nil {
				canvas.Focus(l.gw.super().(event.Focusable))
			}

			l.gw.currentFocus = id
		}

		l.gw.Select(id)
	}
}

// ColumnCount returns the number of columns that are/will be shown
// in this GridWrap, based on the widget's current width.
//
// Since: 1.0
func (l *GridWrap) ColumnCount() int {
	if l.colCountCache < 1 {
		l.colCountCache = l.columnsIn(l.Size().Width)
	}
	return l.colCountCache
}

func (l *gridWrapLayout) updateGrid(newOnly bool) {
	// code here is a mashup of listLayout.updateList and gridWrapLayout.Layout
	padding := l.gw.Theme().Size(theme.SizeNamePadding)

	length := 0
	if f := l.gw.length; f != nil {
		length = f()
	}

	colCount := l.gw.ColumnCount()
	visibleRowsCount := int(math.Ceil(float64(l.gw.scroller.Size().Height)/float64(l.gw.itemMin.Height+padding))) + 1

	offY := l.gw.offsetY - float32(math.Mod(float64(l.gw.offsetY), float64(l.gw.itemMin.Height+padding)))
	minRow := int(offY / (l.gw.itemMin.Height + padding))
	minItem := minRow * colCount
	maxRow := int(math.Min(float64(minRow+visibleRowsCount), math.Ceil(float64(length)/float64(colCount))))
	maxItem := GridWrapItemID(math.Min(float64(maxRow*colCount), float64(length-1)))

	if l.gw.updateItem == nil {
		bellui.LogError("Missing UpdateCell callback required for GridWrap", nil)
	}

	// l.wasVisible now represents the currently visible items, while
	// l.visible will be updated to represent what is visible *after* the update
	l.wasVisible = append(l.wasVisible, l.visible...)
	l.visible = l.visible[:0]

	c := l.gw.scroller.Content().(*bellui.Container)
	oldObjLen := len(kids.Of(c))
	before := kids.Of(c) // read before each append overwrites it, for replaced
	replaced := false
	kids.Set(c, kids.Of(c)[:0])
	y := offY
	curItemID := minItem
	stride := l.gw.itemMin.Width + padding
	rtl := lang.IsRTLDirection()
	l.dir = bellui.DirectionLTR
	if rtl {
		l.dir = bellui.DirectionRTL
	}
	for row := minRow; row <= maxRow && curItemID <= maxItem; row++ {
		for col := 0; col < colCount && curItemID <= maxItem; col++ {
			item, ok := l.searchVisible(l.wasVisible, curItemID)
			if !ok {
				item = l.getItem()
				if item == nil {
					continue
				}
				item.Resize(l.gw.itemMin)
			}

			// Under RTL the columns flip: the first column sits on the right.
			// Rows and scrolling are unchanged.
			x := float32(col) * stride
			if rtl {
				x = float32(colCount-1-col) * stride
			}
			item.Move(geo.NewPos(x, y))
			item.Resize(l.gw.itemMin)

			l.visible = append(l.visible, gridItemAndID{item: item, id: curItemID})
			if n := len(kids.Of(c)); n >= oldObjLen || before[n] != item {
				replaced = true
			}
			kids.Set(c, append(kids.Of(c), item))
			curItemID++
		}
		y += l.gw.itemMin.Height + padding
	}
	l.nilOldSliceData(kids.Of(c), len(kids.Of(c)), oldObjLen)
	if replaced || len(kids.Of(c)) != oldObjLen {
		childrenReplaced(c)
	}

	for _, old := range l.wasVisible {
		if _, ok := l.searchVisible(l.visible, old.id); !ok {
			unfocusInside(l.gw.super(), old.item)
			l.itemPool.put(old.item, l.gw.super())
		}
	}

	if newOnly {
		for _, obj := range l.visible {
			if _, ok := l.searchVisible(l.wasVisible, obj.id); !ok {
				l.setupGridItem(obj.item, obj.id, l.gw.focused && l.gw.currentFocus == obj.id)
			}
		}
	} else {
		for _, obj := range l.visible {
			l.setupGridItem(obj.item, obj.id, l.gw.focused && l.gw.currentFocus == obj.id)
		}
	}

	// we don't need wasVisible now until next call to update
	// nil out all references before truncating slice
	for i := 0; i < len(l.wasVisible); i++ {
		l.wasVisible[i].item = nil
	}
	l.wasVisible = l.wasVisible[:0]
}

// invariant: visible is in ascending order of IDs
func (l *gridWrapLayout) searchVisible(visible []gridItemAndID, id GridWrapItemID) (*gridWrapItem, bool) {
	ln := len(visible)
	idx := sort.Search(ln, func(i int) bool { return visible[i].id >= id })
	if idx < ln && visible[idx].id == id {
		return visible[idx].item, true
	}
	return nil, false
}

func (l *gridWrapLayout) nilOldSliceData(objs []core.CanvasObject, len, oldLen int) {
	if oldLen > len {
		objs = objs[:oldLen] // gain view into old data
		for i := len; i < oldLen; i++ {
			objs[i] = nil
		}
	}
}
