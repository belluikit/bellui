package widget_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/flow"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// These count how often they are brought up to date. Each is an app's own widget
// that embeds one of Bellui's, made without its constructor.
type (
	drawnEntry struct {
		widget.Entry
		draws int
	}
	drawnNumericEntry struct {
		widget.NumericEntry
		draws int
	}
	drawnDateEntry struct {
		widget.DateEntry
		draws int
	}
	drawnDateTimeEntry struct {
		widget.DateTimeEntry
		draws int
	}
	drawnSearchField struct {
		widget.SearchField
		draws int
	}
	drawnSelectEntry struct {
		widget.SelectEntry
		draws int
	}
)

func (w *drawnEntry) SyncState()         { w.draws++; w.Entry.SyncState() }
func (w *drawnNumericEntry) SyncState()  { w.draws++; w.NumericEntry.SyncState() }
func (w *drawnDateEntry) SyncState()     { w.draws++; w.DateEntry.SyncState() }
func (w *drawnDateTimeEntry) SyncState() { w.draws++; w.DateTimeEntry.SyncState() }
func (w *drawnSearchField) SyncState()   { w.draws++; w.SearchField.SyncState() }
func (w *drawnSelectEntry) SyncState()   { w.draws++; w.SelectEntry.SyncState() }

func TestEntry_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnEntry
	bold := bellui.TextStyle{Bold: true}
	icon, action := theme.HomeIcon(), widget.NewIcon(theme.CancelIcon())
	checkSetters(t, []setterCase[W]{
		{"Text", func(e W) { e.SetText("Other") }, func(e W) any { return e.Text() }, "Other"},
		{"NoText", func(e W) { e.SetText("") }, func(e W) any { return e.Text() }, ""},
		{"TextSilently", func(e W) { e.SetTextSilently("Other") }, func(e W) any { return e.Text() }, "Other"},
		{"TextStyle", func(e W) { e.SetTextStyle(bold) }, func(e W) any { return e.TextStyle() }, bold},
		{"Alignment", func(e W) { e.SetAlignment(bellui.TextAlignCenter) }, func(e W) any { return e.Alignment() }, bellui.TextAlignCenter},
		{"Style", func(e W) { e.SetStyle(widget.EntryStyleOutlined) }, func(e W) any { return e.Style() }, widget.EntryStyleOutlined},
		{"Icon", func(e W) { e.SetIcon(icon) }, func(e W) any { return e.Icon() }, icon},
		{"ActionItem", func(e W) { e.SetActionItem(action) }, func(e W) any { return e.ActionItem() }, action},
		{"Password", func(e W) { e.SetPassword(true) }, func(e W) any { return e.Password() }, true},
		{"MultiLine", func(e W) { e.SetMultiLine(true) }, func(e W) any { return e.MultiLine() }, true},
		{"ReadOnly", func(e W) { e.SetReadOnly(true) }, func(e W) any { return e.ReadOnly() }, true},
	}, func() W {
		e := &drawnEntry{}
		e.ExtendBaseWidget(e)
		e.SetText("Some words")
		return e
	}, func(e W) *int { return &e.draws })

	placeHolder := func(e W) { e.SetPlaceHolder("Name") }
	checkSetters(t, []setterCase[W]{
		{"PlaceHolder", placeHolder, func(e W) any { return e.PlaceHolder() }, "Name"},
	}, func() W {
		e := &drawnEntry{}
		e.ExtendBaseWidget(e)
		return e
	}, func(e W) *int { return &e.draws })
}

func TestEntry_SettersOfALongText(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnEntry
	checkSetters(t, []setterCase[W]{
		{"Wrapping", func(e W) { e.SetWrapping(bellui.TextWrapOff) }, func(e W) any { return e.Wrapping() }, bellui.TextWrapOff},
	}, func() W {
		e := &drawnEntry{}
		e.ExtendBaseWidget(e)
		e.SetMultiLine(true)
		e.SetWrapping(bellui.TextWrapWord)
		e.SetText("Some words that need more than the three rows an entry has at first")
		return e
	}, func(e W) *int { return &e.draws })

	checkSetters(t, []setterCase[W]{
		{"Scroll", func(e W) { e.SetScroll(bellui.ScrollNone) }, func(e W) any { return e.Scroll() }, bellui.ScrollNone},
	}, func() W {
		e := &drawnEntry{}
		e.ExtendBaseWidget(e)
		e.SetMultiLine(true)
		e.SetWrapping(bellui.TextWrapOff)
		e.SetText("one\ntwo\nthree\nfour\nfive")
		return e
	}, func(e W) *int { return &e.draws })

	danger := []widget.StyleRun{{Text: "one", ColorName: theme.ColorNameError}}
	red := func(line string, _ int) ([]widget.StyleRun, int) {
		return []widget.StyleRun{{Text: line, ColorName: theme.ColorNameError}}, 0
	}
	overlay := func(row int) []widget.StyleRun {
		if row == 0 {
			return danger
		}
		return nil
	}
	marks := map[int]bool{1: true}
	hidden := []widget.LineRange{{Start: 1, End: 2}}
	checkSetters(t, []setterCase[W]{
		{"HighlightedRow", func(e W) { e.SetHighlightedRow(1) }, func(e W) any { return e.HighlightedRow() }, 1},
		{"BreakpointLines", func(e W) { e.SetBreakpointLines(marks) }, func(e W) any { return e.BreakpointLines() }, marks},
		{"SuppressGutter", func(e W) { e.SetSuppressGutter(true) }, func(e W) any { return e.SuppressGutter() }, true},
		{"LineHighlighter", func(e W) { e.SetLineHighlighter(red) }, func(e W) any { return e.LineHighlighter() != nil }, true},
		{"StyleOverlay", func(e W) { e.SetStyleOverlayForRow(overlay) }, func(e W) any { return e.StyleOverlayForRow() != nil }, true},
		{"MinRowsVisible", func(e W) { e.SetMinRowsVisible(2) }, func(W) any { return nil }, nil},
		{"HiddenRanges", func(e W) { e.SetHiddenRanges(hidden) }, func(e W) any { return e.HiddenRanges() }, hidden},
	}, func() W {
		e := &drawnEntry{}
		e.ExtendBaseWidget(e)
		e.SetMultiLine(true)
		e.SetHighlightedRow(-1)
		e.SetLineHighlighter(func(string, int) ([]widget.StyleRun, int) { return nil, 0 })
		e.SetText("one\ntwo\nthree\nfour")
		return e
	}, func(e W) *int { return &e.draws })
}

// A check of the text shows at once, with a border, an icon or neither.
func TestEntry_ValidatorSetters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnEntry
	bad := func(string) error { return errors.New("no") }
	made := func(more func(e W)) func() W {
		return func() W {
			e := &drawnEntry{}
			e.ExtendBaseWidget(e)
			more(e)
			return e
		}
	}
	isBad := func(e W) any { return e.Validator()("") != nil }
	checkSetters(t, []setterCase[W]{
		{"Validate", func(e W) { e.SetValidator(bad) }, isBad, true},
	}, made(func(e W) { e.SetAlwaysShowValidationError(true) }), func(e W) *int { return &e.draws })
	checkSetters(t, []setterCase[W]{
		{"AlwaysShowValidationError", func(e W) { e.SetAlwaysShowValidationError(true) }, func(e W) any { return e.AlwaysShowValidationError() }, true},
		{"ValidateWithBorder", func(e W) { e.SetAlwaysShowValidationError(true); e.SetValidateWithBorder(true) }, func(e W) any { return e.ValidateWithBorder() }, true},
	}, made(func(e W) { e.SetValidator(bad) }), func(e W) *int { return &e.draws })
	checkSetters(t, []setterCase[W]{
		{"ValidateWithBorder", func(e W) { e.SetValidateWithBorder(true) }, func(e W) any { return e.ValidateWithBorder() }, true},
	}, made(func(e W) { e.SetValidator(bad); e.SetAlwaysShowValidationError(true) }), func(e W) *int { return &e.draws })
}

func TestTextEntries_Setters(t *testing.T) {
	test.NewTempApp(t)
	day := time.Date(2026, 3, 4, 5, 6, 0, 0, time.Local)

	type D = *drawnDateEntry
	checkSetters(t, []setterCase[D]{
		{"Selected", func(e D) { e.SetSelected(day) }, func(e D) any { return e.Selected() }, day},
		{"SelectedSilently", func(e D) { e.SetSelectedSilently(day) }, func(e D) any { return e.Selected() }, day},
	}, func() D {
		e := &drawnDateEntry{}
		e.ExtendBaseWidget(e)
		return e
	}, func(e D) *int { return &e.draws })

	type DT = *drawnDateTimeEntry
	checkSetters(t, []setterCase[DT]{
		{"Selected", func(e DT) { e.SetSelected(day) }, func(e DT) any { return e.Selected() }, day},
	}, func() DT {
		e := &drawnDateTimeEntry{}
		e.ExtendBaseWidget(e)
		e.SetSelected(day.Add(12 * time.Hour))
		return e
	}, func(e DT) *int { return &e.draws })

	type S = *drawnSearchField
	checkSetters(t, []setterCase[S]{
		{"Text", func(e S) { e.SetText("query") }, func(e S) any { return e.Text() }, "query"},
	}, func() S {
		e := &drawnSearchField{}
		e.ExtendBaseWidget(e)
		return e
	}, func(e S) *int { return &e.draws })

	type O = *drawnSelectEntry
	checkSetters(t, []setterCase[O]{
		{"Text", func(e O) { e.SetText("b") }, func(e O) any { return e.Text() }, "b"},
	}, func() O {
		e := &drawnSelectEntry{}
		e.ExtendBaseWidget(e)
		e.SetOptions([]string{"a", "b"})
		return e
	}, func(e O) *int { return &e.draws })

	type N = *drawnNumericEntry
	checkSetters(t, []setterCase[N]{
		{"LocaleFormat", func(e N) { e.SetLocaleFormat(true) }, func(e N) any { return e.LocaleFormat() }, true},
	}, func() N {
		e := &drawnNumericEntry{}
		e.ExtendBaseWidget(e)
		e.SetText("1234567")
		return e
	}, func(e N) *int { return &e.draws })
}

// The settings that only change what the user can do are kept, and draw nothing.
func TestTextEntries_SettingsThatDrawNothing(t *testing.T) {
	test.NewTempApp(t)
	e := &drawnEntry{}
	e.ExtendBaseWidget(e)
	n := &drawnNumericEntry{}
	n.ExtendBaseWidget(n)
	d := &drawnDateTimeEntry{}
	d.ExtendBaseWidget(d)
	w := test.NewTempWindow(t, container.NewVBox(e, n, d))
	test.Frame(w.Canvas())
	e.draws, n.draws, d.draws = 0, 0, 0

	e.SetDeferTextSync(true)
	e.SetProtectedRanges([]widget.ProtectedRange{{}})
	d.SetUse24Hour(true)
	n.SetAllowNegative(true)
	test.Frame(w.Canvas())
	assert.True(t, e.DeferTextSync())
	assert.Len(t, e.ProtectedRanges(), 1)
	assert.True(t, n.AllowNegative())
	assert.True(t, d.Use24Hour())
	assert.Zero(t, d.draws)
	assert.Zero(t, e.draws)
	assert.Zero(t, n.draws)
}

func TestTextEntries_Report(t *testing.T) {
	test.NewTempApp(t)
	type say = func(string, ...any)
	onString := func(s say) func(string) { return func(v string) { s("%s", v) } }
	onDate := func(s say) func(time.Time) { return func(v time.Time) { s("%s", v.Format("2006-01-02 15:04")) } }
	day := time.Date(2026, 3, 4, 5, 6, 0, 0, time.Local)

	e := widget.NewEntry()
	checkReports(t, report{
		"Entry", func(s say) { e.SetOnChanged(onString(s)) }, func(s say) func() { return e.AddChangedListener(onString(s)) },
		func() { e.SetText("x") }, func() { e.SetTextSilently("") }, "x",
	})
	f := widget.NewSearchField(nil)
	checkReports(t, report{
		"SearchField", func(s say) { f.SetOnChanged(onString(s)) }, func(s say) func() { return f.AddChangedListener(onString(s)) },
		func() { f.SetText("x") }, func() { f.SetTextSilently("") }, "x",
	})
	d := widget.NewDateEntry()
	checkReports(t, report{
		"DateEntry", func(s say) { d.SetOnChanged(onDate(s)) }, func(s say) func() { return d.AddChangedListener(onDate(s)) },
		func() { d.SetSelected(day) }, func() { d.SetSelectedSilently(time.Time{}) }, "2026-03-04 05:06",
	})
	dt := widget.NewDateTimeEntry()
	checkReports(t, report{
		"DateTimeEntry", func(s say) { dt.SetOnChanged(onDate(s)) }, func(s say) func() { return dt.AddChangedListener(onDate(s)) },
		func() { dt.SetSelected(day) }, func() { dt.SetSelectedSilently(time.Time{}) }, "2026-03-04 05:06",
	})
	n := widget.NewNumericEntry()
	onFloat := func(s say) func(float64) { return func(v float64) { s("%v", v) } }
	checkReports(t, report{
		"NumericEntry", func(s say) { n.SetOnValueChanged(onFloat(s)) }, func(s say) func() { return n.AddValueChangedListener(onFloat(s)) },
		func() { n.SetText("5") }, func() { n.SetTextSilently("") }, "5",
	})
}

func TestTextEntries_Events(t *testing.T) {
	test.NewTempApp(t)
	enter := &event.KeyEvent{Name: event.KeyReturn}
	text := func(say func()) func(string) { return func(string) { say() } }
	plain := func(say func()) func() { return say }

	e := widget.NewEntry()
	checkEvent(t, "Submitted", e.OnSubmitted, e.SetOnSubmitted, e.AddSubmittedListener, text, func() { e.TypedKey(enter) })
	checkEvent(t, "Escape", e.OnEscape, e.SetOnEscape, e.AddEscapeListener, plain, func() { e.TypedKey(&event.KeyEvent{Name: event.KeyEscape}) })
	c := widget.NewEntry()
	c.SetText("ab")
	checkEvent(t, "CursorChanged", c.OnCursorChanged, c.SetOnCursorChanged, c.AddCursorChangedListener, plain, func() {
		c.SetCursorColumn(1 - c.CursorColumn())
	})
	s := widget.NewSearchField(nil)
	checkEvent(t, "Searched", s.OnSearched, s.SetOnSearched, s.AddSearchedListener, text, func() { s.TypedKey(enter) })
	p := widget.NewCompletionPopup(test.NewTempWindow(t, widget.NewLabel("")).Canvas(), []widget.CompletionItem{{Text: "a"}})
	checkEvent(t, "CompletionPopup", p.OnSelected, p.SetOnSelected, p.AddSelectedListener,
		func(say func()) func(int, widget.CompletionItem) { return func(int, widget.CompletionItem) { say() } },
		func() { p.TypedKey(enter) })
}

// Setting the cursor where it is, or past the text, reports only a real move.
func TestEntry_CursorChangedOnlyOnAMove(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewMultiLineEntry()
	e.SetText("one\ntwo")
	n := 0
	e.SetOnCursorChanged(func() { n++ })
	e.SetCursorRowColumn(1, 2)
	assert.Equal(t, 1, n)
	e.SetCursorRowColumn(1, 2)
	e.Refresh()
	assert.Equal(t, 1, n)
	e.SetCursorRowColumn(9, 9)
	assert.Equal(t, [2]int{1, 3}, [2]int{e.CursorRow(), e.CursorColumn()}, "kept inside the text")
	assert.Equal(t, 2, n)
}

// A binding does not depend on the handler of the app, nor touch it (#2225).
func TestBindEntry_KeepsUpdatingAfterSetOnChanged(t *testing.T) {
	test.NewTempApp(t)
	name := flow.New("")
	e := widget.NewEntry()
	widget.BindEntry(e, name)
	e.SetText("one")
	assert.Equal(t, "one", name.Get())
	n := 0
	e.SetOnChanged(func(s string) {
		n++
		assert.Equal(t, s, name.Get(), "the value is written first")
	})
	e.SetText("two")
	assert.Equal(t, "two", name.Get())
	name.Set("three")
	assert.Equal(t, "three", e.Text())
	assert.Equal(t, 2, n)
}

func TestBindEntry_UnbindLeavesTheHandler(t *testing.T) {
	test.NewTempApp(t)
	name := flow.New("")
	e := widget.NewEntry()
	unbind := widget.BindEntry(e, name)
	n := 0
	e.SetOnChanged(func(string) { n++ })
	unbind()
	e.SetText("two")
	assert.Equal(t, 1, n, "the app's handler is still there")
	assert.Empty(t, name.Get())
	name.Set("three")
	assert.Equal(t, "two", e.Text())
}

func TestBindEntry_WithDeferredText(t *testing.T) {
	test.NewTempApp(t)
	name := flow.New("a")
	e := widget.NewMultiLineEntry()
	e.SetDeferTextSync(true)
	widget.BindEntry(e, name)
	test.NewTempWindow(t, e)
	e.TypedKey(&event.KeyEvent{Name: event.KeyEnd})
	e.TypedRune('b')
	require.Equal(t, "ab", e.Text(), "the text as it shows")
	require.Equal(t, "a", name.Get(), "not reported yet")
	name.Set("c")
	assert.Equal(t, "c", e.Text())
	assert.Equal(t, "c", name.Get())
}

func TestEntry_SilentSetterLeavesBoundDataAlone(t *testing.T) {
	test.NewTempApp(t)
	text := binding.NewString()
	e := widget.NewEntryWithData(text)
	e.SetTextSilently("x")
	got, err := text.Get()
	assert.NoError(t, err)
	assert.Empty(t, got)
}

// Text typed but not reported yet is dropped by SetText, also for the text that
// was reported last.
func TestEntry_DeferredText(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewMultiLineEntry()
	e.SetDeferTextSync(true)
	e.SetText("a")
	test.NewTempWindow(t, e)
	var heard []string
	e.SetOnChanged(func(s string) { heard = append(heard, s) })
	end := &event.KeyEvent{Name: event.KeyEnd}

	e.TypedKey(end)
	e.TypedRune('b')
	assert.Equal(t, "ab", e.Text())
	e.SetText("a")
	assert.Equal(t, "a", e.Text())

	heard = nil
	e.TypedKey(end)
	e.TypedRune('c')
	assert.Empty(t, heard)
	e.SetDeferTextSync(false)
	assert.Equal(t, []string{"ac"}, heard, "nothing holds the edit back any more")
}

func TestEntry_UndoChecksTheText(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewEntry()
	e.SetValidator(func(s string) error {
		if s != "" {
			return errors.New("must be empty")
		}
		return nil
	})
	var last error
	e.SetOnValidationChanged(func(err error) { last = err })
	e.TypedRune('x')
	assert.Error(t, last)
	e.Undo()
	assert.Empty(t, e.Text())
	assert.NoError(t, last)
}

// The app's action item gives way to the widget's own when it is taken away.
func TestEntry_SetActionItemNilRestoresItsOwn(t *testing.T) {
	test.NewTempApp(t)
	d := widget.NewDateEntry()
	w := test.NewTempWindow(t, d)
	test.Frame(w.Canvas())
	was := w.Canvas().Capture()
	d.SetActionItem(widget.NewIcon(theme.HomeIcon()))
	test.Frame(w.Canvas())
	require.NotEqual(t, was, w.Canvas().Capture())
	d.SetActionItem(nil)
	test.Frame(w.Canvas())
	assert.Equal(t, was, w.Canvas().Capture())
}

// A form shows the error of an entry that got its validator after the form.
func TestForm_ShowsTheErrorOfAValidatorSetLater(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewEntry()
	e.SetText("x")
	f := widget.NewForm(widget.NewFormItem("Name", e))
	w := test.NewTempWindow(t, f)
	test.Frame(w.Canvas())
	was := f.MinSize().Height
	e.SetAlwaysShowValidationError(true)
	e.SetValidator(func(string) error { return errors.New("no") })
	w.Canvas().Focus(e)
	test.Type(e, "y")
	w.Canvas().Unfocus()
	test.Frame(w.Canvas())
	assert.Greater(t, f.MinSize().Height, was, "a line for the error")
}

func TestDateEntry_LimitsCheckTheDate(t *testing.T) {
	test.NewTempApp(t)
	day := time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local)
	d, dt := widget.NewDateEntry(), widget.NewDateTimeEntry()
	d.SetSelected(day)
	dt.SetSelected(day)
	for _, e := range []interface {
		SetMin(time.Time)
		SetMax(time.Time)
		Validate() error
	}{d, dt} {
		assert.NoError(t, e.Validate())
		e.SetMin(day.AddDate(0, 0, 1))
		assert.Error(t, e.Validate())
		e.SetMin(time.Time{})
		assert.NoError(t, e.Validate())
		e.SetMax(day.AddDate(0, 0, -1))
		assert.Error(t, e.Validate())
	}
}

// The app's validator is checked besides the widget's own.
func TestNumericEntry_ValidatorAddsToItsOwn(t *testing.T) {
	test.NewTempApp(t)
	n := widget.NewNumericEntry()
	n.SetText("5")
	n.SetValidator(func(s string) error {
		if s == "7" {
			return errors.New("not 7")
		}
		return nil
	})
	assert.NoError(t, n.Validate())
	n.SetText("7")
	assert.Error(t, n.Validate())
	n.SetText("5")
	assert.Equal(t, [2]float64{math.Inf(-1), math.Inf(1)}, [2]float64{n.Min(), n.Max()})
	n.SetMin(6)
	assert.Error(t, n.Validate(), "its own check still counts")
	n.SetMin(math.Inf(-1))
	assert.NoError(t, n.Validate())
	n.SetMax(4)
	assert.Error(t, n.Validate())
}

// As many items as before, or another title, are drawn anew.
func TestCompletionPopup_ShowsNewItems(t *testing.T) {
	test.NewTempApp(t)
	show := func(change func(p *widget.CompletionPopup)) (before, after any) {
		w := test.NewTempWindow(t, widget.NewLabel(""))
		w.Resize(geo.NewSize(300, 300))
		p := widget.NewCompletionPopup(w.Canvas(), []widget.CompletionItem{{Text: "one"}, {Text: "two"}})
		p.SetTitle("Words")
		p.ShowAtCaret(geo.NewRectangle(20, 20, 1, 16))
		test.Frame(w.Canvas())
		before = w.Canvas().Capture()
		change(p)
		test.Frame(w.Canvas())
		return before, w.Canvas().Capture()
	}
	for name, change := range map[string]func(p *widget.CompletionPopup){
		"items":  func(p *widget.CompletionPopup) { p.SetItems([]widget.CompletionItem{{Text: "six"}, {Text: "ten"}}) },
		"title":  func(p *widget.CompletionPopup) { p.SetTitle("Terms") },
		"height": func(p *widget.CompletionPopup) { p.SetMaxVisibleRows(1) },
	} {
		before, after := show(change)
		assert.NotEqual(t, before, after, name)
		_, again := show(change)
		assert.Equal(t, after, again, name)
	}
}

func TestTextEntries_KeepTheirOwnLists(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewMultiLineEntry()
	lines := map[int]bool{1: true}
	e.SetBreakpointLines(lines)
	lines[2] = true
	e.BreakpointLines()[3] = true
	assert.Equal(t, map[int]bool{1: true}, e.BreakpointLines())

	ranges := []widget.LineRange{{Start: 1, End: 2}}
	e.SetHiddenRanges(ranges)
	ranges[0].End = 5
	e.HiddenRanges()[0].End = 6
	assert.Equal(t, []widget.LineRange{{Start: 1, End: 2}}, e.HiddenRanges())
}

// An entry nobody has drawn takes pointer and key events, as a test of an app sends.
func TestEntry_EventsBeforeItIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewMultiLineEntry()
	e.SetText("one\ntwo")
	at := &event.PointEvent{Position: geo.NewPos(5, 5)}
	assert.NotPanics(t, func() {
		e.Tapped(at)
		e.DoubleTapped(at)
		e.Dragged(&event.DragEvent{PointEvent: *at, Dragged: geo.NewDelta(3, 0)})
		e.DragEnd()
		e.TypedKey(&event.KeyEvent{Name: event.KeyPageDown})
		e.TypedRune('x')
		e.FocusGained()
		e.FocusLost()
	})
	var _ core.Widget = e
}

func TestEntry_SetKeepSelectionVisible(t *testing.T) {
	test.NewTempApp(t)
	e := &drawnEntry{}
	e.ExtendBaseWidget(e)
	e.SetText("Some words")
	c := test.NewTempWindow(t, e).Canvas()
	e.Select(0, 0, 0, 4)
	test.Frame(c)
	none := c.Capture()
	e.SetKeepSelectionVisible(true)
	test.Frame(c)
	assert.NotEqual(t, none, c.Capture())
	e.draws = 0
	e.SetKeepSelectionVisible(true)
	test.Frame(c)
	assert.Zero(t, e.draws)
	e.SetKeepSelectionVisible(false)
	test.Frame(c)
	assert.Equal(t, none, c.Capture())
}

func TestEntry_SetCursorRowColumnShows(t *testing.T) {
	test.NewTempApp(t)
	e := &drawnEntry{}
	e.ExtendBaseWidget(e)
	e.SetText("Some words")
	c := test.NewTempWindow(t, e).Canvas()
	c.Focus(e)
	test.Frame(c)
	before := c.Capture()
	e.SetCursorRowColumn(0, 5)
	test.Frame(c)
	assert.NotEqual(t, before, c.Capture())
	e.draws = 0
	e.SetCursorRowColumn(0, 5)
	test.Frame(c)
	assert.Zero(t, e.draws)
}

// SetText clears the selection, also with the text the entry has.
func TestEntry_SetTheSameTextClearsTheSelection(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewEntry()
	e.SetText("Some words")
	e.SetKeepSelectionVisible(true)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(200, 60)) // wide enough not to scroll
	c := w.Canvas()
	test.Frame(c)
	before := c.Capture()
	e.Select(0, 0, 0, 4)
	test.Frame(c)
	require.NotEqual(t, before, c.Capture())
	e.SetText("Some words")
	test.Frame(c)
	assert.Empty(t, e.SelectedText())
	assert.Equal(t, before, c.Capture())
}

func TestDateEntry_TheSameLimitsDrawNothing(t *testing.T) {
	test.NewTempApp(t)
	day := time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local)
	d, dt := &drawnDateEntry{}, &drawnDateTimeEntry{}
	d.ExtendBaseWidget(d)
	dt.ExtendBaseWidget(dt)
	w := test.NewTempWindow(t, container.NewVBox(d, dt))
	n := 0
	for _, e := range []interface {
		SetMin(time.Time)
		SetMax(time.Time)
		SetValidator(bellui.StringValidator)
	}{d, dt} {
		e.SetValidator(func(string) error { n++; return nil })
		e.SetMin(day)
		e.SetMax(day)
	}
	d.SetSelected(day)
	dt.SetSelected(day)
	test.Frame(w.Canvas())
	n, d.draws, dt.draws = 0, 0, 0
	d.SetMin(day)
	d.SetMax(day)
	dt.SetMin(day)
	dt.SetMax(day)
	test.Frame(w.Canvas())
	assert.Zero(t, n, "nothing to check again")
	assert.Zero(t, d.draws+dt.draws)
}

func TestBindEntry_ComparesTheTextThatShows(t *testing.T) {
	test.NewTempApp(t)
	name := flow.New("a")
	e := widget.NewMultiLineEntry()
	e.SetDeferTextSync(true)
	widget.BindEntry(e, name)
	test.NewTempWindow(t, e)
	e.SetTextSilently("b")
	e.TypedKey(&event.KeyEvent{Name: event.KeyEnd})
	e.TypedRune('c')
	require.Equal(t, "bc", e.Text())
	name.Set("b")
	assert.Equal(t, "b", e.Text())
}
