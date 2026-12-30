//go:build !wasm && ((linux && (!x11 || wayland)) || (wayland && !x11 && (freebsd || openbsd || netbsd)))

package glfw

import (
	"unsafe"

	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/internal/async"
)

// waylandContext reads the window's Wayland handles, for RunNative. It can be
// called from any goroutine, and reads them on the main one: the export asks
// the compositor for a handle and waits for the reply, which GLFW allows on the
// main thread only. Elsewhere the event loop reads from the same connection
// meanwhile, and the app crashed or the wait never ended (#2086).
// A window that is gone, or an app that has ended, gives an empty context.
func (w *window) waylandContext() driver.WaylandWindowContext {
	context := driver.WaylandWindowContext{}
	read := func() {
		if !async.IsMainGoroutine() {
			return // run where it was posted: the loop has ended, and GLFW with it
		}
		v := w.view()
		if v == nil {
			return
		}
		context.WaylandSurface = uintptr(unsafe.Pointer(v.GetWaylandWindow()))
		if h, err := v.ExportWaylandHandle(); err == nil {
			context.ExportedHandle = h
		}
	}

	if async.IsMainGoroutine() {
		read() // posting it would wait for itself
	} else {
		runOnMain(read)
	}
	return context
}
