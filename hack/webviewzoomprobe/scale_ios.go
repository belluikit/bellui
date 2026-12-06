//go:build ios

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework UIKit
#import <UIKit/UIKit.h>

static void probeScales(double *scale, double *native) {
	__block double s = 0, n = 0;
	void (^read)(void) = ^{
		s = [UIScreen mainScreen].scale;
		n = [UIScreen mainScreen].nativeScale;
	};
	if ([NSThread isMainThread]) {
		read();
	} else {
		dispatch_sync(dispatch_get_main_queue(), read);
	}
	*scale = s;
	*native = n;
}
*/
import "C"

// screenScales reads UIScreen's scale and nativeScale.
func screenScales() (scale, native float64) {
	var s, n C.double
	C.probeScales(&s, &n)
	return float64(s), float64(n)
}
