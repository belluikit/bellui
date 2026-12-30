//go:build !wasm

package mobile

import (
	"runtime"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
)

func (d *device) hideVirtualKeyboard() {
	if drv, ok := bellui.CurrentApp().Driver().(*driver); ok {
		if drv.app == nil { // not yet running
			return
		}

		drv.app.HideVirtualKeyboard()
		d.keyboardShown = false

		// Detach the text-input mirror; nothing should be pushed while no field
		// is focused (pre-rebrand tracker #770). The next focus rebinds via showVirtualKeyboard.
		if drv.textInput != nil {
			drv.textInput.Unbind()
		}
	}
}

// dismissKeyboard closes the keyboard the user finished with (its Done key),
// leaving the focused widget focused; see keyboardDismissed.
func (d *device) dismissKeyboard() {
	d.hideVirtualKeyboard()
	d.keyboardDismissed = true
}

// handleKeyboard shows the keyboard for obj, or hides it for none. A read-only
// obj takes the native input focus without showing a soft keyboard. It is the
// response to a focus change or a tap on the focused widget, so it ends a
// dismissal (keyboardDismissed).
func (d *device) handleKeyboard(obj event.Focusable) {
	if d != nil {
		d.keyboardDismissed = false
	}
	if takesNativeInput(obj, runtime.GOOS) {
		d.showNativeKeyboard(nativeKeyboard(obj))
	} else {
		d.hideVirtualKeyboard()
	}
}

// takesNativeInput reports whether the platform's text input gets the native
// focus on goos while obj has bellui's. Not for a disabled object.
//
// On iOS, not for one that takes keys but never text either, such as a calendar
// (#2121): the text input would keep a hardware keyboard's arrows, to move a
// caret in text the object does not have, while with none in the way every key
// comes to bellui (#2131). Android's passes the keys on, and has to stay there:
// with the text input let go, a key press brought the soft keyboard back.
func takesNativeInput(obj event.Focusable, goos string) bool {
	if obj == nil || goos == "ios" && intdriver.KeysOnly(obj) {
		return false
	}
	d, ok := obj.(core.Disableable)
	return !ok || !d.Disabled()
}

// nativeKeyboard picks the keyboard for a focused object: the one it asks for,
// the default one for a text editor, and otherwise a keyboard that sends key
// presses. A soft keyboard composes and commits text, which reaches only an
// editor, so a widget that takes keys but no text (a chart waiting for a
// label) would never see the letters typed on it (#666). A read-only object gets
// no soft keyboard, whichever it asks for: nothing typed on it changes the text,
// and it would cover what the user is there to read and copy (#1922). Nor does
// one that takes keys but never text, such as a calendar (#2121).
func nativeKeyboard(obj event.Focusable) (mobile.KeyboardType, app.KeyboardType) {
	if intdriver.NoSoftKeyboard(obj) {
		kind := mobile.DefaultKeyboard
		if keyb, ok := obj.(mobile.Keyboardable); ok {
			kind = keyb.Keyboard()
		}
		return kind, app.ReadOnlyKeyboard
	}
	if keyb, ok := obj.(mobile.Keyboardable); ok {
		return keyb.Keyboard(), app.KeyboardType(keyb.Keyboard())
	}
	if _, ok := obj.(core.AccessibleTexter); ok {
		return mobile.DefaultKeyboard, app.DefaultKeyboard
	}
	return mobile.DefaultKeyboard, app.KeysKeyboard
}

func (d *device) showVirtualKeyboard(keyboard mobile.KeyboardType) {
	d.showNativeKeyboard(keyboard, app.KeyboardType(keyboard))
}

// showNativeKeyboard shows the native keyboard native, recording keyboard as
// the type of the focused field.
func (d *device) showNativeKeyboard(keyboard mobile.KeyboardType, native app.KeyboardType) {
	if drv, ok := bellui.CurrentApp().Driver().(*driver); ok {
		if drv.app == nil { // not yet running
			bellui.LogError("Cannot show keyboard before app is running", nil)
			return
		}

		d.keyboardShown = native != app.ReadOnlyKeyboard
		// Remember the field type so the one-writer IME reroute only suppresses
		// native text-key echoes for prose fields, where Gboard writes through
		// the InputConnection (pre-rebrand tracker #1061). Password/number fields have no IC writer.
		drv.keyboardType = keyboard
		drv.app.ShowVirtualKeyboard(native)

		// Bind the newly focused field to the text-input mirror and push its real
		// content into the native IME shadow (pre-rebrand tracker #572 → pre-rebrand tracker #770 seam). Bind forces the
		// next Sync to push even when a field with the same text as the previous
		// focus (e.g. another empty entry) is focused; a non-texter focus unbinds.
		//
		// When the bound editor's identity changes, tell the native surface FIRST
		// (ordered ahead of the seed push on the same op queue): the IME session
		// state it holds — composing word, echo filters — belongs to the previous
		// field, and the seed push for the new field must never be swallowed by
		// it or leave the old session running (pre-rebrand tracker #966: one Gboard editing session
		// spanning two fields sprayed the password across them).
		if drv.textInput != nil {
			if w := drv.currentWindow(); w != nil {
				if c, ok := w.Canvas().(*canvas); ok {
					if drv.textInput.Bind(c.Focused()) {
						app.KeyboardEditorChanged()
					}
					if runtime.GOOS == "ios" {
						// The same field can come back on a new input view, which
						// knows nothing yet (a password field turned read-only).
						drv.textInput.Invalidate()
					}
					drv.syncKeyboardState()
				}
			}
		}
	}
}
