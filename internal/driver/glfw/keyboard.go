//go:build wasm

package glfw

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/driver/mobile"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/internal/driver"
)

func hideVirtualKeyboard() {
	endComposition(nil)
	if d, ok := bellui.CurrentDevice().(*glDevice); ok {
		d.hideVirtualKeyboard()
	}
}

func handleKeyboard(obj event.Focusable) {
	if !v2OwnsKeyboard(obj) {
		return // another canvas has it now
	}
	if d, ok := bellui.CurrentDevice().(*glDevice); ok {
		d.handleKeyboard(obj)
	}
}

// handleKeyboard focuses the page's hidden input for obj, which brings up the
// soft keyboard of a touch device unless obj needs none, or blurs it when
// there is nothing to type into. The input is a password one for an obj that
// asks for the password keyboard, as an Entry does also while it shows the
// password.
func (d *glDevice) handleKeyboard(obj event.Focusable) {
	endComposition(obj)
	isDisabled := false
	if disWid, ok := obj.(core.Disableable); ok {
		isDisabled = disWid.Disabled()
	}
	if obj != nil && !isDisabled {
		k, ok := obj.(mobile.Keyboardable)
		d.showVirtualKeyboard(driver.NoSoftKeyboard(obj), ok && k.Keyboard() == mobile.PasswordKeyboard)
	} else {
		d.hideVirtualKeyboard()
	}
}
