package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// BottomAppBarAction is an action icon in the bottom app bar.
type BottomAppBarAction struct {
	Icon     bellui.Resource
	OnTapped func()
}

var _ core.Accessible = (*BottomAppBar)(nil)

// AccessibleRole returns [core.RoleToolbar].
func (b *BottomAppBar) AccessibleRole() core.AccessibleRole { return core.RoleToolbar }

// AccessibleLabel returns an empty string.
func (b *BottomAppBar) AccessibleLabel() string { return "" }

// BottomAppBar is an MD3 bottom toolbar with action icons and an optional FAB.
//
// Tab stops at the action icons once, and the arrow keys, Home and End move the
// focus between them. The FAB is a stop of its own, after them.
//
// A disabled bar draws its action icons in the disabled colours and refuses
// every press, its FAB's included: Disable disables the FAB too, and Enable
// enables it again only if the bar was the one that disabled it, so a FAB the
// app disabled itself stays disabled.
type BottomAppBar struct {
	DisableableWidget
	actions []*BottomAppBarAction
	fab     *FAB

	// fabDisabled is the FAB this bar disabled, which it enables again when
	// the bar is enabled or the FAB leaves it (#1214).
	fabDisabled *FAB
}

// NewBottomAppBar creates a bottom app bar.
func NewBottomAppBar(actions []*BottomAppBarAction, fab *FAB) *BottomAppBar {
	b := &BottomAppBar{actions: slices.Clone(actions), fab: fab}
	b.ExtendBaseWidget(b)
	return b
}

// Actions is the list of the actions on the bar. It is a copy.
//
// Since: 2.0
func (b *BottomAppBar) Actions() []*BottomAppBarAction {
	own.Check()
	return slices.Clone(b.actions)
}

// SetActions replaces the actions on the bar. The actions stay the app's own:
// after changing one in place, call Refresh.
//
// Since: 2.0
func (b *BottomAppBar) SetActions(actions []*BottomAppBarAction) {
	own.Check()
	if slices.Equal(b.actions, actions) {
		return
	}
	b.actions = slices.Clone(actions)
	b.stateChanged(tree.Layout)
}

// FAB is the floating action button on the bar, or nil if there is none.
//
// Since: 2.0
func (b *BottomAppBar) FAB() *FAB {
	own.Check()
	return b.fab
}

// SetFAB sets the floating action button at the end of the bar, or none with nil.
//
// Since: 2.0
func (b *BottomAppBar) SetFAB(fab *FAB) {
	own.Check()
	if b.fab == fab {
		return
	}
	b.fab = fab
	b.syncFAB()
	b.stateChanged(tree.Layout)
}

// Disable disables the bar, its action buttons and its FAB.
func (b *BottomAppBar) Disable() {
	b.DisableableWidget.Disable()
	onMain(b.syncFAB)
}

// Enable enables the bar and its action buttons, and the FAB if the bar
// disabled it.
func (b *BottomAppBar) Enable() {
	b.DisableableWidget.Enable()
	onMain(b.syncFAB)
}

// syncFAB gives the FAB the bar's disabled state. The FAB is the app's
// widget, so the bar enables only a FAB it disabled itself: an app's own
// FAB.Disable is not undone by the bar's Enable. A FAB replaced or removed
// while the bar is disabled is enabled again as it leaves.
func (b *BottomAppBar) syncFAB() {
	if held := b.fabDisabled; held != nil && (held != b.fab || !b.Disabled()) {
		b.fabDisabled = nil
		held.Enable()
	}
	if fab := b.fab; fab != nil && b.Disabled() && b.fabDisabled != fab && !fab.Disabled() {
		fab.ExtendBaseWidget(fab)
		b.fabDisabled = fab
		fab.Disable()
	}
}

func (b *BottomAppBar) MinSize() geo.Size {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (b *BottomAppBar) HeightForWidth(width float32) float32 {
	b.ExtendBaseWidget(b)
	return b.BaseWidget.HeightForWidth(width)
}

func (b *BottomAppBar) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	bg := canvas.NewRectangle(nil)

	r := &bottomAppBarRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{bg}),
		bg:           bg,
		bar:          b,
	}
	r.row.shown = func() []*IconButton { return r.actionBtns }
	r.Refresh() // populates the buttons and FAB from the bar
	return r
}

type bottomAppBarRenderer struct {
	internalWidget.BaseRenderer
	bg         *canvas.Rectangle
	actionBtns []*IconButton
	row        focusRow[*IconButton]
	bar        *BottomAppBar
}

func (r *bottomAppBarRenderer) MinSize() geo.Size {
	th := r.bar.Theme()
	return geo.NewSize(200, th.Size(theme.SizeNameBottomBarHeight))
}

func (r *bottomAppBarRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	th := r.bar.Theme()
	btnSize := th.Size(theme.SizeNameIconButtonSize)
	padding := btnSize * 0.4 // 16 at default 40
	stride := btnSize + padding*0.5
	x := padding
	for _, btn := range r.actionBtns {
		btn.Move(geo.NewPos(x, (size.Height-btnSize)/2))
		btn.Resize(geo.NewSize(btnSize, btnSize))
		x += stride
	}
	if r.bar.fab != nil {
		fabSize := r.bar.fab.MinSize()
		r.bar.fab.Move(geo.NewPos(size.Width-fabSize.Width-padding, (size.Height-fabSize.Height)/2))
		r.bar.fab.Resize(fabSize)
	}

	// Under RTL the action icons mirror to the trailing (right) edge and the FAB
	// to the leading (left) edge; the full-width bg maps onto itself.
	mirrorIfRTL(r.Objects(), size.Width)
}

func (r *bottomAppBarRenderer) Refresh() {
	r.updateActions()
	th := r.bar.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerMedium, v))
	r.bg.Refresh()
	r.Layout(r.bar.Size())
	canvas.Refresh(r.bar.super())
}

// updateActions re-syncs the drawn objects with the bar's current Actions and
// FAB (#203, #234), which can change at any time. Surviving buttons are reused with their icon and handler re-synced in
// place. A FAB that arrives after construction is extended here, since only
// its own constructor does that at build time.
func (r *bottomAppBarRenderer) updateActions() {
	if len(r.actionBtns) > len(r.bar.actions) {
		clear(r.actionBtns[len(r.bar.actions):]) // drop the tail's references too
		r.actionBtns = r.actionBtns[:len(r.bar.actions)]
	}
	for i, a := range r.bar.actions {
		if i == len(r.actionBtns) {
			btn := newRowButton(&r.row, a.Icon, a.OnTapped)
			btn.disabled = r.bar.Disabled() // the buttons are the bar's own parts (#1214)
			r.actionBtns = append(r.actionBtns, btn)
			continue
		}
		btn := r.actionBtns[i]
		btn.icon = a.Icon
		btn.onTapped = a.OnTapped
		btn.disabled = r.bar.Disabled()
		btn.Refresh()
	}
	r.bar.syncFAB()

	objects := make([]core.CanvasObject, 0, len(r.actionBtns)+2)
	objects = append(objects, r.bg)
	for _, btn := range r.actionBtns {
		objects = append(objects, btn)
	}
	if fab := r.bar.fab; fab != nil {
		fab.ExtendBaseWidget(fab)
		objects = append(objects, fab)
	}
	r.SetObjects(objects)
}
