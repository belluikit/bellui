package app

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
)

// A keyboard's Home and End are AKEYCODE_MOVE_HOME and AKEYCODE_MOVE_END. They
// had no entry, so they did nothing in a text field (#2043).
func TestAndroidNavigationKeys(t *testing.T) {
	for name, c := range map[string]struct {
		android int32
		want    key.Code
	}{
		"up":    {19, key.CodeUpArrow},
		"down":  {20, key.CodeDownArrow},
		"left":  {21, key.CodeLeftArrow},
		"right": {22, key.CodeRightArrow},
		"home":  {122, key.CodeHome},
		"end":   {123, key.CodeEnd},
	} {
		if got, ok := androidNavigationKeys[c.android]; !ok || got != c.want {
			t.Errorf("%s (%d) = %v, %v; want %v", name, c.android, got, ok, c.want)
		}
	}
	// The system's Home button is not a key of the keyboard.
	if got, ok := androidNavigationKeys[3]; ok {
		t.Errorf("AKEYCODE_HOME = %v, want none", got)
	}
}
