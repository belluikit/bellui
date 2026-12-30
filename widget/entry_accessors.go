package widget

import (
	"maps"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Text is the text of the entry, without what an input method is composing.
//
// With [Entry.SetDeferTextSync] it is the text as it shows, also before the change
// is reported. It is put together then, once after each edit, which takes a while
// for a very long text.
//
// Since: 2.0
func (e *Entry) Text() string {
	own.Check()
	if !e.textView.deferredDirty {
		return e.text
	}
	buf := e.textView.buf
	if e.preeditApplied > 0 {
		return buf.Substring(0, e.preeditAnchor) + buf.Substring(e.preeditAnchor+e.preeditApplied, buf.Len())
	}
	return buf.String()
}

// SetText sets the text, and reports it to the handler and the listeners when it is
// another one. It clears the selection and the undo history, also for the text the
// entry has.
//
// Call it on the main goroutine, or inside bellui.Do.
func (e *Entry) SetText(text string) {
	own.Check()
	e.setText(text, false, false)
}

// SetTextSilently sets the text as [Entry.SetText] does, and calls none of the
// entry's handlers and listeners. A value the entry is bound to stays as it is.
//
// Since: 2.0
func (e *Entry) SetTextSilently(text string) {
	own.Check()
	e.setText(text, true, true)
}

// setText sets the text. keepData leaves the bound data alone, and silent calls
// nobody.
func (e *Entry) setText(text string, keepData, silent bool) {
	// The offsets of a selection mean nothing in another text: one that stayed
	// made the next edit replace a phantom range (pre-rebrand tracker #154).
	cleared := e.clearSelection()
	if text == e.text && !e.textView.deferredDirty && !e.composing {
		e.undoStack.Clear()
		was := e.validationError
		e.validate()
		if cleared || e.validationError != was {
			e.stateChanged(tree.Paint)
		}
	} else {
		if e.preeditApplied == 0 {
			e.textView.lazyMaterialize() // else the edits not synced yet stay in the buffer
		}
		e.restartHighlight()
		e.updateText(text, keepData)
		e.updateCursorAndSelection()
		e.undoStack.Clear()
		if !e.unreported {
			e.validate()
		}
		e.reportText(silent)
		e.showCursor = true
		e.stateChanged(tree.Layout)
	}
	if silent {
		e.reportedRow, e.reportedColumn = e.cursorRow, e.cursorColumn
		return
	}
	if cleared {
		e.sel.notifySelectChanged()
	}
	e.cursorMoved()
}

// restartHighlight drops the colours of the text, to be found anew.
func (e *Entry) restartHighlight() {
	e.hlCache = nil
	e.hlComputedThrough = 0
}

// SyncText returns the current text, and reports the edits that
// [Entry.SetDeferTextSync] held back: if the text changed since the last sync
// point, the validator, the handler, the listeners and any bound value learn of it
// now. Without that mode it only returns the text.
//
// Call it on the main goroutine, or inside bellui.Do.
//
// Since: 1.0
func (e *Entry) SyncText() string {
	own.Check()
	return e.syncDeferredTextNotify()
}

// reportText ends every change of the text: it checks the text, and tells everyone
// who wants to know. It does nothing when the text is as last reported. The value
// bound to it comes first, then the handler.
func (e *Entry) reportText(silent bool) {
	if !e.unreported {
		return
	}
	e.unreported = false
	e.validate()
	if e.textHook != nil {
		e.textHook(silent)
	}
	if silent {
		return
	}
	e.bound.Each(func(changed func(string)) { changed(e.text) })
	if e.onChanged != nil {
		e.onChanged(e.text)
	}
	e.changedListeners.Each(func(changed func(string)) { changed(e.text) })
}

// OnChanged is the handler [Entry.SetOnChanged] set, or nil.
//
// Since: 2.0
func (e *Entry) OnChanged() func(string) {
	own.Check()
	return e.onChanged
}

// SetOnChanged sets the one function to call with the text after it changed, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddChangedListener].
//
// Since: 2.0
func (e *Entry) SetOnChanged(handler func(string)) {
	own.Check()
	e.onChanged = handler
}

// AddChangedListener adds a function to call with the text after it changed, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddChangedListener(listener func(string)) (remove func()) {
	own.Check()
	return e.changedListeners.Add(listener)
}

// OnSubmitted is the handler [Entry.SetOnSubmitted] set, or nil.
//
// Since: 2.0
func (e *Entry) OnSubmitted() func(string) {
	own.Check()
	return e.onSubmitted
}

// SetOnSubmitted sets the one function to call with the text when the user presses Enter, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddSubmittedListener]. In an entry
// of several lines that takes a handler and Shift+Enter, as Enter alone starts a new
// line; without a handler Shift+Enter does so too.
//
// Since: 2.0
func (e *Entry) SetOnSubmitted(handler func(string)) {
	own.Check()
	e.onSubmitted = handler
}

// AddSubmittedListener adds a function to call with the text when the user presses Enter, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddSubmittedListener(listener func(string)) (remove func()) {
	own.Check()
	return e.submittedListeners.Add(listener)
}

func (e *Entry) fireSubmitted(text string) {
	if e.onSubmitted != nil {
		e.onSubmitted(text)
	}
	e.submittedListeners.Each(func(f func(string)) { f(text) })
}

// OnEscape is the handler [Entry.SetOnEscape] set, or nil.
//
// Since: 2.0
func (e *Entry) OnEscape() func() {
	own.Check()
	return e.onEscape
}

// SetOnEscape sets the one function to call when the user presses Escape, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddEscapeListener]. With a
// handler, Escape no longer closes the pop-up or dialog the entry is in; a listener
// doesn't change that. While an input method is composing, Escape drops that text
// and is not reported.
//
// Since: 2.0
func (e *Entry) SetOnEscape(handler func()) {
	own.Check()
	e.onEscape = handler
}

// AddEscapeListener adds a function to call when the user presses Escape, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddEscapeListener(listener func()) (remove func()) {
	own.Check()
	return e.escapeListeners.Add(listener)
}

func (e *Entry) fireEscape() {
	if e.onEscape != nil {
		e.onEscape()
	}
	e.escapeListeners.Each(func(f func()) { f() })
}

// OnCursorChanged is the handler [Entry.SetOnCursorChanged] set, or nil.
//
// Since: 2.0
func (e *Entry) OnCursorChanged() func() {
	own.Check()
	return e.onCursorChanged
}

// SetOnCursorChanged sets the one function to call after the cursor moved to another row
// or column, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddCursorChangedListener].
//
// Since: 2.0
func (e *Entry) SetOnCursorChanged(handler func()) {
	own.Check()
	e.onCursorChanged = handler
}

// AddCursorChangedListener adds a function to call after the cursor moved to another row
// or column, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddCursorChangedListener(listener func()) (remove func()) {
	own.Check()
	return e.cursorChangedListeners.Add(listener)
}

// cursorMoved tells everyone who wants to know, if the cursor is somewhere else than
// at the last call.
func (e *Entry) cursorMoved() {
	if e.cursorRow == e.reportedRow && e.cursorColumn == e.reportedColumn {
		return
	}
	e.reportedRow, e.reportedColumn = e.cursorRow, e.cursorColumn
	if e.onCursorChanged != nil {
		e.onCursorChanged()
	}
	e.cursorChangedListeners.Each(func(f func()) { f() })
}

// OnSelectChanged is the handler [Entry.SetOnSelectChanged] set, or nil.
//
// Since: 2.0
func (e *Entry) OnSelectChanged() func(string) {
	own.Check()
	return e.onSelectChanged
}

// SetOnSelectChanged sets the one function to call with the selected text when the
// selection changes, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddSelectChangedListener].
//
// Since: 2.0
func (e *Entry) SetOnSelectChanged(handler func(string)) {
	own.Check()
	e.onSelectChanged = handler
	e.syncSelectHook()
}

// AddSelectChangedListener adds a function to call with the selected text when the
// selection changes, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddSelectChangedListener(listener func(string)) (remove func()) {
	own.Check()
	remove = e.selectChangedListeners.Add(listener)
	e.syncSelectHook()
	return remove
}

func (e *Entry) fireSelectChanged(text string) {
	if e.onSelectChanged != nil {
		e.onSelectChanged(text)
	}
	e.selectChangedListeners.Each(func(f func(string)) { f(text) })
}

// syncSelectHook connects the selection to who wants to know of it. For nobody it
// needn't put the selected text together.
func (e *Entry) syncSelectHook() {
	if e.sel == nil {
		return
	}
	e.sel.onSelectChanged = nil
	if e.onSelectChanged != nil || !e.selectChangedListeners.Empty() {
		e.sel.onSelectChanged = e.fireSelectChanged
	}
}

// OnScrolled is the handler [Entry.SetOnScrolled] set, or nil.
//
// Since: 2.0
func (e *Entry) OnScrolled() func(geo.Position) {
	own.Check()
	return e.onScrolled
}

// SetOnScrolled sets the one function to call with the offset in pixels after the text
// scrolled, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddScrolledListener].
//
// Since: 2.0
func (e *Entry) SetOnScrolled(handler func(geo.Position)) {
	own.Check()
	e.onScrolled = handler
}

// AddScrolledListener adds a function to call with the offset in pixels after the text
// scrolled, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddScrolledListener(listener func(geo.Position)) (remove func()) {
	own.Check()
	return e.scrolledListeners.Add(listener)
}

func (e *Entry) fireScrolled(offset geo.Position) {
	if e.onScrolled != nil {
		e.onScrolled(offset)
	}
	e.scrolledListeners.Each(func(f func(geo.Position)) { f(offset) })
}

// OnGutterTap is the handler [Entry.SetOnGutterTap] set, or nil.
//
// Since: 2.0
func (e *Entry) OnGutterTap() func(line int) {
	own.Check()
	return e.onGutterTap
}

// SetOnGutterTap sets the one function to call with the line number, from 1, when the user
// clicks in the line number gutter, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddGutterTapListener].
//
// Since: 2.0
func (e *Entry) SetOnGutterTap(handler func(line int)) {
	own.Check()
	e.onGutterTap = handler
}

// AddGutterTapListener adds a function to call with the line number, from 1, when the user
// clicks in the line number gutter, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddGutterTapListener(listener func(line int)) (remove func()) {
	own.Check()
	return e.gutterTapListeners.Add(listener)
}

func (e *Entry) fireGutterTap(line int) {
	if e.onGutterTap != nil {
		e.onGutterTap(line)
	}
	e.gutterTapListeners.Each(func(f func(line int)) { f(line) })
}

// hearsGutterTap reports whether a click in the gutter is for somebody. Otherwise it
// places the cursor.
func (e *Entry) hearsGutterTap() bool {
	return e.onGutterTap != nil || !e.gutterTapListeners.Empty()
}

// OnCompletionSelected is the handler [Entry.SetOnCompletionSelected] set, or nil.
//
// Since: 2.0
func (e *Entry) OnCompletionSelected() func(CompletionItem) {
	own.Check()
	return e.onCompletionSelected
}

// SetOnCompletionSelected sets the one function to call when the user accepts an item of
// [Entry.ShowCompletion], in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [Entry.AddCompletionSelectedListener].
//
// Since: 2.0
func (e *Entry) SetOnCompletionSelected(handler func(CompletionItem)) {
	own.Check()
	e.onCompletionSelected = handler
}

// AddCompletionSelectedListener adds a function to call when the user accepts an item of
// [Entry.ShowCompletion], after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *Entry) AddCompletionSelectedListener(listener func(CompletionItem)) (remove func()) {
	own.Check()
	return e.completionSelectedListeners.Add(listener)
}

func (e *Entry) fireCompletionSelected(item CompletionItem) {
	if e.onCompletionSelected != nil {
		e.onCompletionSelected(item)
	}
	e.completionSelectedListeners.Each(func(f func(CompletionItem)) { f(item) })
}

// PlaceHolder is the text shown while the entry is empty.
//
// Since: 2.0
func (e *Entry) PlaceHolder() string {
	own.Check()
	return e.placeHolder
}

// SetPlaceHolder sets the text shown while the entry is empty.
//
// Call it on the main goroutine, or inside bellui.Do.
//
// Since: 2.0
func (e *Entry) SetPlaceHolder(text string) {
	own.Check()
	if e.placeHolder == text {
		return
	}
	e.placeHolder = text
	e.stateChanged(tree.Layout)
}

// TextStyle is the style of the text and the placeholder.
//
// Since: 2.0
func (e *Entry) TextStyle() bellui.TextStyle {
	own.Check()
	return e.textStyle
}

// SetTextStyle sets the style of the text and the placeholder.
//
// Since: 2.0
func (e *Entry) SetTextStyle(style bellui.TextStyle) {
	own.Check()
	if e.textStyle == style {
		return
	}
	e.textStyle = style
	e.stateChanged(tree.Layout)
}

// Alignment is where the text sits in the entry.
//
// Since: 2.0
func (e *Entry) Alignment() bellui.TextAlign {
	own.Check()
	return e.alignment
}

// SetAlignment sets where the text sits in the entry. It starts as
// [bellui.TextAlignLeading].
//
// Since: 2.0
func (e *Entry) SetAlignment(alignment bellui.TextAlign) {
	own.Check()
	if e.alignment == alignment {
		return
	}
	e.alignment = alignment
	e.stateChanged(tree.Layout)
}

// Style is the look of the entry's box.
//
// Since: 2.0
func (e *Entry) Style() EntryStyle {
	own.Check()
	return e.style
}

// SetStyle sets the look of the entry's box: [EntryStyleFilled], as it is at the
// start, or [EntryStyleOutlined].
//
// Since: 2.0
func (e *Entry) SetStyle(style EntryStyle) {
	own.Check()
	if e.style == style {
		return
	}
	e.style = style
	e.stateChanged(tree.Paint)
}

// Icon is the icon [Entry.SetIcon] set, or nil. A [SearchField] without one shows a
// magnifier.
//
// Since: 2.0
func (e *Entry) Icon() bellui.Resource {
	own.Check()
	return e.icon
}

// SetIcon sets the icon at the start of the entry, such as one for its purpose. It
// can't be clicked. With nil there is none, or the one the widget has by itself.
//
// Call it on the main goroutine, or inside bellui.Do.
//
// Since: 1.0
func (e *Entry) SetIcon(icon bellui.Resource) {
	own.Check()
	if sameResource(e.icon, icon) {
		return
	}
	e.icon = icon
	e.stateChanged(tree.Layout)
}

// shownIcon is the icon the entry shows: the app's, or that of the widget.
func (e *Entry) shownIcon() bellui.Resource {
	if e.icon == nil && e.defaultIcon != nil {
		return e.defaultIcon()
	}
	return e.icon
}

// Password is whether the text is masked. The button of a password entry changes it.
//
// Since: 2.0
func (e *Entry) Password() bool {
	own.Check()
	return e.password
}

// SetPassword sets whether the text is masked. An entry that masks it gets a button
// that shows the text, unless [Entry.SetActionItem] set another. The button stays when
// the app shows the text, for the user to mask it again.
//
// Since: 2.0
func (e *Entry) SetPassword(password bool) {
	own.Check()
	if e.password == password {
		return
	}
	if e.revealed() {
		e.hidePassword()
	}
	e.password = password
	e.stateChanged(tree.Layout)
}

// revealed reports whether the button shows the password now.
func (e *Entry) revealed() bool {
	eye, ok := e.actionItem.(*passwordRevealer)
	return ok && eye.shown
}

// MultiLine is whether the entry takes several lines of text.
//
// Since: 2.0
func (e *Entry) MultiLine() bool {
	own.Check()
	return e.multiLine
}

// SetMultiLine sets whether the entry takes several lines of text. The text stays
// as it is, also when it has several lines and the entry takes one.
//
// Since: 2.0
func (e *Entry) SetMultiLine(multiLine bool) {
	own.Check()
	if e.multiLine == multiLine {
		return
	}
	e.multiLine = multiLine
	e.stateChanged(tree.Layout)
}

// SetMinRowsVisible forces a multi-line entry to show `count` number of rows without scrolling.
// This is not a validation or requirement, it just impacts the minimum visible size.
// Use this carefully as Bellui apps can run on small screens so you may wish to add a scroll container if
// this number is high. Default is 3.
//
// Call it on the main goroutine, or inside bellui.Do.
//
// Since: 1.0
func (e *Entry) SetMinRowsVisible(count int) {
	own.Check()
	if e.multiLineRows == count {
		return
	}
	e.multiLineRows = count
	e.stateChanged(tree.Layout)
}

// Wrapping is how a line wider than the entry is broken.
//
// Since: 2.0
func (e *Entry) Wrapping() bellui.TextWrap {
	own.Check()
	return e.wrapping
}

// SetWrapping sets how a line wider than the entry is broken. An entry of one line
// doesn't break it: there [bellui.TextWrapWord] and [bellui.TextWrapBreak] wait until
// it takes several.
//
// Since: 2.0
func (e *Entry) SetWrapping(wrapping bellui.TextWrap) {
	own.Check()
	if e.wrapping == wrapping {
		return
	}
	e.wrapping = wrapping
	e.stateChanged(tree.Layout)
}

// Scroll is how the entry scrolls text it doesn't wrap.
//
// Since: 2.0
func (e *Entry) Scroll() bellui.ScrollDirection {
	own.Check()
	return e.scroll
}

// SetScroll sets how the entry scrolls its text with [bellui.TextWrapOff]. With
// [bellui.ScrollNone] it doesn't, and is as large as its text.
//
// Since: 2.0
func (e *Entry) SetScroll(direction bellui.ScrollDirection) {
	own.Check()
	if e.scroll == direction {
		return
	}
	e.scroll = direction
	e.stateChanged(tree.Layout)
}

// ReadOnly is whether the user can't edit the text.
//
// Since: 2.0
func (e *Entry) ReadOnly() bool {
	own.Check()
	return e.readOnly
}

// SetReadOnly sets whether the user can't edit the text. The entry keeps its normal
// look, unlike a disabled one, and can still be focused, selected and copied from.
// It stops the edits of a widget built on Entry too, such as those of a clear button,
// a drop-down or a picker. [Entry.SetText] still sets the text. Text an input method
// was composing is dropped.
//
// Since: 2.0
func (e *Entry) SetReadOnly(readOnly bool) {
	own.Check()
	if e.readOnly == readOnly {
		return
	}
	e.readOnly = readOnly
	if readOnly {
		e.hideNativeEditMenu() // it offers to cut and paste
		if e.composing {
			e.cancelComposition()
			e.reportText(false) // the selection the composition replaced
			e.stateChanged(tree.Layout)
			e.cursorMoved()
			return
		}
	}
	e.stateChanged(tree.Paint)
}

// DeferTextSync is whether edits are reported at sync points only.
//
// Since: 2.0
func (e *Entry) DeferTextSync() bool {
	own.Check()
	return e.deferTextSync
}

// SetDeferTextSync sets whether edits are reported at sync points only, which is for
// very long texts. Without it, each keystroke puts the whole text together for the
// handler, the validator and any bound value: one copy of the document per edit, the
// largest part of a keystroke's cost once it has tens of megabytes.
//
// With it, they learn of the edits once, with the full text, at [Entry.SyncText], when
// the entry loses the focus, and before a submission is reported. What the entry
// shows is always current, and so is [Entry.Text]. It works for text of several lines
// with nothing folded; other edits are reported at once. Switching it off is a sync
// point too.
//
// Since: 2.0
func (e *Entry) SetDeferTextSync(deferred bool) {
	own.Check()
	if e.deferTextSync == deferred {
		return
	}
	e.deferTextSync = deferred
	e.textView.deferText = deferred
	if !deferred {
		e.syncDeferredTextNotify()
	}
}

// Validator is the function [Entry.SetValidator] set, or nil.
//
// Since: 2.0
func (e *Entry) Validator() bellui.StringValidator {
	own.Check()
	return e.validator
}

// SetValidator sets the function that says what is wrong with a text, or nil when it
// is right. The check of a data binding, and that of a widget built on Entry such as
// [NumericEntry], come before it and stay.
//
// It runs when the text changes and when the entry is first drawn, and here if the
// entry is drawn already.
//
// Since: 2.0
func (e *Entry) SetValidator(validator bellui.StringValidator) {
	own.Check()
	e.validator = validator
	e.checkAgain()
	e.stateChanged(tree.Layout)
}

// checkAgain checks the text after a rule changed. An entry nobody has drawn or
// checked waits for its first drawing, when all the app sets up is there.
func (e *Entry) checkAgain() {
	drawn := false
	if e.impl != nil {
		_, drawn = cache.CachedRenderer(e.impl)
	}
	switch {
	case !e.hasValidator():
		e.setValidationError(nil)
	case drawn || e.validationError != nil:
		e.validate()
	}
}

// AlwaysShowValidationError is whether an error shows before the user edits.
//
// Since: 2.0
func (e *Entry) AlwaysShowValidationError() bool {
	own.Check()
	return e.alwaysShowValidationError
}

// SetAlwaysShowValidationError sets whether what is wrong with the text shows before
// the user edits it, and whether an error of [Entry.SetValidationError] shows without
// a validator.
//
// Since: 2.0
func (e *Entry) SetAlwaysShowValidationError(always bool) {
	own.Check()
	if e.alwaysShowValidationError == always {
		return
	}
	e.alwaysShowValidationError = always
	e.stateChanged(tree.Layout)
}

// ValidateWithBorder is whether an error shows as a red border and not as an icon.
//
// Since: 2.0
func (e *Entry) ValidateWithBorder() bool {
	own.Check()
	return e.validateWithBorder
}

// SetValidateWithBorder sets whether an error shows as a thicker, red border. Then there
// is no icon, and no room is kept for one.
//
// Since: 2.0
func (e *Entry) SetValidateWithBorder(border bool) {
	own.Check()
	if e.validateWithBorder == border {
		return
	}
	e.validateWithBorder = border
	e.stateChanged(tree.Layout)
}

// CursorRow is the row the cursor is in, from 0. Wrapped text has more rows than
// lines.
//
// Since: 2.0
func (e *Entry) CursorRow() int {
	own.Check()
	return e.cursorRow
}

// SetCursorRow moves the cursor to a row, at the column it has if the row is that
// long. [Entry.SetCursorRowColumn] says the rest.
//
// Since: 2.0
func (e *Entry) SetCursorRow(row int) {
	e.SetCursorRowColumn(row, e.cursorColumn)
}

// CursorColumn is how many characters are before the cursor in its row.
//
// Since: 2.0
func (e *Entry) CursorColumn() int {
	own.Check()
	return e.cursorColumn
}

// SetCursorColumn moves the cursor within its row. [Entry.SetCursorRowColumn] says
// the rest.
//
// Since: 2.0
func (e *Entry) SetCursorColumn(column int) {
	e.SetCursorRowColumn(e.cursorRow, column)
}

// SetCursorRowColumn moves the cursor, to the nearest place there is if the text
// ends before, and scrolls to it. A selection is cleared.
//
// Since: 2.0
func (e *Entry) SetCursorRowColumn(row, column int) {
	own.Check()
	e.syncSelectable()
	row, column = e.truncatePosition(max(row, 0), max(column, 0))
	if row == e.cursorRow && column == e.cursorColumn && !e.sel.selecting {
		return
	}
	cleared := e.clearSelection()
	e.cursorRow, e.cursorColumn, e.cursorUpstream = row, column, false
	e.clampCaretFromOpaque(0)
	e.syncSelectable()
	e.sel.selectRow, e.sel.selectColumn = e.cursorRow, e.cursorColumn
	e.showCursor = true
	e.stateChanged(tree.Paint)
	if cleared {
		e.sel.notifySelectChanged()
	}
	e.cursorMoved()
}

// LineHighlighter is the function [Entry.SetLineHighlighter] set, or nil.
//
// Since: 2.0
func (e *Entry) LineHighlighter() func(line string, state int) ([]StyleRun, int) {
	own.Check()
	return e.lineHighlighter
}

// SetLineHighlighter sets the function that colours the text, line by line. With one,
// the entry also has a gutter with line numbers, unless [Entry.SetSuppressGutter]
// hides it.
//
// The function gets a line and the state at its start, 0 for the first line, and
// returns the coloured runs of the line and the state at its end, which is that of
// the next line. The entry keeps what it returned, so it must depend on these two
// alone: set it again when something else changed. It is called for the lines that
// show, and for those before them, a few in each frame.
//
// Since: 2.0
func (e *Entry) SetLineHighlighter(highlighter func(line string, state int) ([]StyleRun, int)) {
	own.Check()
	e.lineHighlighter = highlighter
	e.stopHlPrefill()
	e.restartHighlight()
	e.hlTrusted = nil
	if highlighter != nil && e.textView.lazy && e.textView.buf != nil {
		e.startHlPrefill()
	}
	e.stateChanged(tree.Layout)
}

// StyleOverlayForRow is the function [Entry.SetStyleOverlayForRow] set, or nil.
//
// Since: 2.0
func (e *Entry) StyleOverlayForRow() func(row int) []StyleRun {
	own.Check()
	return e.styleOverlayForRow
}

// SetStyleOverlayForRow sets the function that gives a row more styles, over those of
// [Entry.SetLineHighlighter], such as the squiggles of a language server. It is called
// for the rows that are drawn, and returns nil for one with nothing to add. Set it
// again when it has something else to say.
//
// The runs it returns cover the row from its first character, each as many characters
// as its Text has; only that length counts. A run with nothing but a Text leaves its
// part as it is. Otherwise a colour replaces the one below, Bold and Italic only
// switch on, and Underline brings its style and colour along. The rest of the row
// stays as it is.
//
// Since: 2.0
func (e *Entry) SetStyleOverlayForRow(overlay func(row int) []StyleRun) {
	own.Check()
	e.styleOverlayForRow = overlay
	e.stateChanged(tree.Paint)
}

// BreakpointLines is the lines with a breakpoint, from 1. The map is a copy.
//
// Since: 2.0
func (e *Entry) BreakpointLines() map[int]bool {
	own.Check()
	return maps.Clone(e.breakpointLines)
}

// SetBreakpointLines sets the lines, from 1, that have a red dot in the gutter. The
// entry keeps a copy of the map.
//
// Since: 2.0
func (e *Entry) SetBreakpointLines(lines map[int]bool) {
	own.Check()
	if maps.Equal(e.breakpointLines, lines) {
		return
	}
	e.breakpointLines = maps.Clone(lines)
	e.stateChanged(tree.Paint)
}

// HighlightedRow is the line with another background, from 1, or 0.
//
// Since: 2.0
func (e *Entry) HighlightedRow() int {
	own.Check()
	return e.highlightedRow
}

// SetHighlightedRow sets the line that has another background, from 1, such as the one
// a debugger stopped at. 0 is none.
//
// Since: 2.0
func (e *Entry) SetHighlightedRow(line int) {
	own.Check()
	if e.highlightedRow == line {
		return
	}
	e.highlightedRow = line
	e.stateChanged(tree.Paint)
}

// KeepSelectionVisible is whether the selection shows without the focus.
//
// Since: 2.0
func (e *Entry) KeepSelectionVisible() bool {
	own.Check()
	return e.keepSelectionVisible
}

// SetKeepSelectionVisible sets whether the selection still shows when the entry doesn't
// have the focus.
//
// Since: 2.0
func (e *Entry) SetKeepSelectionVisible(keep bool) {
	own.Check()
	if e.keepSelectionVisible == keep {
		return
	}
	e.keepSelectionVisible = keep
	e.stateChanged(tree.Paint)
}

// SuppressGutter is whether the line numbers are hidden.
//
// Since: 2.0
func (e *Entry) SuppressGutter() bool {
	own.Check()
	return e.suppressGutter
}

// SetSuppressGutter sets whether the gutter is hidden, with the line numbers, the
// breakpoints and the highlighted row, for an app that shows its own beside the entry.
// The text keeps its colours.
//
// Since: 2.0
func (e *Entry) SetSuppressGutter(suppress bool) {
	own.Check()
	if e.suppressGutter == suppress {
		return
	}
	e.suppressGutter = suppress
	e.stateChanged(tree.Layout)
}

// HiddenRanges is the lines that are folded away. The list is a copy.
//
// Since: 2.0
func (e *Entry) HiddenRanges() []LineRange {
	own.Check()
	return slices.Clone(e.hiddenRanges)
}

// SetHiddenRanges sets the lines that are folded away: they take no room, and the
// cursor skips them. The text and its rows are counted as before. A line is one of the
// text, also when it is wrapped into several rows. Lines past the end are ignored. The
// entry keeps a copy of the list.
//
// Since: 2.0
func (e *Entry) SetHiddenRanges(ranges []LineRange) {
	own.Check()
	if slices.Equal(e.hiddenRanges, ranges) {
		return
	}
	e.hiddenRanges = slices.Clone(ranges)
	e.stateChanged(tree.Layout)
}

// BeforeChange is the function [Entry.SetBeforeChange] set, or nil.
//
// Since: 2.0
func (e *Entry) BeforeChange() func(sel TextRange, next string) bool {
	own.Check()
	return e.beforeChange
}

// SetBeforeChange sets the function that is asked before each edit of the user: sel is
// the part of the text to be replaced, and next what comes there. It returns whether
// the edit may happen. [Entry.SetText], undo and redo don't ask.
//
// Since: 2.0
func (e *Entry) SetBeforeChange(allow func(sel TextRange, next string) bool) {
	own.Check()
	e.beforeChange = allow
}

// ProtectedRanges is the parts of the text the user can't change. The list is a copy.
//
// Since: 2.0
func (e *Entry) ProtectedRanges() []ProtectedRange {
	own.Check()
	return slices.Clone(e.protectedRanges)
}

// SetProtectedRanges sets the parts of the text the user can't change. They stay where
// they are when the text changes, so set them again then. The entry keeps a copy of
// the list.
//
// Since: 2.0
func (e *Entry) SetProtectedRanges(ranges []ProtectedRange) {
	own.Check()
	e.protectedRanges = slices.Clone(ranges)
}

// ActionItem is what sits at the end of the entry, or nil. Until
// [Entry.SetActionItem] sets one it is that of the widget, once it is drawn: the eye of
// a password entry, or the button of a [SearchField], [SelectEntry], [DateEntry] or
// [DateTimeEntry].
//
// Since: 2.0
func (e *Entry) ActionItem() core.CanvasObject {
	own.Check()
	return e.actionItem
}

// SetActionItem sets what sits at the end of the entry, such as a button. With nil it
// is that of the widget again, if it has one: see [Entry.ActionItem].
//
// Since: 2.0
func (e *Entry) SetActionItem(item core.CanvasObject) {
	own.Check()
	if sameObject(e.actionItem, item) || (item == nil && e.ownAction) {
		return
	}
	if e.revealed() {
		e.hidePassword() // the button that would hide it again is gone
	}
	e.actionItem, e.ownAction = item, false
	e.stateChanged(tree.Layout)
}

// syncAction makes the widget's own action item, if it has one and the app set none.
func (e *Entry) syncAction() {
	switch {
	case e.actionItem != nil:
		return
	case e.makeAction != nil:
		e.actionItem = e.makeAction()
	case e.password:
		e.actionItem = newPasswordRevealer(e)
	default:
		return
	}
	e.ownAction = true
}
