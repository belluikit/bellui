//go:build darwin && !ios

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

static NSWindow* yearprobeWindow(void) {
	for (NSWindow* w in [NSApp windows]) {
		if ([[w title] hasPrefix:@"yearprobe"]) {
			return w;
		}
	}
	return nil;
}

// yearprobeKey sends the probe's window a key down and up with the virtual
// key code and the characters it types. It goes to the window's own
// sendEvent:, the path a real key press takes after NSApplication, so GLFW
// and the driver handle it as they would a real one; no Accessibility
// permission is needed and no other window receives it. The pattern is
// hack/releasecheck's.
static int yearprobeKey(unsigned short code, const char* chars) {
	NSString* s = [NSString stringWithUTF8String:chars];
	__block int found = 0;
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSWindow* w = yearprobeWindow();
		if (w == nil) {
			return;
		}
		found = 1;
		NSEventType types[2] = {NSEventTypeKeyDown, NSEventTypeKeyUp};
		for (int i = 0; i < 2; i++) {
			NSEvent* e = [NSEvent keyEventWithType:types[i] location:NSZeroPoint modifierFlags:0
				timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[w windowNumber]
				context:nil characters:s charactersIgnoringModifiers:s isARepeat:NO keyCode:code];
			[w sendEvent:e];
		}
	});
	return found;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// osKey is a macOS virtual key code and the characters it types.
type osKey struct {
	code  uint16
	chars string
}

var (
	osTab    = osKey{48, "\t"}
	osSpace  = osKey{49, " "}
	osReturn = osKey{36, "\r"}
	osEscape = osKey{53, "\x1b"}
	osLeft   = osKey{123, "\uf702"}
	osUp     = osKey{126, "\uf700"}
)

// sendKey posts k to the probe's window through AppKit. It must not run on
// the main goroutine, which AppKit's main queue is.
func sendKey(k osKey) error {
	cs := C.CString(k.chars)
	defer C.free(unsafe.Pointer(cs))
	if C.yearprobeKey(C.ushort(k.code), cs) == 0 {
		return errors.New("no window titled yearprobe")
	}
	return nil
}
