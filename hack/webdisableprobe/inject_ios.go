//go:build ios

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework UIKit -framework WebKit

#import <UIKit/UIKit.h>
#import <UIKit/UIGestureRecognizerSubclass.h>
#import <stdlib.h>
#import <string.h>

static UIView *findClip(UIView *v) {
	if ([NSStringFromClass([v class]) isEqualToString:@"BelluiWebViewClip"]) { return v; }
	for (UIView *s in [v subviews]) { UIView *f = findClip(s); if (f) { return f; } }
	return nil;
}

// ProbeFingers counts the fingers that land over the page, whoever gets them:
// a page that counted none says nothing unless some were there.
@interface ProbeFingers : UIGestureRecognizer
@property(assign) UIView *clip;
@property(assign) int count;
@end
@implementation ProbeFingers
- (void)touchesBegan:(NSSet *)touches withEvent:(UIEvent *)event {
	for (UITouch *t in touches) {
		if (self.clip && CGRectContainsPoint(self.clip.bounds, [t locationInView:self.clip])) { self.count++; }
	}
	self.state = UIGestureRecognizerStateFailed; // it claims nothing
}
@end
static ProbeFingers *fingers;

// What UIKit would give a touch in the middle of the page.
static char *probeHit(void) {
	__block char *out = NULL;
	dispatch_sync(dispatch_get_main_queue(), ^{
		for (UIWindow *w in [UIApplication sharedApplication].windows) {
			UIView *clip = findClip(w);
			if (!clip) { continue; }
			if (!fingers) {
				fingers = [[ProbeFingers alloc] init];
				fingers.cancelsTouchesInView = NO;
				fingers.delaysTouchesEnded = NO;
				[w addGestureRecognizer:fingers];
			}
			fingers.clip = clip;
			CGPoint p = [clip convertPoint:CGPointMake(CGRectGetMidX(clip.bounds), CGRectGetMidY(clip.bounds)) toView:w];
			UIView *hit = [w hitTest:p withEvent:nil];
			NSString *s = [NSString stringWithFormat:@"%@ axHidden=%d fingers=%d", NSStringFromClass([hit class]), clip.accessibilityElementsHidden, fingers.count];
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
	"unsafe"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
)

// hits is what UIKit would give a touch in the middle of the page.
func hits() string {
	s := C.probeHit()
	defer C.free(unsafe.Pointer(s))
	return "hits " + C.GoString(s)
}

// inject can't touch the screen from here, and leaves it to a finger.
func inject(bellui.Window, geo.Rectangle, *webview.WebView) map[string]bool { return nil }

// belluiHasKeys isn't known here.
func belluiHasKeys(bellui.Window) bool { return true }
