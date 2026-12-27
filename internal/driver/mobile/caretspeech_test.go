//go:build !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/textedit"
	"github.com/belluikit/bellui/v2/internal/textinput"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/widget"
)

// move puts the selection at from and then, as an arrow key does, at to, and
// returns what a screen reader is told.
func move(e *widget.Entry, arrow textedit.Arrow, from, to [2]int) string {
	e.SetAccessibleSelection(from[0], from[1])
	before := textinput.Read(e)
	e.SetAccessibleSelection(to[0], to[1])
	return spokenCaretMove(before, textinput.Read(e), arrow, e)
}

func caret(i int) [2]int { return [2]int{i, i} }

// VoiceOver says nothing when an arrow key moves the caret on iOS, so bellui
// says what the caret went past (#1940).
func TestSpokenCaretMove_Across(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	e := widget.NewMultiLineEntry()
	e.SetText("héy you\n\tb")

	assert.Equal(t, "y", move(e, textedit.ArrowAcross, caret(3), caret(2)), "left")
	assert.Equal(t, "é", move(e, textedit.ArrowAcross, caret(1), caret(2)), "right")
	assert.Equal(t, "space", move(e, textedit.ArrowAcross, caret(3), caret(4)))
	assert.Equal(t, "new line", move(e, textedit.ArrowAcross, caret(8), caret(7)))
	assert.Equal(t, "tab", move(e, textedit.ArrowAcross, caret(8), caret(9)))
	assert.Equal(t, "you", move(e, textedit.ArrowAcross, caret(7), caret(4)), "Option+left")
	assert.Empty(t, move(e, textedit.ArrowAcross, caret(4), caret(4)), "nothing moved")
}

func TestSpokenCaretMove_Line(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	e := widget.NewMultiLineEntry()
	e.SetText("first one\n\nlast")
	e.Resize(geo.NewSize(400, 200))

	assert.Equal(t, "last", move(e, textedit.ArrowLine, caret(10), caret(12)), "the line it went to, whole")
	assert.Equal(t, "new line", move(e, textedit.ArrowLine, caret(2), caret(10)), "an empty line")
	assert.Equal(t, "first one", move(e, textedit.ArrowLine, caret(10), caret(0)))
}

func TestSpokenCaretMove_Selection(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	e := widget.NewEntry()
	e.SetText("hello you")

	assert.Equal(t, "h, selected", move(e, textedit.ArrowAcross, caret(0), [2]int{0, 1}))
	assert.Equal(t, "e, selected", move(e, textedit.ArrowAcross, [2]int{0, 1}, [2]int{0, 2}), "only what was added")
	assert.Equal(t, "l, selected", move(e, textedit.ArrowAcross, [2]int{3, 5}, [2]int{2, 5}), "added at the front")
	assert.Equal(t, "e, unselected", move(e, textedit.ArrowAcross, [2]int{0, 2}, [2]int{0, 1}))
	assert.Equal(t, "space, selected", move(e, textedit.ArrowAcross, caret(5), [2]int{5, 6}))
	assert.Equal(t, "hello, unselected", move(e, textedit.ArrowAcross, [2]int{0, 5}, caret(5)), "a plain arrow drops it")
}

// A password field never gives away what it holds.
func TestSpokenCaretMove_Password(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	e := widget.NewPasswordEntry()
	e.SetText("secret")

	assert.Equal(t, "•", move(e, textedit.ArrowAcross, caret(6), caret(5)))
	assert.Equal(t, "••••••, selected", move(e, textedit.ArrowAcross, caret(0), [2]int{0, 6}))
	for _, arrow := range []textedit.Arrow{textedit.ArrowAcross, textedit.ArrowLine} {
		assert.NotContains(t, move(e, arrow, caret(6), caret(0)), "s")
	}
}
