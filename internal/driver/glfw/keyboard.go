//go:build wasm

package glfw

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/internal/driver"
)

func hideVirtualKeyboard() {
	if d, ok := bellui.CurrentDevice().(*glDevice); ok {
		d.hideVirtualKeyboard()
	}
}

func handleKeyboard(obj event.Focusable) {
	if d, ok := bellui.CurrentDevice().(*glDevice); ok {
		d.handleKeyboard(obj)
	}
}

// handleKeyboard focuses the page's hidden input for obj, which brings up the
// soft keyboard of a touch device unless obj is read-only, or blurs it when
// there is nothing to type into.
func (d *glDevice) handleKeyboard(obj event.Focusable) {
	isDisabled := false
	if disWid, ok := obj.(core.Disableable); ok {
		isDisabled = disWid.Disabled()
	}
	if obj != nil && !isDisabled {
		d.showVirtualKeyboard(driver.IsReadOnly(obj))
	} else {
		d.hideVirtualKeyboard()
	}
}
