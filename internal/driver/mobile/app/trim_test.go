// Copyright 2026 The Bellui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package app

import "testing"

// TestTrimCleans pins which of Android's onTrimMemory levels give Go's memory
// back (#1980): the cached list and a running app short of memory, not a
// hidden UI or a moderate hint.
func TestTrimCleans(t *testing.T) {
	levels := map[int]bool{
		trimRunningModerate: false,
		trimRunningLow:      true,
		trimRunningCritical: true,
		trimUIHidden:        false,
		trimBackground:      true,
		trimModerate:        true,
		trimComplete:        true,
		0:                   false,
		100:                 true, // a level a later Android adds above COMPLETE
	}
	for level, want := range levels {
		if got := trimCleans(level); got != want {
			t.Errorf("level %d: cleans %v, want %v", level, got, want)
		}
	}
	if len(levels) != 9 {
		t.Fatalf("checked %d levels, want 9", len(levels))
	}
}
