//go:build darwin

package glfw

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework AppKit

#include <stdbool.h>

void watchCtrlTab(void);
void test_sendCtrlTab(void* window, bool shift);
*/
import "C"

import (
	"unsafe"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// watchCtrlTab gets Ctrl+Tab and Ctrl+Shift+Tab to the window. AppKit keeps
// both for moving between native views, of which a bellui window has one, so
// without this the window never sees them: the way out of a widget that keeps
// Tab (#340) did nothing on macOS, and neither did an app's own shortcut.
func (d *gLDriver) watchCtrlTab() {
	ctrlTabDriver = d
	C.watchCtrlTab()
}

// ctrlTabDriver is the driver whose windows the keys go to.
var ctrlTabDriver *gLDriver

// belluiCtrlTabLeaves reports whether Ctrl+Tab moves focus in the window it was
// pressed in. It then goes ahead of a menu item with that shortcut.
//
//export belluiCtrlTabLeaves
func belluiCtrlTabLeaves(nsWindow unsafe.Pointer) C.bool {
	for _, bw := range ctrlTabDriver.windowList() {
		if w, ok := bw.(*window); ok && w.viewport != nil && w.viewport.GetCocoaWindow() == nsWindow {
			return driver.TabDirection(w.canvas.Focused(), event.KeyModifierControl) != 0
		}
	}
	return false
}

func testSendCtrlTab(nsWindow unsafe.Pointer, shift bool) {
	C.test_sendCtrlTab(nsWindow, C.bool(shift))
}
