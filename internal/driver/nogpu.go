package driver

import "github.com/belluikit/bellui/v2/lang"

// NoGPUMessage is what the user is told, by the system and not in a window of
// Bellui's, when there is nothing to draw the app with (#2144).
func NoGPUMessage() string {
	return lang.L("This app can't show its window, because it found no graphics driver it can use. A system or driver update may help.")
}
