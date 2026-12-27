package driver

import (
	"unicode"

	"github.com/belluikit/bellui/v2/event"
)

// OpeningSpace keeps a Space out of the widget it gave the focus to (#1924).
// A driver delivers a key press as a key and then as a character, each to the
// widget that has the focus by then. So Space on a button that opens a dialog
// and focuses its text field would also type a space there.
//
// Only Space is held back, and only while the press that moved the focus lasts.
// A letter still lands in the field it focused, which is how an app starts a
// search on any letter.
//
// The zero value is ready to use; a driver keeps one per window.
type OpeningSpace struct {
	held bool
}

// Pressed records a key press once it was delivered, and whether it moved the
// focus. A repeat belongs to the press before it.
func (s *OpeningSpace) Pressed(key event.KeyName, movedFocus, repeat bool) {
	if isModifierKey(key) {
		return
	}
	s.held = key == event.KeySpace && (movedFocus || repeat && s.held)
}

// Released records a key release.
func (s *OpeningSpace) Released(key event.KeyName) {
	if key == event.KeySpace {
		s.held = false
	}
}

// Drops reports whether the character r must not be typed. Any other character
// ends the hold, in case the release never arrives.
func (s *OpeningSpace) Drops(r rune) bool {
	s.held = s.held && unicode.IsSpace(r) // Option+Space is a space too
	return s.held
}

// Reset forgets the press. Drivers call it when their window loses focus,
// because the release then goes elsewhere.
func (s *OpeningSpace) Reset() {
	s.held = false
}
