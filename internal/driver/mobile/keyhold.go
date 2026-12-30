package mobile

import (
	"time"
	"unicode"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
)

// keyHoldWindow is how long a raw hardware key is held while bellui waits to see
// whether the keyboard app writes it. A keyboard app writes a key before it
// hands the key back unused, so a write comes before the raw key, or a few
// milliseconds after it.
const keyHoldWindow = 200 * time.Millisecond

// nativeKeyHold decides what happens to a raw hardware key that a text field's
// keyboard app may also have written (#1974).
//
// On Android a hardware key goes to the keyboard app first. A current Gboard
// writes every text key itself (commitText) and never hands its press back: of
// the keys measured on a Pixel 9a with Gboard 18.8.4 (letters, digits,
// punctuation, Space, Shift with a letter, each repeat of a held key, and the
// dead keys of US International), none came back pressed. Only releases and the
// modifier keys themselves did. Those are the echoes imeOwnsNativeKey drops.
// But some keyboard apps write nothing and hand every key back, as Gboard
// 12.4.05 does: dropping those keys lost all hardware typing.
//
// So a pressed text key that comes back while a field has the focus is held for
// keyHoldWindow. If the keyboard app writes anything around it, it was the app's
// copy and is dropped. If not, the key is delivered late, and from then on keys
// are no longer dropped for that keyboard app: it is learned to write nothing.
// Keys that come back while one is held wait behind it, so they keep their
// order. A modifier key on its own never teaches anything, since a keyboard app
// that writes text still hands those back.
//
// It runs on the main goroutine. now, after and deliver are fields so a test
// can drive it.
type nativeKeyHold struct {
	now     func() time.Time
	after   func(time.Duration, func()) (stop func() bool)
	deliver func(key.Event)

	silent    map[string]bool // keyboard apps learned to write nothing
	lastWrite time.Time       // when the keyboard app last wrote

	// dead is a dead key's press that was dropped, since it does not show who
	// writes. If the next key shows that the keyboard app writes nothing, it is
	// delivered first (#2027).
	dead *key.Event

	held     []key.Event // the key held, and keys that came back after it
	heldAt   time.Time
	heldFor  string // the keyboard app the held key was pressed in
	stopTime func() bool
	hold     int // counts holds, so a timer that fired too late to stop ends none
}

func newNativeKeyHold(deliver func(key.Event), post func(func())) *nativeKeyHold {
	return &nativeKeyHold{
		now: time.Now,
		after: func(d time.Duration, f func()) func() bool {
			return time.AfterFunc(d, func() { post(f) }).Stop
		},
		deliver: deliver,
	}
}

// written notes that the keyboard app wrote: text, a composition, or a key it
// sent on itself. A held key was its copy, and is dropped.
func (h *nativeKeyHold) written() {
	h.lastWrite = h.now()
	h.dead = nil
	if len(h.held) > 0 {
		h.release(false)
	}
}

// pass reports whether a raw hardware key e goes on now. owned says whether the
// keyboard app of the focused field is taken to have written it
// (imeOwnsNativeKey). ime names that keyboard app. A key that does not go on now
// has been dropped, or is held and may be delivered later.
func (h *nativeKeyHold) pass(e key.Event, owned bool, ime string) bool {
	if len(h.held) > 0 {
		h.held = append(h.held, e) // keep the order
		return false
	}
	if !owned || h.silent[ime] {
		if e.Direction == key.DirPress && !modifierKey(e.Code) {
			h.dead = nil // this key came after it
		}
		return true
	}
	if !teachesKeyboardApp(e) {
		if _, dead := deadAccent(e.Rune); dead && e.Direction == key.DirPress {
			h.dead = &e
		}
		return false // an echo, as before #1974
	}
	if !h.lastWrite.IsZero() && h.now().Sub(h.lastWrite) < keyHoldWindow {
		return false // the keyboard app has just written it
	}
	h.held = []key.Event{e}
	h.heldAt = h.now()
	h.heldFor = ime
	h.hold++
	hold := h.hold
	h.stopTime = h.after(keyHoldWindow, func() {
		if hold == h.hold {
			h.expire()
		}
	})
	return false
}

// expire ends the hold: nothing was written, so the keyboard app writes nothing
// and the held keys go on.
func (h *nativeKeyHold) expire() {
	if len(h.held) == 0 {
		return
	}
	if h.lastWrite.After(h.heldAt) {
		h.release(false)
		return
	}
	if h.silent == nil {
		h.silent = map[string]bool{}
	}
	h.silent[h.heldFor] = true
	h.release(true)
}

func (h *nativeKeyHold) release(deliver bool) {
	keys := h.held
	if h.dead != nil {
		keys = append([]key.Event{*h.dead}, keys...)
	}
	h.held, h.dead = nil, nil
	if h.stopTime != nil {
		h.stopTime()
		h.stopTime = nil
	}
	if !deliver {
		return
	}
	for _, e := range keys {
		h.deliver(e)
	}
}

// teachesKeyboardApp reports whether a raw key coming back pressed shows that
// the keyboard app did not write it: a key that types a character, or
// Backspace, with no Ctrl, Alt or Cmd. Not a modifier key on its own, nor a
// release.
func teachesKeyboardApp(e key.Event) bool {
	if e.Direction != key.DirPress || e.Modifiers&(key.ModControl|key.ModAlt|key.ModMeta) != 0 {
		return false
	}
	return e.Code == key.CodeDeleteBackspace || (e.Rune > 0 && unicode.IsPrint(e.Rune))
}
