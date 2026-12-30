package cell

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2/internal/listen"
)

// Entry is the text field the text and date editors create: a widget.Entry
// that also reports losing keyboard focus, which is how the grid ends an edit
// when the user clicks outside it (belluikit/bellui#1522). An app's own
// EditorFactory can return one to get the same behaviour.
type Entry struct {
	widget.Entry

	focusLost listen.Callback[func()]
}

// NewEntry returns an empty single-line Entry, set up as widget.NewEntry sets
// one up.
func NewEntry() *Entry {
	e := &Entry{}
	e.SetWrapping(bellui.TextWrap(bellui.TextTruncateClip))
	e.ExtendBaseWidget(e)
	return e
}

// OnFocusLost returns the handler of SetOnFocusLost.
func (e *Entry) OnFocusLost() func() { return e.focusLost.Handler() }

// SetOnFocusLost sets the handler that is called after the entry loses the keyboard
// focus, and when its window does, with the entry still the canvas's focused object.
// The grid sets one that ends the edit, unless the entry has one already.
func (e *Entry) SetOnFocusLost(f func()) { e.focusLost.Set(f, f != nil) }

// AddFocusLostListener adds a function that is called after the handler of
// SetOnFocusLost, and returns what removes it.
func (e *Entry) AddFocusLostListener(f func()) (remove func()) { return e.focusLost.Add(f) }

// FocusLost ends the entry's focus, then runs OnFocusLost.
func (e *Entry) FocusLost() {
	e.Entry.FocusLost()
	e.focusLost.Fire(func(f func()) { f() })
}
