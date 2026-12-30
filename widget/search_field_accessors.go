package widget

import (
	"github.com/belluikit/bellui/v2/internal/own"
)

// OnSearched is the handler [SearchField.SetOnSearched] set, or nil.
//
// Since: 2.0
func (sf *SearchField) OnSearched() func(string) {
	own.Check()
	return sf.onSearched
}

// SetOnSearched sets the one function to call with the text when the user presses Enter, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [SearchField.AddSearchedListener].
//
// Since: 2.0
func (sf *SearchField) SetOnSearched(handler func(string)) {
	own.Check()
	sf.onSearched = handler
}

// AddSearchedListener adds a function to call with the text when the user presses Enter, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (sf *SearchField) AddSearchedListener(listener func(string)) (remove func()) {
	own.Check()
	return sf.searchedListeners.Add(listener)
}

func (sf *SearchField) fireSearched(text string) {
	if sf.onSearched != nil {
		sf.onSearched(text)
	}
	sf.searchedListeners.Each(func(f func(string)) { f(text) })
}
