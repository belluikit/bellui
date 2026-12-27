package common

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
)

// BuiltinKeyboardShortcut returns the standard editing shortcut bound to a key
// pressed with the platform shortcut modifier held (Control, or Super on
// macOS), or nil when the key is not one of the built-ins. Clipboard shortcuts
// (Copy/Cut/Paste) are given clip. Shared by the desktop (glfw) and mobile
// drivers so both map the same keys to the same shortcuts (pre-rebrand tracker #1077).
func BuiltinKeyboardShortcut(key event.KeyName, clip bellui.Clipboard) core.Shortcut {
	switch key {
	case event.KeyZ: // undo
		return &bellui.ShortcutUndo{}
	case event.KeyY: // redo
		return &bellui.ShortcutRedo{}
	case event.KeyV: // paste
		return &bellui.ShortcutPaste{Clipboard: clip}
	case event.KeyC, event.KeyInsert: // copy
		return &bellui.ShortcutCopy{Clipboard: clip}
	case event.KeyX: // cut
		return &bellui.ShortcutCut{Clipboard: clip}
	case event.KeyA: // select all
		return &bellui.ShortcutSelectAll{}
	}
	return nil
}

// BuiltinShiftedKeyboardShortcut returns the standard editing shortcut bound to
// a key pressed with the platform shortcut modifier and Shift, or nil. That is
// only Redo, on Z: the redo key of macOS, and the second one, after Ctrl+Y, of
// most Windows and Linux programs (#1985).
func BuiltinShiftedKeyboardShortcut(key event.KeyName) core.Shortcut {
	if key == event.KeyZ {
		return &bellui.ShortcutRedo{}
	}
	return nil
}

// CustomKeyboardShortcut returns the desktop.CustomShortcut that a key makes
// with mod held, or nil. Any modifier but Shift alone makes one, as long as the
// key is not itself a modifier. It is what a key that is not a
// built-in shortcut becomes, so a shortcut an app registers with AddShortcut
// fires for it. Shared by the desktop and mobile drivers: before #1933 only the
// desktop made one, and a phone's hardware keyboard never fired an app's own
// shortcut.
func CustomKeyboardShortcut(key event.KeyName, mod event.KeyModifier) core.Shortcut {
	if mod == 0 || mod == event.KeyModifierShift || isModifierKey(key) {
		return nil
	}
	return &desktop.CustomShortcut{KeyName: key, Modifier: mod}
}

func isModifierKey(key event.KeyName) bool {
	switch key {
	case desktop.KeyShiftLeft, desktop.KeyShiftRight,
		desktop.KeyControlLeft, desktop.KeyControlRight,
		desktop.KeyAltLeft, desktop.KeyAltRight,
		desktop.KeySuperLeft, desktop.KeySuperRight:
		return true
	}
	return false
}
