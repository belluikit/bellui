package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/textdir"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

// TopAppBarAction is an action icon in the top app bar.
//
// When the bar is too narrow for all its actions, it folds some of them into
// an overflow (⋮) menu so the title keeps about three button widths. Only an
// action with a Label folds, since a menu item is text, and never a Pinned
// one. Folding starts from the last action, so put the most important ones
// first (#1456).
type TopAppBarAction struct {
	Icon     bellui.Resource
	OnTapped func()

	// Label names the action. The overflow menu shows it when the action is
	// folded, and screen readers read it as the button's name. An action
	// without a Label never folds.
	//
	// Since: 1.5
	Label string

	// Pinned keeps the action on the bar at any width: it never folds into
	// the overflow menu.
	//
	// Since: 1.5
	Pinned bool
}

var _ core.Accessible = (*TopAppBar)(nil)

// AccessibleRole returns [core.RoleToolbar].
func (t *TopAppBar) AccessibleRole() core.AccessibleRole { return core.RoleToolbar }

// AccessibleLabel returns the app bar title.
func (t *TopAppBar) AccessibleLabel() string { return t.title }

// TopAppBar is an MD3 top application bar with title, navigation icon, and action icons.
//
// Tab stops at the bar once, and the arrow keys, Home and End move the focus
// between its buttons.
//
// A disabled bar draws its navigation and action icons in the disabled
// colours, and those buttons refuse every press. They are the bar's own, built
// from its navigation icon and actions. The title keeps its colour: it takes no
// input, so only the controls look disabled (#1251). The overflow (⋮) button
// stays pressable, so the folded actions can still be seen, but every item in
// its menu is disabled (#1456).
type TopAppBar struct {
	DisableableWidget
	title          string
	navigationIcon bellui.Resource
	actions        []TopAppBarAction

	onNavigation        func()
	navigationListeners listen.List[func()]
}

// NewTopAppBar creates a top app bar.
func NewTopAppBar(title string, navIcon bellui.Resource, navAction func()) *TopAppBar {
	t := &TopAppBar{title: title, navigationIcon: navIcon, onNavigation: navAction}
	t.ExtendBaseWidget(t)
	return t
}

// Title is the title of the bar.
//
// Since: 2.0
func (t *TopAppBar) Title() string {
	own.Check()
	return t.title
}

// SetTitle sets the title.
//
// Since: 2.0
func (t *TopAppBar) SetTitle(title string) {
	own.Check()
	if t.title == title {
		return
	}
	t.title = title
	t.stateChanged(tree.Paint)
}

// NavigationIcon is the icon of the navigation button, or nil if there is none.
//
// Since: 2.0
func (t *TopAppBar) NavigationIcon() bellui.Resource {
	own.Check()
	return t.navigationIcon
}

// SetNavigationIcon sets the icon of the navigation button, or takes the button
// away with nil.
//
// Since: 2.0
func (t *TopAppBar) SetNavigationIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(t.navigationIcon, icon) {
		return
	}
	t.navigationIcon = icon
	t.stateChanged(tree.Layout)
}

// Actions is the list of the actions at the end of the bar. It is a copy.
//
// Since: 2.0
func (t *TopAppBar) Actions() []TopAppBarAction {
	own.Check()
	return slices.Clone(t.actions)
}

// SetActions replaces the actions at the end of the bar. It draws the bar again
// also when they are the ones it has, as their functions can't be compared.
//
// Since: 2.0
func (t *TopAppBar) SetActions(actions []TopAppBarAction) {
	own.Check()
	if len(t.actions) == 0 && len(actions) == 0 {
		return
	}
	t.actions = slices.Clone(actions)
	t.stateChanged(tree.Layout)
}

// OnNavigation is the handler [TopAppBar.SetOnNavigation] set, or nil.
//
// Since: 2.0
func (t *TopAppBar) OnNavigation() func() {
	own.Check()
	return t.onNavigation
}

// SetOnNavigation sets the one function to call when the navigation button is
// tapped, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [TopAppBar.AddNavigationListener].
//
// Since: 2.0
func (t *TopAppBar) SetOnNavigation(navigation func()) {
	own.Check()
	t.onNavigation = navigation
}

// AddNavigationListener adds a function to call when the navigation button is
// tapped, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (t *TopAppBar) AddNavigationListener(navigation func()) (remove func()) {
	own.Check()
	return t.navigationListeners.Add(navigation)
}

// fireNavigation tells the handler and then the listeners.
func (t *TopAppBar) fireNavigation() {
	if f := t.onNavigation; f != nil {
		f()
	}
	t.navigationListeners.Each(func(navigation func()) { navigation() })
}

func (t *TopAppBar) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *TopAppBar) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

func (t *TopAppBar) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	th := t.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	bg := canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v))
	divider := canvas.NewRectangle(th.Color(theme.ColorNameOutlineVariant, v))
	title := canvas.NewText(t.title, th.Color(theme.ColorNameOnSurface, v))
	title.SetTextSize(th.Size(theme.SizeNameTitleLarge))
	style := title.TextStyle()
	style.Bold = true
	title.SetTextStyle(style)

	objects := []core.CanvasObject{bg, divider, title}

	r := &topAppBarRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(objects),
		bg:           bg,
		divider:      divider,
		title:        title,
		bar:          t,
	}
	r.row.shown = r.rowButtons
	r.overflowBtn = newRowButton(&r.row, theme.MoreVerticalIcon(), r.showOverflow)
	r.overflowBtn.SetAccessibilityLabel(lang.L("More options"))
	r.Refresh() // builds the other buttons
	return r
}

type topAppBarRenderer struct {
	internalWidget.BaseRenderer
	bg         *canvas.Rectangle
	divider    *canvas.Rectangle
	title      *canvas.Text
	navBtn     *IconButton
	actionBtns []*IconButton
	row        focusRow[*IconButton]
	bar        *TopAppBar

	// actions is what actionBtns were last built from, so Layout folds
	// the actions the buttons show, even before Refresh sees a change to
	// the bar's own.
	actions []TopAppBarAction
	// folded holds the indexes of the actions in the overflow menu, in
	// order; their buttons are left out of the bar while it is not empty, and
	// overflowBtn put in.
	folded      []int
	overflowBtn *IconButton
	menu        *PopUpMenu
}

func (r *topAppBarRenderer) MinSize() geo.Size {
	th := r.bar.Theme()
	return geo.NewSize(200, th.Size(theme.SizeNameTopBarHeight))
}

func (r *topAppBarRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	r.divider.Move(geo.NewPos(0, size.Height-1))
	r.divider.Resize(geo.NewSize(size.Width, 1))
	th := r.bar.Theme()
	btnSize := th.Size(theme.SizeNameIconButtonSize)
	padding := btnSize * 0.4 // 16 at default 40
	stride := btnSize + padding*0.5
	x := padding

	if r.navBtn != nil {
		r.navBtn.Move(geo.NewPos(x, (size.Height-btnSize)/2))
		r.navBtn.Resize(geo.NewSize(btnSize, btnSize))
		x += stride
	}

	// Fold what does not fit into the overflow menu, then place the buttons
	// left on the bar from the right, the overflow button last.
	if folded := r.fold(size.Width-x, btnSize, padding); !slices.Equal(folded, r.folded) {
		r.folded = folded
		r.SetObjects(r.collectObjects())
	}
	buttons := r.barButtons()
	ax := size.Width - padding*0.5
	for i := len(buttons) - 1; i >= 0; i-- {
		ax -= btnSize
		buttons[i].Move(geo.NewPos(ax, (size.Height-btnSize)/2))
		buttons[i].Resize(geo.NewSize(btnSize, btnSize))
		ax -= padding * 0.25
	}

	// Title, in the room between the navigation button and the first action
	// (the bar's end padding when there are none), keeping the same gap to an
	// action as the navigation button keeps to the title. A title that does
	// not fit ends in an ellipsis, so it never runs under an action (#1454).
	end := size.Width - padding
	if len(buttons) > 0 {
		end = buttons[0].Position().X - padding*0.5
	}
	r.title.SetTextSize(th.Size(theme.SizeNameTitleLarge))
	r.layoutTitle(x, end-x, size.Height)

	// Under a right-to-left layout, reflect every child horizontally so the
	// navigation icon and title sit at the trailing (right) edge and the action
	// icons at the leading (left) edge. The full-width bg/divider map onto
	// themselves, so a blanket pass is safe.
	mirrorIfRTL(r.Objects(), size.Width)
}

// fold returns the indexes of the actions that go into the overflow menu when
// the title, the action buttons and the bar's end padding share avail: none
// when every action fits with the title keeping three button widths. Else
// labelled, unpinned actions fold from the last one, until the title has that
// room or none are left. Folding a single action would only swap its button
// for the overflow one, so it never happens alone. The minimum does not
// depend on the title text, so the actions on the bar stay the same from one
// title to the next (#1456).
func (r *topAppBarRenderer) fold(avail, btnSize, padding float32) []int {
	minTitle := btnSize * 3
	room := func(buttons int) float32 {
		if buttons == 0 {
			return avail - padding
		}
		n := float32(buttons)
		return avail - n*btnSize - (n-1)*padding*0.25 - padding
	}

	count := len(r.actions)
	if room(count) >= minTitle {
		return nil
	}
	var folded []int
	for i := count - 1; i >= 0; i-- {
		if a := r.actions[i]; a.Label == "" || a.Pinned {
			continue
		}
		folded = append(folded, i)
		if len(folded) > 1 && room(count-len(folded)+1) >= minTitle {
			break
		}
	}
	if len(folded) < 2 {
		return nil
	}
	slices.Reverse(folded)
	return folded
}

// barButtons returns the action buttons on the bar, in order: those of the
// actions not folded, and the overflow button when some are.
func (r *topAppBarRenderer) barButtons() []*IconButton {
	if len(r.folded) == 0 {
		return r.actionBtns
	}
	buttons := make([]*IconButton, 0, len(r.actionBtns)-len(r.folded)+1)
	for i, btn := range r.actionBtns {
		if !slices.Contains(r.folded, i) {
			buttons = append(buttons, btn)
		}
	}
	return append(buttons, r.overflowBtn)
}

// rowButtons returns every button on the bar, in reading order.
func (r *topAppBarRenderer) rowButtons() []*IconButton {
	if r.navBtn == nil {
		return r.barButtons()
	}
	return append([]*IconButton{r.navBtn}, r.barButtons()...)
}

// showOverflow opens the overflow menu under its button, listing the folded
// actions by label and icon. On a disabled bar every item is disabled.
func (r *topAppBarRenderer) showOverflow() {
	c := bellui.CurrentApp().Driver().CanvasForObject(r.overflowBtn)
	if c == nil || len(r.folded) == 0 {
		return
	}
	off := r.bar.Disabled()
	items := make([]*bellui.MenuItem, 0, len(r.folded))
	for _, i := range r.folded {
		a := r.actions[i]
		tapped := a.OnTapped
		item := bellui.NewMenuItemWithIcon(a.Label, a.Icon, func() {
			if tapped != nil && !r.bar.Disabled() {
				tapped()
			}
		})
		item.Disabled = off
		items = append(items, item)
	}

	menu := NewPopUpMenu(bellui.NewMenu("", items...), c)
	InheritDirection(menu, r.overflowBtn)
	// Hang the menu from the button's bottom edge, lined up with the bar's
	// end: the button's right edge, or its left one under RTL, where the
	// overflow button sits at the bar's left end.
	btn, w := r.overflowBtn.Size(), menu.MinSize().Width
	pos := bellui.AbsolutePositionForPoint(r.overflowBtn, geo.NewPos(btn.Width, btn.Height)).SubtractXY(w, 0)
	if isRTLAt(r.overflowBtn) {
		pos = bellui.AbsolutePositionForPoint(r.overflowBtn, geo.NewPos(0, btn.Height))
	}
	pos.X = max(pos.X, 0)
	r.menu = menu
	menu.ShowAtPosition(pos)
}

// layoutTitle places the title at x in a room wide, truncating it with an
// ellipsis when the whole title is wider, and drawing nothing when not even
// the ellipsis fits. The text box is resized to the drawn text's measured
// size, so the box width matches the glyphs: this keeps the painter's
// leading→trailing alignment flip a no-op and gives the RTL mirror pass the
// correct width to reflect. A title whose own direction runs against the
// bar's, such as an Arabic title in a first-strong direction scope in an
// English bar, sits at the room's far end, where it starts (#1735).
func (r *topAppBarRenderer) layoutTitle(x, room, height float32) {
	shown := r.title.Text()
	r.title.SetText(r.bar.title)
	if r.title.MinSize().Width > room {
		runes := []rune(r.bar.title)
		keep := 0
		if room > 0 {
			keep, _ = truncateLimit(r.bar, r.bar.title, r.title, room, []rune{'…'})
			keep = min(keep, len(runes))
		}
		// The shaper's measure and MinSize can disagree by a fraction of a
		// pixel, so trust MinSize, and shorten until it fits.
		for ; keep >= 0; keep-- {
			r.title.SetText(string(runes[:keep]) + "…")
			if r.title.MinSize().Width <= room {
				break
			}
		}
		if keep < 0 {
			r.title.SetText("") // not even the ellipsis fits
		}
	}
	if r.title.Text() != shown {
		r.title.Refresh()
	}
	titleSize := r.title.MinSize()
	if textdir.RTL(r.title.TextStyle().Direction, r.title.Text()) != lang.IsRTLDirection() {
		x += max(room-titleSize.Width, 0)
	}
	r.title.Move(geo.NewPos(x, (height-titleSize.Height)/2))
	r.title.Resize(titleSize)
}

func (r *topAppBarRenderer) Refresh() {
	th := r.bar.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerLow, v))
	r.bg.Refresh()

	r.divider.SetFillColor(th.Color(theme.ColorNameOutlineVariant, v))
	r.divider.Refresh()

	// Layout below sets the title's text: the whole title, or as much of it as
	// fits (#1454).
	r.title.SetColor(th.Color(theme.ColorNameOnSurface, v)) // also while disabled (#1251)
	r.title.Refresh()

	// Dynamically add/remove the navigation button.
	changed := false
	if r.bar.navigationIcon != nil && r.navBtn == nil {
		r.navBtn = newRowButton(&r.row, r.bar.navigationIcon, r.bar.fireNavigation)
		r.navBtn.disabled = r.bar.Disabled()
		changed = true
	} else if r.bar.navigationIcon == nil && r.navBtn != nil {
		r.navBtn = nil
		changed = true
	} else if r.navBtn != nil {
		r.navBtn.icon = r.bar.navigationIcon
		r.navBtn.disabled = r.bar.Disabled()
		r.navBtn.Refresh()
	}

	// The buttons there are stay, so that one keeps the focus when its action
	// changes how many there are.
	if count := len(r.bar.actions); count != len(r.actionBtns) {
		if count < len(r.actionBtns) {
			clear(r.actionBtns[count:])
			r.actionBtns = r.actionBtns[:count]
		}
		for len(r.actionBtns) < count {
			r.actionBtns = append(r.actionBtns, newRowButton(&r.row, nil, nil))
		}
		r.folded = nil // Layout folds afresh
		changed = true
	}
	for i, a := range r.bar.actions {
		r.actionBtns[i].icon = a.Icon
		r.actionBtns[i].onTapped = a.OnTapped
		r.actionBtns[i].disabled = r.bar.Disabled()
		r.actionBtns[i].SetAccessibilityLabel(a.Label)
		r.actionBtns[i].Refresh()
	}
	r.actions = slices.Clone(r.bar.actions)
	r.overflowBtn.Refresh() // never disabled: its menu's items are (#1456)

	if changed {
		r.SetObjects(r.collectObjects())
	}
	r.Layout(r.bar.Size())
	canvas.Refresh(r.bar.super())
}

func (r *topAppBarRenderer) collectObjects() []core.CanvasObject {
	objects := []core.CanvasObject{r.bg, r.divider, r.title}
	if r.navBtn != nil {
		objects = append(objects, r.navBtn)
	}
	for _, btn := range r.barButtons() {
		objects = append(objects, btn)
	}
	return objects
}
