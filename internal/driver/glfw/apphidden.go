//go:build !wasm

package glfw

import (
	"slices"

	"github.com/belluikit/glfw"

	"github.com/belluikit/bellui/v2/driver/desktop"
)

var _ desktop.AppVisibilityDriver = (*gLDriver)(nil)

// platformAppHidden reports whether the user hid the app as a whole, which
// only macOS has. Tests replace it.
var platformAppHidden = nativeAppHidden

// AppHidden implements desktop.AppVisibilityDriver.
func (d *gLDriver) AppHidden() bool {
	return d.appHidden
}

// AddAppHiddenListener implements desktop.AppVisibilityDriver.
func (d *gLDriver) AddAppHiddenListener(fn func(hidden bool)) (remove func()) {
	l := &appHiddenListener{fn: fn}
	d.appHiddenListeners = append(d.appHiddenListeners, l)
	return func() {
		// A new slice, as checkAppHidden may be going through the old one.
		d.appHiddenListeners = slices.DeleteFunc(slices.Clone(d.appHiddenListeners),
			func(e *appHiddenListener) bool { return e == l })
	}
}

// checkAppHidden tells the listeners when the app was hidden or shown since the
// last check. The event loop runs it once per round rather than each event
// calling it, so an app that hides one window and shows another in one step
// does not count as hidden in between.
func (d *gLDriver) checkAppHidden() {
	hidden, known := d.windowsHidden()
	if !known || hidden == d.appHidden {
		return
	}
	d.appHidden = hidden
	for _, l := range d.appHiddenListeners {
		l.fn(hidden)
	}
}

// windowsHidden reports whether none of the app's windows can be seen. It is
// not known while there is no window to go by: before the first is shown, and
// once the last is closing.
func (d *gLDriver) windowsHidden() (hidden, known bool) {
	for _, win := range d.windows {
		w, ok := win.(*window)
		if !ok || !w.created || w.closing {
			continue
		}
		known = true
		if w.visible && !w.minimized() {
			return platformAppHidden(), true
		}
	}
	return true, known
}

// minimized reports whether w is minimized, or was taken off screen with the
// window that owns it. The platforms send no event for the owned one.
func (w *window) minimized() bool {
	for range len(w.driver.windows) + 1 { // ends should two windows own each other
		if w.iconified {
			return true
		}
		parent, ok := w.parent.(*window)
		if !ok || parent.closing {
			return false
		}
		w = parent
	}
	return false
}

// onScreen reports whether the window can be seen, though others may cover it.
func (w *window) onScreen() bool {
	return w.visible && !w.minimized() && !platformAppHidden()
}

// iconifyChanged is GLFW's callback for a window minimized or restored.
func (w *window) iconifyChanged(_ *glfw.Window, iconified bool) {
	w.iconified = iconified
	// The event can come from outside the queue the loop waits on, which then
	// goes on waiting: up to idleTick.
	wakeMainLoop()
}
