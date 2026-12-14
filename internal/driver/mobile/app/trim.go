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
// (cleanCaches). It does once the process is on the cached list
// (TRIM_MEMORY_BACKGROUND, the level Android 14+ sends there, and the older
// MODERATE and COMPLETE above it), where the low-memory killer takes apps, and
// when a running app is told memory is low or critical. It doesn't for
// UI_HIDDEN, which comes as the app leaves the screen while it may still be
// playing, or for RUNNING_MODERATE, which older Android sends while nothing is
// short yet: a collection there would cost CPU for nothing.
func trimCleans(level int) bool {
	switch {
	case level >= trimBackground:
		return true
	case level == trimUIHidden:
		return false
	}
	return level >= trimRunningLow
}
