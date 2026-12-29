package widget

import (
	"image/color"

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
	Items     []*NavigationDrawerItem
	Header    core.CanvasObject // optional header content
	Selected  int
	OnChanged func(int) `json:"-"`
	Modal     bool

	// Side is the edge the drawer opens against. The system insets on that
	// side, such as a landscape notch, move with it. With animations on, the
	// drawer slides in from its edge and back out to it.
	//
	// Since: 1.3
	Side DrawerSide
	// Top is the canvas y where the drawer and its scrim begin. Zero covers
	// the whole height. Above Top the drawer is not there for input: a tap
	// reaches the widget underneath, such as a header button, and leaves the
	// drawer open. The status-bar inset applies only to the part of it below
	// Top.
	//
	// Since: 1.3
	Top float32
	// OnOpenChanged, when set, is told each time the drawer opens or closes,
	// whatever did it: Show, Hide, Toggle, a destination tap, or the user
	// dismissing it (a tap on the scrim, Escape, the accessibility action).
	// An app can then show what the drawer's button would do, such as an X
	// while it's open. It fires on a change only: showing an open drawer
	// again doesn't.
	//
	// Since: 1.3
	OnOpenChanged func(open bool) `json:"-"`
	// Direction is the direction the drawer's destinations and header take,
	// as a container.DirectionScope given it would apply: DirectionLTR or
	// DirectionRTL lays them out in that direction, and
	// bellui.TextDirectionFirstStrong makes their text take its direction
	// from its letters. The drawer is shown on a canvas, outside any scope
	// around the widget that opens it, so a scope does not reach it. The
	// default, DirectionAuto, leaves them in the canvas' direction. Side is
	// read against the canvas' direction, not this one. Set it before Show.
	//
	// Since: 1.11
	Direction bellui.Direction

	canvas  core.Canvas
	popUp   *PopUp
	open    bool
	atRight bool              // the edge the shown drawer opened against
	slide   *bellui.Animation // the slide in or out, while it runs
	closing *PopUp            // the pop-up sliding out, until it is gone

	inset     *bellui.Container // keeps the destinations clear of the system insets
	placedFor placement         // what the shown drawer's geometry was worked out from

	disabled bool
	rows     []*drawerItemWidget // the shown drawer's destinations
	header   *drawerHeaderBox    // holds Header in the shown drawer
	cascade  internalWidget.DisableCascade
}

var _ core.Disableable = (*NavigationDrawer)(nil)

// Disable makes the drawer's destinations inert and disables the widgets in its
// Header. It is safe before the drawer is first shown and while it is open.
// The drawer can still be shown, hidden and toggled.
//
// Since: 1.7
func (d *NavigationDrawer) Disable() {
	d.disabled = true
	d.syncDisabled()
}

// Enable makes the destinations take input again, and enables the Header's
// widgets that Disable disabled: one the app disabled itself stays disabled.
//
// Since: 1.7
func (d *NavigationDrawer) Enable() {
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
	if d.header != nil {
		set(d.header)
	}
	d.cascade.Sync(d.disabled, d.Header)
}

// NewNavigationDrawer creates a navigation drawer.
func NewNavigationDrawer(items []*NavigationDrawerItem, changed func(int)) *NavigationDrawer {
	return &NavigationDrawer{Items: items, OnChanged: changed, Modal: true}
}

// Show displays the drawer on the given canvas.
func (d *NavigationDrawer) Show(c core.Canvas) {
	d.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the drawer at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's drawer over the old: hide the old one, then
// show the new one in place, in the same turn. Show slides in again.
// Hiding it slides it out as usual.
//
// Since: 1.19
func (d *NavigationDrawer) ShowInPlace(c core.Canvas) {
	d.show(c, false)
}

func (d *NavigationDrawer) show(c core.Canvas, slide bool) {
	d.canvas = c
	d.hideNow()

	th := themeOn(c)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	var objects []core.CanvasObject

	d.rows, d.header = nil, nil
	if d.Header != nil {
		d.header = &drawerHeaderBox{content: d.Header}
		d.header.ExtendBaseWidget(d.header)
		objects = append(objects, d.header)
	}

	for i, item := range d.Items {
		if item.IsDivider {
			sep := NewSeparator()
			objects = append(objects, sep)
			continue
		}

		idx := i
		bg := canvas.NewRectangle(color.Transparent)
		bg.CornerRadius = 28

		label := canvas.NewText(item.Label, th.Color(theme.ColorNameOnSurface, v))
		label.TextSize = 14

		iconColor := theme.ColorNameOnSurfaceVariant
		if idx == d.Selected {
			bg.FillColor = th.Color(theme.ColorNameSecondaryContainer, v)
			iconColor = theme.ColorNameOnSecondaryContainer
			label.Color = th.Color(theme.ColorNameOnSecondaryContainer, v)
			label.TextStyle.Bold = true
		} else {
			label.Color = th.Color(theme.ColorNameOnSurfaceVariant, v)
		}
		// The icon gets its source before its size, so the Resize draws it
		// (#1298). An item with no icon is a label alone, starting where the
		// icon would (#1179).
		var res bellui.Resource
		if item.Icon != nil {
			res = theme.NewColoredResource(item.Icon, iconColor)
		}
		icon := canvas.NewImageFromResource(res)
		icon.FillMode = canvas.ImageFillContain
		if res == nil {
			icon.Hide()
		}
		icon.Resize(geo.NewSize(24, 24))

		row := &drawerItemWidget{
			bg: bg, icon: icon, label: label,
			selected: idx == d.Selected,
			onTap: func() {
				if !d.open {
					return // a drawer sliding out takes no choice
				}
				d.Selected = idx
				// The tap closes the drawer, so what OnChanged opens is not
				// the drawer's to take with it (#2084).
				d.popUp.noteAbove()
				if d.OnChanged != nil {
					d.OnChanged(idx)
				}
				d.Hide()
			},
		}
		row.ExtendBaseWidget(row)
		d.rows = append(d.rows, row)
		objects = append(objects, row)
	}
	d.syncDisabled()

	atRight := d.opensAtRight(c)
	d.atRight = atRight
	content := bellui.NewContainer(layout.NewVBoxLayout(), objects...)
	padded := bellui.NewContainer(layout.NewPaddedLayout(), content)
	d.inset = bellui.NewContainer(nil, padded)
	x, top, size := d.place(c)
	// Scroll so destination lists taller than the canvas remain reachable.
	scroll := internalWidget.NewScroll(d.inset)
	scroll.Inert = d.Disabled // a disabled drawer's list does not scroll

	if d.Modal {
		d.popUp = NewModalPopUp(scroll, c)
		d.popUp.modalDismissOnTap = true
	} else {
		d.popUp = NewPopUp(scroll, c)
		d.popUp.edgeToEdge = true // it keeps its destinations clear of the bars itself
	}
	d.popUp.coverTop = top - d.placedFor.room.Pos.Y
	driver.ApplyDirection(d.popUp, d.Direction) // the canvas forgets it when the drawer closes (#1744)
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
	p.onRefresh = func() { d.canvasChanged(p) }
	d.setOpen(true)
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
	top = room.Pos.Y + min(max(d.Top, 0), room.Size.Height)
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

// canvasChanged places the open drawer again when its canvas changed size or
// insets since it was placed, as a rotation does: it stays against the edge
// it opened on, spans the new height, and keeps clear of the new insets
// (#1467). A slide in still running ends where the drawer now rests. The
// pop-up calls it from its Refresh, which is how every driver tells an open
// pop-up its canvas was resized, so it sets the geometry without refreshing
// the pop-up again.
func (d *NavigationDrawer) canvasChanged(p *PopUp) {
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
	if d.OnOpenChanged != nil {
		d.OnOpenChanged(open)
	}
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
	return (d.Side == DrawerSideEnd) != rtl
}

// Hide dismisses the drawer. With animations on, it slides out to its edge;
// it is no longer open from the moment the slide begins. Hiding a drawer
// already sliding out lets the slide finish, as when OnChanged hides it before
// the destination tap does.
func (d *NavigationDrawer) Hide() {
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
	if d.open && d.popUp != nil && !d.popUp.Visible() {
		d.popUp = nil
		d.setOpen(false)
	}
	return d.open
}

// Toggle opens or closes the drawer.
func (d *NavigationDrawer) Toggle(c core.Canvas) {
	if d.IsOpen() {
		d.Hide()
	} else {
		d.Show(c)
	}
}

// --- internal drawer item ---

// drawerItemWidget is one destination. It is disabled with its drawer, and
// the paint walk dims it, its selection pill included.
type drawerItemWidget struct {
	DisableableWidget
	pressTarget
	bg       *canvas.Rectangle
	icon     *canvas.Image
	label    *canvas.Text
	selected bool
	onTap    func()
}

func (w *drawerItemWidget) Tapped(ev *event.PointEvent) {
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
		CornerRadius: w.bg.CornerRadius,
		Content:      w.label.Color,
	}, true
}

// AccessibleRole returns [core.RoleMenuItem]; the drawer is a menu-like
// list of destinations shown in a popup.
func (w *drawerItemWidget) AccessibleRole() core.AccessibleRole { return core.RoleMenuItem }

// AccessibleLabel returns the destination's label.
func (w *drawerItemWidget) AccessibleLabel() string { return w.label.Text }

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
		w.Tapped(nil)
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
