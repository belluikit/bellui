package driver

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
)

// TakesFocus reports whether obj can have the keyboard focus. A focusable can
// say that it is only a part of another widget and stays out of it, as an icon
// button in a tree's row does: Tab passes it, and a click on it counts as a click
// on what it is in (#2136).
func TakesFocus(obj core.CanvasObject) bool {
	if _, ok := obj.(event.Focusable); !ok {
		return false
	}
	n, ok := obj.(interface{ NotFocusable() bool })
	return !ok || !n.NotFocusable()
}

// TabStop reports whether Tab stops at obj. A focusable can say that it is skipped,
// as the buttons of an app bar are but for one: the arrow keys reach them (#2136).
func TabStop(obj core.CanvasObject) bool {
	if !TakesFocus(obj) {
		return false
	}
	s, ok := obj.(interface{ SkippedByTab() bool })
	return !ok || !s.SkippedByTab()
}
