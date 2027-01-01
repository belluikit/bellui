package widget_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

type (
	drawnHyperlink struct {
		widget.Hyperlink
		draws int
	}
	drawnRichText struct {
		widget.RichText
		draws int
	}
	drawnRichEntry struct {
		widget.RichEntry
		draws int
	}
	drawnTextGrid struct {
		widget.TextGrid
		draws int
	}
)

func (w *drawnHyperlink) SyncState() { w.draws++ }

func (w *drawnRichText) SyncState() {
	w.draws++
	w.RichText.SyncState()
}

func (w *drawnRichEntry) SyncState() { w.draws++ }
func (w *drawnTextGrid) SyncState()  { w.draws++ }

func plain(text string) *widget.TextSegment {
	return &widget.TextSegment{Style: widget.RichTextStyleInline, Text: text}
}

func TestHyperlink_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnHyperlink
	bold := bellui.TextStyle{Bold: true}
	font := theme.TextMonospaceFont()
	checkSetters(t, []setterCase[W]{
		{"Text", func(h W) { h.SetText("Other") }, func(h W) any { return h.Text() }, "Other"},
		{"NoText", func(h W) { h.SetText("") }, func(h W) any { return h.Text() }, ""},
		{"Alignment", func(h W) { h.SetAlignment(bellui.TextAlignTrailing) }, func(h W) any { return h.Alignment() }, bellui.TextAlignTrailing},
		{"Wrapping", func(h W) { h.SetWrapping(bellui.TextWrapWord) }, func(h W) any { return h.Wrapping() }, bellui.TextWrapWord},
		{"Truncation", func(h W) { h.SetTruncation(bellui.TextTruncateEllipsis) }, func(h W) any { return h.Truncation() }, bellui.TextTruncateEllipsis},
		{"TextStyle", func(h W) { h.SetTextStyle(bold) }, func(h W) any { return h.TextStyle() }, bold},
		{"SizeName", func(h W) { h.SetSizeName(theme.SizeNameHeadingText) }, func(h W) any { return h.SizeName() }, theme.SizeNameHeadingText},
		{"ColorName", func(h W) { h.SetColorName(theme.ColorNameError) }, func(h W) any { return h.ColorName() }, theme.ColorNameError},
		{"FontSource", func(h W) { h.SetFontSource(font) }, func(h W) any { return h.FontSource() }, font},
	}, func() W {
		h := &drawnHyperlink{}
		h.ExtendBaseWidget(h)
		h.SetText("A link wider than its window")
		return h
	}, func(h W) *int { return &h.draws })
}

// The line under a link and the ring round it follow the text, also when the link
// itself keeps its size.
func TestHyperlink_TheLineUnderItFollowsTheText(t *testing.T) {
	test.NewTempApp(t)
	show := func(h *widget.Hyperlink) core.Canvas {
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(200, 40), h))
		test.Frame(w.Canvas())
		h.HoverIn(&event.HoverEvent{PointEvent: event.PointEvent{Position: geo.NewPos(12, 20)}})
		h.FocusGained()
		test.Frame(w.Canvas())
		return w.Canvas()
	}
	h := widget.NewHyperlink("Go", nil)
	c := show(h)
	h.SetText("Go there")
	test.Frame(c)
	assert.Equal(t, show(widget.NewHyperlink("Go there", nil)).Capture(), c.Capture())
}

func TestHyperlink_URL(t *testing.T) {
	test.NewTempApp(t)
	u, err := url.Parse("https://example.com/a")
	require.NoError(t, err)
	h := widget.NewHyperlink("Go", nil)
	assert.Nil(t, h.URL())
	h.SetURL(u)
	assert.Same(t, u, h.URL())
	assert.Error(t, h.SetURLFromString("http://bad host/%zz"))
	assert.Same(t, u, h.URL(), "a string that is no URL leaves it")
}

func TestHyperlink_TappedHandlerAndListeners(t *testing.T) {
	test.NewTempApp(t)
	var got []string
	say := func(s string) func() { return func() { got = append(got, s) } }
	h := widget.NewHyperlink("Go", nil)
	w := test.NewTempWindow(t, h)
	test.Frame(w.Canvas())
	on := &event.PointEvent{Position: geo.NewPos(12, 12)}

	remove := h.AddTappedListener(say("a"))
	h.AddTappedListener(say("b"))
	h.SetOnTapped(say("handler"))
	want := []string{"handler", "a", "b"}
	h.Tapped(on)
	assert.Equal(t, want, got)
	got = nil
	h.TypedKey(&event.KeyEvent{Name: event.KeySpace})
	assert.Equal(t, want, got)
	got = nil
	h.PerformAccessibleAction(core.ActionPress)
	assert.Equal(t, want, got, "a screen reader's press calls the handler, and doesn't open the URL")

	got = nil
	remove()
	h.SetOnTapped(nil)
	assert.Nil(t, h.OnTapped())
	h.Tapped(on)
	assert.Equal(t, []string{"b"}, got)
}

// openedURLs is an app that keeps the URLs it is asked to open.
type openedURLs struct {
	bellui.App
	got []string
}

func (a *openedURLs) OpenURL(u *url.URL) error {
	a.got = append(a.got, u.String())
	return nil
}

func TestHyperlink_AHandlerTakesThePlaceOfTheURL(t *testing.T) {
	app := &openedURLs{App: test.NewTempApp(t)}
	bellui.SetCurrentApp(app)
	h := widget.NewHyperlink("Go", nil)
	require.NoError(t, h.SetURLFromString("https://example.com/a"))
	h.AddTappedListener(func() {})
	h.PerformAccessibleAction(core.ActionPress)
	assert.Equal(t, []string{"https://example.com/a"}, app.got, "a listener leaves the URL")
	h.SetOnTapped(func() {})
	h.PerformAccessibleAction(core.ActionPress)
	assert.Len(t, app.got, 1)
}

func TestRichText_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnRichText
	segments := []widget.RichTextSegment{plain("Other\nlines"), &widget.SeparatorSegment{}, plain("last")}
	checkSetters(t, []setterCase[W]{
		{"Segments", func(r W) { r.SetSegments(segments) }, func(r W) any { return r.Segments() }, segments},
		{"NoSegments", func(r W) { r.SetSegments(nil) }, func(r W) any { return len(r.Segments()) }, 0},
		{"Wrapping", func(r W) { r.SetWrapping(bellui.TextWrapWord) }, func(r W) any { return r.Wrapping() }, bellui.TextWrapWord},
		{"Truncation", func(r W) { r.SetTruncation(bellui.TextTruncateEllipsis) }, func(r W) any { return r.Truncation() }, bellui.TextTruncateEllipsis},
		{"ScrollBoth", func(r W) { r.SetScroll(bellui.ScrollBoth) }, func(r W) any { return r.Scroll() }, bellui.ScrollBoth},
		{"ScrollVertical", func(r W) { r.SetScroll(bellui.ScrollVerticalOnly) }, func(r W) any { return r.Scroll() }, bellui.ScrollVerticalOnly},
		{"RowHighlighter", func(r W) {
			if r.RowHighlighter() == nil { // two functions can't be compared
				r.SetRowHighlighter(redRows)
			}
		}, func(r W) any { return r.RowHighlighter() != nil }, true},
		{"Selectable", func(r W) { r.SetSelectable(true) }, func(r W) any { return r.Selectable() }, true},
	}, func() W {
		r := &drawnRichText{}
		r.ExtendBaseWidget(r)
		r.SetScroll(bellui.ScrollNone)
		r.SetSegments([]widget.RichTextSegment{plain("A line of text wider than the window\nand another\nand more\nand more\nand more")})
		return r
	}, func(r W) *int { return &r.draws })
}

var highlightedText = "one\ntwo\nthree"

// redRows colours the rows of highlightedText and of the setters' text red.
func redRows(row int) []widget.StyleRun {
	rows := []string{"A line of text wider than the window", "and another", "and more", "and more", "and more"}
	return []widget.StyleRun{{Text: rows[row], ForegroundColor: color.NRGBA{R: 200, A: 255}}}
}

func TestRichText_SettersOfAHighlightedText(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnRichText
	make := func(numbers bool) func() W {
		return func() W {
			r := &drawnRichText{}
			r.ExtendBaseWidget(r)
			r.SetScroll(bellui.ScrollNone)
			r.SetSegments([]widget.RichTextSegment{plain(highlightedText)})
			rows := strings.Split(highlightedText, "\n")
			r.SetRowHighlighter(func(row int) []widget.StyleRun {
				return []widget.StyleRun{{Text: rows[row], ForegroundColor: color.NRGBA{B: 200, A: 255}}}
			})
			r.SetShowLineNumbers(numbers)
			return r
		}
	}
	draws := func(r W) *int { return &r.draws }
	checkSetters(t, []setterCase[W]{
		{"ShowLineNumbers", func(r W) { r.SetShowLineNumbers(true) }, func(r W) any { return r.ShowLineNumbers() }, true},
		{"NoRowHighlighter", func(r W) { r.SetRowHighlighter(nil) }, func(r W) any { return r.RowHighlighter() == nil }, true},
	}, make(false), draws)
	checkSetters(t, []setterCase[W]{
		{"BreakpointLines", func(r W) { r.SetBreakpointLines(map[int]bool{2: true}) }, func(r W) any { return r.BreakpointLines() }, map[int]bool{2: true}},
		{"HighlightedRow", func(r W) { r.SetHighlightedRow(2) }, func(r W) any { return r.HighlightedRow() }, 2},
		{"NoLineNumbers", func(r W) { r.SetShowLineNumbers(false) }, func(r W) any { return r.ShowLineNumbers() }, false},
	}, make(true), draws)
}

func highlighted(text string) *widget.RichText {
	r := widget.NewRichTextWithText(text)
	rows := strings.Split(text, "\n")
	r.SetRowHighlighter(func(row int) []widget.StyleRun {
		return []widget.StyleRun{{Text: rows[row], ForegroundColor: color.NRGBA{B: 200, A: 255}}}
	})
	return r
}

// The coloured text used to take the place of the scroller, so nothing scrolled.
func TestRichText_HighlightedTextScrolls(t *testing.T) {
	test.NewTempApp(t)
	for _, virtualize := range []bool{false, true} {
		r := highlighted(strings.Repeat("A line\n", 60) + "the end")
		r.SetScroll(bellui.ScrollBoth)
		r.SetVirtualize(virtualize)
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), r))
		c := w.Canvas()
		test.Frame(c)
		top := c.Capture()
		test.Scroll(c, geo.NewPos(20, 20), 0, -300)
		test.Frame(c)
		assert.NotEqual(t, top, c.Capture(), "virtualize %v", virtualize)
	}
}

// A widget that extends RichText has one renderer, its own. Its rows used to be
// laid out, and followed the scroll offset, in a second one that nothing draws.
func TestRichText_ExtendedDrawsWhatItLaysOut(t *testing.T) {
	test.NewTempApp(t)
	long := strings.Repeat("A line\n", 300) + "the end"
	show := func(r core.Widget) core.Canvas {
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), r))
		test.Frame(w.Canvas())
		return w.Canvas()
	}
	set := func(r *widget.RichText) {
		r.SetScroll(bellui.ScrollBoth)
		r.SetVirtualize(true)
		r.SetSegments([]widget.RichTextSegment{plain(long)})
	}
	alone := widget.NewRichText()
	set(alone)
	extended := &drawnRichText{}
	extended.ExtendBaseWidget(extended)
	set(&extended.RichText)
	want, got := show(alone), show(extended)
	assert.Equal(t, want.Capture(), got.Capture())
	for _, c := range []core.Canvas{want, got} {
		test.Scroll(c, geo.NewPos(20, 20), 0, -2000)
		test.Frame(c)
	}
	assert.Equal(t, want.Capture(), got.Capture(), "scrolled")
}

// The coloured text used to take the place of the selection too.
func TestRichText_HighlightedTextShowsItsSelection(t *testing.T) {
	test.NewTempApp(t)
	r := highlighted("one\ntwo")
	r.SetSelectable(true)
	w := test.NewTempWindow(t, r)
	c := w.Canvas()
	test.Frame(c)
	test.Drag(c, geo.NewPos(14, 20), 20, 0) // focuses it: a selection shows in focused text only
	test.Frame(c)
	before := c.Capture()
	r.SetAccessibleSelection(0, 3)
	test.Frame(c)
	assert.Equal(t, "one", r.SelectedText())
	assert.NotEqual(t, before, c.Capture())
}

// Laying out the rows doesn't move what is drawn over them.
func TestRichText_HighlightFollowsTheWidth(t *testing.T) {
	test.NewTempApp(t)
	for _, align := range []bellui.TextAlign{bellui.TextAlignLeading, bellui.TextAlignTrailing} {
		show := func() (*widget.RichText, core.Canvas) {
			r := highlighted("one\ntwo")
			r.Segments()[0].(*widget.TextSegment).Style.Alignment = align
			r.SetHighlightedRow(2 * int(1-min(align, 1))) // the first case only
			w := test.NewTempWindow(t, r)
			w.Resize(geo.NewSize(80, 80))
			test.Frame(w.Canvas())
			w.Resize(geo.NewSize(140, 80))
			test.Frame(w.Canvas())
			return r, w.Canvas()
		}
		_, c := show()
		r, want := show()
		r.Refresh()
		test.Frame(want)
		assert.Equal(t, want.Capture(), c.Capture(), "alignment %d", align)
	}
}

func TestRichText_GutterWidthIsUpToDate(t *testing.T) {
	test.NewTempApp(t)
	r := widget.NewRichTextWithText("one")
	r.SetRowHighlighter(func(int) []widget.StyleRun { return nil })
	w := test.NewTempWindow(t, r)
	test.Frame(w.Canvas())
	assert.Zero(t, r.GutterWidth())
	r.SetShowLineNumbers(true)
	assert.NotZero(t, r.GutterWidth())
	r.SetShowLineNumbers(false)
	assert.Zero(t, r.GutterWidth())
}

func TestRichText_ListsAreCopies(t *testing.T) {
	test.NewTempApp(t)
	a, b := plain("a"), plain("b")
	list := []widget.RichTextSegment{a}
	r := widget.NewRichText(list...)
	list[0] = b
	assert.Equal(t, "a", r.String(), "the constructor's list")
	list[0] = a
	r.SetSegments(append(list, b))
	r.Segments()[0] = b
	assert.Equal(t, "ab", r.String(), "the getter's list")
	list = []widget.RichTextSegment{b, a}
	r.SetSegments(list)
	list[0] = a
	assert.Equal(t, "ba", r.String(), "the setter's list")

	lines := map[int]bool{1: true}
	r.SetBreakpointLines(lines)
	lines[2] = true
	r.BreakpointLines()[3] = true
	assert.Equal(t, map[int]bool{1: true}, r.BreakpointLines())
}

// String keeps the text it put together, which new segments of the same lengths
// have to replace before the next frame too.
func TestRichText_StringAfterSetSegments(t *testing.T) {
	test.NewTempApp(t)
	r := widget.NewRichText(plain("one "), plain("two"))
	assert.Equal(t, "one two", r.String())
	r.SetSegments([]widget.RichTextSegment{plain("six "), plain("ten")})
	assert.Equal(t, "six ten", r.String())
}

// What a text scrolls in was made with its renderer only, so scrolling couldn't be
// turned on or off after that (#2207).
func TestRichText_ScrollIsTurnedOnAndOff(t *testing.T) {
	test.NewTempApp(t)
	long := strings.Repeat("A line of the text\n", 60)
	show := func(scroll bellui.ScrollDirection, virtualize bool) (*widget.RichText, core.Canvas) {
		r := widget.NewRichTextWithText(long)
		r.SetScroll(scroll)
		r.SetVirtualize(virtualize)
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), r))
		test.Frame(w.Canvas())
		return r, w.Canvas()
	}
	type look struct {
		scroll     bellui.ScrollDirection
		virtualize bool
	}
	looks := []look{
		{bellui.ScrollNone, false},
		{bellui.ScrollBoth, false},
		{bellui.ScrollVerticalOnly, false},
		{bellui.ScrollBoth, true},
		{bellui.ScrollNone, true},
	}
	for _, from := range looks {
		for _, to := range looks {
			r, c := show(from.scroll, from.virtualize)
			r.SetScroll(to.scroll)
			r.SetVirtualize(to.virtualize)
			test.Frame(c)
			fresh, want := show(to.scroll, to.virtualize)
			assert.Equal(t, fresh.MinSize(), r.MinSize(), "%v to %v", from, to)
			assert.Equal(t, want.Capture(), c.Capture(), "%v to %v", from, to)

			test.Scroll(c, geo.NewPos(20, 20), 0, -300)
			test.Scroll(want, geo.NewPos(20, 20), 0, -300)
			test.Frame(c)
			test.Frame(want)
			assert.Equal(t, want.Capture(), c.Capture(), "%v to %v, scrolled", from, to)
		}
	}
}

func TestRichText_AllowRemoteContent(t *testing.T) {
	test.NewTempApp(t)
	img := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	var data bytes.Buffer
	require.NoError(t, png.Encode(&data, img))
	path := filepath.Join(t.TempDir(), "red.png")
	require.NoError(t, os.WriteFile(path, data.Bytes(), 0o600))

	r := &drawnRichText{}
	r.ExtendBaseWidget(r)
	r.SetSegments([]widget.RichTextSegment{&widget.ImageSegment{Source: storage.NewFileURI(path)}})
	w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(100, 100), r))
	c := w.Canvas()
	reds := func() (n int) {
		got := c.Capture()
		for y := range got.Bounds().Dy() {
			for x := range got.Bounds().Dx() {
				if r, g, b, _ := got.At(x, y).RGBA(); r > 0xf000 && g < 0x1000 && b < 0x1000 {
					n++
				}
			}
		}
		return n
	}
	test.Frame(c)
	assert.False(t, r.AllowRemoteContent())
	assert.Zero(t, reds())
	r.SetAllowRemoteContent(true)
	assert.True(t, r.AllowRemoteContent())
	test.Frame(c)
	assert.NotZero(t, reds())

	r.draws = 0
	r.SetAllowRemoteContent(true)
	test.Frame(c)
	assert.Zero(t, r.draws)
}

// These change nothing in the picture, but the renderer or an assistive
// technology has to hear of them.
func TestRichText_UnseenChangesAreDrawnOnce(t *testing.T) {
	test.NewTempApp(t)
	text := &drawnRichText{}
	text.ExtendBaseWidget(text)
	text.SetScroll(bellui.ScrollBoth)
	text.SetSegments([]widget.RichTextSegment{plain(strings.Repeat("A line\n", 60))})
	entry := &drawnRichEntry{}
	widget.InitRichEntry(&entry.RichEntry)
	entry.ExtendBaseWidget(entry)
	w := test.NewTempWindow(t, container.NewVBox(text, entry))
	for name, tt := range map[string]struct {
		set   func()
		draws *int
	}{
		"Virtualize": {func() { text.SetVirtualize(true) }, &text.draws},
		"Selectable": {func() { text.SetSelectable(true) }, &text.draws},
		"ReadOnly":   {func() { entry.SetReadOnly(true) }, &entry.draws},
	} {
		test.Frame(w.Canvas())
		*tt.draws = 0
		tt.set()
		test.Frame(w.Canvas())
		assert.NotZero(t, *tt.draws, name)
		*tt.draws = 0
		tt.set()
		test.Frame(w.Canvas())
		assert.Zero(t, *tt.draws, "%s again", name)
	}
	assert.True(t, text.Virtualize())
}

func TestRichEntry_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnRichEntry
	checkSetters(t, []setterCase[W]{
		{"Wrapping", func(e W) { e.SetWrapping(bellui.TextWrapWord) }, func(e W) any { return e.Wrapping() }, bellui.TextWrapWord},
		{"Style", func(e W) { e.SetStyle(widget.EntryStyleOutlined) }, func(e W) any { return e.Style() }, widget.EntryStyleOutlined},
		{"ReadOnly", func(e W) { e.SetReadOnly(true) }, func(e W) any { return e.ReadOnly() }, true},
	}, func() W {
		e := &drawnRichEntry{}
		widget.InitRichEntry(&e.RichEntry)
		e.ExtendBaseWidget(e)
		e.SetSegments([]widget.RichTextSegment{plain("A line of text wider than its window")})
		return e
	}, func(e W) *int { return &e.draws })
}

func TestRichEntry_TypingStyle(t *testing.T) {
	test.NewTempApp(t)
	e := widget.NewRichEntry()
	e.SetTypingStyle(widget.RichTextStyleStrong)
	assert.Equal(t, widget.RichTextStyleStrong, e.TypingStyle())
	e.TypedRune('a')
	assert.True(t, e.Segments()[0].(*widget.TextSegment).Style.TextStyle.Bold)
}

func TestRichEntry_ReadOnlyDropsAComposition(t *testing.T) {
	test.NewTempApp(t)
	show := func() (*widget.RichEntry, core.Canvas) {
		e := widget.NewRichEntry()
		e.SetSegments([]widget.RichTextSegment{plain("abc")})
		w := test.NewTempWindow(t, e)
		w.Resize(geo.NewSize(200, 100)) // room for what is composed, or it grows
		test.Frame(w.Canvas())
		return e, w.Canvas()
	}
	e, c := show()
	e.Compose(&event.PreeditEvent{Text: "xyz", CursorPos: 3})
	test.Frame(c)
	composing := c.Capture()
	e.SetReadOnly(true)
	test.Frame(c)
	assert.NotEqual(t, composing, c.Capture())
	_, want := show()
	assert.Equal(t, want.Capture(), c.Capture())
}

func TestRichEntry_ChangedHandlersAndListeners(t *testing.T) {
	test.NewTempApp(t)
	var got []string
	e := widget.NewRichEntry()
	content := func(s string) func([]widget.RichTextSegment) {
		return func(segs []widget.RichTextSegment) {
			got = append(got, s+" "+segs[0].Textual())
			segs[0] = nil // it is this one's own list
		}
	}
	e.SetOnContentChanged(content("content"))
	removeContent := e.AddContentChangedListener(content("content listener"))
	e.SetOnChanged(func() { got = append(got, "changed") })
	remove := e.AddChangedListener(func() { got = append(got, "changed listener") })
	assert.NotNil(t, e.OnChanged())
	assert.NotNil(t, e.OnContentChanged())

	e.TypedRune('a')
	assert.Equal(t, []string{"changed", "changed listener", "content a", "content listener a"}, got)
	assert.Equal(t, "a", e.String())

	got = nil
	remove()
	removeContent()
	e.SetOnChanged(nil)
	e.TypedRune('b')
	assert.Equal(t, []string{"content ab"}, got)

	e.Segments()[0] = nil
	assert.Equal(t, "ab", e.Segments()[0].Textual(), "the getter's list")
}

func gridCells(text string) (cells []widget.TextGridCell) {
	for _, r := range text {
		cells = append(cells, widget.TextGridCell{Rune: r})
	}
	return cells
}

func TestTextGrid_Setters(t *testing.T) {
	test.NewTempApp(t)
	type W = *drawnTextGrid
	red := &widget.CustomTextGridStyle{FGColor: color.NRGBA{R: 200, A: 255}, BGColor: color.NRGBA{G: 90, A: 255}}
	rows := []widget.TextGridRow{{Cells: gridCells("other")}, {Cells: gridCells("rows"), Style: red}}
	checkSetters(t, []setterCase[W]{
		{"Rows", func(g W) { g.SetRows(rows) }, func(g W) any { return g.Rows() }, rows},
		{"MoreRows", func(g W) { g.SetText("a\nb\nc\nd\ne") }, func(g W) any { return g.RowCount() }, 5},
		{"Text", func(g W) { g.SetText("Other") }, func(g W) any { return g.Text() }, "Other"},
		{"NoText", func(g W) { g.SetText("") }, func(g W) any { return g.Text() }, ""},
		{"Row", func(g W) { g.SetRow(1, rows[1]) }, func(g W) any { return g.Row(1) }, rows[1]},
		{"RowAdded", func(g W) { g.SetRow(4, rows[1]) }, func(g W) any { return g.Row(4) }, rows[1]},
		{"RowStyle", func(g W) { g.SetRowStyle(0, red) }, func(g W) any { return g.Row(0).Style }, red},
		{"Cell", func(g W) { g.SetCell(0, 0, widget.TextGridCell{Rune: 'X', Style: red}) }, func(g W) any { return g.Row(0).Cells[0].Rune }, 'X'},
		{"CellAdded", func(g W) { g.SetCell(3, 12, widget.TextGridCell{Rune: 'X'}) }, func(g W) any { return g.Row(3).Cells[12].Rune }, 'X'},
		{"Rune", func(g W) { g.SetRune(0, 0, 'X') }, func(g W) any { return g.Row(0).Cells[0].Rune }, 'X'},
		{"CellStyle", func(g W) { g.SetStyle(0, 0, red) }, func(g W) any { return g.Row(0).Cells[0].Style }, red},
		{"ShowLineNumbers", func(g W) { g.SetShowLineNumbers(true) }, func(g W) any { return g.ShowLineNumbers() }, true},
		{"ShowWhitespace", func(g W) { g.SetShowWhitespace(true) }, func(g W) any { return g.ShowWhitespace() }, true},
		{"TabWidth", func(g W) { g.SetTabWidth(8) }, func(g W) any { return g.TabWidth() }, 8},
		{"ScrollBoth", func(g W) { g.SetScroll(bellui.ScrollBoth) }, func(g W) any { return g.Scroll() }, bellui.ScrollBoth},
	}, func() W {
		g := &drawnTextGrid{}
		g.ExtendBaseWidget(g)
		g.SetScroll(bellui.ScrollNone)
		g.SetText("a\tb c\nd e")
		return g
	}, func(g W) *int { return &g.draws })
}

func TestTextGrid_ScrollIsTurnedOnAndOff(t *testing.T) {
	test.NewTempApp(t)
	show := func(scroll bellui.ScrollDirection) (*widget.TextGrid, core.Canvas) {
		g := widget.NewTextGridFromString(strings.Repeat("A line of the text\n", 60))
		g.SetScroll(scroll)
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), g))
		test.Frame(w.Canvas())
		return g, w.Canvas()
	}
	directions := []bellui.ScrollDirection{bellui.ScrollNone, bellui.ScrollBoth, bellui.ScrollVerticalOnly}
	for _, from := range directions {
		for _, to := range directions {
			g, c := show(from)
			g.SetScroll(to)
			test.Frame(c)
			fresh, want := show(to)
			assert.Equal(t, fresh.MinSize(), g.MinSize(), "%v to %v", from, to)
			assert.Equal(t, want.Capture(), c.Capture(), "%v to %v", from, to)
			g.ScrollToBottom()
			fresh.ScrollToBottom()
			test.Frame(c)
			test.Frame(want)
			assert.Equal(t, want.Capture(), c.Capture(), "%v to %v, scrolled", from, to)
		}
	}
}

func TestTextGrid_TabWidthMovesTheTabs(t *testing.T) {
	test.NewTempApp(t)
	const text = "\ta\tbc\n  \t d\n\t\n"
	g := widget.NewTextGridFromString(text)
	for _, width := range []int{8, 2, 1, 0, 3} {
		g.SetTabWidth(width)
		assert.Equal(t, text, g.Text(), "%d", width)
		fresh := widget.NewTextGrid()
		fresh.SetTabWidth(width)
		fresh.SetText(text)
		assert.Equal(t, fresh.Rows(), g.Rows(), "%d", width)
	}
}

func TestTextGrid_RowsAreCopies(t *testing.T) {
	test.NewTempApp(t)
	rows := []widget.TextGridRow{{Cells: gridCells("ab")}}
	g := widget.NewTextGrid()
	g.SetRows(rows)
	rows[0].Cells[0].Rune = 'x'
	g.Rows()[0].Cells[0].Rune = 'x'
	g.Row(0).Cells[0].Rune = 'x'
	assert.Equal(t, "ab", g.Text())

	g.SetRow(0, rows[0])
	assert.Equal(t, "xb", g.Text())
	rows[0].Cells[0].Rune = 'y'
	assert.Equal(t, "xb", g.Text())
}

// A grid nobody has drawn yet has no cells to change or to measure.
func TestTextGrid_BeforeItIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	g := widget.NewTextGridFromString("abc\ndef")
	g.SetCell(0, 0, widget.TextGridCell{Rune: 'x'})
	g.SetStyleRange(0, 0, 1, 2, nil)
	assert.Equal(t, "xbc\ndef", g.Text())

	pos := g.PositionForCursorLocation(1, 2)
	assert.NotZero(t, pos.X)
	row, col := g.CursorLocationForPosition(pos.AddXY(1, 1))
	assert.Equal(t, []int{1, 2}, []int{row, col})

	w := test.NewTempWindow(t, g)
	test.Frame(w.Canvas())
	g.SetShowLineNumbers(true)
	assert.Greater(t, g.PositionForCursorLocation(1, 2).X, pos.X, "after the line numbers, with no frame between")
}

func TestTextGrid_AppendIsShown(t *testing.T) {
	test.NewTempApp(t)
	show := func(text string) (*widget.TextGrid, core.Canvas) {
		g := widget.NewTextGridFromString(text)
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), g))
		test.Frame(w.Canvas())
		return g, w.Canvas()
	}
	g, c := show("first")
	g.Append("second")
	test.Frame(c)
	_, want := show("first\nsecond")
	assert.Equal(t, want.Capture(), c.Capture())
}

// A line longer than the grid is wide gets cells that no resize places.
func TestTextGrid_ALineGrowsPastTheView(t *testing.T) {
	test.NewTempApp(t)
	for _, scroll := range []bellui.ScrollDirection{bellui.ScrollNone, bellui.ScrollVerticalOnly, bellui.ScrollBoth} {
		show := func(text string) (*widget.TextGrid, core.Canvas) {
			g := widget.NewTextGridFromString(text)
			g.SetScroll(scroll)
			w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), g))
			test.Frame(w.Canvas())
			return g, w.Canvas()
		}
		long := "first" + strings.Repeat(" more", 20)
		_, want := show(long)
		g, c := show("first")
		g.SetText(long)
		test.Frame(c)
		assert.Equal(t, want.Capture(), c.Capture(), "SetText, scroll %d", scroll)
		g, c = show("first")
		for i, r := range long {
			g.SetRune(0, i, r)
		}
		test.Frame(c)
		assert.Equal(t, want.Capture(), c.Capture(), "SetRune, scroll %d", scroll)
	}
}

func TestTextGrid_AppendThenScrollToBottom(t *testing.T) {
	test.NewTempApp(t)
	show := func(text string) (*widget.TextGrid, core.Canvas) {
		g := widget.NewTextGridFromString(text)
		g.SetScroll(bellui.ScrollBoth)
		w := test.NewTempWindow(t, container.NewGridWrap(geo.NewSize(120, 80), g))
		test.Frame(w.Canvas())
		return g, w.Canvas()
	}
	more := strings.Repeat("\nmore", 20) + "\nlast"
	g, c := show("first")
	g.Append(more[1:])
	g.ScrollToBottom()
	test.Frame(c)
	fresh, want := show("first" + more)
	fresh.ScrollToBottom()
	test.Frame(want)
	assert.Equal(t, want.Capture(), c.Capture())
}
