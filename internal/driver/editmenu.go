package driver

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// EditMenuItem is one action of a text edit menu: its label, and what it does
// when picked. The action runs on bellui's goroutine.
type EditMenuItem struct {
	Label  string
	Action func()
}

// EditMenuShower is a driver that can show the platform's own edit menu for
// text: the callout of a phone or tablet (#2034). That menu leaves the focus
// and the soft keyboard with the field, so typing goes on while it is up, and
// the platform places it clear of the selection.
type EditMenuShower interface {
	// ShowEditMenu shows the menu for target, the selection or the caret in
	// canvas coordinates, replacing a menu already shown. It reports false
	// when the platform has no such menu, and the caller then shows its own.
	ShowEditMenu(c core.Canvas, target geo.Rectangle, items []EditMenuItem) bool
	// HideEditMenu closes the menu ShowEditMenu showed, if it is still up.
	HideEditMenu()
}
