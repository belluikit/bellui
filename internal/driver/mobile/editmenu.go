//go:build !wasm

package mobile

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	internaldriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/scale"
)

// editMenuPlatform is the platform's own edit menu for text (#2034): iOS's
// UIEditMenuInteraction, Android's floating text toolbar. A variable, so a
// test can stand in for the platform.
var editMenuPlatform = struct {
	available func() bool
	show      func(menu int, labels []string, x, y, w, h int)
	hide      func()
}{app.EditMenuAvailable, app.ShowEditMenu, app.HideEditMenu}

// editMenu is the edit menu the driver showed last. Each menu shown gets a
// number of its own, and the platform reports picks and closes with it, so a
// close that arrives after the next menu was shown (Select all shows the menu
// again over the new selection) is not taken for that one.
type editMenu struct {
	n     int
	items []internaldriver.EditMenuItem
	shown bool
}

var _ internaldriver.EditMenuShower = (*driver)(nil)

// ShowEditMenu implements internaldriver.EditMenuShower: the platform's own
// menu for target, in canvas coordinates.
func (d *driver) ShowEditMenu(c core.Canvas, target geo.Rectangle, items []internaldriver.EditMenuItem) bool {
	if len(items) == 0 || !editMenuPlatform.available() {
		return false
	}
	labels := make([]string, len(items))
	for i, it := range items {
		labels[i] = it.Label
	}
	d.editMenu.n++
	d.editMenu.items = items
	d.editMenu.shown = true
	d.editMenuChanged()
	x, y := scale.ToScreenCoordinate(c, target.Pos.X), scale.ToScreenCoordinate(c, target.Pos.Y)
	w, h := scale.ToScreenCoordinate(c, target.Size.Width), scale.ToScreenCoordinate(c, target.Size.Height)
	editMenuPlatform.show(d.editMenu.n, labels, x, y, w, h)
	return true
}

// HideEditMenu implements internaldriver.EditMenuShower.
func (d *driver) HideEditMenu() {
	if !d.editMenuShown() {
		return
	}
	d.editMenu.shown = false
	d.editMenuChanged()
	editMenuPlatform.hide()
}

// editMenuPicked runs the item the user picked from the menu shown last. The
// items stay until the next menu replaces them: the platform may report the
// close before the pick.
func (d *driver) editMenuPicked(e app.EditMenuActionEvent) {
	if e.Menu != d.editMenu.n || e.Index < 0 || e.Index >= len(d.editMenu.items) {
		return
	}
	d.editMenu.shown = false
	d.editMenuChanged()
	if act := d.editMenu.items[e.Index].Action; act != nil {
		act()
	}
}

// editMenuClosed notes that the menu shown last is no longer up.
func (d *driver) editMenuClosed(e app.EditMenuDismissedEvent) {
	if e.Menu == d.editMenu.n && d.editMenu.shown {
		d.editMenu.shown = false
		d.editMenuChanged()
	}
}

// editMenuShown reports whether the platform's edit menu is up.
func (d *driver) editMenuShown() bool {
	return d != nil && d.editMenu.shown
}

// editMenuChanged asks for a frame when the menu opens or closes, so the
// screen reader's elements follow it: while it is up, the scrub and a
// backdrop close it (#2034). Nothing else in the picture changes with it.
func (d *driver) editMenuChanged() {
	if w := d.currentWindow(); w != nil {
		w.canvas.SetDirty()
	}
}
