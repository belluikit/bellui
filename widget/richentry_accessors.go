package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// OnChanged is the handler [RichEntry.SetOnChanged] set, or nil.
//
// Since: 2.0
func (e *RichEntry) OnChanged() func() {
	own.Check()
	return e.onChanged
}

// SetOnChanged sets the one function to call after an edit that changes the
// content, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [RichEntry.AddChangedListener].
//
// Since: 2.0
func (e *RichEntry) SetOnChanged(changed func()) {
	own.Check()
	e.onChanged = changed
}

// AddChangedListener adds a function to call after an edit that changes the
// content, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (e *RichEntry) AddChangedListener(changed func()) (remove func()) {
	own.Check()
	return e.changedListeners.Add(changed)
}

// OnContentChanged is the handler [RichEntry.SetOnContentChanged] set, or nil.
//
// Since: 2.0
func (e *RichEntry) OnContentChanged() func([]RichTextSegment) {
	own.Check()
	return e.onContentChanged
}

// SetOnContentChanged sets the one function to call with the content after an edit
// that changes it, in place of the one it had. It is called after that of
// [RichEntry.SetOnChanged]. The list is a copy, and the segments in it are the
// editor's own: don't change them. It belongs to whoever makes the widget; other
// code uses [RichEntry.AddContentChangedListener].
//
// Since: 2.0
func (e *RichEntry) SetOnContentChanged(changed func([]RichTextSegment)) {
	own.Check()
	e.onContentChanged = changed
}

// AddContentChangedListener adds a function to call with the content after an edit
// that changes it, after the handler and the listeners added before. The function
// it returns removes it.
//
// Since: 2.0
func (e *RichEntry) AddContentChangedListener(changed func([]RichTextSegment)) (remove func()) {
	own.Check()
	return e.contentChangedListeners.Add(changed)
}

// fireChanged tells everyone who wants to know that the content changed. Each gets
// a list of their own.
func (e *RichEntry) fireChanged() {
	if e.onChanged != nil {
		e.onChanged()
	}
	e.changedListeners.Each(func(changed func()) { changed() })
	if e.onContentChanged != nil {
		e.onContentChanged(slices.Clone(e.doc.segments()))
	}
	e.contentChangedListeners.Each(func(changed func([]RichTextSegment)) {
		changed(slices.Clone(e.doc.segments()))
	})
}

// Wrapping is how a line wider than the editor is broken.
//
// Since: 2.0
func (e *RichEntry) Wrapping() bellui.TextWrap {
	own.Check()
	return e.wrapping
}

// SetWrapping sets how a line wider than the editor is broken. With
// [bellui.TextWrapOff], as it is at the start, each line stays on one row, and
// scrolling sideways is up to the app. The other values break it into several, and
// the caret and the selection follow.
//
// Since: 2.0
func (e *RichEntry) SetWrapping(wrapping bellui.TextWrap) {
	own.Check()
	if e.wrapping == wrapping {
		return
	}
	e.wrapping = wrapping
	e.stateChanged(tree.Layout)
}

// Style is the look of the editor's box.
//
// Since: 2.0
func (e *RichEntry) Style() EntryStyle {
	own.Check()
	return e.style
}

// SetStyle sets the look of the editor's box, as for an [Entry]:
// [EntryStyleFilled], as it is at the start, has a filled background, and
// [EntryStyleOutlined] an outline and no background.
//
// Since: 2.0
func (e *RichEntry) SetStyle(style EntryStyle) {
	own.Check()
	if e.style == style {
		return
	}
	e.style = style
	e.stateChanged(tree.Paint)
}

// TypingStyle is the style of text typed from now on. Its zero value is the style
// at the caret.
//
// Since: 2.0
func (e *RichEntry) TypingStyle() RichTextStyle {
	own.Check()
	return e.typingStyle
}

// SetTypingStyle sets the style of text typed from now on, whatever is around it.
// The zero value takes the style at the caret, so typing inside bold text stays
// bold. It changes no text that is there; [RichEntry.ApplyStyle] does.
//
// Since: 2.0
func (e *RichEntry) SetTypingStyle(style RichTextStyle) {
	own.Check()
	e.typingStyle = style
}

// ReadOnly is whether the content can't be edited.
//
// Since: 2.0
func (e *RichEntry) ReadOnly() bool {
	own.Check()
	return e.readOnly
}

// SetReadOnly sets whether the content can't be edited. The editor keeps its
// normal look, and can still be focused, selected and copied from. Every edit that
// can be undone is refused, so [RichEntry.ApplyStyle] on a selection, the
// InsertImage methods, [RichEntry.Undo] and [RichEntry.Redo] do nothing.
// [RichEntry.SetSegments] still replaces the content. Text an input method was
// composing is dropped.
//
// Since: 2.0
func (e *RichEntry) SetReadOnly(readOnly bool) {
	own.Check()
	if e.readOnly == readOnly {
		return
	}
	e.readOnly = readOnly
	if readOnly && e.composing {
		e.clearPreedit()
		e.stateChanged(tree.Layout)
		return
	}
	e.stateChanged(tree.Paint)
}
