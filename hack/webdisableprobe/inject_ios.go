//go:build ios

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework UIKit -framework WebKit

#import <UIKit/UIKit.h>
#import <stdlib.h>
#import <string.h>

static UIView *findClip(UIView *v) {
	if ([NSStringFromClass([v class]) isEqualToString:@"BelluiWebViewClip"]) { return v; }
	for (UIView *s in [v subviews]) { UIView *f = findClip(s); if (f) { return f; } }
	return nil;
}

// What UIKit would give a touch in the middle of the page.
static char *probeHit(void) {
	__block char *out = NULL;
	dispatch_sync(dispatch_get_main_queue(), ^{
		for (UIWindow *w in [UIApplication sharedApplication].windows) {
			UIView *clip = findClip(w);
			if (!clip) { continue; }
			CGPoint p = [clip convertPoint:CGPointMake(CGRectGetMidX(clip.bounds), CGRectGetMidY(clip.bounds)) toView:w];
			UIView *hit = [w hitTest:p withEvent:nil];
			NSString *s = [NSString stringWithFormat:@"%@ axHidden=%d", NSStringFromClass([hit class]), clip.accessibilityElementsHidden];
			out = strdup([s UTF8String]);
			return;
		}
		out = strdup("no clip");
	});
	return out;
}
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/webview"
)

// inject can't touch the screen from here. It prints what UIKit would hit in
// the page, and leaves the touching to a finger.
func inject(bellui.Window, geo.Rectangle, *webview.WebView) map[string]bool {
	s := C.probeHit()
	defer C.free(unsafe.Pointer(s))
	fmt.Println("webdisableprobe: UIKit hits", C.GoString(s))
	return nil
}

// belluiHasKeys isn't known here.
func belluiHasKeys(bellui.Window) bool { return true }
