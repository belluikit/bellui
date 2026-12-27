package widget

import (
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// Read-only text inputs (#1274): the user can focus, select and copy, but no
// path edits the text, the widget's own button or popup included, and the
// widget keeps its normal look.

// tapObject taps the middle of o through the canvas, as a pointer does.
func tapObject(c core.Canvas, o core.CanvasObject) {
	pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(o)
	test.TapCanvas(c, pos.AddXY(o.Size().Width/2, o.Size().Height/2))
}

func deleteWordShortcut(key event.KeyName) core.Shortcut {
	mod := event.KeyModifierShortcutDefault
	if runtime.GOOS == "darwin" {
		mod = event.KeyModifierAlt
	}
	return &desktop.CustomShortcut{KeyName: key, Modifier: mod}
}

// assertLooksEditable checks that read-only in is drawn as it was while
// editable, and that the check would see it dimmed.
func assertLooksEditable(t *testing.T, c core.Canvas, in core.Disableable, editable image.Image) {
	t.Helper()
	assert.Equal(t, editable, c.Capture(), "a read-only input is drawn as an editable one")
	in.Disable()
	assert.NotEqual(t, editable, c.Capture(), "a disabled input is dimmed, or the check above proves nothing")
	in.Enable()
}

// readOnlyInput is what the drivers reach a text input through.
type readOnlyInput interface {
	core.Widget
	core.Disableable
	event.Focusable
	event.Composable
	core.AccessibleStateful
	core.AccessibleTexter
	core.AccessibleActioner
	AccessibleComposing() bool
	bellui.Shortcutable
	SelectedText() string
}

// assertTakesNoEdit drives every user path into in, which is read-only and
// holds text, has history to undo, and is in c. typed is a rune and pasted a
// text the input would accept when editable.
func assertTakesNoEdit(t *testing.T, c core.Canvas, in readOnlyInput, typed rune, pasted string) {
	t.Helper()
	cb := bellui.CurrentApp().Clipboard()
	want := in.AccessibleText()
	require.NotEmpty(t, want, "an empty input would prove nothing")
	unchanged := func(path string) {
		t.Helper()
		assert.Equal(t, want, in.AccessibleText(), path)
	}

	c.Focus(in)
	require.Equal(t, event.Focusable(in), c.Focused(), "a read-only input takes the focus")
	assert.True(t, in.AccessibleState().Has(core.StateReadOnly))
	assert.False(t, in.AccessibleState().Has(core.StateDisabled))

	selectAll := func() {
		t.Helper()
		in.TypedShortcut(&bellui.ShortcutSelectAll{})
		require.Equal(t, want, in.SelectedText(), "a read-only input can be selected")
	}
	selectAll()
	cb.SetContent("")
	in.TypedShortcut(&bellui.ShortcutCopy{Clipboard: cb})
	assert.Equal(t, want, cb.Content(), "a read-only input can be copied")

	// Each edit once over a selection and once at a bare caret.
	for _, over := range []string{"selection", "caret"} {
		place := selectAll
		if over == "caret" {
			place = func() { in.SetAccessibleSelection(1, 1) }
		}
		place()
		in.TypedRune(typed)
		unchanged("typing over a " + over)
		for _, key := range []event.KeyName{event.KeyBackspace, event.KeyDelete, event.KeyReturn} {
			place()
			in.TypedKey(&event.KeyEvent{Name: key})
			unchanged(string(key) + " over a " + over)
		}
		for _, key := range []event.KeyName{event.KeyBackspace, event.KeyDelete} {
			place()
			in.TypedShortcut(deleteWordShortcut(key))
			unchanged("delete word with " + string(key) + " over a " + over)
		}
		place()
		cb.SetContent(pasted)
		in.TypedShortcut(&bellui.ShortcutPaste{Clipboard: cb})
		unchanged("paste over a " + over)
		place()
		in.TypedShortcut(&bellui.ShortcutCut{Clipboard: cb})
		unchanged("cut over a " + over)
		place()
		in.Compose(&event.PreeditEvent{Text: pasted, CursorPos: 1})
		unchanged("composing over a " + over)
		assert.False(t, in.AccessibleComposing(), "a read-only input shows no composition")
		in.ComposeCommit(pasted)
		unchanged("committing over a " + over)
		place()
		in.ReplaceAccessibleSelection(pasted)
		unchanged("assistive-tech replace over a " + over)
	}

	in.TypedShortcut(&bellui.ShortcutUndo{})
	unchanged("undo")
	in.TypedShortcut(&bellui.ShortcutRedo{})
	unchanged("redo")
	in.PerformAccessibleAction(core.ActionUndo)
	unchanged("assistive-tech undo")
	in.PerformAccessibleAction(core.ActionRedo)
	unchanged("assistive-tech redo")
	for _, a := range in.AccessibleActions() {
		assert.NotContains(t, []string{core.ActionUndo, core.ActionRedo}, a.Name)
	}
}

// inputCase is one Entry-based input: how to make it read-only and how its own
// button and popup would edit it.
type inputCase struct {
	in       readOnlyInput
	entry    *Entry
	typed    rune   // typed first, to leave something to undo
	pasted   string // a text the input accepts
	changes  *int   // counts its change callbacks
	viaPopup bool   // its button opens a popup, rather than editing at once
	// finish makes the open popup write its value.
	finish func(t *testing.T, c core.Canvas)
}

func tapButtonNamed(t *testing.T, c core.Canvas, text string) {
	t.Helper()
	top := c.Overlays().Top()
	require.NotNil(t, top)
	for _, o := range test.LaidOutObjects(top) {
		if b, ok := o.(*Button); ok && b.Text == text {
			tapObject(c, b)
			return
		}
	}
	require.Fail(t, "no button "+text)
}

func readOnlyInputCases() map[string]func() inputCase {
	return map[string]func() inputCase{
		"Entry": func() inputCase {
			n := 0
			e := NewEntry()
			e.OnChanged = func(string) { n++ }
			return inputCase{in: e, entry: e, typed: '1', pasted: "2", changes: &n}
		},
		"SearchField": func() inputCase {
			n := 0
			e := NewSearchField(func(string) { n++ })
			return inputCase{in: e, entry: &e.Entry, typed: '1', pasted: "2", changes: &n}
		},
		"DateEntry": func() inputCase {
			n := 0
			e := NewDateEntry()
			e.SetDate(time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC))
			e.OnChanged = func(time.Time) { n++ }
			return inputCase{
				in: e, entry: &e.Entry, typed: '1', pasted: "2", changes: &n, viaPopup: true,
				finish: func(t *testing.T, c core.Canvas) { tapButtonNamed(t, c, "OK") },
			}
		},
		"DateTimeEntry": func() inputCase {
			n := 0
			e := NewDateTimeEntry()
			e.SetDateTime(time.Date(2025, time.March, 5, 14, 30, 0, 0, time.UTC))
			e.OnChanged = func(time.Time) { n++ }
			return inputCase{
				in: e, entry: &e.Entry, typed: '1', pasted: "2", changes: &n, viaPopup: true,
				finish: func(t *testing.T, c core.Canvas) { tapButtonNamed(t, c, "OK") },
			}
		},
		"SelectEntry": func() inputCase {
			n := 0
			e := NewSelectEntry([]string{"apple", "pear"})
			e.OnOptionSelected = func(string) { n++ }
			return inputCase{
				in: e, entry: &e.Entry, typed: '1', pasted: "2", changes: &n, viaPopup: true,
				finish: func(*testing.T, core.Canvas) { e.popUp.Items[1].(*menuItem).Tapped(nil) },
			}
		},
	}
}

func TestReadOnly_EntryInputs(t *testing.T) {
	for name, newCase := range readOnlyInputCases() {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			lang.SetLocaleForTests(t, "en-US")
			tc := newCase()
			e := tc.entry
			w := test.NewTempWindow(t, &bellui.Container{Layout: &fixedSizeLayout{width: 300, height: 40}, Objects: []core.CanvasObject{tc.in}})
			w.Resize(geo.NewSize(500, 700))
			c := w.Canvas()

			// Something to undo, something to redo, and something to show.
			e.CursorColumn = len(e.Text)
			tc.in.TypedRune(tc.typed)
			bellui.CurrentApp().Clipboard().SetContent(tc.pasted)
			tc.in.TypedShortcut(&bellui.ShortcutPaste{Clipboard: bellui.CurrentApp().Clipboard()})
			e.Undo()
			require.True(t, e.undoStack.CanUndo(), "nothing to undo, so undo would prove nothing")
			require.True(t, e.undoStack.CanRedo(), "nothing to redo, so redo would prove nothing")

			editable := c.Capture()
			e.ReadOnly = true
			tc.in.Refresh()
			assertLooksEditable(t, c, tc.in, editable)

			*tc.changes = 0
			text := e.Text
			assertTakesNoEdit(t, c, tc.in, tc.typed, tc.pasted)

			if e.ActionItem != nil {
				tapObject(c, e.ActionItem)
				assert.Nil(t, c.Overlays().Top(), "its button opens nothing")
				assert.Equal(t, text, e.Text, "its button")
			}
			if tc.viaPopup {
				// A popup left open when the input became read-only.
				e.ReadOnly = false
				tapObject(c, e.ActionItem)
				require.NotNil(t, c.Overlays().Top(), "the button opens the popup while editable")
				e.ReadOnly = true
				tc.finish(t, c)
				assert.Equal(t, text, e.Text, "its open popup")
				assert.Nil(t, c.Overlays().Top(), "the popup closes")
			}
			assert.Zero(t, *tc.changes, "nothing changed, so nothing is reported")

			e.ReadOnly = false
			c.Focus(tc.in)
			tc.in.TypedShortcut(&bellui.ShortcutUndo{})
			assert.NotEqual(t, text, e.Text, "the history is kept for when it is editable again")
			tc.in.TypedShortcut(&bellui.ShortcutRedo{})
			assert.Equal(t, text, e.Text)
			if tc.viaPopup {
				tapObject(c, e.ActionItem)
				tc.finish(t, c)
				assert.NotEqual(t, text, e.Text, "its popup edits again")
			} else if e.ActionItem != nil {
				tapObject(c, e.ActionItem)
				assert.Empty(t, e.Text, "its button edits again")
			}
		})
	}
}

// Cutting from a read-only entry copies, and reports no change: none happened.
func TestReadOnly_CutReportsNoChange(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("abc")
	changes := 0
	e.OnChanged = func(string) { changes++ }
	e.ReadOnly = true
	cb := bellui.CurrentApp().Clipboard()
	e.TypedShortcut(&bellui.ShortcutSelectAll{})
	e.TypedShortcut(&bellui.ShortcutCut{Clipboard: cb})
	assert.Equal(t, "abc", cb.Content())
	assert.Equal(t, "abc", e.Text)
	assert.Zero(t, changes)
}

// A composition open when the input becomes read-only is dropped on commit.
func TestReadOnly_WhileComposing(t *testing.T) {
	test.NewTempApp(t)

	e := NewEntry()
	test.NewTempWindow(t, e)
	e.SetText("ab")
	e.CursorColumn = 1
	e.Compose(&event.PreeditEvent{Text: "xy", CursorPos: 2})
	require.True(t, e.composing)
	e.ReadOnly = true
	e.ComposeCommit("xy")
	assert.False(t, e.composing)
	assert.Equal(t, "ab", e.Text)
	assert.Equal(t, "ab", e.textProvider().String(), "the preedit leaves the display")
	assert.Equal(t, 1, e.CursorColumn)

	// A caret the user moved past the composition stays on its character: the
	// dropped text adds nothing before it.
	e.ReadOnly = false
	e.SetText("abcdef")
	e.CursorColumn = 1
	e.Compose(&event.PreeditEvent{Text: "xy", CursorPos: 2})
	e.CursorColumn = 5 // "axybc|def"
	e.ReadOnly = true
	e.ComposeCommit("xy")
	assert.Equal(t, "abcdef", e.Text)
	assert.Equal(t, 3, e.CursorColumn) // "abc|def"

	r := NewRichEntry()
	test.NewTempWindow(t, r)
	typeString(r, "ab")
	r.Compose(&event.PreeditEvent{Text: "xy", CursorPos: 2})
	require.True(t, r.composing)
	r.ReadOnly = true
	r.ComposeCommit("xy")
	assert.False(t, r.composing)
	assert.Equal(t, "ab", r.String())
	assert.Equal(t, "ab", r.provider.String(), "the preedit leaves the display")
}

func TestReadOnly_RichEntry(t *testing.T) {
	test.NewTempApp(t)
	e := NewRichEntry()
	changes := 0
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(400, 500))
	c := w.Canvas()
	typeString(e, "hello world again")
	e.Undo() // takes out "again"
	require.True(t, e.undo.canUndo())
	require.True(t, e.undo.canRedo())
	e.OnChanged = func() { changes++ }

	editable := c.Capture()
	e.ReadOnly = true
	e.Refresh()
	assertLooksEditable(t, c, e, editable)

	assertTakesNoEdit(t, c, e, 'x', "yz")

	// The host's toolbar.
	segs := len(e.Segments())
	e.selectAll()
	e.ApplyStyle(boldStyle())
	e.InsertImageResource(theme.Current().Icon(theme.IconNameHome))
	e.Undo()
	e.Redo()
	assert.Equal(t, "hello world ", e.String())
	assert.Len(t, e.Segments(), segs)
	assert.False(t, e.doc.styleAt(1).TextStyle.Bold)
	assert.Zero(t, changes)

	menuLabels := func() (labels []string) {
		e.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10)})
		labels = popupMenuLabels(t, c)
		c.Overlays().Remove(c.Overlays().Top())
		return labels
	}
	assert.Equal(t, []string{"Copy", "Select all"}, menuLabels())

	// The program can still replace the content, as with Entry.SetText.
	e.SetSegments([]RichTextSegment{&TextSegment{Style: RichTextStyleInline, Text: "new"}})
	assert.Equal(t, "new", e.String())

	e.ReadOnly = false
	e.TypedRune('x')
	assert.Equal(t, "xnew", e.String())
	assert.Equal(t, 1, changes)
	assert.Equal(t, []string{"Undo", "Cut", "Copy", "Paste", "Select all"}, menuLabels())
}

func TestReadOnly_SearchSelect(t *testing.T) {
	test.NewTempApp(t)
	changes := 0
	s := NewSearchSelect([]string{"apple", "pear"}, func(string) { changes++ })
	s.Selected = "apple"
	w := test.NewTempWindow(t, &bellui.Container{Layout: &fixedSizeLayout{width: 300, height: 40}, Objects: []core.CanvasObject{s}})
	w.Resize(geo.NewSize(500, 700))
	c := w.Canvas()

	editable := c.Capture()
	s.ReadOnly = true
	s.Refresh()
	assertLooksEditable(t, c, s, editable)

	tapObject(c, s)
	assert.Nil(t, c.Overlays().Top(), "a tap opens no list")
	_, pressed := s.pressShape()
	assert.False(t, pressed, "a tap that does nothing shows no press")

	// A list left open when the field became read-only.
	s.ReadOnly = false
	tapObject(c, s)
	require.NotNil(t, c.Overlays().Top())
	s.ReadOnly = true
	s.list.Select(1)
	assert.Equal(t, "apple", s.Selected)
	assert.Nil(t, c.Overlays().Top(), "the list closes")
	assert.Zero(t, changes)

	s.SetSelected("pear") // the program still sets it, as with Entry.SetText
	assert.Equal(t, "pear", s.Selected)

	s.ReadOnly = false
	tapObject(c, s)
	require.NotNil(t, c.Overlays().Top())
	s.list.Select(0)
	assert.Equal(t, "apple", s.Selected)
}
