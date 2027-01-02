package widget

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// NavigationDrawerItem represents a destination in a NavigationDrawer.
type NavigationDrawerItem struct {
	Label     string
	Icon      bellui.Resource
	IsDivider bool // true = render as separator
}

// drawerScrimStrip is the scrim a drawer leaves uncovered on a canvas too
// narrow for its full width, so a tap beside it can close it: the screen width
// less one app bar, as Material sizes a modal drawer on a phone (#1238).
const drawerScrimStrip = 56

// DrawerSide is the edge of the canvas a [NavigationDrawer] opens against.
//
// Since: 1.3
type DrawerSide int

const (
	// DrawerSideStart opens the drawer against the start edge: the left in a
	// left-to-right layout, the right in a right-to-left one.
	//
	// Since: 1.3
	DrawerSideStart DrawerSide = iota
	// DrawerSideEnd opens the drawer against the end edge: the right in a
	// left-to-right layout, the left in a right-to-left one.
	//
	// Since: 1.3
	DrawerSideEnd
)

// NavigationDrawer is an MD3 slide-out side panel with destinations.
//
// A disabled drawer (Disable) can still be shown and hidden, from code and by
// the user: a tap on the scrim, Escape and the accessibility dismiss close it,
// so a disabled drawer never traps the user (owner, #1277). Its destinations
// take no taps and no accessibility action, OnChanged does not fire, and its
// list does not scroll. The rows are dimmed to MD3's 38%. The Header is the
// app's: its disableable widgets are disabled with the drawer and enabled again
// with it, as a disabled container's content is (belluikit/player#641), and
// what it draws is dimmed.
type NavigationDrawer struct {
	BaseWidget

	items     []*NavigationDrawerItem
	header    core.CanvasObject
	selected  int
	modal     bool
	side      DrawerSide
	top       float32
	direction bellui.Direction

	onChanged            func(int)
	changedListeners     listen.List[func(int)]
	onOpenChanged        func(bool)
	openChangedListeners listen.List[func(bool)]

	canvas  core.Canvas // the last one it was shown on
	popUp   *PopUp
	open    bool
	atRight bool              // the edge the shown drawer opened against
	slide   *bellui.Animation // the slide in or out, while it runs
	closing *PopUp            // the pop-up sliding out, until it is gone

	inset     *bellui.Container // keeps the destinations clear of the system insets
	placedFor placement         // what the shown drawer's geometry was worked out from

	disabled  bool
	list      *bellui.Container   // the shown drawer's header, destinations and dividers
	rows      []*drawerItemWidget // the shown drawer's destinations
	row       focusRow[*drawerItemWidget]
	scroll    *internalWidget.Scroll // holds the list in the shown drawer
	headerBox *drawerHeaderBox       // holds the header in the shown drawer
	cascade   internalWidget.DisableCascade
}

var _ core.Disableable = (*NavigationDrawer)(nil)

// Disable makes the drawer's destinations inert and disables the widgets in its
// Header. It is safe before the drawer is first shown and while it is open.
// The drawer can still be shown, hidden and toggled.
//
// Since: 1.7
func (d *NavigationDrawer) Disable() {
	own.Check()
	d.disabled = true
	d.syncDisabled()
}

// Enable makes the destinations take input again, and enables the Header's
// widgets that Disable disabled: one the app disabled itself stays disabled.
//
// Since: 1.7
func (d *NavigationDrawer) Enable() {
	own.Check()
	d.disabled = false
	d.syncDisabled()
}

// Disabled reports whether the drawer is disabled.
//
// Since: 1.7
func (d *NavigationDrawer) Disabled() bool { return d.disabled }

// syncDisabled gives the shown drawer's rows and header the drawer's state,
// and runs the header's cascade. Show runs it too, for the rows it builds and
// a Header the app replaced.
func (d *NavigationDrawer) syncDisabled() {
	set := func(w core.Disableable) {
		if d.disabled {
			w.Disable()
		} else {
			w.Enable()
		}
	}
	for _, row := range d.rows {
		set(row)
	}
	if d.headerBox != nil {
		set(d.headerBox)
	}
	d.cascade.Sync(d.disabled, d.header)
}

// NewNavigationDrawer creates a navigation drawer.
func NewNavigationDrawer(items []*NavigationDrawerItem, changed func(int)) *NavigationDrawer {
	d := &NavigationDrawer{items: slices.Clone(items), onChanged: changed, modal: true}
	d.row.Shown = func() []*drawerItemWidget { return d.rows }
	d.row.Chosen = func() (*drawerItemWidget, bool) {
		for _, row := range d.rows {
			if row.index == d.selected {
				return row, true
			}
		}
		return nil, false
	}
	d.row.Reveal = func(w *drawerItemWidget) { internalWidget.ScrollToShow(d.scroll, w) }
	d.ExtendBaseWidget(d)
	return d
}

// Items is the list of the destinations and dividers. It is a copy.
//
// Since: 2.0
func (d *NavigationDrawer) Items() []*NavigationDrawerItem {
	own.Check()
	return slices.Clone(d.items)
}

// SetItems replaces the destinations and dividers, also while the drawer is open.
// The index of the selected one stays. The items stay the app's own: after
// changing one in place, call Refresh.
//
// Since: 2.0
func (d *NavigationDrawer) SetItems(items []*NavigationDrawerItem) {
	own.Check()
	if slices.Equal(d.items, items) {
		return
	}
	d.items = slices.Clone(items)
	if p := d.popUp; p.showing() {
		d.list.SetObjects(d.build()...)
		p.stateChanged(tree.Layout)
	}
}

// Header is what the drawer shows above its destinations, or nil.
//
// Since: 2.0
func (d *NavigationDrawer) Header() core.CanvasObject {
	own.Check()
	return d.header
}

// SetHeader sets what the drawer shows above its destinations, or nothing when it
// is nil. The widgets in it are disabled with the drawer.
//
// Since: 2.0
func (d *NavigationDrawer) SetHeader(header core.CanvasObject) {
	own.Check()
	if sameObject(d.header, header) {
		return
	}
	d.header = header
	d.syncDisabled() // one that left is enabled again
	if p := d.popUp; p.showing() {
		d.list.SetObjects(d.build()...)
		p.stateChanged(tree.Layout)
	}
}

// Selected is the index of the selected destination in [NavigationDrawer.Items],
// which counts the dividers too. One out of range selects nothing.
//
// Since: 2.0
func (d *NavigationDrawer) Selected() int {
	own.Check()
	return d.selected
}

// SetSelected selects the destination at index, or none when it is out of range.
// It reports the change as the user's own does, and leaves the drawer open.
// [NavigationDrawer.SetSelectedSilently] doesn't report it.
//
// Since: 2.0
func (d *NavigationDrawer) SetSelected(index int) {
	if d.setSelected(index) {
		d.fireChanged(index)
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is
// called.
//
// Since: 2.0
func (d *NavigationDrawer) SetSelectedSilently(index int) {
	d.setSelected(index)
}

func (d *NavigationDrawer) setSelected(index int) (changed bool) {
	own.Check()
	if d.selected == index {
		return false
	}
	d.selected = index
	for _, row := range d.rows {
		if row.selected != (row.index == index) {
			row.stateChanged(tree.Paint)
		}
	}
	return true
}

// OnChanged is the handler [NavigationDrawer.SetOnChanged] set, or nil.
//
// Since: 2.0
func (d *NavigationDrawer) OnChanged() func(int) {
	own.Check()
	return d.onChanged
}

// SetOnChanged sets the one function to call with the index of the destination
// the user picked, also when it was selected already, in place of the one it had.
// It belongs to whoever makes the widget; other code uses
// [NavigationDrawer.AddChangedListener].
//
// Since: 2.0
func (d *NavigationDrawer) SetOnChanged(changed func(int)) {
	own.Check()
	d.onChanged = changed
}

// AddChangedListener adds a function to call with the index of the destination
// the user picked, also when it was selected already, after the handler and the
// listeners added before. The function it returns removes it.
//
// Since: 2.0
func (d *NavigationDrawer) AddChangedListener(changed func(int)) (remove func()) {
	own.Check()
	return d.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (d *NavigationDrawer) fireChanged(index int) {
	if f := d.onChanged; f != nil {
		f(index)
	}
	d.changedListeners.Each(func(changed func(int)) { changed(index) })
}

// Modal reports whether the drawer keeps the user from what is beneath it.
//
// Since: 2.0
func (d *NavigationDrawer) Modal() bool {
	own.Check()
	return d.modal
}

// SetModal sets whether the drawer keeps the user from what is beneath it, under
// a scrim, which is so unless set. A tap beside the drawer closes it either way.
//
// Since: 2.0
func (d *NavigationDrawer) SetModal(modal bool) {
	own.Check()
	if d.modal == modal {
		return
	}
	d.modal = modal
	if p := d.popUp; p.showing() {
		p.modalDismissOnTap = modal
		p.setModal(modal)
	}
}

// Side is the edge the drawer opens against.
//
// Since: 2.0
func (d *NavigationDrawer) Side() DrawerSide {
	own.Check()
	return d.side
}

// SetSide sets the edge the drawer opens against. An open one moves there. The
// system insets on that side, such as a landscape notch, move with it. With
// animations on, the drawer slides in from its edge and back out to it.
//
// Since: 2.0
func (d *NavigationDrawer) SetSide(side DrawerSide) {
	own.Check()
	if d.side == side {
		return
	}
	d.side = side
	if p := d.popUp; p.showing() {
		d.atRight = d.opensAtRight(p.canvas)
		d.placedFor = placement{}
		p.stateChanged(tree.Layout)
	}
}

// Top is the canvas y where the drawer and its scrim begin.
//
// Since: 2.0
func (d *NavigationDrawer) Top() float32 {
	own.Check()
	return d.top
}

// SetTop sets the canvas y where the drawer and its scrim begin. Zero covers the
// whole height. Above it the drawer is not there for input: a tap reaches the
// widget underneath, such as a header button, and leaves the drawer open. The
// status-bar inset applies only to the part of it below top.
//
// Since: 2.0
func (d *NavigationDrawer) SetTop(top float32) {
	own.Check()
	if d.top == top {
		return
	}
	d.top = top
	if p := d.popUp; p.showing() {
		d.placedFor = placement{}
		p.stateChanged(tree.Layout)
	}
}

// Direction is the direction [NavigationDrawer.SetDirection] set.
//
// Since: 2.0
func (d *NavigationDrawer) Direction() bellui.Direction {
	own.Check()
	return d.direction
}

// SetDirection sets the direction the drawer's destinations and header take, as a
// container.DirectionScope given it would apply: DirectionLTR or DirectionRTL
// lays them out in that direction, and bellui.TextDirectionFirstStrong makes
// their text take its direction from its letters. The drawer is shown on a
// canvas, outside any scope around the widget that opens it, so a scope does not
// reach it. The default, DirectionAuto, leaves them in the canvas' direction. The
// side is read against the canvas' direction, not this one.
//
// Since: 2.0
func (d *NavigationDrawer) SetDirection(direction bellui.Direction) {
	own.Check()
	if d.direction == direction {
		return
	}
	d.direction = direction
	if p := d.popUp; p.showing() {
		driver.ApplyDirection(p, direction)
		p.Refresh() // text already laid out takes it when refreshed
	}
}

// OnOpenChanged is the handler [NavigationDrawer.SetOnOpenChanged] set, or nil.
//
// Since: 2.0
func (d *NavigationDrawer) OnOpenChanged() func(bool) {
	own.Check()
	return d.onOpenChanged
}

// SetOnOpenChanged sets the one function to call with whether the drawer is open,
// each time it opens or closes, in place of the one it had. It belongs to whoever
// makes the widget; other code uses [NavigationDrawer.AddOpenChangedListener]. It
// is told whatever did it: ShowOn, Hide, Toggle, a destination tap, or the user
// dismissing the drawer (a tap on the scrim, Escape, the accessibility action).
// An app can then show what the drawer's button would do, such as an X while it's
// open. It is told of a change only: showing an open drawer again isn't one.
//
// Since: 2.0
func (d *NavigationDrawer) SetOnOpenChanged(openChanged func(bool)) {
	own.Check()
	d.onOpenChanged = openChanged
}

// AddOpenChangedListener adds a function to call with whether the drawer is open,
// each time it opens or closes, after the handler and the listeners added before.
// The function it returns removes it.
//
// Since: 2.0
func (d *NavigationDrawer) AddOpenChangedListener(openChanged func(bool)) (remove func()) {
	own.Check()
	return d.openChangedListeners.Add(openChanged)
}

// fireOpenChanged tells the handler and then the listeners.
func (d *NavigationDrawer) fireOpenChanged(open bool) {
	if f := d.onOpenChanged; f != nil {
		f(open)
	}
	d.openChangedListeners.Each(func(openChanged func(bool)) { openChanged(open) })
}

// Show shows the drawer again on the canvas it was shown on last. It does nothing
// when the drawer is open, or before the first [NavigationDrawer.ShowOn].
func (d *NavigationDrawer) Show() {
	own.Check()
	if d.canvas != nil && !d.IsOpen() {
		d.ShowOn(d.canvas)
	}
}

// Visible reports whether the drawer is open, as [NavigationDrawer.IsOpen] does.
func (d *NavigationDrawer) Visible() bool { return d.IsOpen() }

// Refresh draws an open drawer again, with what changed in its items.
func (d *NavigationDrawer) Refresh() {
	own.Check()
	if d.popUp.showing() {
		d.list.SetObjects(d.build()...)
		d.popUp.Refresh()
	}
}

// CreateRenderer returns a renderer that draws nothing: the drawer is shown over a
// canvas, and not where it is put.
func (d *NavigationDrawer) CreateRenderer() core.WidgetRenderer {
	d.ExtendBaseWidget(d)
	return &overlayRenderer{}
}

// ShowOn displays the drawer on the given canvas.
//
// Since: 2.0
func (d *NavigationDrawer) ShowOn(c core.Canvas) {
	own.Check()
	d.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the drawer at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's drawer over the old: hide the old one, then
// show the new one in place, in the same turn. ShowOn slides in again.
// Hiding it slides it out as usual.
//
// Since: 1.19
func (d *NavigationDrawer) ShowInPlace(c core.Canvas) {
	own.Check()
	d.show(c, false)
}

func (d *NavigationDrawer) show(c core.Canvas, slide bool) {
	d.canvas = c
	d.hideNow()

	d.headerBox, d.rows = nil, nil
	d.row.Reset()
	d.list = bellui.NewContainer(layout.NewVBoxLayout(), d.build()...)

	atRight := d.opensAtRight(c)
	d.atRight = atRight
	padded := bellui.NewContainer(layout.NewPaddedLayout(), d.list)
	d.inset = bellui.NewContainer(nil, padded)
	x, top, size := d.place(c)
	// Scroll so destination lists taller than the canvas remain reachable.
	scroll := internalWidget.NewScroll(d.inset)
	d.scroll = scroll
	scroll.SetInert(d.Disabled) // a disabled drawer's list does not scroll

	d.popUp = NewPopUp(scroll, c)
	d.popUp.modal = d.modal
	d.popUp.modalDismissOnTap = d.modal
	d.popUp.edgeToEdge = true // it keeps its destinations clear of the bars itself
	d.popUp.coverTop = top - d.placedFor.room.Pos.Y
	driver.ApplyDirection(d.popUp, d.direction) // the canvas forgets it when the drawer closes (#1744)
	// The scrim, Escape and the accessibility dismiss close the drawer as
	// Hide does, so they slide it out too (#1186).
	d.popUp.onDismissed = d.Hide

	d.popUp.Resize(size)
	if slide {
		d.popUp.Show()
		d.slideIn(x, top, size.Width, atRight)
	} else {
		d.popUp.showInPlace(geo.NewPos(x, top))
	}
	// Set last: the Show and Move above refresh the pop-up, and the drawer
	// is already placed for this canvas.
	p := d.popUp
	p.onRefresh = func() { d.placeAgain(p) }
	d.setOpen(true)
}

// build makes the rows of the shown drawer, and returns them with the dividers
// and the header. It keeps the header's box while the header is the same, and the
// rows it has, so that a focus in them stays.
func (d *NavigationDrawer) build() []core.CanvasObject {
	var objects []core.CanvasObject
	switch {
	case d.header == nil:
		d.headerBox = nil
	case d.headerBox == nil || !sameObject(d.headerBox.content, d.header):
		d.headerBox = &drawerHeaderBox{content: d.header}
		d.headerBox.ExtendBaseWidget(d.headerBox)
	}
	if d.headerBox != nil {
		objects = append(objects, d.headerBox)
	}

	had := d.rows
	d.rows = nil
	for i, item := range d.items {
		if item.IsDivider {
			objects = append(objects, NewSeparator())
			continue
		}
		row, ok := itemAt(had, len(d.rows))
		if ok {
			row.item, row.index = item, i
			row.look()
		} else {
			row = newDrawerItemWidget(d, item, i)
		}
		d.rows = append(d.rows, row)
		objects = append(objects, row)
	}
	d.syncDisabled()
	if d.popUp != nil {
		d.row.ItemsChanged(d.popUp)
	}
	return objects
}

// pick is a tap on the destination at index: it selects it and closes the drawer.
func (d *NavigationDrawer) pick(index int) {
	if !d.open {
		return // a drawer sliding out takes no choice
	}
	d.setSelected(index)
	// The tap closes the drawer, so what the handler opens is not the drawer's
	// to take with it (#2084).
	d.popUp.noteAbove()
	d.fireChanged(index)
	d.Hide()
}

// placement is what a drawer's geometry was worked out from: the
// room for pop-ups on its canvas, and the interactive area, which a rotation
// changes (#1467).
type placement struct {
	room     geo.Rectangle
	areaPos  geo.Position
	areaSize geo.Size
}

func placementOf(c core.Canvas) placement {
	areaPos, areaSize := c.InteractiveArea()
	return placement{room: driver.PopUpRoom(c), areaPos: areaPos, areaSize: areaSize}
}

// place works out the drawer's geometry on c: the x it rests at against its
// edge, the top it starts at, and its size. It sets the inset container's
// padding, which keeps the destinations clear of the system insets, and
// records what the geometry was worked out from.
func (d *NavigationDrawer) place(c core.Canvas) (x, top float32, size geo.Size) {
	// The drawer surface runs edge to edge, but its destinations keep clear of
	// the system insets (status bar, home indicator, a landscape notch).
	d.placedFor = placementOf(c)
	insetPos, insetSize := d.placedFor.areaPos, d.placedFor.areaSize
	room := d.placedFor.room
	right, bottom := room.Pos.X+room.Size.Width, room.Pos.Y+room.Size.Height
	top = room.Pos.Y + min(max(d.top, 0), room.Size.Height)
	insetTop := max(insetPos.Y-top, 0)
	insetBottom := max(bottom-insetPos.Y-insetSize.Height, 0)
	insetLeft := insetPos.X - room.Pos.X
	insetRight := max(right-insetPos.X-insetSize.Width, 0)
	if d.atRight {
		insetLeft = 0
	} else {
		insetRight = 0
	}
	// No wider than the canvas less a strip of scrim: the pop-up would cut a
	// wider drawer to the canvas but keep its x, so an end drawer stopped
	// short of its edge (#1238).
	width := min(float32(360)+insetLeft+insetRight, max(room.Size.Width-drawerScrimStrip, 0))
	kids.SetLayout(d.inset, layout.NewCustomPaddedLayout(insetTop, insetBottom, insetLeft, insetRight))
	x = room.Pos.X
	if d.atRight {
		x = right - width
	}
	return x, top, geo.NewSize(width, bottom-top)
}

// placeAgain places the open drawer again when its side or top was set, or its
// canvas changed size or insets since it was placed, as a rotation does: it stays against the edge
// it opened on, spans the new height, and keeps clear of the new insets
// (#1467). A slide in still running ends where the drawer now rests. The
// pop-up calls it from its Refresh, which is how every driver tells an open
// pop-up its canvas was resized, so it sets the geometry without refreshing
// the pop-up again.
func (d *NavigationDrawer) placeAgain(p *PopUp) {
	if p != d.popUp || placementOf(p.canvas) == d.placedFor {
		return // a drawer sliding out, or nothing changed
	}
	d.stopSlide()
	x, top, size := d.place(p.canvas)
	p.coverTop = top - d.placedFor.room.Pos.Y
	p.innerSize = size
	p.innerPos = geo.NewPos(x, top)
	p.innerPosMoved = true
}

// setOpen records whether the drawer is open, and tells OnOpenChanged when
// that changes.
func (d *NavigationDrawer) setOpen(open bool) {
	if d.open == open {
		return
	}
	d.open = open
	d.fireOpenChanged(open)
}

// slideIn moves the drawer in from beyond its edge to x, as SideSheet does
// (#1171).
func (d *NavigationDrawer) slideIn(x, top, width float32, atRight bool) {
	room := d.placedFor.room
	from := room.Pos.X - width
	if atRight {
		from = room.Pos.X + room.Size.Width
	}
	p := d.popUp
	p.Move(geo.NewPos(from, top))
	d.slide = bellui.NewAnimation(canvas.DurationMedium2, func(done float32) {
		p.Move(geo.NewPos(from+(x-from)*done, top))
	})
	d.slide.Curve = bellui.AnimationEaseStandardDecelerate
	d.slide.Start()
}

// slideOut moves the closing drawer from where it is to beyond the edge it
// opened against, then hides its pop-up (#1186). The exit is shorter than the
// entrance and accelerates, as MD3 motion has it. Until it is gone the pop-up
// is hiding: it absorbs taps on its scrim and leaves Escape to what is beneath.
func (d *NavigationDrawer) slideOut(p *PopUp) {
	from, top := p.innerPos.X, p.innerPos.Y
	// The edge is read on every frame: a rotation during the slide moves the
	// right edge, and a target fixed at the start would leave the drawer on
	// screen when it hides (#1467).
	to := func() float32 {
		room := p.room()
		if d.atRight {
			return room.Pos.X + room.Size.Width
		}
		return room.Pos.X - p.innerSize.Width
	}
	p.isHiding = true
	d.closing = p
	d.slide = bellui.NewAnimation(canvas.DurationShort4, func(done float32) {
		if d.closing != p {
			return
		}
		p.Move(geo.NewPos(from+(to()-from)*done, top))
		if done >= 1 {
			d.closing = nil
			d.slide = nil
			p.Hide()
		}
	})
	d.slide.Curve = bellui.AnimationEaseStandardAccelerate
	d.slide.Start()
}

// opensAtRight reports whether the drawer opens against the right edge of c:
// the end side in a left-to-right layout, the start side in a right-to-left
// one.
func (d *NavigationDrawer) opensAtRight(c core.Canvas) bool {
	rtl := lang.IsRTLDirection()
	if content := c.Content(); content != nil {
		rtl = isRTLAt(content)
	}
	return (d.side == DrawerSideEnd) != rtl
}

// Hide dismisses the drawer. With animations on, it slides out to its edge;
// it is no longer open from the moment the slide begins. Hiding a drawer
// already sliding out lets the slide finish, as when OnChanged hides it before
// the destination tap does.
func (d *NavigationDrawer) Hide() {
	own.Check()
	p := d.popUp
	if p == nil && d.closing != nil {
		return
	}
	slide := p != nil && p.Visible() && bellui.CurrentApp().Settings().ShowAnimations()
	if slide {
		d.stopSlide()
		p.noteAbove() // before OnOpenChanged and the slide: what they open stays (#2084)
		d.popUp = nil
	} else {
		d.hideNow()
	}
	// closed from here, slid out or not: one place tells OnOpenChanged
	d.setOpen(false)
	if slide {
		d.slideOut(p)
	}
}

// hideNow dismisses the drawer without the slide out, and ends one in
// progress: Show replaces a closing drawer at once. It leaves open to its
// caller: Show, putting the drawer back at once, keeps it open.
func (d *NavigationDrawer) hideNow() {
	d.stopSlide()
	if d.closing != nil {
		d.closing.Hide()
		d.closing = nil
	}
	if d.popUp != nil {
		d.popUp.Hide()
		d.popUp = nil
	}
}

func (d *NavigationDrawer) stopSlide() {
	if d.slide != nil {
		d.slide.Stop()
		d.slide = nil
	}
}

// IsOpen returns whether the drawer is showing.
func (d *NavigationDrawer) IsOpen() bool {
	own.Check()
	if d.open && d.popUp != nil && !d.popUp.Visible() {
		d.popUp = nil
		d.setOpen(false)
	}
	return d.open
}

// Toggle opens or closes the drawer.
func (d *NavigationDrawer) Toggle(c core.Canvas) {
	own.Check()
	if d.IsOpen() {
		d.Hide()
	} else {
		d.ShowOn(c)
	}
}

// --- internal drawer item ---

// drawerItemWidget is one destination. It is disabled with its drawer, and
// the paint walk dims it, its selection pill included.
type drawerItemWidget struct {
	DisableableWidget
	pressTarget
	internalWidget.RowFocus[*drawerItemWidget]
	drawer   *NavigationDrawer
	item     *NavigationDrawerItem
	index    int // in the drawer's items
	bg       *canvas.Rectangle
	icon     *canvas.Image
	label    *canvas.Text
	selected bool
	onTap    func()

	iconOf    bellui.Resource // what the icon was drawn from,
	iconColor color.Color     // and in which color
}

func newDrawerItemWidget(d *NavigationDrawer, item *NavigationDrawerItem, index int) *drawerItemWidget {
	w := &drawerItemWidget{
		drawer: d, item: item, index: index,
		bg:    canvas.NewRectangle(color.Transparent),
		icon:  canvas.NewImageFromResource(nil),
		label: canvas.NewText("", color.Transparent),
	}
	w.onTap = func() { d.pick(w.index) }
	w.RowFocus = navFocus(&d.row, w, func() { w.pick(nil) })
	w.bg.SetCornerRadius(28)
	w.icon.SetFillMode(canvas.ImageFillContain)
	w.label.SetTextSize(14)
	w.look()
	w.icon.Resize(geo.NewSize(24, 24))
	w.ExtendBaseWidget(w)
	return w
}

// look gives the row what its item and the theme say, and the pill of the
// selected one.
func (w *drawerItemWidget) look() {
	th := themeOn(w.drawer.canvas)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	w.selected = w.index == w.drawer.selected
	fg, bg := theme.ColorNameOnSurfaceVariant, color.Color(color.Transparent)
	if w.selected {
		fg, bg = theme.ColorNameOnSecondaryContainer, th.Color(theme.ColorNameSecondaryContainer, v)
	}
	if w.HasFocus {
		bg = blendColor(bg, theme.StateLayerFocus(th.Color(fg, v)))
	}
	w.bg.SetFillColor(bg)
	w.label.SetText(w.item.Label)
	w.label.SetColor(th.Color(fg, v))
	style := w.label.TextStyle()
	style.Bold = w.selected
	w.label.SetTextStyle(style)

	// An item with no icon is a label alone, starting where the icon would
	// (#1179). The icon is drawn again only for another picture or color.
	if sameResource(w.iconOf, w.item.Icon) && w.iconColor == w.label.Color() {
		return
	}
	w.iconOf, w.iconColor = w.item.Icon, w.label.Color()
	if w.item.Icon == nil {
		w.icon.SetResource(nil)
		w.icon.Hide()
		return
	}
	w.icon.SetResource(theme.NewColoredResource(w.item.Icon, fg))
	w.icon.Show()
	w.icon.Refresh()
}

func (w *drawerItemWidget) Tapped(ev *event.PointEvent) {
	w.pick(ev) // it closes the drawer, and the focus in it goes with that
}

// pick selects the destination. ev is nil for a press that is not a tap.
func (w *drawerItemWidget) pick(ev *event.PointEvent) {
	if w.onTap != nil && !w.Disabled() {
		internalWidget.TapPress(&w.pressTarget, ev)
		w.onTap()
	}
}

// HoverIn does nothing: the item is Hoverable for HoverOut.
func (w *drawerItemWidget) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (w *drawerItemWidget) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the item: it gets no MouseUp
// for a release elsewhere.
func (w *drawerItemWidget) HoverOut() {
	internalWidget.CancelPress(&w.pressTarget)
}

// pressShape is the whole item, a pill like its selection, in its label's
// colour.
func (w *drawerItemWidget) pressShape() (internalWidget.PressShape, bool) {
	if w.onTap == nil || w.Disabled() {
		return internalWidget.PressShape{}, false
	}
	return internalWidget.PressShape{
		Size:         w.Size(),
		CornerRadius: w.bg.CornerRadius(),
		Content:      w.label.Color(),
	}, true
}

// AccessibleRole returns [core.RoleMenuItem]; the drawer is a menu-like
// list of destinations shown in a popup.
func (w *drawerItemWidget) AccessibleRole() core.AccessibleRole { return core.RoleMenuItem }

// AccessibleLabel returns the destination's label.
func (w *drawerItemWidget) AccessibleLabel() string { return w.label.Text() }

// AccessibleState reports whether the destination is selected, and whether
// its drawer is disabled.
func (w *drawerItemWidget) AccessibleState() core.AccessibleState {
	var s core.AccessibleState
	if w.selected {
		s |= core.StateSelected
	}
	if w.Disabled() {
		s |= core.StateDisabled
	}
	return s
}

// AccessibleActions returns the "select" action.
func (w *drawerItemWidget) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this destination"}}
}

// PerformAccessibleAction selects the destination like a tap would.
func (w *drawerItemWidget) PerformAccessibleAction(name string) {
	if name == core.ActionSelect {
		w.pick(nil)
	}
}

func (w *drawerItemWidget) CreateRenderer() core.WidgetRenderer {
	w.ExtendBaseWidget(w)
	return &drawerItemRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{w.bg, internalWidget.AttachPress(&w.pressTarget, w.pressShape), w.icon, w.label}),
		item:         w,
	}
}

type drawerItemRenderer struct {
	internalWidget.BaseRenderer
	item *drawerItemWidget
}

func (r *drawerItemRenderer) MinSize() geo.Size {
	return geo.NewSize(280, 56)
}

// Layout places the icon and then the label from the start edge: the left in
// a left-to-right layout, the right in a right-to-left one (#1459). It reads
// the item's own direction, not the ambient one, as a menu item does: the
// drawer lays its rows out when shown, outside a layout walk.
func (r *drawerItemRenderer) Layout(size geo.Size) {
	rtl := isRTLAt(r.item)
	place := func(o core.CanvasObject, x, y float32) {
		if rtl {
			x = size.Width - x - o.Size().Width
		}
		o.Move(geo.NewPos(x, y))
	}
	r.item.bg.Resize(size)
	r.item.icon.Resize(geo.NewSize(24, 24))
	place(r.item.icon, 16, (size.Height-24)/2)
	labelSize := r.item.label.MinSize()
	labelX := float32(52)
	if !r.item.icon.Visible() {
		labelX = 16
	}
	r.item.label.Resize(labelSize)
	place(r.item.label, labelX, (size.Height-labelSize.Height)/2)
}

func (r *drawerItemRenderer) Refresh() {
	r.item.look()
	r.Layout(r.item.Size())
	canvas.Refresh(r.item.super())
}

// drawerHeaderBox holds the app's Header in the drawer. Disabled with the
// drawer, it makes what the Header draws inert, so the paint walk dims a label
// or an image there, and leaves a widget that draws its own disabled look,
// such as a Button the cascade disabled, alone (#1393).
type drawerHeaderBox struct {
	DisableableWidget
	content core.CanvasObject
}

func (b *drawerHeaderBox) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	return NewSimpleRenderer(b.content)
}
