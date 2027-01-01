//go:build darwin && !no_glfw && !ci && !mobile

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/widget"
)

// AppKit keeps Ctrl+Tab for itself, so the tests that call keyPressed pass
// while a real key press never reaches the window. This one sends the key
// through the application.
func TestWindow_CtrlTabArrivesThroughAppKit(t *testing.T) {
	if onLoop(t, TestWindow_CtrlTabArrivesThroughAppKit) {
		return
	}
	w := createWindow("Test")
	before, entry, after := widget.NewButton("before", nil), widget.NewMultiLineEntry(), widget.NewButton("after", nil)
	w.SetContent(container.NewVBox(before, entry, after))
	repaintWindow(w)

	send := func(shift bool) (focused event.Focusable) {
		inLoop(func() {
			w.window.canvas.Focus(entry)
			testSendCtrlTab(w.window.viewport.GetCocoaWindow(), shift)
			focused = w.window.canvas.Focused()
		})
		return focused
	}
	assert.Equal(t, after, send(false), "Ctrl+Tab leaves the entry")
	assert.Equal(t, before, send(true), "Ctrl+Shift+Tab leaves it backwards")
	assert.Empty(t, entry.Text(), "neither types a tab")
}

// A menu item with the shortcut gets it, except from a widget that keeps Tab,
// which would trap the keyboard (#340).
func TestWindow_CtrlTabMenuItem(t *testing.T) {
	if onLoop(t, TestWindow_CtrlTabMenuItem) {
		return
	}
	w := createWindow("Test")
	entry, button := widget.NewMultiLineEntry(), widget.NewButton("after", nil)
	w.SetContent(container.NewVBox(entry, button))
	chosen := 0
	item := bellui.NewMenuItem("Next", func() { chosen++ })
	item.Shortcut = &desktop.CustomShortcut{KeyName: event.KeyTab, Modifier: event.KeyModifierControl}
	inLoop(func() { w.window.SetMainMenu(bellui.NewMainMenu(bellui.NewMenu("Go", item))) })
	repaintWindow(w)

	send := func(from event.Focusable) {
		inLoop(func() {
			w.window.canvas.Focus(from)
			testSendCtrlTab(w.window.viewport.GetCocoaWindow(), false)
		})
		inLoop(func() {}) // the menu may queue its action
	}
	send(button)
	assert.Equal(t, 1, chosen, "the menu item gets it")
	assert.Equal(t, button, w.Canvas().Focused())

	send(entry)
	assert.Equal(t, 1, chosen, "the entry's way out comes first")
	assert.Equal(t, button, w.Canvas().Focused())
}
