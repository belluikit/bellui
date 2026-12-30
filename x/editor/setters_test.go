package editor

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// setters are the setters that change the picture.
var setters = map[string]func(e *Editor){
	"SetGutter":           func(e *Editor) { e.SetGutter(NewBreakpointGutter(nil)) },
	"SetGutter to nil":    func(e *Editor) { e.SetGutter(nil) },
	"SetDecorators":       func(e *Editor) { e.SetDecorators([]RowDecorator{NewCurrentLineDecorator(2)}) },
	"SetSpanDecorators":   func(e *Editor) { e.SetSpanDecorators(nil) },
	"SetHighlighter":      func(e *Editor) { e.SetHighlighter(HighlighterFunc(redLines)) },
	"SetMinRows":          func(e *Editor) { e.SetMinRows(9) },
	"SetAutoGrow":         func(e *Editor) { e.SetAutoGrow(true) },
	"SetMinAutoGrowRows":  func(e *Editor) { e.SetAutoGrow(true); e.SetMinAutoGrowRows(8) },
	"SetMaxAutoGrowRows":  func(e *Editor) { e.SetAutoGrow(true); e.SetMaxAutoGrowRows(3) },
	"Breakpoint Lines":    func(e *Editor) { gutterOf[*BreakpointGutter](e).SetLines(map[int]bool{2: true}) },
	"Breakpoint Tapped":   func(e *Editor) { gutterOf[*BreakpointGutter](e).Tapped(2) },
	"Breakpoint DotColor": func(e *Editor) { gutterOf[*BreakpointGutter](e).SetDotColor(color.NRGBA{B: 255, A: 255}) },
	"Breakpoint DotScale": func(e *Editor) { gutterOf[*BreakpointGutter](e).SetDotScale(1) },
	"Diagnostics":         func(e *Editor) { gutterOf[*DiagnosticGutter](e).SetDiagnostics(nil) },
	"Diagnostic DotScale": func(e *Editor) { gutterOf[*DiagnosticGutter](e).SetDotScale(1) },
	"Diagnostic MarkerFunc": func(e *Editor) {
		gutterOf[*DiagnosticGutter](e).SetMarkerFunc(func(_ Severity, size geo.Size, _ float32) []core.CanvasObject {
			r := canvas.NewRectangle(color.NRGBA{G: 255, A: 255})
			r.Resize(size)
			return []core.CanvasObject{r}
		})
	},
	"MinDigits":        func(e *Editor) { gutterOf[*LineNumberGutter](e).SetMinDigits(7) },
	"Fold MarkerColor": func(e *Editor) { e.FoldGutter().SetMarkerColor(color.NRGBA{R: 255, A: 255}) },
	"CurrentLine Row":  func(e *Editor) { e.Decorators()[0].(*CurrentLineDecorator).SetRow(2) },
	"CurrentLine Color": func(e *Editor) {
		e.Decorators()[0].(*CurrentLineDecorator).SetColor(color.NRGBA{B: 255, A: 255})
	},
	"SearchHighlight Rows": func(e *Editor) {
		e.Decorators()[1].(*SearchHighlightDecorator).SetRows(map[int]bool{5: true})
	},
	"SearchHighlight Color": func(e *Editor) {
		e.Decorators()[1].(*SearchHighlightDecorator).SetColor(color.NRGBA{B: 255, A: 255})
	},
	"StaticSpan Spans": func(e *Editor) { e.SpanDecorators()[0].(*StaticSpanDecorator).SetSpans(nil) },
	"SearchMatch Matches": func(e *Editor) {
		e.SpanDecorators()[1].(*SearchMatchSpanDecorator).SetMatches([]TextRange{{EndCol: 1}})
	},
	"SearchMatch Active": func(e *Editor) { e.SpanDecorators()[1].(*SearchMatchSpanDecorator).SetActive(1) },
	"SearchMatch Color": func(e *Editor) {
		e.SpanDecorators()[1].(*SearchMatchSpanDecorator).SetColor(color.NRGBA{B: 255, A: 255})
	},
	"SearchMatch ActiveColor": func(e *Editor) {
		e.SpanDecorators()[1].(*SearchMatchSpanDecorator).SetActiveColor(color.NRGBA{B: 255, A: 255})
	},
	"Fold Scale": func(e *Editor) { e.FoldGutter().SetScale(1) },
}

func boxAroundWord() *StaticSpanDecorator {
	return NewStaticSpanDecorator([]DecoratedSpan{{
		Range: TextRange{StartRow: 1, EndRow: 1, EndCol: 3}, Kind: SpanBackground, Color: color.NRGBA{G: 200, A: 255},
	}})
}

func redLines(line string, state int) ([]StyleRun, int) {
	return []StyleRun{{Text: line, ForegroundColor: color.NRGBA{R: 255, A: 255}}}, state
}

func gutterOf[G GutterProvider](e *Editor) (found G) {
	for _, p := range e.Gutter().(*CompositeGutter).Providers() {
		if g, ok := p.(G); ok {
			found = g
		}
	}
	return found
}

// editorWithGutters has something in each of its gutters and decorators.
func editorWithGutters() *Editor {
	e := NewEditor()
	e.SetMinRows(6)
	e.SetText("one {\n  two\n}\nfour\nfive")
	bp, diag := NewBreakpointGutter(nil), NewDiagnosticGutter()
	bp.SetLines(map[int]bool{1: true})
	diag.SetDiagnostics([]Diagnostic{{Range: TextRange{StartRow: 3, EndRow: 3, EndCol: 4}}})
	e.SetGutter(NewCompositeGutter(bp, diag, NewLineNumberGutter(), e.FoldGutter()))
	e.SetFoldRegions([]FoldRegion{{Range: TextRange{EndRow: 2}}})
	marked := NewSearchHighlightDecorator()
	marked.SetRows(map[int]bool{4: true})
	e.SetDecorators([]RowDecorator{NewCurrentLineDecorator(1), marked})
	e.SetSpanDecorators([]SpanDecorator{boxAroundWord(), NewSearchMatchSpanDecorator([]TextRange{
		{StartRow: 3, EndRow: 3, EndCol: 2}, {StartRow: 4, EndRow: 4, EndCol: 2},
	})})
	return e
}

// widening are the setters that change the width of the gutter.
var widening = []string{"Breakpoint DotScale", "Diagnostic DotScale", "MinDigits", "Fold Scale"}

// picture draws the next frame of w. The test driver doesn't lay a widget out again
// when a child asks for another size, as a window does. So for a setter that needs
// that, w gets another size and its own again.
func picture(t *testing.T, w bellui.Window, layOut bool) *image.NRGBA {
	t.Helper()
	if layOut {
		w.Resize(geo.NewSize(301, 200))
		w.Resize(geo.NewSize(300, 200))
	}
	test.Frame(w.Canvas())
	img, ok := w.Canvas().Capture().(*image.NRGBA)
	require.True(t, ok)
	return img
}

// TestSetters_DrawAtOnce pins that a setter on an editor on screen leads, by itself,
// to the picture of an editor that had the value before it was first drawn.
func TestSetters_DrawAtOnce(t *testing.T) {
	for name, set := range setters {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			show := func(e *Editor) bellui.Window {
				w := test.NewTempWindow(t, e)
				w.Resize(geo.NewSize(300, 200))
				return w
			}
			set0 := editorWithGutters()
			set(set0)
			want := picture(t, show(set0), false)

			e := editorWithGutters()
			w := show(e)
			picture(t, w, false) // the gutter has the places of the rows from the second on
			before := picture(t, w, false)
			set(e)
			got := picture(t, w, false)
			if e.MinSize().Height == editorWithGutters().MinSize().Height { // it doesn't ask for another height
				assert.False(t, bytes.Equal(before.Pix, got.Pix), "the setter drew nothing")
			}
			if slices.Contains(widening, name) {
				got = picture(t, w, true)
			}
			assert.Equal(t, set0.MinSize(), e.MinSize())
			assert.True(t, bytes.Equal(want.Pix, got.Pix), "another picture than when it is set first")
		})
	}
}

// TestSetters_SameValueRebuildsNothing pins that setting the value the editor has
// leaves its widgets alone.
func TestSetters_SameValueRebuildsNothing(t *testing.T) {
	test.NewTempApp(t)
	e := editorWithGutters()
	rows, spans := []RowDecorator{NewCurrentLineDecorator(2)}, []SpanDecorator{boxAroundWord()}
	e.SetDecorators(rows)
	e.SetSpanDecorators(spans)
	test.NewTempWindow(t, e)

	gutter, overlay := e.gutterW, e.decOverlay
	e.SetGutter(e.Gutter())
	e.SetDecorators(e.Decorators())
	e.SetSpanDecorators(e.SpanDecorators())
	assert.Same(t, gutter, e.gutterW)
	assert.Same(t, overlay, e.decOverlay)

	// The lists are the editor's own.
	e.Decorators()[0], rows[0] = nil, nil
	e.SpanDecorators()[0], spans[0] = nil, nil
	assert.NotNil(t, e.Decorators()[0])
	assert.NotNil(t, e.SpanDecorators()[0])
}

// TestSetters_Kept pins the values that only act later.
func TestSetters_Kept(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	assert.Equal(t, 4, e.TabWidth())
	assert.True(t, e.AutoIndent() && e.UseSpaces())
	assert.False(t, e.DeferTextSync() || e.ReadOnly() || e.AutoGrow())

	e.SetTabWidth(2)
	e.SetUseSpaces(false)
	e.SetAutoIndent(false)
	e.SetReadOnly(true)
	e.SetDeferTextSync(true)
	e.SetMinRows(3)
	e.SetMinAutoGrowRows(4)
	e.SetMaxAutoGrowRows(5)
	e.SetMaxCompletionRows(6)
	assert.Equal(t, []int{2, 3, 4, 5, 6},
		[]int{e.TabWidth(), e.MinRows(), e.MinAutoGrowRows(), e.MaxAutoGrowRows(), e.MaxCompletionRows()})
	assert.False(t, e.UseSpaces() || e.AutoIndent())
	assert.True(t, e.ReadOnly() && e.DeferTextSync())
}

// TestSetMaxCompletionRows_OpenList changes the list that is open.
func TestSetMaxCompletionRows_OpenList(t *testing.T) {
	e := renderedWordEditor(t, nil, "alpha", "alphabet", "alpine", "alps")
	test.Type(e.entry, "al")
	require.True(t, e.completion.visible())
	e.SetMaxCompletionRows(2)
	assert.Equal(t, 2, e.completion.popup.MaxVisibleRows())
	e.SetMaxCompletionRows(0)
	assert.Equal(t, maxVisibleCompletions, e.completion.popup.MaxVisibleRows())
}

// TestSetKeyMap_AfterShown pins that new shortcuts replace the old ones of an editor
// that is on screen.
func TestSetKeyMap_AfterShown(t *testing.T) {
	e := renderedWordEditor(t, nil, "alpha", "beta")
	old := e.KeyMap().Completion
	km := e.KeyMap()
	km.Completion = desktop.CustomShortcut{KeyName: event.KeyE, Modifier: event.KeyModifierControl}
	e.SetKeyMap(km)
	e.entry.TypedShortcut(&old)
	assert.False(t, e.completion.visible())
	e.entry.TypedShortcut(&km.Completion)
	assert.True(t, e.completion.visible())
}

// TestGutter_InAnotherEditor pins which editor a provider redraws.
func TestGutter_InAnotherEditor(t *testing.T) {
	test.NewTempApp(t)
	a, b, bp := NewEditor(), NewEditor(), NewBreakpointGutter(nil)
	a.SetGutter(NewCompositeGutter(bp))
	assert.Same(t, a, bp.editor)
	b.SetGutter(bp)
	a.SetGutter(nil)
	assert.Same(t, b, bp.editor, "the editor it left cut it off from the one it is in")
	b.SetGutter(nil)
	assert.Nil(t, bp.editor)
}

// TestDecorator_InAnotherEditor pins which editor a decorator redraws, and that one
// of an app's own is left alone, also when it is a plain struct around one of ours.
func TestDecorator_InAnotherEditor(t *testing.T) {
	test.NewTempApp(t)
	type wrapped struct{ *CurrentLineDecorator }
	a, b, row, span := NewEditor(), NewEditor(), NewCurrentLineDecorator(1), NewStaticSpanDecorator(nil)
	a.SetDecorators([]RowDecorator{row})
	a.SetSpanDecorators([]SpanDecorator{span})
	assert.Same(t, a, row.editor)
	assert.Same(t, a, span.editor)
	b.SetDecorators([]RowDecorator{wrapped{row}})
	b.SetSpanDecorators([]SpanDecorator{span})
	a.SetDecorators(nil)
	a.SetSpanDecorators(nil)
	assert.Same(t, b, row.editor)
	assert.Same(t, b, span.editor)
	b.SetDecorators([]RowDecorator{rowFunc(nil), (*CurrentLineDecorator)(nil)})
	b.SetSpanDecorators(nil)
	assert.Nil(t, row.editor)
	assert.Nil(t, span.editor)
}

type rowFunc func()

func (rowFunc) Decorate(int, geo.Position, geo.Size) []core.CanvasObject { return nil }

// TestDecorators_OwnTheirLists pins that an app can't change a decorator's lists
// behind its back.
func TestDecorators_OwnTheirLists(t *testing.T) {
	rows, spans := map[int]bool{1: true}, []DecoratedSpan{{Kind: SpanBox}}
	matches := []TextRange{{EndCol: 1}}
	h, s, m := NewSearchHighlightDecorator(), NewStaticSpanDecorator(spans), NewSearchMatchSpanDecorator(matches)
	h.SetRows(rows)
	check := func() {
		t.Helper()
		assert.Equal(t, map[int]bool{1: true}, h.Rows())
		assert.Equal(t, []DecoratedSpan{{Kind: SpanBox}}, s.Spans())
		assert.Equal(t, []TextRange{{EndCol: 1}}, m.Matches())
	}
	rows[2], spans[0].Kind, matches[0].EndCol = true, SpanBackground, 9
	h.Rows()[3], s.Spans()[0].Kind, m.Matches()[0].EndCol = true, SpanBackground, 9
	check()

	spans, matches = []DecoratedSpan{{Kind: SpanBox}}, []TextRange{{EndCol: 1}}
	s.SetSpans(spans)
	m.SetMatches(nil)
	m.SetMatches(matches)
	spans[0].Kind, matches[0].EndCol = SpanBackground, 9
	check()
}

// TestEvents pins the handler and the listeners of each event: the handler first,
// and none after it was removed.
func TestEvents(t *testing.T) {
	var got []string
	note := func(s string) { got = append(got, s) }
	shortcut := func(k event.KeyName) core.Shortcut {
		return &desktop.CustomShortcut{KeyName: k, Modifier: event.KeyModifierShortcutDefault}
	}
	bp := NewBreakpointGutter(nil)
	for name, tc := range map[string]struct {
		set  func(e *Editor, on bool)
		add  func(e *Editor) func()
		fire func(e *Editor)
		has  func(e *Editor) bool
	}{
		"Changed": {
			func(e *Editor, on bool) { e.SetOnChanged(when(on, func(string) { note("handler") })) },
			func(e *Editor) func() { return e.AddChangedListener(func(string) { note("listener") }) },
			func(e *Editor) { e.entry.TypedRune('x') },
			func(e *Editor) bool { return e.OnChanged() != nil },
		},
		"Run": {
			func(e *Editor, on bool) { e.SetOnRun(when(on, func() { note("handler") })) },
			func(e *Editor) func() { return e.AddRunListener(func() { note("listener") }) },
			func(e *Editor) { e.entry.TypedShortcut(shortcut(event.KeyR)) },
			func(e *Editor) bool { return e.OnRun() != nil },
		},
		"Save": {
			func(e *Editor, on bool) { e.SetOnSave(when(on, func() { note("handler") })) },
			func(e *Editor) func() { return e.AddSaveListener(func() { note("listener") }) },
			func(e *Editor) { e.entry.TypedShortcut(shortcut(event.KeyS)) },
			func(e *Editor) bool { return e.OnSave() != nil },
		},
		"CursorChanged": {
			func(e *Editor, on bool) { e.SetOnCursorChanged(when(on, func(int, int) { note("handler") })) },
			func(e *Editor) func() { return e.AddCursorChangedListener(func(int, int) { note("listener") }) },
			func(e *Editor) { _, c := e.CursorPos(); e.SetCursorPos(0, 3-c) },
			func(e *Editor) bool { return e.OnCursorChanged() != nil },
		},
		"DiagnosticsChanged": {
			func(e *Editor, on bool) {
				e.SetOnDiagnosticsChanged(when(on, func([]Diagnostic) { note("handler") }))
			},
			func(e *Editor) func() {
				return e.AddDiagnosticsChangedListener(func([]Diagnostic) { note("listener") })
			},
			func(e *Editor) { e.SetDiagnostics(nil) },
			func(e *Editor) bool { return e.OnDiagnosticsChanged() != nil },
		},
		"ProtectedEditAttempt": {
			func(e *Editor, on bool) {
				e.SetOnProtectedEditAttempt(when(on, func(TextRange) { note("handler") }))
			},
			func(e *Editor) func() {
				return e.AddProtectedEditAttemptListener(func(TextRange) { note("listener") })
			},
			func(e *Editor) {
				e.SetProtectedRanges([]TextRange{{EndCol: 5}})
				e.SetCursorPos(0, 2)
				e.entry.TypedRune('x')
			},
			func(e *Editor) bool { return e.OnProtectedEditAttempt() != nil },
		},
		"Breakpoints": {
			func(_ *Editor, on bool) { bp.SetOnChanged(when(on, func(map[int]bool) { note("handler") })) },
			func(*Editor) func() { return bp.AddChangedListener(func(map[int]bool) { note("listener") }) },
			func(*Editor) { bp.Tapped(1) },
			func(*Editor) bool { return bp.OnChanged() != nil },
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			e := NewEditor()
			e.SetText("hello")
			test.NewTempWindow(t, e)
			fired := func() []string { got = nil; tc.fire(e); return got }

			remove := tc.add(e)
			assert.False(t, tc.has(e))
			tc.set(e, true)
			assert.True(t, tc.has(e))
			assert.Equal(t, []string{"handler", "listener"}, fired())
			tc.set(e, false)
			assert.False(t, tc.has(e))
			assert.Equal(t, []string{"listener"}, fired())
			remove()
			assert.Empty(t, fired())
		})
	}
}

func when[F any](on bool, f F) (none F) {
	if on {
		return f
	}
	return none
}

// TestRequestNavigation_NeedsAHandler pins that a listener alone doesn't make the
// gesture do something.
func TestRequestNavigation_NeedsAHandler(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetText("hello")
	var got []string
	remove := e.AddRequestNavigationListener(func(int, int) { got = append(got, "listener") })
	e.GoToDefinitionAtCursor()
	assert.Empty(t, got)
	assert.Nil(t, e.OnRequestNavigation())
	e.SetOnRequestNavigation(func(int, int) { got = append(got, "handler") })
	assert.NotNil(t, e.OnRequestNavigation())
	e.GoToDefinitionAtCursor()
	remove()
	e.GoToDefinitionAtCursor()
	assert.Equal(t, []string{"handler", "listener", "handler"}, got)
}

// TestBreakpointGutter_LinesAreItsOwn pins that neither the app nor a handler holds
// the map the gutter changes.
func TestBreakpointGutter_LinesAreItsOwn(t *testing.T) {
	var reported map[int]bool
	g := NewBreakpointGutter(func(m map[int]bool) { reported = m })
	mine := map[int]bool{1: true}
	g.SetLines(mine)
	g.Tapped(2)
	assert.Equal(t, map[int]bool{1: true, 2: true}, reported)
	reported[3], mine[4], g.Lines()[5] = true, true, true
	assert.Equal(t, map[int]bool{1: true, 2: true}, g.Lines())
}

// TestSetters_Rows pins the height each setter of it leads to, before the editor is
// drawn and after.
func TestSetters_Rows(t *testing.T) {
	test.NewTempApp(t)
	height := func(rows int) float32 {
		e := NewEditor()
		e.entry.SetMinRowsVisible(rows)
		return e.entry.MinSize().Height
	}
	for _, shown := range []bool{false, true} {
		e := NewEditor()
		e.SetText("1\n2\n3\n4\n5")
		if shown {
			test.NewTempWindow(t, e)
		}
		for i, step := range []struct {
			set  func()
			rows int
		}{
			{func() {}, 20},
			{func() { e.SetMinRows(7) }, 7},
			{func() { e.SetAutoGrow(true) }, 5},
			{func() { e.SetMinAutoGrowRows(6) }, 6},
			{func() { e.SetMinAutoGrowRows(0) }, 5},
			{func() { e.SetMaxAutoGrowRows(4) }, 4},
			{func() { e.SetText("1") }, 3},
			{func() { e.SetMinRows(8) }, 3},
			{func() { e.SetAutoGrow(false) }, 8},
			{func() { e.SetMinRows(0) }, 20},
		} {
			step.set()
			assert.Equal(t, height(step.rows), e.entry.MinSize().Height, "step %d, shown %v", i, shown)
		}
	}
}

// TestSetters_KeepTheScrollPosition pins that a gutter, decorators and a highlighter
// set on a scrolled editor draw their rows where the text is, and that neither they
// nor what a language server publishes scrolls back to the caret.
func TestSetters_KeepTheScrollPosition(t *testing.T) {
	for name, set := range map[string]func(e *Editor){
		"gutter": func(e *Editor) { e.SetGutter(NewLineNumberGutter()) },
		"decorators": func(e *Editor) {
			e.SetDecorators([]RowDecorator{NewCurrentLineDecorator(32)})
		},
		"highlighter": func(e *Editor) { e.SetHighlighter(HighlighterFunc(redLines)) },
		"semantic tokens": func(e *Editor) {
			e.SetSemanticTokens([]SemanticToken{{Row: 32, Length: 2, Style: "keyword"}})
		},
		"semantic styles": func(e *Editor) { e.SetSemanticStyles(nil) },
		"folds": func(e *Editor) {
			e.SetFoldRegions([]FoldRegion{{Range: TextRange{StartRow: 32, EndRow: 34}, Collapsed: true}})
		},
		"refresh highlights": func(e *Editor) { e.RefreshHighlighter() },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			shown := func(first bool) (*Editor, bellui.Window) {
				e := NewEditor()
				e.SetMinRows(5)
				e.SetText(strings.Repeat("row\n", 60))
				if name == "gutter" {
					e.SetGutter(nil)
				}
				if first {
					set(e)
				}
				w := test.NewTempWindow(t, e)
				w.Resize(geo.NewSize(300, 200))
				picture(t, w, false)
				test.Scroll(w.Canvas(), geo.NewPos(200, 50), 0, -520)
				return e, w
			}
			_, w := shown(true)
			want := picture(t, w, false)
			e, w := shown(false)
			picture(t, w, false)
			require.EqualValues(t, 520, e.scrollY)
			set(e)
			got := picture(t, w, false)
			assert.EqualValues(t, 520, e.scrollY)
			assert.True(t, bytes.Equal(want.Pix, got.Pix), "another picture than when it is set first")
			if e.gutterW != nil {
				assert.Positive(t, e.gutterW.stride)
			}
			assert.Positive(t, e.decOverlay.stride)
		})
	}
}

// TestSetText_ReportsNothing pins that only the user's changes are reported.
func TestSetText_ReportsNothing(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetOnChanged(func(string) { t.Error("reported") })
	e.SetText("other")
}
