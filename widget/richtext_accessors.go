package widget

import (
	"maps"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
)

// Segments is the content, in order. The list is a copy, and the segments in it
// are the text's own: after changing the fields of one, call Refresh. That misses
// a change that keeps the length of a text, so it is better to give
// [RichText.SetSegments] a new segment in its place.
//
// Since: 2.0
func (t *RichText) Segments() []RichTextSegment {
	own.Check()
	return slices.Clone(t.segments)
}

// SetSegments sets the content. It keeps a copy of the list, and does nothing for
// a list of the segments the text has already.
//
// Since: 2.0
func (t *RichText) SetSegments(segments []RichTextSegment) {
	own.Check()
	if slices.Equal(t.segments, segments) {
		return
	}
	t.segments = slices.Clone(segments)
	t.rowBoundsVersion++ // String is asked before the next refresh too
	t.stateChanged(tree.Layout)
}

// Wrapping is how a line wider than the widget is broken.
//
// Since: 2.0
func (t *RichText) Wrapping() bellui.TextWrap {
	own.Check()
	return t.wrapping
}

// SetWrapping sets how a line wider than the widget is broken.
//
// Since: 2.0
func (t *RichText) SetWrapping(wrapping bellui.TextWrap) {
	own.Check()
	if t.wrapping == wrapping {
		return
	}
	t.wrapping = wrapping
	t.stateChanged(tree.Layout)
}

// Truncation is how text that doesn't fit is cut off.
//
// Since: 2.0
func (t *RichText) Truncation() bellui.TextTruncation {
	own.Check()
	return t.truncation
}

// SetTruncation sets how text that doesn't fit is cut off.
//
// Since: 2.0
func (t *RichText) SetTruncation(truncation bellui.TextTruncation) {
	own.Check()
	if t.truncation == truncation {
		return
	}
	t.truncation = truncation
	t.stateChanged(tree.Layout)
}

// Scroll is the directions the text scrolls in by itself.
//
// Since: 2.0
func (t *RichText) Scroll() bellui.ScrollDirection {
	own.Check()
	return t.scroll
}

// SetScroll sets the directions the text scrolls in by itself. With
// [bellui.ScrollNone], as NewRichText makes it, the text is as large as its
// content.
//
// Since: 2.0
func (t *RichText) SetScroll(scroll bellui.ScrollDirection) {
	own.Check()
	if t.scroll == scroll {
		return
	}
	t.scroll = scroll
	t.stateChanged(tree.Layout)
}

// Virtualize is whether only the rows in view are made while the text scrolls.
//
// Since: 2.0
func (t *RichText) Virtualize() bool {
	own.Check()
	return t.virtualize
}

// SetVirtualize sets whether only the rows in view are made, so that a document
// of thousands of rows scrolls without laying out all of them first. It does
// nothing with [bellui.ScrollNone] or a truncation.
//
// It is off at the start, as it is worth it for large documents only: how far the
// text scrolls is estimated from the rows made so far, and changes while it is
// scrolled.
//
// Since: 2.0
func (t *RichText) SetVirtualize(virtualize bool) {
	own.Check()
	if t.virtualize == virtualize {
		return
	}
	t.virtualize = virtualize
	t.stateChanged(tree.Layout)
}

// AllowRemoteContent is whether images are loaded from the network and from files.
//
// Since: 2.0
func (t *RichText) AllowRemoteContent() bool {
	own.Check()
	return t.allowRemoteContent
}

// SetAllowRemoteContent sets whether an image segment whose source is an http,
// https or file URI is loaded. It is off at the start, and such an image shows a
// placeholder, so that HTML or Markdown from someone else can't make the app send
// requests or read files. Turn it on only for content you trust.
//
// Since: 2.0
func (t *RichText) SetAllowRemoteContent(allow bool) {
	own.Check()
	if t.allowRemoteContent == allow {
		return
	}
	t.allowRemoteContent = allow
	t.stateChanged(tree.Layout)
}

// RowHighlighter is the function [RichText.SetRowHighlighter] set, or nil.
//
// Since: 2.0
func (t *RichText) RowHighlighter() func(row int) []StyleRun {
	own.Check()
	return t.rowHighlighter
}

// SetRowHighlighter sets a function that returns the styled runs of a row, as for
// syntax highlighting. The segments stay as they are. The rows are asked for
// again after each call, because functions can't be compared; call Refresh when
// the same function has new answers.
//
// Since: 2.0
func (t *RichText) SetRowHighlighter(highlighter func(row int) []StyleRun) {
	own.Check()
	if t.rowHighlighter == nil && highlighter == nil {
		return
	}
	t.rowHighlighter = highlighter
	t.stateChanged(tree.Layout)
}

// ShowLineNumbers is whether a gutter with line numbers is shown.
//
// Since: 2.0
func (t *RichText) ShowLineNumbers() bool {
	own.Check()
	return t.showLineNumbers
}

// SetShowLineNumbers shows line numbers in a gutter before the text. The gutter is
// there only with a row highlighter ([RichText.SetRowHighlighter]).
//
// Since: 2.0
func (t *RichText) SetShowLineNumbers(show bool) {
	own.Check()
	if t.showLineNumbers == show {
		return
	}
	t.showLineNumbers = show
	t.stateChanged(tree.Layout)
}

// GutterWidth is the width of the line-number gutter, or 0 without one. It follows
// from the content and is known once the text is laid out.
//
// Since: 2.0
func (t *RichText) GutterWidth() float32 {
	own.Check()
	t.Size() // lays out a change not drawn yet
	return t.gutterWidth
}

// BreakpointLines is a copy of the set of lines, counted from 1, that have a
// breakpoint marker in the gutter.
//
// Since: 2.0
func (t *RichText) BreakpointLines() map[int]bool {
	own.Check()
	return maps.Clone(t.breakpointLines)
}

// SetBreakpointLines sets the lines, counted from 1, that have a breakpoint marker
// (a red dot) in the gutter. It keeps a copy.
//
// Since: 2.0
func (t *RichText) SetBreakpointLines(lines map[int]bool) {
	own.Check()
	if maps.Equal(t.breakpointLines, lines) {
		return
	}
	t.breakpointLines = maps.Clone(lines)
	t.stateChanged(tree.Paint)
}

// HighlightedRow is the line, counted from 1, that has a background of its own, or
// 0 for none.
//
// Since: 2.0
func (t *RichText) HighlightedRow() int {
	own.Check()
	return t.highlightedRow
}

// SetHighlightedRow gives a line, counted from 1, a background of its own, such as
// the one a debugger has stopped at. 0 takes it away.
//
// Since: 2.0
func (t *RichText) SetHighlightedRow(row int) {
	own.Check()
	if t.highlightedRow == row {
		return
	}
	t.highlightedRow = row
	t.stateChanged(tree.Paint)
}

// Selectable is whether the user can select the text.
//
// Since: 2.0
func (t *RichText) Selectable() bool {
	own.Check()
	return t.selectable
}

// SetSelectable sets whether the user can select the text. It is off at the start.
// The window's SelectableMode can still forbid it.
//
// Since: 2.0
func (t *RichText) SetSelectable(selectable bool) {
	own.Check()
	if t.selectable == selectable {
		return
	}
	t.selectable = selectable
	t.stateChanged(tree.Paint)
}

// syncScroll makes or drops what the text scrolls in, to match its direction, and
// turns windowing on and off with it. An Entry scrolls the text itself and sets
// windowed, which this leaves alone.
func (t *RichText) syncScroll() {
	scrolls := t.scroll != widget.ScrollNone
	if scrolls && t.scr == nil {
		t.scr = widget.NewScroll(bellui.NewContainer(richTextScrollLayout{t},
			t.prop, &bellui.Container{},
		))
		t.scr.SetOnScrolled(func(geo.Position) { t.updateVirtualViewport() })
		t.rowBoundsVersion++
	} else if !scrolls && t.scr != nil {
		t.scr = nil
		t.rowBoundsVersion++
	}

	// Opted in: the text drives its own window of rows from the scroll offset
	// (pre-rebrand tracker #158). Without, the scroller shows all of them (#169).
	if on := scrolls && t.virtualize; on != t.windowedByScroll {
		t.windowed, t.windowedByScroll = on, on
		t.rowBoundsVersion++
	}
}
