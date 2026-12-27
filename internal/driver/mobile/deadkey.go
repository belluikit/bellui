package mobile

import (
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
)

// combiningAccent is Android's KeyCharacterMap.COMBINING_ACCENT: the top bit of
// a key's character says that the key is dead, and the rest is its accent.
const combiningAccent = 1 << 31

// deadAccent returns the accent a dead key starts, if r is one's character.
func deadAccent(r rune) (accent rune, dead bool) {
	if uint32(r)&combiningAccent == 0 {
		return 0, false
	}
	accent = rune(uint32(r) &^ combiningAccent)
	// -1 is a key without a character, not a dead key.
	return accent, accent > 0 && accent <= 0x10FFFF
}

// deadKeys composes the dead keys of a hardware keyboard on Android, for the
// keys no keyboard app wrote (#2027). One that writes them composes them itself.
//
// A dead key types nothing. The next key types the accented letter, or, when the
// two do not combine, the accent and then its own character. An Android text
// view shows the accent at once and replaces it, so what ends up in the text is
// the same: Backspace after a dead key takes the accent away.
type deadKeys struct {
	// combine is Android's KeyCharacterMap.getDeadChar: the character an accent
	// and a character make, the accent itself for a Space, or 0 for none.
	combine func(accent, c rune) rune

	accent rune            // the accent waiting for the next key, or 0
	focus  event.Focusable // where it was started
}

// keys returns the key events to deliver for e, a raw key event: none, e
// itself, or an accent before it.
func (k *deadKeys) keys(e key.Event, focus event.Focusable) []key.Event {
	accent, dead := deadAccent(e.Rune)
	if dead {
		e.Rune = -1
	}
	if e.Direction != key.DirPress || modifierKey(e.Code) {
		return []key.Event{e}
	}

	waiting := k.accent
	if k.focus != focus {
		waiting = 0 // it was meant for another widget
	}
	k.accent, k.focus = 0, nil

	if dead {
		if waiting != 0 {
			if c := k.combine(waiting, accent); c != 0 {
				return []key.Event{typed(c), e} // the same dead key twice types its accent
			}
		}
		k.accent, k.focus = accent, focus
		if waiting != 0 {
			return []key.Event{typed(waiting), e}
		}
		return []key.Event{e}
	}
	if waiting == 0 {
		return []key.Event{e}
	}

	if e.Code == key.CodeDeleteBackspace {
		return nil
	}
	if e.Rune > 0 && e.Modifiers&(key.ModControl|key.ModMeta) == 0 {
		if c := k.combine(waiting, e.Rune); c != 0 {
			e.Rune = c
			return []key.Event{e}
		}
	}
	return []key.Event{typed(waiting), e}
}

// reset forgets a waiting accent: something else has written since.
func (k *deadKeys) reset() { k.accent, k.focus = 0, nil }

// typed is a raw key press that types r and is no key by name.
func typed(r rune) key.Event {
	return key.Event{Rune: r, Direction: key.DirPress, Native: true}
}

func modifierKey(c key.Code) bool {
	switch c {
	case key.CodeLeftShift, key.CodeRightShift, key.CodeLeftControl, key.CodeRightControl,
		key.CodeLeftAlt, key.CodeRightAlt, key.CodeLeftGUI, key.CodeRightGUI, key.CodeCapsLock:
		return true
	}
	return false
}
