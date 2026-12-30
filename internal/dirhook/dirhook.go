// Package dirhook lets code that lays objects out outside a layout walk — a
// Refresh from a timer, an animation or a binding, a Container's Add, a
// widget resized by hand — run that layout in the direction the object sits
// in (#749). The lookup lives in internal/driver, which the root package
// cannot import, so the root package and the widget bases reach it through
// the hook installed here. It imports only core, so every package can use it.
//
// While no direction other than the process-wide one can apply anywhere (no
// container.DirectionScope has been rendered, no canvas has its own
// direction), [InUse] is false and callers run their layout directly: an
// atomic load is the whole cost for an app without scopes.
package dirhook

import (
	"sync/atomic"

	"github.com/belluikit/bellui/v2/core"
)

var (
	inUse atomic.Bool
	enter atomic.Pointer[func(core.CanvasObject) bool]
	exit  atomic.Pointer[func()]
)

// Note records that a direction other than the process-wide one may now
// apply somewhere: a direction scope was rendered, a canvas was given its own
// direction, or an overlay inherited its opener's. It stays set.
func Note() { inUse.Store(true) }

// InUse reports whether [Note] has been called. Until it has, every object is
// in the process-wide direction and [Run] has nothing to push.
func InUse() bool { return inUse.Load() }

// SetEnter installs enterF as the function [Enter] delegates to, and exitF
// as the one [Exit] calls to undo a push. internal/driver installs them at
// init.
func SetEnter(enterF func(obj core.CanvasObject) bool, exitF func()) {
	exit.Store(&exitF)
	enter.Store(&enterF)
}

// Enter makes obj's layout direction the ambient one, when [InUse] and a hook
// is installed, until the matching [Exit]; it reports whether it pushed one.
// Pair them with a defer, so a panic in between unwinds the push:
//
//	defer dirhook.Exit(dirhook.Enter(obj))
//
// Unlike [Run] it takes no closure, so a hot path such as a widget's Refresh
// allocates nothing for it (#772).
func Enter(obj core.CanvasObject) bool {
	if h := enter.Load(); h != nil && InUse() {
		return (*h)(obj)
	}
	return false
}

// Exit undoes the push of the [Enter] that returned pushed.
func Exit(pushed bool) {
	if pushed {
		(*exit.Load())()
	}
}

// Run runs f with obj's layout direction as the ambient one, when [InUse] and
// a hook is installed; otherwise it just runs f. Callers on hot paths test
// [InUse] first, so the closure they pass is only built when it is needed, or
// use [Enter] and [Exit], which take none.
func Run(obj core.CanvasObject, f func()) {
	defer Exit(Enter(obj))
	f()
}
