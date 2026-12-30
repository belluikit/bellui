//go:build wasm

package glfw

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver"
)

func hideVirtualKeyboard() {
	endComposition(nil)
	if d, ok := bellui.CurrentDevice().(*glDevice); ok {
		d.hideVirtualKeyboard()
	}
}

func handleKeyboard(obj event.Focusable) {
	if !hasKeyboard(obj) {
		return // it gets it with the canvas it is on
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
