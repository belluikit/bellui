//go:build darwin && !ios

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void miniaturize(void *w) { [(NSWindow *)w miniaturize:nil]; }
static void deminiaturize(void *w) { [(NSWindow *)w deminiaturize:nil]; }
static void hideApp(void) { [NSApp hide:nil]; }
static void unhideApp(void) { [NSApp unhide:nil]; }
static void activateFinder(void) {
	NSRunningApplication *f = [[NSRunningApplication
		runningApplicationsWithBundleIdentifier:@"com.apple.finder"] firstObject];
	if (@available(macOS 14.0, *)) {
		[NSApp yieldActivationToApplication:f];
	}
	[f activateWithOptions:NSApplicationActivateAllWindows];
}
*/
import "C"

import (
	"unsafe"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver"
)

// AppKit restores a minimized window that is ordered front.
var (
	showRestores = []bool{false}
	showLeaves   []bool
)

func platformCanMinimize(bellui.Window) bool { return true }

func nsWindow(w bellui.Window) (win unsafe.Pointer) {
	native(w, func(ctx any) {
		h := ctx.(driver.MacWindowContext).NSWindow
		win = *(*unsafe.Pointer)(unsafe.Pointer(&h))
	})
	return win
}

func minimize(w bellui.Window) { C.miniaturize(nsWindow(w)) }
func restore(w bellui.Window)  { C.deminiaturize(nsWindow(w)) }
func focusAnotherApp()         { C.activateFinder() }

func (p *probe) platformSteps() {
	p.step("hide the app", func() { C.hideApp() }, true)
	p.step("unhide the app", func() { C.unhideApp() }, false)
	p.step("minimize both", func() { minimize(p.one); minimize(p.two) }, true)
	p.step("hide the app as well", func() { C.hideApp() })
	p.step("unhide it, still minimized", func() { C.unhideApp() })
	p.step("restore one", func() { restore(p.one) }, false)
}
