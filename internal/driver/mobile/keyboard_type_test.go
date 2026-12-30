//go:build !wasm

package mobile

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/widget"
)

// numberKeys takes keys, is not an editor, and asks for the number keyboard.
type numberKeys struct{ *keyRecorder }

func (numberKeys) Keyboard() mobile.KeyboardType { return mobile.NumberKeyboard }

// A focused widget that takes keys but is not an editor gets the keys keyboard,
// on which the IME sends key presses instead of committing text that only an
// editor can take (#666). Editors, and widgets that name a keyboard, keep theirs.
func TestNativeKeyboard(t *testing.T) {
	multi := widget.NewMultiLineEntry()
	single := widget.NewEntry()
	password := widget.NewPasswordEntry()

	for name, tt := range map[string]struct {
		kind   mobile.KeyboardType
		native app.KeyboardType
		got    func() (mobile.KeyboardType, app.KeyboardType)
	}{
		"non-editor": {mobile.DefaultKeyboard, app.KeysKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(newKeyRecorder())
		}},
		"non-editor naming a keyboard": {mobile.NumberKeyboard, app.NumberKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(numberKeys{newKeyRecorder()})
		}},
		"multi-line entry": {mobile.DefaultKeyboard, app.DefaultKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(multi)
		}},
		"single-line entry": {mobile.SingleLineKeyboard, app.SingleLineKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(single)
		}},
		"password entry": {mobile.PasswordKeyboard, app.KeyboardType(mobile.PasswordKeyboard), func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(password)
		}},
		"rich entry": {mobile.DefaultKeyboard, app.DefaultKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(widget.NewRichEntry())
		}},
		"calendar, which takes keys but no text (#2121)": {mobile.DefaultKeyboard, app.ReadOnlyKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			return nativeKeyboard(widget.NewDatePicker(time.Time{}, nil))
		}},
		"read-only single-line entry": {mobile.SingleLineKeyboard, app.ReadOnlyKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			e := widget.NewEntry()
			e.SetReadOnly(true)
			return nativeKeyboard(e)
		}},
		"read-only rich entry": {mobile.DefaultKeyboard, app.ReadOnlyKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			e := widget.NewRichEntry()
			e.SetReadOnly(true)
			return nativeKeyboard(e)
		}},
		"entry made editable again": {mobile.SingleLineKeyboard, app.SingleLineKeyboard, func() (mobile.KeyboardType, app.KeyboardType) {
			e := widget.NewEntry()
			e.SetReadOnly(true)
			nativeKeyboard(e)
			e.SetReadOnly(false)
			return nativeKeyboard(e)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			kind, native := tt.got()
			assert.Equal(t, tt.kind, kind)
			assert.Equal(t, tt.native, native)
		})
	}
}

// The platform's text input gets the native focus for a widget that may take
// text. A calendar takes keys only: on iOS the text input would keep its arrows
// (#2131), and on Android it holds the soft keyboard back (#2121).
func TestTakesNativeInput(t *testing.T) {
	calendar := widget.NewDatePicker(time.Time{}, nil)
	readOnly := widget.NewEntry()
	readOnly.SetReadOnly(true)
	disabled := widget.NewEntry()
	disabled.Disable()

	assert.False(t, takesNativeInput(calendar, "ios"))
	assert.True(t, takesNativeInput(calendar, "android"))
	for _, goos := range []string{"ios", "android"} {
		assert.True(t, takesNativeInput(widget.NewEntry(), goos), goos)
		assert.True(t, takesNativeInput(readOnly, goos), "its text can be selected and copied")
		assert.True(t, takesNativeInput(newKeyRecorder(), goos), "it may be waiting for text")
		assert.False(t, takesNativeInput(disabled, goos), goos)
		assert.False(t, takesNativeInput(nil, goos), goos)
	}
}
