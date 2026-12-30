package app

import "github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"

// The NDK's AKEYCODE_* values of the keys that move the caret. Mirrored here so
// the conversion builds, and is tested, off Android.
const (
	keycodeDpadUp    = 19  // AKEYCODE_DPAD_UP
	keycodeDpadDown  = 20  // AKEYCODE_DPAD_DOWN
	keycodeDpadLeft  = 21  // AKEYCODE_DPAD_LEFT
	keycodeDpadRight = 22  // AKEYCODE_DPAD_RIGHT
	keycodeMoveHome  = 122 // AKEYCODE_MOVE_HOME
	keycodeMoveEnd   = 123 // AKEYCODE_MOVE_END
)

// androidNavigationKeys are the arrows, Home and End.
//
// Such a key comes on the raw queue when no keyboard app takes it: with nothing
// focused, and in a field whose keyboard app leaves the keys to the app (Gboard
// 12.4.05). A keyboard app that does take it, as Gboard 18 does, sends it
// through the input connection instead (keyboardArrowKey) and not here as well,
// so it is never typed twice (#1935, #1974).
//
// AKEYCODE_HOME is not the Home key of a keyboard: it is the system's button
// that leaves the app. A keyboard sends AKEYCODE_MOVE_HOME (#2043).
var androidNavigationKeys = map[int32]key.Code{
	keycodeDpadUp:    key.CodeUpArrow,
	keycodeDpadDown:  key.CodeDownArrow,
	keycodeDpadLeft:  key.CodeLeftArrow,
	keycodeDpadRight: key.CodeRightArrow,
	keycodeMoveHome:  key.CodeHome,
	keycodeMoveEnd:   key.CodeEnd,
}
