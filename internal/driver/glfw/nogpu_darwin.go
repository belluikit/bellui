//go:build !gl && !ios && !wasm

package glfw

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>

// The system shows it, so it needs no window and no particular thread.
static void belluiShowMessage(const char *title, const char *text) {
	CFStringRef t = CFStringCreateWithCString(NULL, title, kCFStringEncodingUTF8);
	CFStringRef m = CFStringCreateWithCString(NULL, text, kCFStringEncodingUTF8);
	if (t != NULL && m != NULL) {
		CFUserNotificationDisplayNotice(0, kCFUserNotificationStopAlertLevel, NULL, NULL, NULL, t, m, NULL);
	}
	if (t != NULL) CFRelease(t);
	if (m != NULL) CFRelease(m);
}
*/
import "C"

import "unsafe"

func showMessage(title, text string) {
	t, m := C.CString(title), C.CString(text)
	defer C.free(unsafe.Pointer(t))
	defer C.free(unsafe.Pointer(m))
	C.belluiShowMessage(t, m)
}
