package widget

import (
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// isolateEntry is a one-row Entry showing line, coloured by a highlighter
// that makes the string `"مرحبا "` one run with direction dir, and by a
// semantic overlay that cuts the string in two (bold from rune 5).
func isolateEntry(t *testing.T, line string, dir bellui.TextDirection) (*Entry, *textRenderer) {
	t.Helper()
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	e := NewMultiLineEntry()
	e.lineHighlighter = func(text string, _ int) ([]StyleRun, int) {
		r := []rune(text)
		if len(r) != 14 {
			return []StyleRun{{Text: text}}, 0
		}
		return []StyleRun{
			{Text: string(r[:2])},
			{Text: string(r[2:10]), ColorName: theme.ColorNamePrimary, Direction: dir},
			{Text: string(r[10:])},
		}, 0
	}
	e.styleOverlayForRow = func(row int) []StyleRun {
		return []StyleRun{{Text: `f("مر`}, {Text: `حبا`, Bold: true}}
	}
	e.SetText(line)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(400, 120))
	return e, test.TempWidgetRenderer(t, e.textProvider()).(*textRenderer)
}

// drawnRow reads the highlighted row's text left to right as its fragments
// draw it: each fragment in x order, a right-to-left one's runes reversed.
func drawnRow(t *testing.T, r *textRenderer) string {
	t.Helper()
	type frag struct {
		x    float32
		text string
	}
	var frags []frag
	for _, o := range r.Objects() {
		txt, ok := o.(*canvas.Text)
		if !ok || txt.Text() == "1" {
			continue // the line number
		}
		if _, _, _, a := txt.Color().RGBA(); a == 0 {
			continue // the row's own text, made transparent under the fragments
		}
		runes := []rune(txt.Text())
		if txt.TextStyle().Direction == bellui.TextDirectionRTL {
			slices.Reverse(runes)
		}
		frags = append(frags, frag{txt.Position().X, string(runes)})
	}
	sort.SliceStable(frags, func(a, b int) bool { return frags[a].x < frags[b].x })
	s := ""
	for _, f := range frags {
		s += f.text
	}
	return s
}

// caretRow reads the row's runes left to right as its carets place them.
func caretRow(t *testing.T, e *Entry, rowText string) string {
	t.Helper()
	layout, ok := e.textProvider().rowVisualLayout(0)
	require.True(t, ok, "the row has a visual layout")
	runes := []rune(rowText)
	idx := make([]int, len(runes))
	lefts := make([]float32, len(runes))
	for i := range runes {
		l, _, ok := layout.RuneExtent(i)
		require.True(t, ok)
		idx[i], lefts[i] = i, l
	}
	sort.SliceStable(idx, func(a, b int) bool { return lefts[idx[a]] < lefts[idx[b]] })
	out := make([]rune, len(runes))
	for k, i := range idx {
		out[k] = runes[i]
	}
	return string(out)
}

// A string a highlighter marks TextDirectionFirstStrong reads right to left
// with its space at its own end, and the code after it stays after it, in
// its carets and in what is drawn, even when a semantic overlay cuts the
// string in two (#1760).
func TestEntry_HighlightDirectionIsolatesTheString(t *testing.T) {
	const line = `f("مرحبا ", 2)`
	e, r := isolateEntry(t, line, bellui.TextDirectionFirstStrong)
	assert.Equal(t, `f(" ابحرم", 2)`, caretRow(t, e, line), "carets")
	assert.Equal(t, `f(" ابحرم", 2)`, drawnRow(t, r), "drawn")
}

// Without a Direction the row reorders as one line, as a plain Entry shows
// it. What is drawn follows the carets: drawn token by token in logical
// order, ", 2" sat where the carets put the Arabic (#1760).
func TestEntry_HighlightedBidiRowDrawsWhereItsCaretsAre(t *testing.T) {
	const line = `f("مرحبا ", 2)`
	e, r := isolateEntry(t, line, bellui.TextDirectionAuto)
	assert.Equal(t, `f("2 ," ابحرم)`, caretRow(t, e, line), "carets")
	assert.Equal(t, caretRow(t, e, line), drawnRow(t, r), "drawn")
}

// mergeStyleRun takes an overlay's Direction, and a run cut by an overlay
// keeps its own.
func TestOverlaySubrange_Direction(t *testing.T) {
	fs := bellui.TextDirectionFirstStrong
	base := []StyleRun{{Text: "ab"}, {Text: `"xyz"`, Direction: fs}}
	out := overlaySubrange(base, 3, 5, StyleRun{Bold: true})
	require.Len(t, out, 4)
	for _, p := range out[1:] {
		assert.Equal(t, fs, p.Direction, "piece %q", p.Text)
	}
	out = overlaySubrange(base, 0, 2, StyleRun{Direction: bellui.TextDirectionRTL})
	assert.Equal(t, bellui.TextDirectionRTL, out[0].Direction)
	assert.True(t, styleRunStyled(StyleRun{Direction: fs}), "a Direction-only overlay run is not a spacer")
}

// A row that is one isolated run, a comment on a line of its own, is an
// isolate too: the "!" ends the Arabic on its left, and the "#" before the
// Arabic sits on its right (#1760).
func TestEntry_HighlightDirectionWholeRow(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	const line = "# تحية المستخدم بالاسم!"
	e := NewMultiLineEntry()
	e.lineHighlighter = func(text string, _ int) ([]StyleRun, int) {
		return []StyleRun{{Text: text, Italic: true, Direction: bellui.TextDirectionFirstStrong}}, 0
	}
	e.SetText(line)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(400, 120))
	r := test.TempWidgetRenderer(t, e.textProvider()).(*textRenderer)
	assert.Equal(t, "!مسالاب مدختسملا ةيحت #", caretRow(t, e, line), "carets")
	assert.Equal(t, "!مسالاب مدختسملا ةيحت #", drawnRow(t, r), "drawn")
}
