// Package kids is how Bellui's own code reads and changes the children of a
// bellui.Container. The field is not exported, and Container.Objects returns a
// copy, so an app cannot change the list where nothing sees it (#2126). Every
// change made here or by Container's own methods goes through one function in
// the root package.
//
// Set, SetAt and SetLayout only store: they lay nothing out and repaint
// nothing. Use them in a renderer's Layout or Refresh, which do that
// themselves.
package kids

import "github.com/belluikit/bellui/v2/core"

var (
	get func(core.CanvasObject) []core.CanvasObject
	set func(core.CanvasObject, []core.CanvasObject)

	setLayout func(core.CanvasObject, core.Layout)
)

// Install is called by the root package, which this one cannot import.
func Install(g func(core.CanvasObject) []core.CanvasObject, s func(core.CanvasObject, []core.CanvasObject), l func(core.CanvasObject, core.Layout)) {
	get, set, setLayout = g, s, l
}

// Of returns the children of container c, without a copy. Do not change it.
func Of(c core.CanvasObject) []core.CanvasObject { return get(c) }

// Set replaces the children of container c, and keeps objs.
func Set(c core.CanvasObject, objs []core.CanvasObject) { set(c, objs) }

// SetAt replaces child i of container c.
func SetAt(c core.CanvasObject, i int, obj core.CanvasObject) {
	objs := get(c)
	objs[i] = obj
	set(c, objs)
}

// SetLayout changes what arranges the children of container c.
func SetLayout(c core.CanvasObject, l core.Layout) { setLayout(c, l) }
