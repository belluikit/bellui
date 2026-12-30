package editor

import (
	"reflect"
	"slices"
)

// same reports whether a and b are one value. Values that can't be compared,
// such as functions, are never the same.
func same(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}
	return reflect.ValueOf(a).Comparable() && reflect.ValueOf(b).Comparable() && a == b
}

// drawn reports whether the editor has a renderer, which made the gutter widget
// and the overlay. Until then a setter only keeps its value.
func (e *Editor) drawn() bool { return e.decOverlay != nil }

// Gutter returns what is drawn to the left of the text, or nil without a gutter.
func (e *Editor) Gutter() GutterProvider { return e.gutter }

// SetGutter sets what is drawn to the left of the text; nil removes the gutter.
// Use [NewCompositeGutter] to combine several, such as line numbers and
// breakpoints. A new editor has a [LineNumberGutter]. After a change inside a
// provider of your own call [Editor.RefreshGutter]. A provider that is in several
// editors redraws only the one it was given to last.
func (e *Editor) SetGutter(g GutterProvider) {
	if same(e.gutter, g) {
		return
	}
	eachGutter(e.gutter, e.leave)
	e.gutter = g
	eachGutter(g, e.join)
	if !e.drawn() {
		return
	}
	e.applyGutter()
	e.syncExternalWidgets()
}

// Decorators returns the decorators drawn behind or over whole rows.
func (e *Editor) Decorators() []RowDecorator { return slices.Clone(e.decorators) }

// SetDecorators sets the decorators drawn behind or over whole rows, applied in
// order. After a change inside one of your own call [Editor.RefreshDecorators]. One
// that is in several editors redraws only the one it was given to last.
func (e *Editor) SetDecorators(decorators []RowDecorator) {
	if slices.EqualFunc(e.decorators, decorators, func(a, b RowDecorator) bool { return same(a, b) }) {
		return
	}
	for _, d := range e.decorators {
		e.leave(d)
	}
	e.decorators = slices.Clone(decorators)
	for _, d := range decorators {
		e.join(d)
	}
	e.decoratorsChanged()
}

// SpanDecorators returns the decorators of character ranges.
func (e *Editor) SpanDecorators() []SpanDecorator { return slices.Clone(e.spanDecorators) }

// SetSpanDecorators sets the decorators of character ranges: squiggles,
// backgrounds of a part of a line, boxes and opaque bars. They are applied in
// order, over the row decorators. After a change inside one of your own call
// [Editor.RefreshDecorators]. One that is in several editors redraws only the one it
// was given to last.
func (e *Editor) SetSpanDecorators(decorators []SpanDecorator) {
	if slices.EqualFunc(e.spanDecorators, decorators, func(a, b SpanDecorator) bool { return same(a, b) }) {
		return
	}
	for _, d := range e.spanDecorators {
		e.leave(d)
	}
	e.spanDecorators = slices.Clone(decorators)
	for _, d := range decorators {
		e.join(d)
	}
	e.decoratorsChanged()
}

func (e *Editor) decoratorsChanged() {
	if !e.drawn() {
		return
	}
	e.applyDecorators()
	e.syncExternalWidgets()
}

// Highlighter returns the syntax highlighter, or nil for plain text.
func (e *Editor) Highlighter() Highlighter { return e.highlighter }

// SetHighlighter sets the syntax highlighter; nil shows plain text. When the
// highlighter itself changed, such as the names it knows, call
// [Editor.RefreshHighlighter].
func (e *Editor) SetHighlighter(h Highlighter) {
	if same(e.highlighter, h) {
		return
	}
	e.highlighter = h
	e.applyHighlighter()
}

// KeyMap returns the shortcuts for completion, signature help and going to a
// definition.
func (e *Editor) KeyMap() KeyMap { return e.keyMap }

// SetKeyMap sets the shortcuts for completion, signature help and going to a
// definition. A new editor has those of [DefaultKeyMap]. The shortcuts to find,
// save and run are not part of it.
func (e *Editor) SetKeyMap(m KeyMap) { e.keyMap = m }

// MinRows returns the least number of rows shown. 0 is the default, 20.
func (e *Editor) MinRows() int { return e.minRows }

// SetMinRows sets the least number of rows shown, such as 5 for a compact
// editor. 0 is the default, 20. With [Editor.SetAutoGrow] on, the text decides.
func (e *Editor) SetMinRows(rows int) {
	if e.minRows == rows {
		return
	}
	e.minRows = rows
	e.updateRows()
}

// AutoGrow reports whether the editor's height follows its content.
func (e *Editor) AutoGrow() bool { return e.autoGrow }

// SetAutoGrow makes the editor's height follow its content, between
// [Editor.SetMinAutoGrowRows] and [Editor.SetMaxAutoGrowRows].
func (e *Editor) SetAutoGrow(on bool) {
	if e.autoGrow == on {
		return
	}
	e.autoGrow = on
	e.updateRows()
}

// MinAutoGrowRows returns the least rows an editor that grows takes. 0 is the
// default, 3.
func (e *Editor) MinAutoGrowRows() int { return e.minAutoGrowRows }

// SetMinAutoGrowRows sets the least rows an editor that grows takes. 0 or less
// is the default, 3.
func (e *Editor) SetMinAutoGrowRows(rows int) {
	if e.minAutoGrowRows == rows {
		return
	}
	e.minAutoGrowRows = rows
	e.updateRows()
}

// MaxAutoGrowRows returns the most rows an editor that grows takes. 0 is the
// default, 50.
func (e *Editor) MaxAutoGrowRows() int { return e.maxAutoGrowRows }

// SetMaxAutoGrowRows sets the most rows an editor that grows takes; longer text
// scrolls. 0 or less is the default, 50. There is no setting without a limit:
// for a very tall editor set the most rows it may take.
func (e *Editor) SetMaxAutoGrowRows(rows int) {
	if e.maxAutoGrowRows == rows {
		return
	}
	e.maxAutoGrowRows = rows
	e.updateRows()
}

// MaxCompletionRows returns the most rows the completion list shows at a time.
// 0 is the default, 8.
func (e *Editor) MaxCompletionRows() int { return e.maxCompletionRows }

// SetMaxCompletionRows sets the most rows the completion list shows at a time;
// the others scroll. 0 is the default, 8. The list is drawn over the window, so
// it may be taller than a compact editor.
func (e *Editor) SetMaxCompletionRows(rows int) {
	if e.maxCompletionRows == rows {
		return
	}
	e.maxCompletionRows = rows
	e.completion.limitRows()
}

// AutoIndent reports whether the editor indents by itself.
func (e *Editor) AutoIndent() bool { return e.autoIndent }

// SetAutoIndent sets whether the editor indents by itself. Then a new line starts
// with the leading whitespace of the line before it, or with what the
// [Editor.IndentProvider] returns, and Tab and Shift+Tab indent and dedent the
// line or the selected block. A new editor has it on. When it is off, Enter
// inserts a bare newline and Tab a tab.
func (e *Editor) SetAutoIndent(on bool) { e.autoIndent = on }

// IndentProvider returns the language's rule for indenting, or nil.
func (e *Editor) IndentProvider() IndentProvider { return e.indentProvider }

// SetIndentProvider sets the language's rule for [Editor.SetAutoIndent]. With nil
// a new line is indented like the one before it.
func (e *Editor) SetIndentProvider(p IndentProvider) { e.indentProvider = p }

// TabWidth returns the width of one level of indentation, in spaces.
func (e *Editor) TabWidth() int { return e.tabWidth }

// SetTabWidth sets the width of one level of indentation, in spaces. A new editor
// has 4.
func (e *Editor) SetTabWidth(spaces int) { e.tabWidth = spaces }

// UseSpaces reports whether a level of indentation is spaces and not a tab.
func (e *Editor) UseSpaces() bool { return e.useSpaces }

// SetUseSpaces sets whether a level of indentation is [Editor.TabWidth] spaces,
// as in a new editor, or a single tab.
func (e *Editor) SetUseSpaces(on bool) { e.useSpaces = on }

// ReadOnly reports whether the text can only be selected and copied.
func (e *Editor) ReadOnly() bool { return e.entry.ReadOnly() }

// DeferTextSync reports whether changes of the text are reported later than each
// key. See [Editor.SetDeferTextSync].
func (e *Editor) DeferTextSync() bool { return e.deferTextSync }

// OnChanged returns the handler of [Editor.SetOnChanged].
func (e *Editor) OnChanged() func(text string) { return e.changed.handler }

// SetOnChanged sets the handler that is called when the user changes the text:
// after each edit, or at sync points under [Editor.SetDeferTextSync].
// [Editor.SetText] doesn't call it.
func (e *Editor) SetOnChanged(f func(text string)) { e.changed.set(f, f != nil) }

// AddChangedListener adds a function that is called after the handler of
// SetOnChanged, and returns what removes it.
func (e *Editor) AddChangedListener(f func(text string)) (remove func()) { return e.changed.add(f) }

// OnRun returns the handler of [Editor.SetOnRun].
func (e *Editor) OnRun() func() { return e.run.handler }

// SetOnRun sets the handler that is called when the user presses Cmd+R on macOS
// and Ctrl+R elsewhere.
func (e *Editor) SetOnRun(f func()) { e.run.set(f, f != nil) }

// AddRunListener adds a function that is called after the handler of SetOnRun,
// and returns what removes it.
func (e *Editor) AddRunListener(f func()) (remove func()) { return e.run.add(f) }

// OnSave returns the handler of [Editor.SetOnSave].
func (e *Editor) OnSave() func() { return e.save.handler }

// SetOnSave sets the handler that is called when the user presses Cmd+S on macOS
// and Ctrl+S elsewhere.
func (e *Editor) SetOnSave(f func()) { e.save.set(f, f != nil) }

// AddSaveListener adds a function that is called after the handler of SetOnSave,
// and returns what removes it.
func (e *Editor) AddSaveListener(f func()) (remove func()) { return e.save.add(f) }

// OnCursorChanged returns the handler of [Editor.SetOnCursorChanged].
func (e *Editor) OnCursorChanged() func(row, col int) { return e.cursorChanged.handler }

// SetOnCursorChanged sets the handler that is called when the caret moves.
func (e *Editor) SetOnCursorChanged(f func(row, col int)) { e.cursorChanged.set(f, f != nil) }

// AddCursorChangedListener adds a function that is called after the handler of
// SetOnCursorChanged, and returns what removes it.
func (e *Editor) AddCursorChangedListener(f func(row, col int)) (remove func()) {
	return e.cursorChanged.add(f)
}

// OnDiagnosticsChanged returns the handler of [Editor.SetOnDiagnosticsChanged].
func (e *Editor) OnDiagnosticsChanged() func([]Diagnostic) { return e.diagnosticsChanged.handler }

// SetOnDiagnosticsChanged sets the handler that is called when
// [Editor.SetDiagnostics] replaced the diagnostics, for a list of problems beside
// the editor.
func (e *Editor) SetOnDiagnosticsChanged(f func([]Diagnostic)) {
	e.diagnosticsChanged.set(f, f != nil)
}

// AddDiagnosticsChangedListener adds a function that is called after the handler
// of SetOnDiagnosticsChanged, and returns what removes it.
func (e *Editor) AddDiagnosticsChangedListener(f func([]Diagnostic)) (remove func()) {
	return e.diagnosticsChanged.add(f)
}

// OnRequestNavigation returns the handler of [Editor.SetOnRequestNavigation].
func (e *Editor) OnRequestNavigation() func(row, col int) { return e.requestNavigation.handler }

// SetOnRequestNavigation sets the handler that goes to the definition of what
// is at a place, counted from 0: after a Cmd+click on macOS, a Ctrl+click
// elsewhere, or [Editor.GoToDefinitionAtCursor]. It finds the target, which may be
// in another document, and calls [Editor.RevealRange] there. The editor never
// opens files itself. Without a handler the gesture does nothing.
func (e *Editor) SetOnRequestNavigation(f func(row, col int)) {
	e.requestNavigation.set(f, f != nil)
}

// AddRequestNavigationListener adds a function that is called after the handler
// of SetOnRequestNavigation, and returns what removes it. Without a handler
// nobody goes anywhere, and it is not called.
func (e *Editor) AddRequestNavigationListener(f func(row, col int)) (remove func()) {
	return e.requestNavigation.add(f)
}

// OnProtectedEditAttempt returns the handler of [Editor.SetOnProtectedEditAttempt].
func (e *Editor) OnProtectedEditAttempt() func(TextRange) { return e.protected.attempted.handler }

// SetOnProtectedEditAttempt sets the handler that is called with the protected
// range when an edit was refused because of it.
func (e *Editor) SetOnProtectedEditAttempt(f func(TextRange)) {
	e.protected.attempted.set(f, f != nil)
}

// AddProtectedEditAttemptListener adds a function that is called after the handler
// of SetOnProtectedEditAttempt, and returns what removes it.
func (e *Editor) AddProtectedEditAttemptListener(f func(TextRange)) (remove func()) {
	return e.protected.attempted.add(f)
}
