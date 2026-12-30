//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
	"github.com/belluikit/bellui/v2/widget"
)

type shortcutRecorder struct {
	belluicanvas.Rectangle
	shortcuts []core.Shortcut
	keys      []*event.KeyEvent
}

func (r *shortcutRecorder) FocusGained()                  {}
func (r *shortcutRecorder) FocusLost()                    {}
func (r *shortcutRecorder) TypedRune(rune)                {}
func (r *shortcutRecorder) TypedKey(ev *event.KeyEvent)   { r.keys = append(r.keys, ev) }
func (r *shortcutRecorder) TypedShortcut(s core.Shortcut) { r.shortcuts = append(r.shortcuts, s) }

// Hardware-keyboard editing shortcuts forwarded from the Android IME (pre-rebrand tracker #1077)
// reach the focused Shortcutable as the matching bellui.Shortcut, and a bare
// Ctrl/Cmd combo does not also fire TypedKey. A Shift-mixed combo is not a
// built-in shortcut: it becomes a custom one, as on the desktop (#1933).
func Test_mobileDriver_HardwareShortcut(t *testing.T) {
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	rec := &shortcutRecorder{}
	c.SetContent(rec)
	c.Focus(rec)

	d.typeDownCanvas(c, 0, key.CodeA, key.ModControl)
	require.Len(t, rec.shortcuts, 1)
	assert.Equal(t, "SelectAll", rec.shortcuts[0].ShortcutName())
	assert.Empty(t, rec.keys, "a shortcut combo must not also fire TypedKey")

	d.typeDownCanvas(c, 0, key.CodeC, key.ModControl)
	d.typeDownCanvas(c, 0, key.CodeV, key.ModControl)
	d.typeDownCanvas(c, 0, key.CodeX, key.ModControl)
	require.Len(t, rec.shortcuts, 4)
	assert.Equal(t, "Copy", rec.shortcuts[1].ShortcutName())
	assert.Equal(t, "Paste", rec.shortcuts[2].ShortcutName())
	assert.Equal(t, "Cut", rec.shortcuts[3].ShortcutName())

	// Cmd/Meta is a shortcut modifier too (future iOS hardware keyboards).
	d.typeDownCanvas(c, 0, key.CodeA, key.ModMeta)
	require.Len(t, rec.shortcuts, 5)
	assert.Equal(t, "SelectAll", rec.shortcuts[4].ShortcutName())

	// Shift+Ctrl+A is not a built-in shortcut, so it is a custom one.
	d.typeDownCanvas(c, 0, key.CodeA, key.ModControl|key.ModShift)
	require.Len(t, rec.shortcuts, 6)
	if sc, ok := rec.shortcuts[5].(*desktop.CustomShortcut); assert.True(t, ok) {
		assert.Equal(t, event.KeyA, sc.KeyName)
		assert.Equal(t, event.KeyModifierControl|event.KeyModifierShift, sc.Modifier)
	}
	assert.Empty(t, rec.keys)

	// A bare key is unaffected.
	d.typeDownCanvas(c, 'b', key.CodeB, 0)
	assert.Len(t, rec.shortcuts, 6)
	require.Len(t, rec.keys, 1)
	assert.Equal(t, event.KeyB, rec.keys[0].Name)

	// Shift+Ctrl+Z and Shift+Cmd+Z redo, like Ctrl+Y (#1985).
	keys := len(rec.keys)
	for _, mod := range []key.Modifiers{key.ModControl | key.ModShift, key.ModMeta | key.ModShift} {
		d.typeDownCanvas(c, 0, key.CodeZ, mod)
		assert.Equal(t, "Redo", rec.shortcuts[len(rec.shortcuts)-1].ShortcutName())
	}
	assert.Len(t, rec.shortcuts, 8)
	assert.Len(t, rec.keys, keys, "not also a key")
}

// A shortcut an app registers itself fires for its key from a hardware
// keyboard, as on the desktop: on the canvas when no Shortcutable has the
// focus, and on the focused widget when one has. Before #1933 any key with Ctrl
// that wasn't a built-in shortcut went on to TypedKey, and the shortcut never
// fired.
func Test_mobileDriver_CustomShortcut(t *testing.T) {
	d := &driver{}
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	plain := &keyModRecorder{} // takes keys, but no shortcuts
	c.SetContent(plain)
	ctrlK := &desktop.CustomShortcut{KeyName: event.KeyK, Modifier: event.KeyModifierControl}
	fired := 0
	c.AddShortcut(ctrlK, func(core.Shortcut) { fired++ })

	d.typeDownCanvas(c, 0, key.CodeK, key.ModControl)
	assert.Equal(t, 1, fired, "nothing focused: the canvas's shortcut fires")

	c.Focus(plain)
	d.typeDownCanvas(c, 0, key.CodeK, key.ModControl)
	assert.Equal(t, 2, fired, "a focused widget that takes no shortcuts leaves it to the canvas")
	assert.Empty(t, plain.keys, "and doesn't also get the key")

	entry := widget.NewEntry()
	entryFired := 0
	entry.AddShortcut(ctrlK, func(core.Shortcut) { entryFired++ })
	c.SetContent(entry)
	c.Focus(entry)
	d.typeDownCanvas(c, 0, key.CodeK, key.ModControl)
	assert.Equal(t, 1, entryFired, "the focused Entry's own shortcut fires")
	assert.Equal(t, 2, fired, "and the canvas's does not, as on the desktop")
	assert.Empty(t, entry.Text())

	// Alt may type a character (AltGr+e is é): the shortcut is made, and the
	// character is still typed, as the desktop's character callback types it.
	d.typeDownCanvas(c, 'é', key.CodeE, key.ModAlt)
	assert.Equal(t, "é", entry.Text())
}
