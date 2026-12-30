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
	"github.com/belluikit/bellui/v2/internal/cache"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// ListItemID uniquely identifies an item within a list.
type ListItemID = int

// Declare conformity with interfaces.
var (
	_ core.Widget      = (*List)(nil)
	_ event.Focusable  = (*List)(nil)
	_ core.Accessible  = (*List)(nil)
	_ core.Disableable = (*List)(nil)
)

// AccessibleRole returns [core.RoleList].
func (l *List) AccessibleRole() core.AccessibleRole { return core.RoleList }

// AccessibleLabel returns an empty string; lists have no intrinsic label.
func (l *List) AccessibleLabel() string { return "" }

// List is a widget that pools list items for performance and
// lays the items out in a vertical direction inside of a scroller.
// By default, List requires that all items are the same size, but specific
// rows can have their heights set with SetItemHeight.
//
// A disabled List takes no input: a tap selects no row, the wheel and a touch
// drag do not scroll it, keys do nothing and Tab skips it. The selected row
// shows in the disabled colours. The widgets CreateItem returns are the app's
// and are left as they are. Select, ScrollTo and the other calls from code
// still work.
//
// Since: 1.0
type List struct {
	DisableableWidget

	length         func() int
	createItem     func() core.CanvasObject
	updateItem     func(id ListItemID, item core.CanvasObject)
	hideSeparators bool

	onSelected          func(id ListItemID)
	selectedListeners   listen.List[func(id ListItemID)]
	onUnselected        func(id ListItemID)
	unselectedListeners listen.List[func(id ListItemID)]
	// boundSelected are the functions of BindListSelection and BindListEditing.
	boundSelected listen.List[func(id ListItemID)]

	currentFocus  ListItemID
	focused       bool
	remoteFocus   bool                       // another widget has the focus and moves currentFocus for this list
	keyHook       func(*event.KeyEvent) bool // handles a key before the list, and reports whether it did
	scroller      *widget.Scroll
	selected      []ListItemID
	itemMin       geo.Size
	itemHeights   map[ListItemID]float32
	offsetY       float32
	offsetUpdated func(geo.Position)
	minSizeCache  geo.Size
}

// NewList creates and returns a list widget for displaying items in
// a vertical layout with scrolling and caching for performance.
//
// Since: 1.0
func NewList(length func() int, createItem func() core.CanvasObject, updateItem func(ListItemID, core.CanvasObject)) *List {
	list := &List{length: length, createItem: createItem, updateItem: updateItem}
	list.ExtendBaseWidget(list)
	return list
}

// Length is the function that says how many rows there are, or nil.
//
// Since: 2.0
func (l *List) Length() func() int {
	own.Check()
	return l.length
}

// SetLength sets the function that says how many rows there are. Call Refresh
// when it would answer something else than before.
//
// Since: 2.0
func (l *List) SetLength(length func() int) {
	own.Check()
	if l.length == nil && length == nil {
		return
	}
	l.length = length
	l.cleanItemHeights()
	l.minSizeCache = geo.Size{}
	l.stateChanged(tree.Layout)
}

// CreateItem is the function that makes the object a row is shown with, or nil.
//
// Since: 2.0
func (l *List) CreateItem() func() core.CanvasObject {
	own.Check()
	return l.createItem
}

// SetCreateItem sets the function that makes the object a row is shown with. The
// List makes only as many as it shows, and uses them again for other rows.
// Setting it lets go of those made before. When UpdateItem has to change with it,
// set both one after the other: the new objects are made for the next frame.
//
// Since: 2.0
func (l *List) SetCreateItem(createItem func() core.CanvasObject) {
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
func (l *List) UpdateItem() func(id ListItemID, item core.CanvasObject) {
	own.Check()
	return l.updateItem
}

// SetUpdateItem sets the function that fills in an object of CreateItem for the
// row it is to show. It should change that object only, and nothing else of the
// List.
//
// Since: 2.0
func (l *List) SetUpdateItem(updateItem func(id ListItemID, item core.CanvasObject)) {
	own.Check()
	if l.updateItem == nil && updateItem == nil {
		return
	}
	l.updateItem = updateItem
	l.stateChanged(tree.Paint)
}

// HideSeparators is whether there are no lines between the rows.
//
// Since: 2.0
func (l *List) HideSeparators() bool {
	own.Check()
	return l.hideSeparators
}

// SetHideSeparators hides the lines between the rows, or shows them, as they are
// at first.
//
// Since: 2.0
func (l *List) SetHideSeparators(hide bool) {
	own.Check()
	if l.hideSeparators == hide {
		return
	}
	l.hideSeparators = hide
	l.stateChanged(tree.Paint)
}

// OnSelected is the handler [List.SetOnSelected] set, or nil.
//
// Since: 2.0
func (l *List) OnSelected() func(id ListItemID) {
	own.Check()
	return l.onSelected
}

// SetOnSelected sets the one function to call with a row that was selected, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [List.AddSelectedListener].
//
// Since: 2.0
func (l *List) SetOnSelected(selected func(id ListItemID)) {
	own.Check()
	l.onSelected = selected
}

// AddSelectedListener adds a function to call with a row that was selected, after
// the handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (l *List) AddSelectedListener(selected func(id ListItemID)) (remove func()) {
	own.Check()
	return l.selectedListeners.Add(selected)
}

// OnUnselected is the handler [List.SetOnUnselected] set, or nil.
//
// Since: 2.0
func (l *List) OnUnselected() func(id ListItemID) {
	own.Check()
	return l.onUnselected
}

// SetOnUnselected sets the one function to call with a row that was unselected,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [List.AddUnselectedListener].
//
// Since: 2.0
func (l *List) SetOnUnselected(unselected func(id ListItemID)) {
	own.Check()
	l.onUnselected = unselected
}

// AddUnselectedListener adds a function to call with a row that was unselected,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (l *List) AddUnselectedListener(unselected func(id ListItemID)) (remove func()) {
	own.Check()
	return l.unselectedListeners.Add(unselected)
}

// fireSelected tells what is bound to the list, the handler and then the
// listeners.
func (l *List) fireSelected(id ListItemID) {
	l.boundSelected.Each(func(f func(id ListItemID)) { f(id) })
	if f := l.onSelected; f != nil {
		f(id)
	}
	l.selectedListeners.Each(func(selected func(id ListItemID)) { selected(id) })
}

// fireUnselected tells the handler and then the listeners.
func (l *List) fireUnselected(id ListItemID) {
	if f := l.onUnselected; f != nil {
		f(id)
	}
	l.unselectedListeners.Each(func(unselected func(id ListItemID)) { unselected(id) })
}

// dropItems lets go of the objects CreateItem made, shown or kept for later.
func (l *List) dropItems() {
	if l.scroller == nil {
		return
	}
	lo := l.scroller.Content().(*bellui.Container).Layout().(*listLayout)
	for _, shown := range lo.visible {
		unfocusInside(l.super(), shown.item)
	}
	clear(lo.visible)
	lo.visible = lo.visible[:0]
	lo.itemPool.drain()
}

// NewListWithData creates a new list widget that will display the contents of the provided data.
//
// Since: 1.0
func NewListWithData(data binding.DataList, createItem func() core.CanvasObject, updateItem func(binding.DataItem, core.CanvasObject)) *List {
	l := NewList(
		data.Length,
		createItem,
		func(i ListItemID, o core.CanvasObject) {
			item, err := data.GetItem(i)
			if err != nil {
				bellui.LogError(fmt.Sprintf("Error getting data item %d", i), err)
				return
			}
			updateItem(item, o)
		},
	)

	data.AddListener(binding.NewDataListener(l.Refresh))
	return l
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (l *List) CreateRenderer() core.WidgetRenderer {
	l.ExtendBaseWidget(l)

	if f := l.createItem; f != nil && l.itemMin.IsZero() {
		l.itemMin = measureTemplate(createItemAndApplyThemeScope(f, l))
	}

	layout := bellui.NewContainer(newListLayout(l))
	l.scroller = widget.NewVScroll(layout)
	l.scroller.SetInert(l.Disabled) // a disabled list does not scroll (#1215)
	layout.Resize(layout.MinSize())
	objects := []core.CanvasObject{l.scroller}
	return newListRenderer(objects, l, l.scroller, layout)
}

// FocusGained is called after this List has gained focus.
func (l *List) FocusGained() {
	l.focused = true
	l.RefreshItem(l.currentFocus)
}

// FocusLost is called after this List has lost focus.
func (l *List) FocusLost() {
	l.focused = false
	l.RefreshItem(l.currentFocus)
}

// MinSize returns the size that this widget should not shrink below.
func (l *List) MinSize() geo.Size {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (l *List) HeightForWidth(width float32) float32 {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.HeightForWidth(width)
}

// RefreshItem refreshes a single item, specified by the item ID passed in.
//
// Since: 1.0
func (l *List) RefreshItem(id ListItemID) {
	l.minSizeCache = geo.Size{}
	if l.scroller == nil {
		return
	}
	l.BaseWidget.Refresh()
	lo := l.scroller.Content().(*bellui.Container).Layout().(*listLayout)
	item, ok := lo.searchVisible(lo.visible, id)
	if ok {
		lo.setupListItem(item, id, l.showsFocus(id))
	}
}

// focusedItemObject returns the realized listItem for the currently focused row,
// or nil when it is not currently laid out. It lets keyboard activation report
// the same item object the pointer path hit-tests (pre-rebrand tracker #834).
func (l *List) focusedItemObject() core.CanvasObject {
	if l.scroller == nil {
		return nil
	}
	cont, ok := l.scroller.Content().(*bellui.Container)
	if !ok {
		return nil
	}
	lo, ok := cont.Layout().(*listLayout)
	if !ok {
		return nil
	}
	if item, ok := lo.searchVisible(lo.visible, l.currentFocus); ok {
		return item
	}
	return nil
}

// SetItemHeight supports changing the height of the specified list item. Items normally take the height of the template
// returned from the CreateItem callback. The height parameter uses the same units as a geo.Size type and refers
// to the internal content height not including the divider size.
//
// Since: 1.0
func (l *List) SetItemHeight(id ListItemID, height float32) {
	if l.itemHeights == nil {
		l.itemHeights = make(map[ListItemID]float32)
	}

	refresh := l.itemHeights[id] != height
	l.itemHeights[id] = height

	if refresh {
		l.RefreshItem(id)
	}
}

func (l *List) scrollTo(id ListItemID) {
	if l.scroller == nil {
		return
	}

	separatorThickness := l.Theme().Size(theme.SizeNamePadding)
	y := float32(0)
	lastItemHeight := l.itemMin.Height

	if len(l.itemHeights) == 0 {
		y = (float32(id) * l.itemMin.Height) + (float32(id) * separatorThickness)
	} else {
		i := 0
		for ; i < id; i++ {
			height := l.itemMin.Height
			if h, ok := l.itemHeights[i]; ok {
				height = h
			}

			y += height + separatorThickness
		}
		lastItemHeight = l.itemMin.Height
		if h, ok := l.itemHeights[i]; ok {
			lastItemHeight = h
		}
	}
	if y < l.scroller.Offset().Y {
		widget.StoreScrollOffset(l.scroller, geo.NewPos(l.scroller.Offset().X, y))
	} else if y+l.itemMin.Height > l.scroller.Offset().Y+l.scroller.Size().Height {
		widget.StoreScrollOffset(l.scroller, geo.NewPos(l.scroller.Offset().X, y+lastItemHeight-l.scroller.Size().Height))
	}
	l.offsetUpdated(l.scroller.Offset())
}

// Resize is called when this list should change size. We refresh to ensure invisible items are drawn.
func (l *List) Resize(s geo.Size) {
	l.BaseWidget.Resize(s)
	if l.scroller == nil {
		return
	}

	l.offsetUpdated(l.scroller.Offset())
	l.scroller.Content().(*bellui.Container).Layout().(*listLayout).updateList(true)
}

// Select add the item identified by the given ID to the selection.
func (l *List) Select(id ListItemID) {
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
	l.selected = []ListItemID{id}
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
//
// Since: 1.0
func (l *List) ScrollTo(id ListItemID) {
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
//
// Since: 1.0
func (l *List) ScrollToBottom() {
	l.scroller.ScrollToBottom()
	l.offsetUpdated(l.scroller.Offset())
}

// ScrollToTop scrolls to the start of the list
//
// Since: 1.0
func (l *List) ScrollToTop() {
	l.scroller.ScrollToTop()
	l.offsetUpdated(l.scroller.Offset())
}

// ScrollToOffset scrolls the list to the given offset position.
//
// Since: 1.0
func (l *List) ScrollToOffset(offset float32) {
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

// GetScrollOffset returns the current scroll offset position
//
// Since: 1.0
func (l *List) GetScrollOffset() float32 {
	return l.offsetY
}

// TypedKey is called if a key event happens while this List is focused.
func (l *List) TypedKey(ev *event.KeyEvent) {
	if l.Disabled() {
		return
	}
	if l.keyHook != nil && l.keyHook(ev) {
		return
	}
	switch ev.Name {
	case event.KeySpace:
		l.selectFocused()
	case event.KeyDown:
		if f := l.length; f != nil && l.currentFocus >= f()-1 {
			return
		}
		l.moveFocus(l.currentFocus + 1)
	case event.KeyUp:
		if l.currentFocus <= 0 {
			return
		}
		l.moveFocus(l.currentFocus - 1)
	}
}

// showsFocus reports whether the row id is drawn as the one the keys act on.
func (l *List) showsFocus(id ListItemID) bool {
	return (l.focused || l.remoteFocus) && l.currentFocus == id
}

// moveFocus makes the row id the one the keys act on, and scrolls to it.
func (l *List) moveFocus(id ListItemID) {
	l.RefreshItem(l.currentFocus)
	l.currentFocus = id
	l.scrollTo(id)
	l.RefreshItem(id)
}

// selectFocused selects the row the keys act on.
func (l *List) selectFocused() {
	l.Select(l.currentFocus)
	// Keyboard activation targets the focused item; report the realized
	// item object (not the List) so autocapture sees RoleListItem, matching
	// the pointer path which hit-tests the item (pre-rebrand tracker #834, pre-rebrand tracker #700).
	if item := l.focusedItemObject(); item != nil {
		core.NotifyActivation(item, true)
	}
}

// TypedRune is called if a text event happens while this List is focused.
func (l *List) TypedRune(_ rune) {
	// intentionally left blank
}

// Unselect removes the item identified by the given ID from the selection.
func (l *List) Unselect(id ListItemID) {
	if len(l.selected) == 0 || l.selected[0] != id {
		return
	}

	l.selected = nil
	l.Refresh()
	l.fireUnselected(id)
}

// UnselectAll removes all items from the selection.
//
// Since: 1.0
func (l *List) UnselectAll() {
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

// Refresh causes this List to be redrawn in its current state
func (l *List) Refresh() {
	l.cleanItemHeights()
	l.minSizeCache = geo.Size{}
	l.BaseWidget.Refresh()
}

// cleanItemHeights removes stale entries from itemHeights for IDs that
// are no longer within the current list length.
func (l *List) cleanItemHeights() {
	if l.itemHeights == nil || l.length == nil {
		return
	}
	length := l.length()
	for id := range l.itemHeights {
		if id >= length {
			delete(l.itemHeights, id)
		}
	}
}

func (l *List) contentMinSize() geo.Size {
	if !l.minSizeCache.IsZero() {
		return l.minSizeCache
	}

	separatorThickness := l.Theme().Size(theme.SizeNamePadding)
	if l.length == nil {
		return geo.NewSize(0, 0)
	}
	items := l.length()

	if len(l.itemHeights) == 0 {
		return geo.NewSize(l.itemMin.Width,
			(l.itemMin.Height+separatorThickness)*float32(items)-separatorThickness)
	}

	height := float32(0)
	totalCustom := 0
	templateHeight := l.itemMin.Height
	for id, itemHeight := range l.itemHeights {
		if id < items {
			totalCustom++
			height += itemHeight
		}
	}
	height += float32(items-totalCustom) * templateHeight

	size := geo.NewSize(l.itemMin.Width, height+separatorThickness*float32(items-1))
	l.minSizeCache = size
	return size
}

// fills l.visibleRowHeights and also returns offY and minRow
func (l *listLayout) calculateVisibleRowHeights(itemHeight float32, length int, th bellui.Theme) (offY float32, minRow int) {
	rowOffset := float32(0)
	isVisible := false
	l.visibleRowHeights = l.visibleRowHeights[:0]

	if l.list.scroller.Size().Height <= 0 {
		return offY, minRow
	}

	padding := th.Size(theme.SizeNamePadding)

	if len(l.list.itemHeights) == 0 {
		paddedItemHeight := itemHeight + padding

		offY = float32(math.Floor(float64(l.list.offsetY/paddedItemHeight))) * paddedItemHeight
		minRow = int(math.Floor(float64(offY / paddedItemHeight)))
		maxRow := int(math.Ceil(float64((offY + l.list.scroller.Size().Height) / paddedItemHeight)))

		if minRow > length-1 {
			minRow = length - 1
		}
		if minRow < 0 {
			minRow = 0
			offY = 0
		}

		if maxRow > length-1 {
			maxRow = length - 1
		}

		for i := 0; i <= maxRow-minRow; i++ {
			l.visibleRowHeights = append(l.visibleRowHeights, itemHeight)
		}
		return offY, minRow
	}

	for i := 0; i < length; i++ {
		height := itemHeight
		if h, ok := l.list.itemHeights[i]; ok {
			height = h
		}

		if rowOffset <= l.list.offsetY-height-padding {
			// before scroll
		} else if rowOffset <= l.list.offsetY {
			minRow = i
			offY = rowOffset
			isVisible = true
		}
		if rowOffset >= l.list.offsetY+l.list.scroller.Size().Height {
			break
		}

		rowOffset += height + padding
		if isVisible {
			l.visibleRowHeights = append(l.visibleRowHeights, height)
		}
	}
	return offY, minRow
}

// Declare conformity with WidgetRenderer interface.
var _ core.WidgetRenderer = (*listRenderer)(nil)

type listRenderer struct {
	widget.BaseRenderer

	list     *List
	scroller *widget.Scroll
	layout   *bellui.Container
}

func newListRenderer(objects []core.CanvasObject, l *List, scroller *widget.Scroll, layout *bellui.Container) *listRenderer {
	lr := &listRenderer{BaseRenderer: widget.NewBaseRenderer(objects), list: l, scroller: scroller, layout: layout}
	lr.scroller.SetOnScrolled(l.offsetUpdated)
	return lr
}

func (l *listRenderer) Layout(size geo.Size) {
	l.scroller.Resize(size)
}

func (l *listRenderer) MinSize() geo.Size {
	return l.scroller.MinSize().Max(l.list.itemMin)
}

func (l *listRenderer) Refresh() {
	l.list.minSizeCache = geo.Size{}
	if f := l.list.createItem; f != nil {
		l.list.itemMin = measureTemplate(createItemAndApplyThemeScope(f, l.list))
	} else {
		l.list.itemMin = geo.Size{}
	}
	l.Layout(l.list.Size())
	l.scroller.Refresh()
	layout := l.layout.Layout().(*listLayout)
	layout.updateList(false)

	for _, s := range layout.separators {
		s.Refresh()
	}
	canvas.Refresh(l.list.super())
}

// Declare conformity with interfaces.
var (
	_ core.Widget     = (*listItem)(nil)
	_ event.Tappable  = (*listItem)(nil)
	_ event.Hoverable = (*listItem)(nil)
)

type listItem struct {
	BaseWidget
	pressTarget

	onTapped          func()
	background        *canvas.Rectangle
	child             core.CanvasObject
	hovered, selected bool

	// list is the List the row belongs to, nil for a row made on its own. A
	// row of a disabled list takes no tap, hover or press (#1215).
	list *List
	// disabledShown is whether the row was last drawn in the disabled look,
	// so the list knows to redraw it when that changes.
	disabledShown bool
}

// disabled reports whether the row's list is disabled.
func (li *listItem) disabled() bool {
	return li.list != nil && li.list.Disabled()
}

func newListItem(child core.CanvasObject, tapped func()) *listItem {
	li := &listItem{
		child:    child,
		onTapped: tapped,
	}

	li.ExtendBaseWidget(li)
	return li
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (li *listItem) CreateRenderer() core.WidgetRenderer {
	li.ExtendBaseWidget(li)
	th := li.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	li.background = canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	li.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	li.background.Hide()

	accent := canvas.NewRectangle(th.Color(theme.ColorNamePrimary, v))
	accent.Hide()

	ripple := widget.AttachPress(&li.pressTarget, li.pressShape)
	objects := []core.CanvasObject{li.background, accent, ripple, li.child}

	return &listItemRenderer{BaseRenderer: widget.NewBaseRenderer(objects), item: li, accent: accent}
}

// MinSize returns the size that this widget should not shrink below.
func (li *listItem) MinSize() geo.Size {
	li.ExtendBaseWidget(li)
	return li.BaseWidget.MinSize()
}

func (li *listItem) HeightForWidth(width float32) float32 {
	li.ExtendBaseWidget(li)
	return li.BaseWidget.HeightForWidth(width)
}

// HoverIn is called when a desktop pointer enters the widget.
func (li *listItem) HoverIn(*event.HoverEvent) {
	if li.disabled() {
		return
	}
	li.hovered = true
	li.Refresh()
}

// HoverMoved is called when a desktop pointer hovers over the widget.
func (li *listItem) HoverMoved(*event.HoverEvent) {
}

// HoverOut is called when a desktop pointer exits the widget.
func (li *listItem) HoverOut() {
	li.hovered = false
	widget.CancelPress(&li.pressTarget)
	li.Refresh()
}

// Tapped is called when a pointer tapped event is captured and triggers any tap handler.
func (li *listItem) Tapped(ev *event.PointEvent) {
	if li.onTapped != nil && !li.disabled() {
		widget.TapPress(&li.pressTarget, ev)
		li.selected = true
		li.Refresh()
		li.onTapped()
	}
}

// pressShape is the whole row, while it has a tap handler.
func (li *listItem) pressShape() (widget.PressShape, bool) {
	if li.onTapped == nil || li.disabled() {
		return widget.PressShape{}, false
	}
	return rowPressShape(li.Theme(), li.Size()), true
}

// AccessibleRole returns [core.RoleListItem].
func (li *listItem) AccessibleRole() core.AccessibleRole { return core.RoleListItem }

// AccessibleLabel returns an empty string; the item's template content
// provides its own semantics as child nodes.
func (li *listItem) AccessibleLabel() string { return "" }

// AccessibleState reports whether the row is selected.
func (li *listItem) AccessibleState() core.AccessibleState {
	if li.selected {
		return core.StateSelected
	}
	return 0
}

// AccessibleActions returns the "select" action.
func (li *listItem) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this item"}}
}

// PerformAccessibleAction selects the row like a tap would.
func (li *listItem) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		li.Tapped(nil)
	}
}

// Declare conformity with the WidgetRenderer interface.
var _ core.WidgetRenderer = (*listItemRenderer)(nil)

type listItemRenderer struct {
	widget.BaseRenderer

	item   *listItem
	accent *canvas.Rectangle
}

// MinSize calculates the minimum size of a listItem.
// This is based on the size of the status indicator and the size of the child object.
func (li *listItemRenderer) MinSize() geo.Size {
	return li.item.child.MinSize()
}

// Layout the components of the listItem widget.
func (li *listItemRenderer) Layout(size geo.Size) {
	li.item.background.Resize(size)
	if li.accent != nil {
		accentWidth := float32(3)
		li.accent.Resize(geo.NewSize(accentWidth, size.Height*0.6))
		// At the leading edge (#1506). Placed directly, not through
		// mirrorIfRTL: the accent is hidden until its row is selected, and
		// MirrorChildren skips a hidden object.
		var x float32
		if lang.IsRTLDirection() {
			x = size.Width - accentWidth
		}
		li.accent.Move(geo.NewPos(x, size.Height*0.2))
	}
	li.item.child.Resize(size)
}

func (li *listItemRenderer) Refresh() {
	th := li.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	style := internaltheme.RenderStyleForWidget(li.item)

	disabled := li.item.disabled()
	li.item.disabledShown = disabled
	li.item.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	if li.item.selected && disabled {
		li.item.background.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
		li.item.background.Show()
	} else if li.item.selected {
		li.item.background.SetFillColor(th.Color(theme.ColorNameSelection, v))
		li.item.background.Show()
	} else if li.item.hovered && !disabled {
		onSurface := th.Color(theme.ColorNameOnSurface, v)
		li.item.background.SetFillColor(theme.StateLayerHover(onSurface))
		li.item.background.Show()
	} else {
		li.item.background.Hide()
	}
	li.item.background.Refresh()

	// Show the accent bar, at the leading edge, on selected items in modern mode.
	if li.accent != nil {
		if li.item.selected && style == internaltheme.RenderStyleModern {
			li.accent.SetFillColor(th.Color(theme.ColorNamePrimary, v))
			if disabled {
				li.accent.SetFillColor(th.Color(theme.ColorNameDisabled, v))
			}
			li.accent.SetCornerRadius(1.5)
			li.accent.Show()
			li.accent.Refresh()
		} else {
			li.accent.Hide()
		}
	}

	canvas.Refresh(li.item.super())
}

// Declare conformity with Layout interface.
var _ core.Layout = (*listLayout)(nil)

type listItemAndID struct {
	item *listItem
	id   ListItemID
}

type listLayout struct {
	list       *List
	separators []core.CanvasObject
	children   []core.CanvasObject

	itemPool          rowPool[*listItem]
	visible           []listItemAndID
	wasVisible        []listItemAndID
	visibleRowHeights []float32

	// rtl is the direction of the last layout: updateList also runs on a
	// scroll, outside one.
	rtl bool
}

func newListLayout(list *List) core.Layout {
	l := &listLayout{list: list}
	list.offsetUpdated = l.offsetUpdated
	return l
}

func (l *listLayout) Layout([]core.CanvasObject, geo.Size) {
	l.rtl = lang.IsRTLDirection()
	l.updateList(true)
}

// mirrorRow places a row or separator, laid out left-to-right, for the
// direction. Rows are as wide as the List, so left-to-right they reach past
// the content's right edge, under the strip the Scroll keeps for its vertical
// bar. Right-to-left that strip is on the left (#1496), so they are mirrored
// across the content's width and reach under it there.
func (l *listLayout) mirrorRow(o core.CanvasObject) {
	if l.rtl {
		layout.MirrorChildren([]core.CanvasObject{o}, l.list.scroller.Content().Size().Width)
	}
}

func (l *listLayout) MinSize([]core.CanvasObject) geo.Size {
	return l.list.contentMinSize()
}

func (l *listLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return l.MinSize(objs).Height
}

func (l *listLayout) getItem() *listItem {
	li, ok := l.itemPool.get()
	if !ok {
		f := l.list.createItem
		if f == nil {
			return nil
		}
		li = newListItem(createItemAndApplyThemeScope(f, l.list), nil)
	}
	li.list = l.list
	return matchThemeScope(li, l.list)
}

func (l *listLayout) offsetUpdated(pos geo.Position) {
	if l.list.offsetY == pos.Y {
		return
	}
	l.list.offsetY = pos.Y
	l.updateList(true)
}

func (l *listLayout) setupListItem(li *listItem, id ListItemID, focus bool) {
	previousIndicator := li.selected
	li.selected = false
	for _, s := range l.list.selected {
		if id == s {
			li.selected = true
			break
		}
	}
	disabled := l.list.Disabled()
	if focus && !disabled {
		li.hovered = true
		li.Refresh()
	} else if previousIndicator != li.selected || li.hovered || li.disabledShown != disabled {
		li.hovered = false
		li.Refresh()
	}
	if f := l.list.updateItem; f != nil {
		f(id, li.child)
	}
	li.onTapped = func() {
		if !bellui.CurrentDevice().IsMobile() {
			canvas := bellui.CurrentApp().Driver().CanvasForObject(l.list.super())
			if canvas != nil {
				canvas.Focus(l.list.super().(event.Focusable))
			}

			l.list.currentFocus = id
		}

		l.list.Select(id)
	}
}

func (l *listLayout) updateList(newOnly bool) {
	th := l.list.Theme()
	separatorThickness := th.Size(theme.SizeNamePadding)
	width := l.list.Size().Width
	length := 0
	if f := l.list.length; f != nil {
		length = f()
	}
	if l.list.updateItem == nil {
		bellui.LogError("Missing UpdateCell callback required for List", nil)
	}

	// l.wasVisible now represents the currently visible items, while
	// l.visible will be updated to represent what is visible *after* the update
	l.wasVisible = append(l.wasVisible, l.visible...)
	l.visible = l.visible[:0]

	offY, minRow := l.calculateVisibleRowHeights(l.list.itemMin.Height, length, th)
	if len(l.visibleRowHeights) == 0 && length > 0 { // we can't show anything until we have some dimensions
		return
	}

	oldChildrenLen := len(l.children)
	l.children = l.children[:0]

	y := offY
	for index, itemHeight := range l.visibleRowHeights {
		row := index + minRow
		size := geo.NewSize(width, itemHeight)

		c, ok := l.searchVisible(l.wasVisible, row)
		if !ok {
			c = l.getItem()
			if c == nil {
				continue
			}
			c.Resize(size)
		}

		c.Move(geo.NewPos(0, y))
		c.Resize(size)
		l.mirrorRow(c)

		y += itemHeight + separatorThickness
		l.visible = append(l.visible, listItemAndID{id: row, item: c})
		l.children = append(l.children, c)
	}
	l.nilOldSliceData(l.children, len(l.children), oldChildrenLen)

	for _, wasVis := range l.wasVisible {
		if _, ok := l.searchVisible(l.visible, wasVis.id); !ok {
			unfocusInside(l.list.super(), wasVis.item)
			l.itemPool.put(wasVis.item, l.list.super())
		}
	}

	l.updateSeparators()

	c := l.list.scroller.Content().(*bellui.Container)
	oldObjLen := len(kids.Of(c))
	replaced := !objectsAre(kids.Of(c), l.children, l.separators)
	kids.Set(c, kids.Of(c)[:0])
	kids.Set(c, append(kids.Of(c), l.children...))
	kids.Set(c, append(kids.Of(c), l.separators...))
	l.nilOldSliceData(kids.Of(c), len(kids.Of(c)), oldObjLen)
	if replaced {
		childrenReplaced(c)
	}

	if newOnly {
		for _, vis := range l.visible {
			if _, ok := l.searchVisible(l.wasVisible, vis.id); !ok {
				l.setupListItem(vis.item, vis.id, l.list.showsFocus(vis.id))
			}
		}
	} else {
		for _, vis := range l.visible {
			l.setupListItem(vis.item, vis.id, l.list.showsFocus(vis.id))
		}

		// a full refresh may change theme, we should drain the pool of unused items instead of refreshing them.
		l.itemPool.drain()
	}

	// we don't need wasVisible now until next call to update
	// nil out all references before truncating slice
	for i := 0; i < len(l.wasVisible); i++ {
		l.wasVisible[i].item = nil
	}
	l.wasVisible = l.wasVisible[:0]
}

func (l *listLayout) updateSeparators() {
	if l.list.hideSeparators {
		l.separators = dropObjects(l.separators, 0)
		return
	}
	if lenChildren := len(l.children); lenChildren > 1 {
		if lenSep := len(l.separators); lenSep > lenChildren {
			l.separators = dropObjects(l.separators, lenChildren)
		} else {
			for i := lenSep; i < lenChildren; i++ {
				l.separators = append(l.separators, matchThemeScope(NewSeparator(), l.list))
			}
		}
	} else {
		l.separators = dropObjects(l.separators, 0)
	}

	th := l.list.Theme()
	separatorThickness := th.Size(theme.SizeNameSeparatorThickness)
	dividerOff := (th.Size(theme.SizeNamePadding) + separatorThickness) / 2
	for i, child := range l.children {
		if i == 0 {
			continue
		}
		l.separators[i].Move(geo.NewPos(0, child.Position().Y-dividerOff))
		l.separators[i].Resize(geo.NewSize(l.list.Size().Width, separatorThickness))
		l.separators[i].Show()
		l.mirrorRow(l.separators[i]) // after Show: MirrorChildren skips a hidden object
	}
}

// invariant: visible is in ascending order of IDs
func (l *listLayout) searchVisible(visible []listItemAndID, id ListItemID) (*listItem, bool) {
	ln := len(visible)
	idx := sort.Search(ln, func(i int) bool { return visible[i].id >= id })
	if idx < ln && visible[idx].id == id {
		return visible[idx].item, true
	}
	return nil, false
}

func (l *listLayout) nilOldSliceData(objs []core.CanvasObject, len, oldLen int) {
	if oldLen > len {
		objs = objs[:oldLen] // gain view into old data
		for i := len; i < oldLen; i++ {
			objs[i] = nil
		}
	}
}

// measureTemplate measures an item template that is never shown, then
// destroys the renderers measuring it cached, for the whole tree under it.
// They would otherwise wait for the next frame, and without a driver there is
// none (#722).
func measureTemplate(template core.CanvasObject) geo.Size {
	size := template.MinSize()
	intdriver.DestroyRenderers(template)
	return size
}

// releaseRenderer destroys the cached renderer of an object a widget stops
// holding, such as a separator it no longer needs, without waiting for the
// next frame (#722).
func releaseRenderer(o core.CanvasObject) {
	if w, ok := o.(core.Widget); ok {
		cache.DestroyRenderer(w)
	}
}

// dropObjects keeps the first n objects of s and releases the renderers of
// the rest, which leave the tree (#722).
func dropObjects(s []core.CanvasObject, n int) []core.CanvasObject {
	if n >= len(s) {
		return s
	}
	for _, o := range s[n:] {
		releaseRenderer(o)
	}
	clear(s[n:])
	return s[:n]
}

func createItemAndApplyThemeScope(f func() core.CanvasObject, scope core.Widget) core.CanvasObject {
	return matchThemeScope(f(), scope)
}

// matchThemeScope gives o the theme override scope that parent carries, when o
// does not carry that scope already, and returns o. An override is applied by
// walking the tree as it stands, so an object a collection makes after it — a
// divider, a separator, a row wrapper — or takes back from a pool it parked
// before it, would otherwise draw with the app theme (#755). Comparing the
// scope first keeps the walk and its cache reset off objects that match.
func matchThemeScope[T core.CanvasObject](o T, parent core.CanvasObject) T {
	if any(o) == nil {
		return o
	}
	theme.MatchScope(parent, o)
	return o
}
