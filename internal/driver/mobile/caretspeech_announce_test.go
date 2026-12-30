//go:build accessibility && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/textedit"
	"github.com/belluikit/bellui/v2/internal/textinput"
	"github.com/belluikit/bellui/v2/widget"
)

// Only a move an arrow key made is announced (#1940): VoiceOver speaks its own
// moves, and a backspace selects the character it is about to delete.
func TestHandleTextEdit_AnnouncesArrowMoves(t *testing.T) {
	var said []string
	remove := accessibility.AddAnnouncementListener(func(text string, assertive bool) {
		assert.True(t, assertive, "the next key has to cut the last one short")
		said = append(said, text)
	})
	defer remove()

	d := &driver{textInput: textinput.NewSession(keyboardStateBackend{})}
	entry := widget.NewEntry()
	entry.SetText("abc")
	entry.SetReadOnly(true)
	d.textInput.Bind(entry)

	d.handleTextEdit(nil, textedit.Event{Start: 3, End: 3, Selection: true})
	assert.Empty(t, said)

	d.handleTextEdit(nil, textedit.Event{Start: 2, End: 2, Selection: true, Arrow: textedit.ArrowAcross})
	d.handleTextEdit(nil, textedit.Event{Start: 1, End: 1, Selection: true, Arrow: textedit.ArrowAcross})
	assert.Equal(t, []string{"c", "b"}, said)
	assert.Equal(t, 1, entry.AccessibleCaret())
}
