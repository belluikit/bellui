package container

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	intTheme "github.com/belluikit/bellui/v2/internal/theme"
	intwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// TabItem represents a single view in a tab view.
// The Text and Icon are used for the tab button and the Content is shown when the corresponding tab is active.
//
// Since: 1.0
type TabItem struct {
	Text    string
	Icon    bellui.Resource
	Content core.CanvasObject

	button *tabButton

	disabled bool
}

// Disabled returns whether or not the TabItem is disabled.
//
// Since: 1.0
func (ti *TabItem) Disabled() bool {
	return ti.disabled
}

func (ti *TabItem) disable() {
	ti.disabled = true
	if ti.button != nil {
		ti.button.Disable()
	}
}

func (ti *TabItem) enable() {
	ti.disabled = false
	if ti.button != nil {
		ti.button.Enable()
	}
}

// TabLocation is the location where the tabs of a tab container should be rendered
//
// Since: 1.0
type TabLocation int

// TabLocation values
const (
	TabLocationTop TabLocation = iota
	TabLocationLeading
	TabLocationBottom
	TabLocationTrailing
)

// NewTabItem creates a new item for a tabbed widget - each item specifies the content and a label for its tab.
//
// Since: 1.0
func NewTabItem(text string, content core.CanvasObject) *TabItem {
	return &TabItem{Text: text, Content: content}
}

// NewTabItemWithIcon creates a new item for a tabbed widget - each item specifies the content and a label with an icon for its tab.
//
// Since: 1.0
func NewTabItemWithIcon(text string, icon bellui.Resource, content core.CanvasObject) *TabItem {
	return &TabItem{Text: text, Icon: icon, Content: content}
}

type baseTabs interface {
	core.Widget
	Disabled() bool

	fireUnselected(*TabItem)
	fireSelected(*TabItem)

	tabItems() []*TabItem
	setItems([]*TabItem)

	selected() int
	setSelected(int)

	tabLocation() TabLocation

	transitioning() bool
	setTransitioning(bool)
}

func isMobile(b baseTabs) bool {
	if mobile, ok := intTheme.DeviceIsMobileForWidget(b); ok {
		return mobile
	}

	return bellui.CurrentDevice().IsMobile()
}

func tabsAdjustedLocation(l TabLocation, b baseTabs) TabLocation {
	// Mobile has limited screen space, so don't put app tab bar on long edges
	if isMobile(b) {
		if o := bellui.CurrentDevice().Orientation(); bellui.IsVertical(o) {
			if l == TabLocationLeading {
				return TabLocationTop
			} else if l == TabLocationTrailing {
				return TabLocationBottom
			}
		} else {
			if l == TabLocationTop {
				return TabLocationLeading
			} else if l == TabLocationBottom {
				return TabLocationTrailing
			}
		}
	}

	return l
}

func buildPopUpMenu(t baseTabs, button *widget.Button, items []*bellui.MenuItem) *widget.PopUpMenu {
	d := bellui.CurrentApp().Driver()
	c := d.CanvasForObject(button)
	popUpMenu := widget.NewPopUpMenu(bellui.NewMenu("", items...), c)
	buttonSize := button.Size()
	popUpMin := popUpMenu.MinSize()
	// Each case anchors the menu at a corner of the button, mapped to where a
	// transform draws it (#1003), and offsets by the menu's size on the canvas.
	corner := func(x, y float32) geo.Position { return bellui.AbsolutePositionForPoint(button, geo.NewPos(x, y)) }
	var popUpPos geo.Position
	switch t.tabLocation() {
	case TabLocationLeading:
		popUpPos = corner(buttonSize.Width, buttonSize.Height).SubtractXY(0, popUpMin.Height)
	case TabLocationTrailing:
		popUpPos = corner(0, buttonSize.Height).SubtractXY(popUpMin.Width, popUpMin.Height)
	case TabLocationTop:
		popUpPos = corner(buttonSize.Width, buttonSize.Height).SubtractXY(popUpMin.Width, 0)
	case TabLocationBottom:
		popUpPos = corner(buttonSize.Width, 0).SubtractXY(popUpMin.Width, popUpMin.Height)
	}
	if popUpPos.X < 0 {
		popUpPos.X = 0
	}
	if popUpPos.Y < 0 {
		popUpPos.Y = 0
	}
	driver.InheritDirection(popUpMenu, button) // a scope around the tabs applies to the menu (#749)
	popUpMenu.ShowAtPosition(popUpPos)
	return popUpMenu
}

func removeIndex(t baseTabs, index int) {
	items := t.tabItems()
	if index < 0 || index >= len(items) {
		return
	}
	removed := items[index]
	selected := t.selected()
	// Move the selection before setItems sees the shorter list, so that it
	// never has to clamp it: a tab before the selected one shifts it down
	// (#1201), and the selected tab itself hands over to the tab after it,
	// or the one before when it was last.
	switch {
	case index < selected:
		t.setSelected(selected - 1)
	case index == selected:
		t.setSelected(min(selected, len(items)-2))
	}
	setItems(t, append(items[:index], items[index+1:]...))
	if index != selected {
		return
	}

	// The selected tab went, so the selection changed: report it as
	// selectIndex does, wherever the tab was (#1204).
	t.fireUnselected(removed)
	if s := t.selected(); s >= 0 {
		t.setTransitioning(true)
		t.fireSelected(t.tabItems()[s])
	}
}

func removeItem(t baseTabs, item *TabItem) {
	for index, existingItem := range t.tabItems() {
		if existingItem == item {
			removeIndex(t, index)
			break
		}
	}
}

func selected(t baseTabs) *TabItem {
	selected := t.selected()
	items := t.tabItems()
	if selected < 0 || selected >= len(items) {
		return nil
	}
	return items[selected]
}

func selectIndex(t baseTabs, index int) {
	selected := t.selected()

	if selected == index {
		// No change, so do nothing
		return
	}

	items := t.tabItems()

	if selected >= 0 && selected < len(items) {
		t.fireUnselected(items[selected])
	}

	if index < 0 || index >= len(items) {
		// Out of bounds, so do nothing
		return
	}

	t.setTransitioning(true)
	t.setSelected(index)
	t.Refresh()

	t.fireSelected(items[index])
}

func selectItem(t baseTabs, item *TabItem) {
	for i, child := range t.tabItems() {
		if child == item {
			selectIndex(t, i)
			return
		}
	}
}

func setItems(t baseTabs, items []*TabItem) {
	if build.HasHints && mismatchedTabItems(items) {
		internal.LogHint("Tab items should all have the same type of content (text, icons or both)")
	}
	t.setItems(items)
	selected := t.selected()
	count := len(items)
	switch {
	case count == 0:
		// No items available to be selected
		selectIndex(t, -1) // Unsure OnUnselected gets called if applicable
		t.setSelected(-1)
	case selected < 0:
		// Current is first tab item
		selectIndex(t, 0)
	case selected >= count:
		// Current doesn't exist, select last tab
		selectIndex(t, count-1)
	}
}

func disableIndex(t baseTabs, index int) {
	items := t.tabItems()
	if index < 0 || index >= len(items) {
		return
	}

	item := items[index]
	item.disable()

	if selected(t) == item {
		// the disabled tab is currently selected, so select the first enabled tab
		for i, it := range items {
			if !it.Disabled() {
				selectIndex(t, i)
				break
			}
		}
	}

	if selected(t) == item {
		selectIndex(t, -1) // no other tab is able to be selected
	}
}

func disableItem(t baseTabs, item *TabItem) {
	for i, it := range t.tabItems() {
		if it == item {
			disableIndex(t, i)
			return
		}
	}
}

func enableIndex(t baseTabs, index int) {
	items := t.tabItems()
	if index < 0 || index >= len(items) {
		return
	}

	item := items[index]
	item.enable()
}

func enableItem(t baseTabs, item *TabItem) {
	for i, it := range t.tabItems() {
		if it == item {
			enableIndex(t, i)
			return
		}
	}
}

type baseTabsRenderer struct {
	positionAnimation, sizeAnimation *bellui.Animation

	lastIndicatorPos    geo.Position
	lastIndicatorSize   geo.Size
	lastIndicatorHidden bool

	action             *widget.Button
	bar                *bellui.Container
	divider, indicator *canvas.Rectangle

	tabs baseTabs
}

func (r *baseTabsRenderer) Destroy() {
}

func (r *baseTabsRenderer) applyTheme(t baseTabs) {
	if r.action != nil {
		r.action.SetIcon(moreIcon(t))
	}
	th := theme.CurrentForWidget(t)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.divider.SetFillColor(th.Color(theme.ColorNameShadow, v))
	r.indicator.SetFillColor(th.Color(r.indicatorColor(), v))
	r.indicator.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))

	for _, tab := range r.tabs.tabItems() {
		tab.Content.Refresh()
	}
}

func (r *baseTabsRenderer) layout(t baseTabs, size geo.Size) {
	var (
		barPos, dividerPos, contentPos    geo.Position
		barSize, dividerSize, contentSize geo.Size
	)

	barMin := r.bar.MinSize()

	th := theme.CurrentForWidget(t)
	padding := th.Size(theme.SizeNamePadding)
	// The divider strip plus the tab content margin separate the bar from
	// the selected tab's content.
	gap := padding + th.Size(theme.SizeNameTabContentMargin)
	switch t.tabLocation() {
	case TabLocationTop:
		barHeight := barMin.Height
		barPos = geo.NewPos(0, 0)
		barSize = geo.NewSize(size.Width, barHeight)
		dividerPos = geo.NewPos(0, barHeight)
		dividerSize = geo.NewSize(size.Width, padding)
		contentPos = geo.NewPos(0, barHeight+gap)
		contentSize = geo.NewSize(size.Width, size.Height-barHeight-gap)
	case TabLocationLeading:
		barWidth := barMin.Width
		barPos = geo.NewPos(0, 0)
		barSize = geo.NewSize(barWidth, size.Height)
		dividerPos = geo.NewPos(barWidth, 0)
		dividerSize = geo.NewSize(padding, size.Height)
		contentPos = geo.NewPos(barWidth+gap, 0)
		contentSize = geo.NewSize(size.Width-barWidth-gap, size.Height)
	case TabLocationBottom:
		barHeight := barMin.Height
		barPos = geo.NewPos(0, size.Height-barHeight)
		barSize = geo.NewSize(size.Width, barHeight)
		dividerPos = geo.NewPos(0, size.Height-barHeight-padding)
		dividerSize = geo.NewSize(size.Width, padding)
		contentPos = geo.NewPos(0, 0)
		contentSize = geo.NewSize(size.Width, size.Height-barHeight-gap)
	case TabLocationTrailing:
		barWidth := barMin.Width
		barPos = geo.NewPos(size.Width-barWidth, 0)
		barSize = geo.NewSize(barWidth, size.Height)
		dividerPos = geo.NewPos(size.Width-barWidth-padding, 0)
		dividerSize = geo.NewSize(padding, size.Height)
		contentPos = geo.NewPos(0, 0)
		contentSize = geo.NewSize(size.Width-barWidth-gap, size.Height)
	}

	r.bar.Move(barPos)
	r.bar.Resize(barSize)
	r.divider.Move(dividerPos)
	r.divider.Resize(dividerSize)
	selected := t.selected()
	for i, ti := range t.tabItems() {
		if i == selected {
			ti.Content.Move(contentPos)
			ti.Content.Resize(contentSize)
			ti.Content.Show()
		} else {
			ti.Content.Hide()
		}
	}
}

func (r *baseTabsRenderer) minSize(t baseTabs) geo.Size {
	th := theme.CurrentForWidget(t)
	pad := th.Size(theme.SizeNamePadding)
	buttonPad := pad
	barMin := r.bar.MinSize()
	tabsMin := kids.Of(r.bar)[0].MinSize()
	accessory := kids.Of(r.bar)[1]
	accessoryMin := accessory.MinSize()
	if scroll, ok := kids.Of(r.bar)[0].(*Scroll); ok && len(kids.Of(scroll.Content().(*bellui.Container))) == 0 {
		tabsMin = geo.Size{} // scroller forces 32 where we don't need any space
		buttonPad = 0
	} else if group, ok := kids.Of(r.bar)[0].(*bellui.Container); ok && len(kids.Of(group)) > 0 {
		tabsMin = kids.Of(group)[0].MinSize()
		buttonPad = 0
	}
	if !accessory.Visible() || accessoryMin.Width == 0 {
		buttonPad = 0
		accessoryMin = geo.Size{}
	}

	contentMin := geo.NewSize(0, 0)
	for _, content := range t.tabItems() {
		contentMin = contentMin.Max(content.Content.MinSize())
	}

	gap := pad + th.Size(theme.SizeNameTabContentMargin)
	switch t.tabLocation() {
	case TabLocationLeading, TabLocationTrailing:
		return geo.NewSize(barMin.Width+contentMin.Width+gap,
			geo.Max(contentMin.Height, accessoryMin.Height+buttonPad+tabsMin.Height))
	default:
		return geo.NewSize(geo.Max(contentMin.Width, accessoryMin.Width+buttonPad+tabsMin.Width),
			barMin.Height+contentMin.Height+gap)
	}
}

// heightForWidth is the height the tabs need at width, with a bar of at least
// the size barMin there. It counts the pages that are not selected, as minSize
// does, so that selecting one does not need another height.
func (r *baseTabsRenderer) heightForWidth(t baseTabs, width float32, barMin geo.Size) float32 {
	th := theme.CurrentForWidget(t)
	gap := th.Size(theme.SizeNamePadding) + th.Size(theme.SizeNameTabContentMargin)
	switch t.tabLocation() {
	case TabLocationLeading, TabLocationTrailing:
		return geo.Max(barMin.Height, pagesHeight(t, width-barMin.Width-gap))
	default:
		return barMin.Height + gap + pagesHeight(t, width)
	}
}

// pagesHeight is the height the tallest of the pages needs at width.
func pagesHeight(t baseTabs, width float32) float32 {
	height := float32(0)
	for _, ti := range t.tabItems() {
		height = geo.Max(height, ti.Content.HeightForWidth(width))
	}
	return height
}

func (r *baseTabsRenderer) moveIndicator(pos geo.Position, siz geo.Size, th bellui.Theme, animate bool) {
	isSameState := r.lastIndicatorPos == pos && r.lastIndicatorSize == siz &&
		r.lastIndicatorHidden != r.indicator.Visible()
	if isSameState {
		return
	}

	if r.positionAnimation != nil {
		r.positionAnimation.Stop()
		r.positionAnimation = nil
	}
	if r.sizeAnimation != nil {
		r.sizeAnimation.Stop()
		r.sizeAnimation = nil
	}

	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.indicator.SetFillColor(th.Color(r.indicatorColor(), v))
	if r.indicator.Position().IsZero() {
		r.indicator.Move(pos)
		r.indicator.Resize(siz)
		r.indicator.Refresh()
		return
	}

	r.lastIndicatorPos = pos
	r.lastIndicatorSize = siz
	r.lastIndicatorHidden = !r.indicator.Visible()

	if animate && bellui.CurrentApp().Settings().ShowAnimations() {
		r.positionAnimation = canvas.NewPositionAnimation(r.indicator.Position(), pos, canvas.DurationShort, func(p geo.Position) {
			r.indicator.Move(p)
			r.indicator.Refresh()
			if pos == p {
				r.positionAnimation.Stop()
				r.positionAnimation = nil
			}
		})
		r.sizeAnimation = canvas.NewSizeAnimation(r.indicator.Size(), siz, canvas.DurationShort, func(s geo.Size) {
			r.indicator.Resize(s)
			r.indicator.Refresh()
			if siz == s {
				r.sizeAnimation.Stop()
				r.sizeAnimation = nil
			}
		})

		r.positionAnimation.Start()
		r.sizeAnimation.Start()
	} else {
		r.indicator.Move(pos)
		r.indicator.Resize(siz)
		r.indicator.Refresh()
	}
}

// indicatorColor is the selection indicator's colour: Primary, or the
// disabled colour, as the selected tab's label, while the tabs are disabled.
func (r *baseTabsRenderer) indicatorColor() bellui.ThemeColorName {
	if r.tabs != nil && r.tabs.Disabled() {
		return theme.ColorNameDisabled
	}
	return theme.ColorNamePrimary
}

// setDisabled disables or enables one of the bar's own buttons, which are
// the tabs' and so follow their state alone.
func setDisabled(b *widget.Button, off bool) {
	if b == nil || b.Disabled() == off {
		return
	}
	if off {
		b.Disable()
	} else {
		b.Enable()
	}
}

func (r *baseTabsRenderer) objects(t baseTabs) []core.CanvasObject {
	objects := []core.CanvasObject{r.bar, r.divider, r.indicator}
	return append(objects, tabPages(t)...)
}

// tabPages returns the selected tab's content, and that of the others once it
// is hidden. They are still in the window, and the object tree has to know:
// their canvas, theme and direction are those of the tabs (#2154).
func tabPages(t baseTabs) []core.CanvasObject {
	selected, items := t.selected(), t.tabItems()
	pages := make([]core.CanvasObject, 0, len(items))
	for i, ti := range items {
		if i == selected || !ti.Content.Visible() {
			pages = append(pages, ti.Content)
		}
	}
	return pages
}

func (r *baseTabsRenderer) refresh(t baseTabs) {
	r.applyTheme(t)

	r.bar.Refresh()
	r.divider.Refresh()
	r.indicator.Refresh()
}

type buttonIconPosition int

const (
	buttonIconInline buttonIconPosition = iota
	buttonIconTop
)

var (
	_ core.Widget     = (*tabButton)(nil)
	_ event.Tappable  = (*tabButton)(nil)
	_ event.Hoverable = (*tabButton)(nil)
)

type tabButton struct {
	widget.DisableableWidget
	intwidget.PressTarget
	intwidget.RowFocus[*tabButton]
	hovered       bool
	icon          bellui.Resource
	iconPosition  buttonIconPosition
	importance    widget.Importance
	onTapped      func()
	onClosed      func()
	text          string
	textAlignment bellui.TextAlign

	tabs baseTabs
}

// belongsTo reports whether b was made for t. A tab moved here from other tabs
// brings their button, which selects there and may be hidden in their overflow.
func (b *tabButton) belongsTo(t baseTabs) bool { return b != nil && b.tabs == t }

// newTabButton creates the button of a tab of t. row is the row of t's buttons, and
// closed is nil for a tab the user cannot close.
func newTabButton(t baseTabs, row *intwidget.FocusRow[*tabButton], tapped, closed func()) *tabButton {
	b := &tabButton{onTapped: tapped, onClosed: closed, tabs: t}
	b.RowFocus = intwidget.RowFocus[*tabButton]{Row: row, Item: b, Press: func() { b.activate(nil) }}
	b.ExtendBaseWidget(b)
	return b
}

// setUpTabRow makes the tabs in t's bar one stop for Tab, which comes to the
// selected one. The arrow keys move the focus alone, and Space selects (#2352).
func setUpTabRow(t baseTabs, row *intwidget.FocusRow[*tabButton]) {
	takesFocus := func(ti *TabItem) bool {
		return ti.button.belongsTo(t) && ti.button.Visible() && !ti.Disabled()
	}
	row.Shown = func() []*tabButton {
		var shown []*tabButton
		if a, ok := t.(*AppTabs); ok && a.hideTabBar {
			return nil
		}
		for _, ti := range t.tabItems() {
			if takesFocus(ti) {
				shown = append(shown, ti.button)
			}
		}
		return shown
	}
	row.Chosen = func() (*tabButton, bool) {
		ti := selected(t)
		if ti == nil || !takesFocus(ti) {
			return nil, false
		}
		return ti.button, true
	}
}

func (b *tabButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	th := b.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	background.Hide()
	icon := canvas.NewImageFromResource(b.icon)
	if b.icon == nil {
		icon.Hide()
	}

	label := canvas.NewText(b.text, th.Color(theme.ColorNameForeground, v))
	style := label.TextStyle()
	style.Bold = true
	label.SetTextStyle(style)

	close := &tabCloseButton{
		parent:   b,
		onTapped: b.close,
	}
	close.ExtendBaseWidget(close)
	close.Hide()

	ripple := intwidget.AttachPress(&b.PressTarget, b.pressShape)
	objects := []core.CanvasObject{background, ripple, label, close, icon}
	return &tabButtonRenderer{
		button:     b,
		background: background,
		icon:       icon,
		label:      label,
		close:      close,
		objects:    objects,
	}
}

func (b *tabButton) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

func (b *tabButton) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

// inert reports whether the tab takes no input: it is disabled, or the tabs
// are.
func (b *tabButton) inert() bool {
	return b.Disabled() || (b.tabs != nil && b.tabs.Disabled())
}

func (b *tabButton) HoverIn(*event.HoverEvent) {
	b.hovered = true
	b.Refresh()
}

func (b *tabButton) HoverMoved(*event.HoverEvent) {
}

func (b *tabButton) HoverOut() {
	b.hovered = false
	intwidget.CancelPress(&b.PressTarget)
	b.Refresh()
}

func (b *tabButton) Tapped(ev *event.PointEvent) {
	intwidget.DropFocus(b)
	b.activate(ev)
}

// TypedKey selects the tab on Space and closes it on Delete and Backspace, if the
// user can close it. The arrow keys, Home and End move the focus between the tabs.
func (b *tabButton) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeyDelete || ev.Name == event.KeyBackspace {
		b.close()
		return
	}
	b.RowFocus.TypedKey(ev)
}

// close closes the tab, if the user can close it.
func (b *tabButton) close() {
	if b.onClosed != nil && !b.inert() {
		b.onClosed()
	}
}

// activate selects the tab. ev is nil for a press that is not a tap.
func (b *tabButton) activate(ev *event.PointEvent) {
	if b.inert() {
		return
	}

	intwidget.TapPress(&b.PressTarget, ev)
	b.onTapped()
}

// pressShape is the whole tab, in the colour of its label: Primary on the
// current tab (#1091).
func (b *tabButton) pressShape() (intwidget.PressShape, bool) {
	r, ok := cache.Renderer(b).(*tabButtonRenderer)
	if !ok || b.inert() {
		return intwidget.PressShape{}, false
	}
	return intwidget.PressShape{
		Size:         b.Size(),
		CornerRadius: b.Theme().Size(theme.SizeNameSelectionRadius),
		Content:      r.label.Color(),
	}, true
}

// AccessibleRole returns [core.RoleTab]; AppTabs/DocTabs are the tab list.
func (b *tabButton) AccessibleRole() core.AccessibleRole { return core.RoleTab }

// AccessibleLabel returns the tab's text.
func (b *tabButton) AccessibleLabel() string { return b.text }

// AccessibleState reports the selected and disabled states. The current
// tab is rendered with high importance, which doubles as the selection flag.
func (b *tabButton) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if b.importance == widget.HighImportance {
		state |= core.StateSelected
	}
	if b.inert() {
		state |= core.StateDisabled
	}
	return state
}

// AccessibleActions returns the "select" action, and "delete" for a tab that the
// user can close.
func (b *tabButton) AccessibleActions() []core.AccessibleAction {
	actions := []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this tab"}}
	if b.onClosed != nil {
		actions = append(actions, core.AccessibleAction{Name: core.ActionDelete, Description: "Close this tab"})
	}
	return actions
}

// PerformAccessibleAction selects the tab like a tap would, or closes it.
func (b *tabButton) PerformAccessibleAction(name string) {
	switch name {
	case core.ActionSelect:
		b.activate(nil)
	case core.ActionDelete:
		b.close()
	}
}

type tabButtonRenderer struct {
	button     *tabButton
	background *canvas.Rectangle
	icon       *canvas.Image
	label      *canvas.Text
	close      *tabCloseButton
	objects    []core.CanvasObject
}

func (r *tabButtonRenderer) Destroy() {
}

func (r *tabButtonRenderer) Layout(size geo.Size) {
	th := r.button.Theme()
	pad := th.Size(theme.SizeNamePadding)
	r.background.Resize(size)
	padding := r.padding()
	innerSize := size.Subtract(padding)
	innerOffset := geo.NewPos(padding.Width/2, padding.Height/2)
	labelShift := float32(0)
	if r.icon.Visible() {
		iconSize := r.iconSize()
		var iconOffset geo.Position
		if r.button.iconPosition == buttonIconTop {
			iconOffset = geo.NewPos((innerSize.Width-iconSize)/2, 0)
		} else {
			iconOffset = geo.NewPos(0, (innerSize.Height-iconSize)/2)
		}
		r.icon.Resize(geo.NewSquareSize(iconSize))
		r.icon.Move(innerOffset.Add(iconOffset))
		labelShift = iconSize + pad
	}
	if r.label.Text() != "" {
		var labelOffset geo.Position
		var labelSize geo.Size
		if r.button.iconPosition == buttonIconTop {
			labelOffset = geo.NewPos(0, labelShift)
			labelSize = geo.NewSize(innerSize.Width, r.label.MinSize().Height)
		} else {
			labelOffset = geo.NewPos(labelShift, 0)
			labelSize = geo.NewSize(innerSize.Width-labelShift, innerSize.Height)
		}
		r.label.Resize(labelSize)
		r.label.Move(innerOffset.Add(labelOffset))
	}
	inlineIconSize := th.Size(theme.SizeNameInlineIcon)
	r.close.Move(geo.NewPos(size.Width-inlineIconSize-pad, (size.Height-inlineIconSize)/2))
	r.close.Resize(geo.NewSquareSize(inlineIconSize))
}

func (r *tabButtonRenderer) MinSize() geo.Size {
	th := r.button.Theme()
	var contentWidth, contentHeight float32
	textSize := r.label.MinSize()
	iconSize := r.iconSize()
	padding := th.Size(theme.SizeNamePadding)
	if r.button.iconPosition == buttonIconTop {
		contentWidth = geo.Max(textSize.Width, iconSize)
		if r.icon.Visible() {
			contentHeight += iconSize
		}
		if r.label.Text() != "" {
			if r.icon.Visible() {
				contentHeight += padding
			}
			contentHeight += textSize.Height
		}
	} else {
		contentHeight = geo.Max(textSize.Height, iconSize)
		if r.icon.Visible() {
			contentWidth += iconSize
		}
		if r.label.Text() != "" {
			if r.icon.Visible() {
				contentWidth += padding
			}
			contentWidth += textSize.Width
		}
	}
	if r.button.onClosed != nil {
		inlineIconSize := th.Size(theme.SizeNameInlineIcon)
		contentWidth += inlineIconSize + padding
		contentHeight = geo.Max(contentHeight, inlineIconSize)
	}
	return geo.NewSize(contentWidth, contentHeight).Add(r.padding())
}

func (r *tabButtonRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *tabButtonRenderer) Refresh() {
	th := r.button.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	inert := r.button.inert()
	focused := r.button.HasFocus && !inert
	if focused || (r.button.hovered && !inert) {
		fill := th.Color(theme.ColorNameHover, v)
		if focused {
			content := theme.ColorNameForeground
			if r.button.importance == widget.HighImportance {
				content = theme.ColorNamePrimary
			}
			fill = theme.StateLayerFocus(th.Color(content, v))
		}
		r.background.SetFillColor(fill)
		r.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
		r.background.Show()
	} else {
		r.background.Hide()
	}
	r.background.Refresh()

	r.label.SetText(r.button.text)
	r.label.SetAlignment(r.button.textAlignment)
	if !inert {
		if r.button.importance == widget.HighImportance {
			r.label.SetColor(th.Color(theme.ColorNamePrimary, v))
		} else {
			r.label.SetColor(th.Color(theme.ColorNameForeground, v))
		}
	} else {
		r.label.SetColor(th.Color(theme.ColorNameDisabled, v))
	}
	r.label.SetTextSize(th.Size(theme.SizeNameText))
	if r.button.text == "" {
		r.label.Hide()
	} else {
		r.label.Show()
	}

	r.icon.SetResource(r.button.icon)
	if r.icon.Resource() != nil {
		r.icon.Show()
		switch res := r.icon.Resource().(type) {
		case *theme.ThemedResource:
			if r.button.importance == widget.HighImportance {
				r.icon.SetResource(theme.NewPrimaryThemedResource(res))
			}
		case *theme.PrimaryThemedResource:
			if r.button.importance != widget.HighImportance {
				r.icon.SetResource(res.Original())
			}
		}
		if inert {
			switch res := r.icon.Resource().(type) {
			case *theme.ThemedResource:
				r.icon.SetResource(theme.NewDisabledResource(res))
			case *theme.PrimaryThemedResource:
				r.icon.SetResource(theme.NewDisabledResource(res.Original()))
			}
		}
		r.icon.Refresh()
	} else {
		r.icon.Hide()
	}

	// A tab with the focus shows its close button, as one under the pointer does. A
	// disabled one shows none: it cannot be closed.
	// On mobile, where it always shows, it stays, drawn disabled.
	if r.button.onClosed != nil && (isMobile(r.button.tabs) || (!inert && (focused || r.button.hovered || r.close.hovered))) {
		r.close.Show()
	} else {
		r.close.Hide()
	}
	r.close.Refresh()

	canvas.Refresh(r.button)
}

func (r *tabButtonRenderer) iconSize() float32 {
	iconSize := r.button.Theme().Size(theme.SizeNameInlineIcon)
	if r.button.iconPosition == buttonIconTop {
		return 2 * iconSize
	}

	return iconSize
}

func (r *tabButtonRenderer) padding() geo.Size {
	padding := r.button.Theme().Size(theme.SizeNameInnerPadding)
	if r.label.Text() != "" && r.button.iconPosition == buttonIconInline {
		return geo.NewSquareSize(padding * 2)
	}
	return geo.NewSize(padding, padding*2)
}

var (
	_ core.Widget     = (*tabCloseButton)(nil)
	_ event.Tappable  = (*tabCloseButton)(nil)
	_ event.Hoverable = (*tabCloseButton)(nil)
)

type tabCloseButton struct {
	widget.BaseWidget
	intwidget.PressTarget
	parent   *tabButton
	hovered  bool
	onTapped func()
}

func (b *tabCloseButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	th := b.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	background := canvas.NewRectangle(th.Color(theme.ColorNameHover, v))
	background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
	background.Hide()
	icon := canvas.NewImageFromResource(theme.CancelIcon())

	return &tabCloseButtonRenderer{
		button:     b,
		background: background,
		icon:       icon,
		objects:    []core.CanvasObject{background, intwidget.AttachPress(&b.PressTarget, b.pressShape), icon},
	}
}

// pressShape is a circle around the icon, in its colour, wherever on the
// button the press lands.
func (b *tabCloseButton) pressShape() (intwidget.PressShape, bool) {
	if b.parent.inert() {
		return intwidget.PressShape{}, false
	}
	th := b.Theme()
	content := th.Color(theme.ColorNameForeground, bellui.CurrentApp().Settings().ThemeVariant())
	if b.parent.importance == widget.HighImportance {
		content = th.Color(theme.ColorNamePrimary, bellui.CurrentApp().Settings().ThemeVariant())
	}
	size := b.Size()
	return intwidget.PressShape{
		Size:         size,
		CornerRadius: geo.Min(size.Width, size.Height) / 2,
		Content:      content,
		FromCenter:   true,
	}, true
}

func (b *tabCloseButton) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

func (b *tabCloseButton) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

func (b *tabCloseButton) HoverIn(*event.HoverEvent) {
	b.hovered = true
	b.parent.Refresh()
}

func (b *tabCloseButton) HoverMoved(*event.HoverEvent) {
}

func (b *tabCloseButton) HoverOut() {
	b.hovered = false
	intwidget.CancelPress(&b.PressTarget)
	b.parent.Refresh()
}

func (b *tabCloseButton) Tapped(ev *event.PointEvent) {
	if b.parent.inert() {
		return
	}
	intwidget.TapPress(&b.PressTarget, ev)
	b.onTapped()
}

type tabCloseButtonRenderer struct {
	button     *tabCloseButton
	background *canvas.Rectangle
	icon       *canvas.Image
	objects    []core.CanvasObject
}

func (r *tabCloseButtonRenderer) Destroy() {
}

func (r *tabCloseButtonRenderer) Layout(size geo.Size) {
	r.background.Resize(size)
	r.icon.Resize(size)
}

func (r *tabCloseButtonRenderer) MinSize() geo.Size {
	return geo.NewSquareSize(r.button.Theme().Size(theme.SizeNameInlineIcon))
}

func (r *tabCloseButtonRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *tabCloseButtonRenderer) Refresh() {
	th := r.button.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	inert := r.button.parent.inert()
	if r.button.hovered && !inert {
		r.background.SetFillColor(th.Color(theme.ColorNameHover, v))
		r.background.SetCornerRadius(th.Size(theme.SizeNameSelectionRadius))
		r.background.Show()
	} else {
		r.background.Hide()
	}
	r.background.Refresh()
	if _, ok := r.icon.Resource().(*theme.DisabledResource); ok {
		r.icon.SetResource(theme.CancelIcon())
	}
	switch res := r.icon.Resource().(type) {
	case *theme.ThemedResource:
		if inert {
			r.icon.SetResource(theme.NewDisabledResource(res))
		} else if r.button.parent.importance == widget.HighImportance {
			r.icon.SetResource(theme.NewPrimaryThemedResource(res))
		}
	case *theme.PrimaryThemedResource:
		if inert {
			r.icon.SetResource(theme.NewDisabledResource(res.Original()))
		} else if r.button.parent.importance != widget.HighImportance {
			r.icon.SetResource(res.Original())
		}
	}
	r.icon.Refresh()
}

func mismatchedTabItems(items []*TabItem) bool {
	var hasText, hasIcon bool
	for _, tab := range items {
		hasText = hasText || tab.Text != ""
		hasIcon = hasIcon || tab.Icon != nil
	}

	mismatch := false
	for _, tab := range items {
		if (hasText && tab.Text == "") || (hasIcon && tab.Icon == nil) {
			mismatch = true
			break
		}
	}

	return mismatch
}

func moreIcon(t baseTabs) bellui.Resource {
	if l := t.tabLocation(); l == TabLocationLeading || l == TabLocationTrailing {
		return theme.MoreVerticalIcon()
	}
	return theme.MoreHorizontalIcon()
}
