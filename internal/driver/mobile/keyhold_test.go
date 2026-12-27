package mobile

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
)

// fakeHold is a nativeKeyHold on a clock the test moves, whose timer fires
// when the test says.
type fakeHold struct {
	*nativeKeyHold
	clock     time.Time
	pending   []func()
	delivered []key.Event
}

func newFakeHold() *fakeHold {
	f := &fakeHold{clock: time.Unix(1000, 0)}
	f.nativeKeyHold = &nativeKeyHold{
		now: func() time.Time { return f.clock },
		after: func(_ time.Duration, fn func()) func() bool {
			i := len(f.pending)
			f.pending = append(f.pending, fn)
			return func() bool { f.pending[i] = nil; return true }
		},
		deliver: func(e key.Event) { f.delivered = append(f.delivered, e) },
	}
	return f
}

// fire runs the timers that are due, as the run loop would once they had posted.
func (f *fakeHold) fire() {
	f.clock = f.clock.Add(keyHoldWindow)
	for i, fn := range f.pending {
		if fn != nil {
			f.pending[i] = nil
			fn()
		}
	}
}

func press(r rune, code key.Code) key.Event {
	return key.Event{Rune: r, Code: code, Direction: key.DirPress, Native: true}
}

func releaseOf(e key.Event) key.Event {
	e.Direction = key.DirRelease
	return e
}

const (
	oldGboard = "com.google.android.inputmethod.latin/old"
	gboard    = "com.google.android.inputmethod.latin/current"
)

// A keyboard app that writes nothing for hardware keys (Gboard 12.4.05) hands
// them all back. The first is held, then delivered late with what came back
// after it, in order; from then on its keys go on at once (#1974).
func TestNativeKeyHold_LearnsAKeyboardAppThatWritesNothing(t *testing.T) {
	h := newFakeHold()
	a, b := press('a', key.CodeA), press('b', key.CodeB)

	assert.False(t, h.pass(a, true, oldGboard), "the first key is held")
	assert.False(t, h.pass(releaseOf(a), true, oldGboard), "and what comes after waits behind it")
	assert.Empty(t, h.delivered)

	h.fire()
	assert.Equal(t, []key.Event{a, releaseOf(a)}, h.delivered, "nothing was written: delivered late, in order")

	assert.True(t, h.pass(b, true, oldGboard), "learned: the next key goes on at once")
	assert.True(t, h.pass(releaseOf(b), true, oldGboard))
	assert.True(t, h.pass(press(0, key.CodeDeleteBackspace), true, oldGboard), "Backspace too")
	assert.True(t, h.pass(key.Event{Code: key.CodeE, Modifiers: key.ModAlt, Rune: 'é', Direction: key.DirPress, Native: true}, true, oldGboard),
		"and keys with a modifier, which such a keyboard app hands back as well")

	assert.False(t, h.pass(press('c', key.CodeC), true, gboard), "learned for that keyboard app only")
}

// A keyboard app that writes a key and also hands it back has its copy dropped,
// whether the write comes before the raw key or while it is held, and is never
// learned as one that writes nothing.
func TestNativeKeyHold_DropsWhatTheKeyboardAppWrote(t *testing.T) {
	h := newFakeHold()
	a := press('a', key.CodeA)

	h.written()
	assert.False(t, h.pass(a, true, gboard), "written just before: dropped at once")
	assert.Empty(t, h.pending, "without a hold")

	h.clock = h.clock.Add(time.Second)
	assert.False(t, h.pass(a, true, gboard), "held")
	h.written()
	assert.False(t, h.pass(releaseOf(a), true, gboard), "the release came after the write: an echo")
	h.fire()
	assert.Empty(t, h.delivered, "written while held: dropped")
	assert.False(t, h.silent[gboard])

	h.clock = h.clock.Add(time.Second)
	assert.False(t, h.pass(a, true, gboard), "still held, not passed on")
}

// What a current Gboard hands back is never its pressed text keys, only
// releases and the modifier keys themselves. Neither teaches anything: they are
// dropped as before, with no hold, so Gboard is never taken for a keyboard app
// that writes nothing (#1974, measured on a Pixel 9a with Gboard 18.8.4).
func TestNativeKeyHold_EchoesTeachNothing(t *testing.T) {
	h := newFakeHold()
	for _, e := range []key.Event{
		releaseOf(press('a', key.CodeA)),
		{Code: key.CodeLeftShift, Modifiers: key.ModShift, Direction: key.DirPress, Native: true, Rune: -1},
		{Code: key.CodeLeftAlt, Modifiers: key.ModAlt, Direction: key.DirPress, Native: true, Rune: -1},
		{Code: key.CodeLeftControl, Modifiers: key.ModControl, Direction: key.DirPress, Native: true, Rune: -1},
		{Code: key.CodeK, Modifiers: key.ModControl, Direction: key.DirPress, Native: true},
		{Code: key.CodeApostrophe, Direction: key.DirPress, Native: true, Rune: -2147483609}, // a dead key's accent
	} {
		assert.False(t, h.pass(e, true, gboard), "%+v", e)
	}
	assert.Empty(t, h.pending, "no hold")
	assert.False(t, h.silent[gboard])
}

// A key the keyboard app is not taken to have written goes on at once, as
// before.
func TestNativeKeyHold_KeysTheKeyboardAppDoesNotOwn(t *testing.T) {
	h := newFakeHold()
	enter := press('\n', key.CodeReturnEnter)
	assert.True(t, h.pass(enter, false, gboard))
	assert.Empty(t, h.pending)

	// Unless a key is held: then it waits, so the order is kept.
	assert.False(t, h.pass(press('a', key.CodeA), true, oldGboard))
	assert.False(t, h.pass(enter, false, oldGboard))
	h.fire()
	assert.Equal(t, []key.Event{press('a', key.CodeA), enter}, h.delivered)
}

// A timer that fired after its hold had ended ends no later hold.
func TestNativeKeyHold_LateTimerEndsNoOtherHold(t *testing.T) {
	h := newFakeHold()
	var late func()
	h.after = func(_ time.Duration, fn func()) func() bool {
		late = fn
		return func() bool { return false } // too late to stop
	}

	assert.False(t, h.pass(press('a', key.CodeA), true, gboard))
	first := late
	h.written() // the hold ends: dropped

	h.clock = h.clock.Add(time.Second)
	assert.False(t, h.pass(press('b', key.CodeB), true, gboard), "a new hold")
	first()
	assert.Empty(t, h.delivered, "the first hold's timer does not end the second")
	assert.False(t, h.silent[gboard])
}
