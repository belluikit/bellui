package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
)

// Android marks a dead key's character with the top bit: the values are those
// measured on the Android 14 emulator (#2027).
const (
	deadAcute      = rune(-2147483468) // 0x800000B4
	deadCircumflex = rune(-2147482938) // 0x800002C6
)

// combineLikeAndroid answers as KeyCharacterMap.getDeadChar does for the pairs
// the tests use. That Android's own table is asked is checked on a device.
func combineLikeAndroid(accent, c rune) rune {
	switch {
	case c == accent || c == ' ':
		return accent
	case accent == '´' && c == 'e':
		return 'é'
	case accent == 'ˆ' && c == 'o':
		return 'ô'
	}
	return 0
}

// typedBy returns the text the keys type, with ⌫ for a Backspace.
func typedBy(k *deadKeys, focus event.Focusable, keys ...key.Event) string {
	out := ""
	for _, e := range keys {
		for _, d := range k.keys(e, focus) {
			if d.Direction != key.DirPress {
				continue
			}
			if d.Code == key.CodeDeleteBackspace {
				out += "⌫"
			} else if d.Rune > 0 {
				out += string(d.Rune)
			}
		}
	}
	return out
}

func TestDeadAccent(t *testing.T) {
	accent, dead := deadAccent(deadAcute)
	assert.True(t, dead)
	assert.Equal(t, '´', accent)
	for _, r := range []rune{'e', 0, -1} {
		_, dead := deadAccent(r)
		assert.False(t, dead, "%d", r)
	}
}

func TestDeadKeys(t *testing.T) {
	acute, circumflex := press(deadAcute, key.CodeE), press(deadCircumflex, key.Code6)
	shift := key.Event{Code: key.CodeLeftShift, Modifiers: key.ModShift, Rune: -1, Direction: key.DirPress, Native: true}
	for _, c := range []struct {
		name string
		keys []key.Event
		want string
	}{
		{"alone it types nothing", []key.Event{acute, releaseOf(acute)}, ""},
		{"with a letter", []key.Event{acute, releaseOf(acute), press('e', key.CodeE), press('e', key.CodeE)}, "ée"},
		{"Shift in between", []key.Event{circumflex, releaseOf(circumflex), releaseOf(shift), shift, press('o', key.CodeO)}, "ô"},
		{"with Space", []key.Event{acute, press(' ', key.CodeSpacebar)}, "´"},
		{"with a letter it does not combine with", []key.Event{acute, press('x', key.CodeX)}, "´x"},
		{"twice", []key.Event{acute, acute, press('e', key.CodeE)}, "´e"},
		{"two different ones", []key.Event{acute, circumflex, press('o', key.CodeO)}, "´ô"},
		{"with Backspace", []key.Event{acute, press(0, key.CodeDeleteBackspace), press('e', key.CodeE)}, "e"},
		{"with a key that types nothing", []key.Event{acute, press(0, key.CodeLeftArrow), press('e', key.CodeE)}, "´e"},
	} {
		k := &deadKeys{combine: combineLikeAndroid}
		assert.Equal(t, c.want, typedBy(k, nil, c.keys...), c.name)
	}
}

// An accent started in one widget is not typed into the next, nor after the
// keyboard app has written.
func TestDeadKeys_Forgotten(t *testing.T) {
	k := &deadKeys{combine: combineLikeAndroid}
	first, second := &focusStub{id: 1}, &focusStub{id: 2}
	assert.Empty(t, typedBy(k, first, press(deadAcute, key.CodeE)))
	assert.Equal(t, "e", typedBy(k, second, press('e', key.CodeE)))

	assert.Empty(t, typedBy(k, first, press(deadAcute, key.CodeE)))
	k.reset()
	assert.Equal(t, "e", typedBy(k, first, press('e', key.CodeE)))
}

type focusStub struct{ id int }

func (*focusStub) FocusGained()             {}
func (*focusStub) FocusLost()               {}
func (*focusStub) TypedRune(rune)           {}
func (*focusStub) TypedKey(*event.KeyEvent) {}

// A dead key pressed before the keyboard app is known to write nothing teaches
// nothing, so it is dropped; the letter after it teaches, and brings it back.
func TestNativeKeyHold_FirstKeyIsDead(t *testing.T) {
	for name, mod := range map[string]key.Modifiers{"bare": 0, "with Alt": key.ModAlt} {
		dead := press(deadAcute, key.CodeE)
		dead.Modifiers = mod
		e := press('e', key.CodeE)

		h := newFakeHold()
		assert.False(t, h.pass(dead, true, oldGboard), name)
		assert.False(t, h.pass(releaseOf(dead), true, oldGboard), name)
		// The modifier's own release, which no keyboard app is taken to own.
		assert.True(t, h.pass(key.Event{Code: key.CodeLeftAlt, Rune: -1, Direction: key.DirRelease, Native: true}, false, oldGboard), name)
		assert.False(t, h.pass(e, true, oldGboard), name)
		h.fire()
		assert.Equal(t, []key.Event{dead, e}, h.delivered, name)

		// A keyboard app that writes composes it: nothing comes back.
		h = newFakeHold()
		assert.False(t, h.pass(dead, true, gboard), name)
		h.written()
		h.clock = h.clock.Add(2 * keyHoldWindow)
		assert.False(t, h.pass(e, true, gboard), name)
		h.fire()
		assert.Equal(t, []key.Event{e}, h.delivered, name)
	}
}
