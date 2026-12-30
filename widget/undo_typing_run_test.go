package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// undoField is an Entry or a RichEntry, as far as these tests drive them.
type undoField interface {
	core.Widget
	event.Focusable
	TypedShortcut(core.Shortcut)
	Undo()
	Redo()
	AccessibleText() string
}

// forUndoFields runs a test on each editable text widget, focused and empty,
// with another field in the window to move the focus to.
func forUndoFields(t *testing.T, run func(t *testing.T, f undoField, leaveAndReturn func())) {
	for name, build := range map[string]func() undoField{
		"Entry":      func() undoField { return widget.NewEntry() },
		"multi-line": func() undoField { return widget.NewMultiLineEntry() },
		"RichEntry":  func() undoField { return widget.NewRichEntry() },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			f, other := build(), widget.NewEntry()
			w := test.NewTempWindow(t, container.NewVBox(f, other))
			w.Canvas().Focus(f)
			run(t, f, func() {
				w.Canvas().Focus(other)
				w.Canvas().Focus(f)
				f.TypedKey(&event.KeyEvent{Name: event.KeyEnd}) // Entry selects all on focus
			})
		})
	}
}

func typeInto(f undoField, s string) {
	for _, r := range s {
		f.TypedRune(r)
	}
}

// One undo used to take back what was typed before the focus left, together
// with what was typed after it came back.
func TestUndo_LeavingTheFieldEndsTheTypingRun(t *testing.T) {
	forUndoFields(t, func(t *testing.T, f undoField, leaveAndReturn func()) {
		typeInto(f, "three")
		leaveAndReturn()
		typeInto(f, "ab")
		assert.Equal(t, "threeab", f.AccessibleText())

		f.Undo()
		assert.Equal(t, "three", f.AccessibleText(), "the letters typed together go together, and only they")
		f.Redo()
		assert.Equal(t, "threeab", f.AccessibleText())
		f.Undo()
		f.Undo()
		assert.Empty(t, f.AccessibleText())
	})
}

func TestUndo_PasteIsItsOwnStep(t *testing.T) {
	forUndoFields(t, func(t *testing.T, f undoField, _ func()) {
		clip := test.NewClipboard()
		clip.SetContent("pasted")
		typeInto(f, "ab")
		f.TypedShortcut(&bellui.ShortcutPaste{Clipboard: clip})
		typeInto(f, "cd")
		assert.Equal(t, "abpastedcd", f.AccessibleText())

		f.Undo()
		assert.Equal(t, "abpasted", f.AccessibleText())
		f.Undo()
		assert.Equal(t, "ab", f.AccessibleText())
		f.Undo()
		assert.Empty(t, f.AccessibleText())
	})
}

func TestUndo_TypingAfterUndoStartsARun(t *testing.T) {
	forUndoFields(t, func(t *testing.T, f undoField, leaveAndReturn func()) {
		typeInto(f, "ab")
		leaveAndReturn()
		typeInto(f, "cd")
		f.Undo()
		typeInto(f, "ef")
		assert.Equal(t, "abef", f.AccessibleText())

		f.Undo()
		assert.Equal(t, "ab", f.AccessibleText())
		f.Redo()
		assert.Equal(t, "abef", f.AccessibleText())
		typeInto(f, "g")
		f.Undo()
		assert.Equal(t, "abef", f.AccessibleText(), "typing after a redo starts a run too")
	})
}

// A run of typed letters, and one of deleted letters, stays one step.
func TestUndo_OneRunIsOneStep(t *testing.T) {
	forUndoFields(t, func(t *testing.T, f undoField, _ func()) {
		typeInto(f, "three")
		f.Undo()
		assert.Empty(t, f.AccessibleText())
		f.Redo()
		assert.Equal(t, "three", f.AccessibleText())
	})
}
