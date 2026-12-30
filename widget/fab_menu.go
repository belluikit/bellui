package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// FABMenuItem is an action in a FAB menu.
type FABMenuItem struct {
	Label    string
	Icon     bellui.Resource
	OnTapped func()
}

// FABMenu is an MD3 speed-dial FAB that expands to show action items.
type FABMenu struct {
	BaseWidget

	icon  bellui.Resource
	items []*FABMenuItem

	canvas core.Canvas  // the last one it was shown on,
	pos    geo.Position // and the FAB's corner there
	popUp  *PopUp
	box    *bellui.Container // the actions
}

// NewFABMenu creates a FAB menu.
func NewFABMenu(icon bellui.Resource, items []*FABMenuItem) *FABMenu {
	f := &FABMenu{icon: icon, items: slices.Clone(items)}
	f.ExtendBaseWidget(f)
	return f
}

// Icon is the icon of the FAB that opens the menu.
//
// Since: 2.0
func (f *FABMenu) Icon() bellui.Resource {
	own.Check()
	return f.icon
}

// SetIcon sets the icon of the FAB that opens the menu. The menu keeps it for the
// app and doesn't draw it: the FAB is a widget of the app's own.
//
// Since: 2.0
func (f *FABMenu) SetIcon(icon bellui.Resource) {
	own.Check()
	f.icon = icon
}

// Items is the list of the actions. It is a copy.
//
// Since: 2.0
func (f *FABMenu) Items() []*FABMenuItem {
	own.Check()
	return slices.Clone(f.items)
}

// SetItems replaces the actions, also while the menu is open. The items stay the
// app's own: after changing one in place, call Refresh.
//
// Since: 2.0
func (f *FABMenu) SetItems(items []*FABMenuItem) {
	own.Check()
	if slices.Equal(f.items, items) {
		return
	}
	f.items = slices.Clone(items)
	if p := f.popUp; p.showing() {
		f.rebuild(p)
	}
}

// rebuild gives the open menu its actions again, and places it for their size.
func (f *FABMenu) rebuild(p *PopUp) {
	f.box.SetObjects(f.actions()...)
	p.innerPos = f.place()
	p.stateChanged(tree.Layout)
}

// Show shows the menu again where it was shown last. It does nothing when the menu
// is open, or before the first [FABMenu.ShowOn].
func (f *FABMenu) Show() {
	own.Check()
	if f.canvas != nil && !f.IsOpen() {
		f.ShowOn(f.canvas, f.pos)
	}
}

// Visible reports whether the menu is open, as [FABMenu.IsOpen] does.
func (f *FABMenu) Visible() bool { return f.IsOpen() }

// Refresh draws an open menu again, with what changed in its items.
func (f *FABMenu) Refresh() {
	own.Check()
	if p := f.popUp; p.showing() {
		f.rebuild(p)
	}
}

// CreateRenderer returns a renderer that draws nothing: the menu is shown over a
// canvas, and not where it is put.
func (f *FABMenu) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	return &overlayRenderer{}
}

// ShowOn opens the menu above pos, the FAB's top corner on its trailing side.
//
// In a left-to-right window pos is the FAB's top-right corner: the menu opens
// up and to the left of it, its right edge on pos.X and its bottom edge 8 dp
// above pos.Y, which lines it up with a FAB at the trailing (right) edge. In a
// right-to-left window it is the mirror: pass the FAB's top-left corner and
// the menu opens up and to the right, its left edge on pos.X. The direction
// is the window's; ShowOn is given no FAB, so a container.DirectionScope around
// the FAB does not change it.
//
// The menu is kept fully on the canvas: one that would open past an edge is
// moved inside it, so a FAB at the leading edge gets a menu flush with that
// edge rather than one that opens off-screen (#1424).
//
// Since: 2.0
func (f *FABMenu) ShowOn(c core.Canvas, pos geo.Position) {
	own.Check()
	f.canvas, f.pos = c, pos
	f.Hide()

	f.box = bellui.NewContainer(layout.NewVBoxLayout(), f.actions()...)
	f.popUp = NewPopUp(f.box, c)
	f.popUp.noPadding = true
	f.popUp.bgName = theme.ColorNameSurface
	f.popUp.ShowAtPosition(f.place())
}

// actions makes a small FAB for each item.
func (f *FABMenu) actions() []core.CanvasObject {
	objects := make([]core.CanvasObject, len(f.items))
	for i, item := range f.items {
		miniFab := NewExtendedFAB(item.Label, item.Icon, func() {
			f.Hide()
			if item.OnTapped != nil {
				item.OnTapped()
			}
		})
		miniFab.style = FABStyleSurface
		objects[i] = miniFab
	}
	return objects
}

// place is where the menu goes: above the FAB, towards the leading side, then kept
// on the canvas.
func (f *FABMenu) place() geo.Position {
	size := f.box.MinSize()
	x := f.pos.X - size.Width
	if root := f.canvas.Content(); root != nil && isRTLAt(root) {
		x = f.pos.X
	}
	room := driver.PopUpRoom(f.canvas)
	return keepInside(geo.NewPos(x, f.pos.Y-size.Height-8), size, room.Pos, room.Size)
}

// Hide dismisses the FAB menu.
func (f *FABMenu) Hide() {
	own.Check()
	if f.popUp != nil {
		f.popUp.Hide()
		f.popUp = nil
	}
}

// IsOpen returns whether the menu is currently shown.
func (f *FABMenu) IsOpen() bool {
	own.Check()
	return f.popUp.showing()
}

// Toggle opens the menu if closed, closes if open. pos is as for ShowOn.
func (f *FABMenu) Toggle(c core.Canvas, pos geo.Position) {
	if f.IsOpen() {
		f.Hide()
	} else {
		f.ShowOn(c, pos)
	}
}
