package common

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
)

func TestBuiltinKeyboardShortcut(t *testing.T) {
	clip := test.NewClipboard()
	name := func(k event.KeyName) string {
		sc := BuiltinKeyboardShortcut(k, clip)
		if sc == nil {
			return ""
		}
		return sc.ShortcutName()
	}

	assert.Equal(t, "SelectAll", name(event.KeyA))
	assert.Equal(t, "Copy", name(event.KeyC))
	assert.Equal(t, "Copy", name(event.KeyInsert))
	assert.Equal(t, "Cut", name(event.KeyX))
	assert.Equal(t, "Paste", name(event.KeyV))
	assert.Equal(t, "Undo", name(event.KeyZ))
	assert.Equal(t, "Redo", name(event.KeyY))

	// Non-shortcut keys map to nil.
	assert.Nil(t, BuiltinKeyboardShortcut(event.KeyB, clip))
	assert.Nil(t, BuiltinKeyboardShortcut(event.KeyReturn, clip))
	assert.Nil(t, BuiltinKeyboardShortcut(event.KeyUnknown, clip))

	// Clipboard shortcuts carry the passed clipboard.
	if sc, ok := BuiltinKeyboardShortcut(event.KeyC, clip).(*bellui.ShortcutCopy); assert.True(t, ok) {
		assert.Equal(t, clip, sc.Clipboard)
	}
}

func TestCustomKeyboardShortcut(t *testing.T) {
	ctrlK := CustomKeyboardShortcut(event.KeyK, event.KeyModifierControl)
	if sc, ok := ctrlK.(*desktop.CustomShortcut); assert.True(t, ok) {
		assert.Equal(t, event.KeyK, sc.KeyName)
		assert.Equal(t, event.KeyModifierControl, sc.Modifier)
	}
	// Every modifier but Shift alone makes one, Shift added included.
	for _, mod := range []event.KeyModifier{
		event.KeyModifierAlt,
		event.KeyModifierSuper,
		event.KeyModifierControl | event.KeyModifierShift,
		event.KeyModifierAlt | event.KeyModifierShift,
	} {
		assert.NotNil(t, CustomKeyboardShortcut(event.KeyLeft, mod), "modifier %v", mod)
	}

	// Shift alone with an arrow selects; it is no shortcut.
	assert.Nil(t, CustomKeyboardShortcut(event.KeyLeft, event.KeyModifierShift))
	assert.Nil(t, CustomKeyboardShortcut(event.KeyK, 0))
	// A modifier key pressed with another held is no shortcut either.
	assert.Nil(t, CustomKeyboardShortcut(desktop.KeyShiftLeft, event.KeyModifierControl))
	assert.Nil(t, CustomKeyboardShortcut(desktop.KeySuperRight, event.KeyModifierAlt))
}
