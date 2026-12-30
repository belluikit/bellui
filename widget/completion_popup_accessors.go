package widget

import (
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// OnSelected is the handler [CompletionPopup.SetOnSelected] set, or nil.
//
// Since: 2.0
func (p *CompletionPopup) OnSelected() func(index int, item CompletionItem) {
	own.Check()
	return p.onSelected
}

// SetOnSelected sets the one function to call when the user accepts an item, with Enter,
// Tab or a tap, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [CompletionPopup.AddSelectedListener].
//
// Since: 2.0
func (p *CompletionPopup) SetOnSelected(handler func(index int, item CompletionItem)) {
	own.Check()
	p.onSelected = handler
}

// AddSelectedListener adds a function to call when the user accepts an item, with Enter,
// Tab or a tap, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (p *CompletionPopup) AddSelectedListener(listener func(index int, item CompletionItem)) (remove func()) {
	own.Check()
	return p.selectedListeners.Add(listener)
}

func (p *CompletionPopup) fireSelected(index int, item CompletionItem) {
	if p.onSelected != nil {
		p.onSelected(index, item)
	}
	p.selectedListeners.Each(func(f func(index int, item CompletionItem)) { f(index, item) })
}

// OnMoved is the handler [CompletionPopup.SetOnMoved] set, or nil.
//
// Since: 2.0
func (p *CompletionPopup) OnMoved() func(geo.Rectangle) {
	own.Check()
	return p.onMoved
}

// SetOnMoved sets the one function to call with the place of the pop-up on the canvas
// when it is shown, moved or resized, and with the zero rectangle when it is hidden, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [CompletionPopup.AddMovedListener]. It is
// for something that stands beside the pop-up.
//
// Since: 2.0
func (p *CompletionPopup) SetOnMoved(handler func(geo.Rectangle)) {
	own.Check()
	p.onMoved = handler
}

// AddMovedListener adds a function to call with the place of the pop-up on the canvas
// when it is shown, moved or resized, and with the zero rectangle when it is hidden, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (p *CompletionPopup) AddMovedListener(listener func(geo.Rectangle)) (remove func()) {
	own.Check()
	return p.movedListeners.Add(listener)
}

func (p *CompletionPopup) fireMoved(area geo.Rectangle) {
	if p.onMoved != nil {
		p.onMoved(area)
	}
	p.movedListeners.Each(func(f func(geo.Rectangle)) { f(area) })
}

// MaxVisibleRows is how many rows show at once, at most.
//
// Since: 2.0
func (p *CompletionPopup) MaxVisibleRows() int {
	own.Check()
	return p.maxVisibleRows
}

// SetMaxVisibleRows sets how many rows show at once, at most. A longer list scrolls.
// 0, as it is at the start, is 8 rows.
//
// Since: 2.0
func (p *CompletionPopup) SetMaxVisibleRows(rows int) {
	own.Check()
	if p.maxVisibleRows == rows {
		return
	}
	p.maxVisibleRows = rows
	p.scrollSelectionIntoView()
	p.contentChanged()
}

// KeepHostFocus is whether the pop-up leaves the focus where it is.
//
// Since: 2.0
func (p *CompletionPopup) KeepHostFocus() bool {
	own.Check()
	return p.keepHostFocus
}

// SetKeepHostFocus sets whether the pop-up leaves the focus where it is, the next time
// it is shown. The widget with the focus then goes on getting the keys, and offers them
// to [CompletionPopup.HandleKey]. A click outside the pop-up hides it and reaches what is
// there, on a desktop. It is for an editor that has its own cursor and shortcuts.
//
// Since: 2.0
func (p *CompletionPopup) SetKeepHostFocus(keep bool) {
	own.Check()
	if p.keepHostFocus == keep {
		return
	}
	p.keepHostFocus = keep
}
