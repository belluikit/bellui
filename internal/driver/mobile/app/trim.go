// Copyright 2026 The Bellui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package app

// Android's onTrimMemory levels (ComponentCallbacks2), as the activity passes
// them on (#1980).
const (
	trimRunningModerate = 5
	trimRunningLow      = 10
	trimRunningCritical = 15
	trimUIHidden        = 20
	trimBackground      = 40
	trimModerate        = 60
	trimComplete        = 80
)

// trimCleans reports whether an onTrimMemory level gives Go's memory back
// (cleanCaches): any from RUNNING_LOW up, so a running app short of memory and
// a process on the cached list (BACKGROUND, the level Android 14+ sends there,
// and the older MODERATE and COMPLETE), where the low-memory killer takes
// apps. Not UI_HIDDEN, which comes as the app leaves the screen while it may
// still be playing, nor RUNNING_MODERATE, which older Android sends while
// nothing is short yet: a collection there would cost CPU for nothing.
func trimCleans(level int) bool {
	return level >= trimRunningLow && level != trimUIHidden
}
