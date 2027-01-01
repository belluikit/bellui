package widget

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	paint "github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The remembered height is the one the whole text measures, whatever was edited:
// lines with a taller font come and go, at the start, in the middle and at the end.
func TestRichText_SegmentHeightFollowsEdits(t *testing.T) {
	test.NewTempApp(t)
	pieces := []string{
		"plain", "שלום", "مرحبا", "你好", "こんにちは", "😀", "👩‍👩‍👧", "✓ →", "é", "e\u0301", "\n", "\n", "\n", " ", "12.", "(", "\t", "ไทย", "हिन्दी", "\r\n", "",
	}
	seg := &TextSegment{Style: RichTextStyleInline, Text: "one\nשלום\nthree"}
	rich := NewRichText(seg)
	rng := rand.New(rand.NewPCG(1, 2))
	heights := map[float32]bool{}
	for i := range 3000 {
		runes := []rune(seg.Text)
		lo := rng.IntN(len(runes) + 1)
		hi := min(len(runes), lo+rng.IntN(8))
		if len(runes) > 200 { // shrink again, down to nothing now and then
			lo, hi = rng.IntN(20), len(runes)-rng.IntN(20)
		}
		seg.Text = string(runes[:lo]) + pieces[rng.IntN(len(pieces))] + string(runes[hi:])
		switch i % 500 {
		case 100:
			cache.ResetThemeCaches()
		case 200:
			seg.Style.TextStyle = bellui.TextStyle{Bold: true}
		case 300:
			seg.Style.TextStyle = bellui.TextStyle{LineHeightScale: bellui.Ptr(float32(1.5))}
		case 400:
			seg.Style.TextStyle = bellui.TextStyle{}
		}
		want, _ := cache.MeasureText(rich, seg.Text, seg.size(), seg.Style.TextStyle, nil)
		got := rich.textSegmentHeight(seg)
		require.Equal(t, want.Height, got, "after edit %d, for %q", i, seg.Text)
		heights[got] = true
	}
	require.NotNil(t, rich.segmentHeights[seg], "the height was never remembered: the test measured nothing")
	require.Greater(t, len(heights), 3, "every text had the same height: the test can't tell a wrong one")
}

// An edit measures the lines it changed, and no others.
func TestSegmentHeights_EditMeasuresChangedLines(t *testing.T) {
	long := strings.Repeat("a line\n", 5000)
	for name, tt := range map[string]struct {
		was, now string
		measured []string
	}{
		"a letter":          {long + "שלו\n" + long, long + "שלום\n" + long, []string{"שלו", "שלום"}},
		"at the start":      {"a\n" + long, "ab\n" + long, []string{"a", "ab"}},
		"at the end":        {long + "a", long + "ab", []string{"a", "ab"}},
		"a new last line":   {long, long + "b", []string{"", "b"}},
		"a line split":      {long + "abcd\n" + long, long + "ab\ncd\n" + long, []string{"abcd", "ab", "cd"}},
		"two lines joined":  {long + "ab\ncd\n" + long, long + "abcd\n" + long, []string{"ab", "cd", "abcd"}},
		"half of a letter":  {long + "א\n" + long, long + "ב\n" + long, []string{"א", "ב"}},
		"nothing":           {long, long, nil},
		"everything it had": {"ab", "", []string{"ab", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			var measured []string
			measure := func(line string) paint.LineReach {
				measured = append(measured, line)
				return paint.LineReach{Above: float32(len(line)), Below: float32(strings.Count(line, "b"))}
			}
			var h segmentHeights
			h.reset(tt.was, measure)
			measured = nil
			require.True(t, h.edit(tt.now, measure))
			assert.Equal(t, tt.measured, measured)

			var fresh segmentHeights
			fresh.reset(tt.now, measure)
			assert.Equal(t, fresh.height, h.height)
		})
	}
}

// Segments that were replaced, and the text in them, are let go of.
func TestRichText_SegmentHeightsOfReplacedSegments(t *testing.T) {
	test.NewTempApp(t)
	rich := NewRichText()
	for range 10 {
		seg := &TextSegment{Style: RichTextStyleInline, Text: "שלום\nlines"}
		rich.SetSegments([]RichTextSegment{seg})
		rich.textSegmentHeight(seg)
	}
	assert.Len(t, rich.segmentHeights, 1)
}

// countingApp counts the letters its driver is asked to measure.
type countingApp struct {
	bellui.App
	letters *int
}

func (a countingApp) Driver() bellui.Driver { return countingDriver{a.App.Driver(), a.letters} }

type countingDriver struct {
	bellui.Driver
	letters *int
}

func (d countingDriver) RenderedTextSize(text string, size float32, style bellui.TextStyle, source bellui.Resource) (geo.Size, float32) {
	*d.letters += len(text)
	return d.Driver.RenderedTextSize(text, size, style, source)
}

// A letter typed in a right-to-left row measures as many letters in a long text as
// in a short one (#2323).
func TestEntry_TypingInRTLRowOfALongText(t *testing.T) {
	typing := func(t *testing.T, lines int) int {
		app := test.NewTempApp(t)
		e := NewMultiLineEntry()
		w := test.NewTempWindow(t, e)
		w.Resize(geo.NewSize(400, 300))
		line := "the quick brown fox jumps over the lazy dog ש again\n"
		e.SetText(strings.Repeat(line, lines/2) + "שלום עולם\n" + strings.Repeat(line, lines/2))
		w.Canvas().Focus(e)
		e.SetCursorRow(lines / 2)
		e.SetCursorColumn(4)
		e.TypedRune('א') // measures every line, once
		test.Frame(w.Canvas())

		require.Len(t, e.textView.segmentHeights, 1, "the caret did not ask how tall its row is")
		var heights *segmentHeights
		for _, heights = range e.textView.segmentHeights {
		}
		before, letters := heights.letters, 0
		bellui.SetCurrentApp(countingApp{app, &letters})
		defer bellui.SetCurrentApp(app)
		for _, r := range "בגד" {
			e.TypedRune(r)
			test.Frame(w.Canvas())
		}
		require.Contains(t, e.Text(), "שלוםאבגד עולם")
		require.Greater(t, heights.letters, before, "the heights were not asked for again")
		return letters + heights.letters - before
	}
	short, long := typing(t, 20), typing(t, 20000)
	require.NotZero(t, short)
	assert.Less(t, long, short+100, "letters measured while typing three: %d in 20,000 lines, %d in 20", long, short)
}

// tallFont is the default theme with the monospace font, which has
// taller lines, for all text.
type tallFont struct{ bellui.Theme }

func (tallFont) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// The height follows the font: of another theme, and of the theme override the text
// is moved to.
func TestRichText_SegmentHeightFollowsTheFont(t *testing.T) {
	test.NewTempApp(t)
	seg := &TextSegment{Style: RichTextStyleInline, Text: "one\nשלום\nthree"}
	rich := NewRichText(seg)
	check := func(when string) float32 {
		got := rich.textSegmentHeight(seg)
		want, _ := cache.MeasureText(rich, seg.Text, seg.size(), seg.Style.TextStyle, nil)
		require.Equal(t, want.Height, got, when)
		return got
	}
	normal := check("in the default theme")
	test.ApplyTheme(t, tallFont{theme.DefaultTheme()})
	require.NotEqual(t, normal, check("in another theme"), "the fonts are as tall: the test measures nothing")

	seg.Style.TextStyle.Monospace = true
	check("in another style")
	seg.Style.TextStyle.Monospace = false

	// Both overrides are there before the text is in either, so that moving it is all
	// that happens.
	a, b := bellui.NewContainer(nil), bellui.NewContainer(nil)
	cache.OverrideTheme(a, theme.DefaultTheme())
	cache.OverrideTheme(b, tallFont{theme.DefaultTheme()})
	a.Add(rich)
	inA := check("in an override")
	a.Remove(rich)
	b.Add(rich)
	require.NotEqual(t, inA, check("in another override"))
}
