//go:build darwin && !ios

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework ApplicationServices

#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>

// The events go through -[NSApplication sendEvent:], so they take AppKit's own
// path (hit testing, the first responder) without moving the user's pointer.
static NSEvent *mouseAt(NSWindow *w, NSEventType type, NSPoint p, int clicks) {
	return [NSEvent mouseEventWithType:type location:p modifierFlags:0
		timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[w windowNumber]
		context:nil eventNumber:0 clickCount:clicks pressure:(type == NSEventTypeLeftMouseDown ? 1 : 0)];
}

static NSPoint fromTop(NSWindow *w, double x, double y) {
	return NSMakePoint(x, [[w contentView] bounds].size.height - y);
}

static void probeClick(uintptr_t h, double x, double y) {
	NSWindow *w = (NSWindow *)(void *)h;
	NSPoint p = fromTop(w, x, y);
	[NSApp sendEvent:mouseAt(w, NSEventTypeLeftMouseDown, p, 1)];
	[NSApp sendEvent:mouseAt(w, NSEventTypeLeftMouseUp, p, 1)];
}

static void probeRightClick(uintptr_t h, double x, double y) {
	NSWindow *w = (NSWindow *)(void *)h;
	NSPoint p = fromTop(w, x, y);
	[NSApp sendEvent:mouseAt(w, NSEventTypeRightMouseDown, p, 1)];
	[NSApp sendEvent:mouseAt(w, NSEventTypeRightMouseUp, p, 1)];
}

// A tracking area's owner gets the pointer's moves past hit testing, so they
// are delivered to the owners, as the window server would.
static int probeTracked(NSView *v, NSWindow *w, NSPoint p) {
	int n = 0;
	for (NSTrackingArea *a in [v trackingAreas]) {
		id owner = [a owner];
		if (([a options] & NSTrackingMouseMoved) && [owner respondsToSelector:@selector(mouseMoved:)]) {
			[owner mouseMoved:mouseAt(w, NSEventTypeMouseMoved, p, 0)];
			n++;
		}
	}
	for (NSView *s in [v subviews]) { n += probeTracked(s, w, p); }
	return n;
}

static NSView *findClip(NSView *v) {
	if ([NSStringFromClass([v class]) isEqualToString:@"BelluiWebViewClip"]) { return v; }
	for (NSView *s in [v subviews]) { NSView *f = findClip(s); if (f) { return f; } }
	return nil;
}

static int probeMove(uintptr_t h, double x, double y) {
	NSWindow *w = (NSWindow *)(void *)h;
	return probeTracked(findClip([w contentView]), w, fromTop(w, x, y));
}

static void probeWheel(uintptr_t h, double x, double y) {
	NSWindow *w = (NSWindow *)(void *)h;
	NSPoint s = [w convertPointToScreen:fromTop(w, x, y)];
	CGEventRef e = CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitPixel, 1, -60);
	CGEventSetLocation(e, CGPointMake(s.x, [[[NSScreen screens] firstObject] frame].size.height - s.y));
	NSEvent *ev = [NSEvent eventWithCGEvent:e];
	// An event made here names no window, so it is given to the view that
	// AppKit would hit there.
	NSView *hit = [[w contentView] hitTest:fromTop(w, x, y)];
	[hit scrollWheel:ev];
	CFRelease(e);
}

static void probeKey(uintptr_t h) {
	NSWindow *w = (NSWindow *)(void *)h;
	for (int i = 0; i < 2; i++) {
		[NSApp sendEvent:[NSEvent keyEventWithType:(i == 0 ? NSEventTypeKeyDown : NSEventTypeKeyUp)
			location:NSZeroPoint modifierFlags:0 timestamp:[[NSProcessInfo processInfo] systemUptime]
			windowNumber:[w windowNumber] context:nil characters:@"1" charactersIgnoringModifiers:@"1"
			isARepeat:NO keyCode:18]];
	}
}

static int probeDragTypes(uintptr_t h) {
	NSView *clip = findClip([(NSWindow *)(void *)h contentView]);
	return (int)[[[[clip subviews] firstObject] registeredDraggedTypes] count];
}

// probeKeysReachBellui reports whether the GLFW content view has the keyboard.
static int probeKeysReachBellui(uintptr_t h) {
	NSWindow *w = (NSWindow *)(void *)h;
	return [w firstResponder] == [w contentView];
}

static int probeAXChildren(uintptr_t h) {
	return (int)[[findClip([(NSWindow *)(void *)h contentView]) accessibilityChildren] count];
}
*/
import "C"

import (
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
)

// belluiHasKeys reports whether a key pressed now reaches bellui.
func belluiHasKeys(w bellui.Window) (has bool) {
	bellui.DoAndWait(func() {
		w.(driver.NativeWindow).RunNative(func(ctx any) {
			has = C.probeKeysReachBellui(C.uintptr_t(ctx.(driver.MacWindowContext).NSWindow)) != 0
		})
	})
	return has
}

// inject clicks the page's button and input, moves the pointer over it, turns
// the wheel and types, and reports the counters that have to move for it.
func inject(w bellui.Window, r geo.Rectangle, view *webview.WebView) map[string]bool {
	var h C.uintptr_t
	bellui.DoAndWait(func() {
		w.(driver.NativeWindow).RunNative(func(ctx any) {
			h = C.uintptr_t(ctx.(driver.MacWindowContext).NSWindow)
		})
	})
	at := func(x, y float32) (C.double, C.double) {
		return C.double(r.Pos.X + x), C.double(r.Pos.Y + y)
	}
	step := func(f func()) {
		bellui.DoAndWait(f)
		time.Sleep(400 * time.Millisecond)
	}
	step(func() {
		x, y := at(100, 45)
		n := C.probeMove(h, x, y)
		fmt.Println("webdisableprobe: tracking owners", n)
	})
	step(func() { x, y := at(100, 45); C.probeClick(h, x, y) })
	step(func() { x, y := at(100, 110); C.probeClick(h, x, y) })
	step(func() { C.probeKey(h) })
	step(func() { x, y := at(100, 250); C.probeWheel(h, x, y) })
	step(func() { fmt.Println("webdisableprobe: TakeFocus", view.TakeFocus()) })
	step(func() { C.probeKey(h) })
	bellui.DoAndWait(func() {
		fmt.Println("webdisableprobe: drag types", C.probeDragTypes(h), "accessible children", C.probeAXChildren(h))
		view.ResignFocus()
	})
	// WebKit scrolls off the main thread here and reports no wheel event, and the
	// input keeps the page's own focus between the phases.
	return map[string]bool{"down": true, "move": true, "click": true, "key": true, "scroll": true}
}

// hits is known on iOS only.
func hits() string { return "" }
