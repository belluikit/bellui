package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// showTextEditMenu shows the edit menu of a text widget (Cut, Copy, Paste,
// Select all and the like).
//
// On a phone or tablet it is the platform's own menu, where the driver offers
// it (#2034). That menu leaves the focus with the field, so the keyboard stays
// up and typing goes on while it shows, and the platform places it clear of
// the selection. It returns nil then.
//
// Elsewhere it is bellui's PopUpMenu at pos, which it returns. host gives the
// selection the platform's menu keeps clear of.
func showTextEditMenu(host selectionHandleHost, c core.Canvas, items []*bellui.MenuItem, pos geo.Position) *PopUpMenu {
	if d, ok := bellui.CurrentApp().Driver().(driver.EditMenuShower); ok {
		native := make([]driver.EditMenuItem, 0, len(items))
		for _, it := range items {
			if it.IsSeparator || it.Disabled {
				continue
			}
			native = append(native, driver.EditMenuItem{Label: it.Label, Action: it.Action})
		}
		if d.ShowEditMenu(c, selectionMenuTarget(host), native) {
			return nil
		}
	}
	obj := host.selectionHandleObject()
	pop := NewPopUpMenu(bellui.NewMenu("", items...), c)
	InheritDirection(pop, obj) // #749
	pop.ShowAtPosition(pos)
	return pop
}

// hideTextEditMenu closes the platform's edit menu, if the driver showed one.
// bellui's own menu is the caller's to hide.
func hideTextEditMenu() {
	if d, ok := bellui.CurrentApp().Driver().(driver.EditMenuShower); ok {
		d.HideEditMenu()
	}
}

// selectionMenuTarget is the selection of host, or its caret when nothing is
// selected, in canvas coordinates: what an edit menu must not cover. A
// selection over several rows takes the host's whole width. The part outside
// the host's bounds, scrolled out of view, is left out.
func selectionMenuTarget(host selectionHandleHost) geo.Rectangle {
	obj := host.selectionHandleObject()
	size := obj.Size()
	scroll := host.selectionHandleScroll()
	rowA, colA, rowB, colB := host.selectionHandleEdges()
	a := host.selectionHandleCaretRect(rowA, colA)
	b := host.selectionHandleCaretRect(rowB, colB)

	left, right := min(a.Pos.X, b.Pos.X), max(a.Pos.X+a.Size.Width, b.Pos.X+b.Size.Width)
	if rowA != rowB {
		left, right = 0, size.Width
	}
	top, bottom := a.Pos.Y-scroll.Y, b.Pos.Y+b.Size.Height-scroll.Y
	left, right = left-scroll.X, right-scroll.X

	// Kept inside the host: the menu goes beside what can be seen.
	left, right = max(left, 0), min(right, size.Width)
	top, bottom = max(top, 0), min(bottom, size.Height)
	if right < left {
		right = left
	}
	if bottom < top {
		bottom = top
	}

	p1 := hostPointAbsolute(obj, geo.NewPos(left, top))
	p2 := hostPointAbsolute(obj, geo.NewPos(right, bottom))
	return geo.NewRectangle(min(p1.X, p2.X), min(p1.Y, p2.Y), abs32(p2.X-p1.X), abs32(p2.Y-p1.Y))
}
