//go:build !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// Leaving the window hides the password a field shows (#1952), also while the
// field's menu is open, when the canvas tells the menu and not the field.
func TestWindow_FocusLossHidesPassword(t *testing.T) {
	if onLoop(t, TestWindow_FocusLossHidesPassword) {
		return
	}
	for _, withMenu := range []bool{false, true} {
		password := widget.NewPasswordEntry()
		w := keyWindow(password)
		w.canvas.Focus(password)
		password.ActionItem().(event.Tappable).Tapped(&event.PointEvent{})
		assert.False(t, password.Password(), "shown")
		if withMenu {
			widget.ShowPopUpMenuAtPosition(bellui.NewMenu("", bellui.NewMenuItem("Paste", nil)), w.canvas, geo.NewPos(5, 5))
			assert.NotNil(t, w.canvas.Overlays().Top())
			assert.False(t, password.Password(), "the menu leaves it")
		}
		w.processFocused(false)
		assert.True(t, password.Password(), "hidden, menu: %v", withMenu)
	}
}
