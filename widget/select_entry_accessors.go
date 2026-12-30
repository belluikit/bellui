package widget

import (
	"github.com/belluikit/bellui/v2/internal/own"
)

// OnOptionSelected is the handler [SelectEntry.SetOnOptionSelected] set, or nil.
//
// Since: 2.0
func (e *SelectEntry) OnOptionSelected() func(string) {
	own.Check()
	return e.onOptionSelected
}

// SetOnOptionSelected sets the one function to call with the option when the user picks one
// from the menu, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [SelectEntry.AddOptionSelectedListener]. The text is set and reported
// before. Typing never calls it, even when the text is an option.
//
// Since: 2.0
func (e *SelectEntry) SetOnOptionSelected(handler func(string)) {
	own.Check()
	e.onOptionSelected = handler
}

// AddOptionSelectedListener adds a function to call with the option when the user picks one
// from the menu, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *SelectEntry) AddOptionSelectedListener(listener func(string)) (remove func()) {
	own.Check()
	return e.optionSelectedListeners.Add(listener)
}

func (e *SelectEntry) fireOptionSelected(option string) {
	if e.onOptionSelected != nil {
		e.onOptionSelected(option)
	}
	e.optionSelectedListeners.Each(func(f func(string)) { f(option) })
}
