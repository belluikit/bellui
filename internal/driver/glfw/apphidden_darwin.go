//go:build darwin

package glfw

/*
#include <stdbool.h>

bool belluiAppIsHidden(void);
void belluiWatchAppHidden(void);
*/
import "C"

// nativeAppHidden reports whether the user hid the app (Cmd-H).
func nativeAppHidden() bool {
	return bool(C.belluiAppIsHidden())
}

// watchAppHidden has the loop woken when the app is hidden or unhidden, so
// that its next round sees it (checkAppHidden).
func watchAppHidden() {
	C.belluiWatchAppHidden()
}

//export belluiAppHiddenChanged
func belluiAppHiddenChanged() {
	wakeMainLoop()
}
