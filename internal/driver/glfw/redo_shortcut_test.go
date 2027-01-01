//go:build !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/widget"
)

// Shift with the shortcut modifier and Z redoes, as Cmd+Y or Ctrl+Y does: the
// Mac's redo key, and the second one of most Windows and Linux programs (#1985).
func TestWindow_ShiftShortcutZRedoes(t *testing.T) {
	if onLoop(t, TestWindow_ShiftShortcutZRedoes) {
		return
	}
	mod := event.KeyModifierControl
	if isMacOSRuntime() {
		mod = event.KeyModifierSuper
	}
	for _, redo := range []struct {
		name string
		key  event.KeyName
		mod  event.KeyModifier
	}{
		{"shift+Z", event.KeyZ, mod | event.KeyModifierShift},
		{"Y", event.KeyY, mod},
	} {
		runOnLoop(t, redo.name, func(t *testing.T) {
			e := widget.NewEntry()
			w := keyWindow(e)
			w.canvas.Focus(e)
			e.TypedRune('a')
			e.TypedRune('b')

			assert.True(t, w.triggersShortcut(event.KeyZ, event.KeyZ, mod))
			assert.Empty(t, e.Text(), "undone")
			assert.True(t, w.triggersShortcut(redo.key, redo.key, redo.mod))
			assert.Equal(t, "ab", e.Text(), "redone")
		})
	}

	// Shift with another letter is still the app's own shortcut.
	e := widget.NewEntry()
	w := keyWindow(e)
	w.canvas.Focus(e)
	e.TypedRune('a')
	w.triggersShortcut(event.KeyA, event.KeyA, mod|event.KeyModifierShift)
	assert.Empty(t, e.SelectedText(), "not Select All")
}
