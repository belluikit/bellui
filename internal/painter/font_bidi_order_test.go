package painter

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/belluikit/typesetting/bidi"
	"github.com/belluikit/typesetting/shaping"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
)

// drawnRuneSpans shapes s as DrawString lays it out and returns, per logical
// rune, the [left, right] pixel span of the glyph cluster that holds it. A
// rune with no glyph of its own (inside a ligature or cluster) gets the span of
// its cluster.
func drawnRuneSpans(t *testing.T, s string, style bellui.TextStyle) [][2]float32 {
	t.Helper()
	face := CachedFontFace(style, nil, nil)
	n := len([]rune(s))
	spans := make([][2]float32, n)
	seen := make([]bool, n)
	adv := float32(0)
	walkString(face.Fonts, s, float32ToFixed266(14), style, &adv, 1, func(out shaping.Output, x float32) {
		for _, g := range out.Glyphs {
			w := fixed266ToFloat32(g.Advance)
			for r := g.TextIndex(); r < g.TextIndex()+max(g.RunesCount(), 1) && r < n; r++ {
				if !seen[r] {
					spans[r] = [2]float32{x, x + w}
					seen[r] = true
				} else {
					spans[r][0] = min(spans[r][0], x)
					spans[r][1] = max(spans[r][1], x+w)
				}
			}
			x += w
		}
	})
	return spans
}

// runeIndex returns the logical index of the first occurrence of sub in s, in
// runes.
func runeIndex(t *testing.T, s, sub string) int {
	t.Helper()
	rs, ss := []rune(s), []rune(sub)
	for i := 0; i+len(ss) <= len(rs); i++ {
		if string(rs[i:i+len(ss)]) == sub {
			return i
		}
	}
	t.Fatalf("%q not in %q", sub, s)
	return -1
}

// wordSpan is the pixel span covered by the runes of the first sub in s.
func wordSpan(t *testing.T, spans [][2]float32, s, sub string) [2]float32 {
	t.Helper()
	i := runeIndex(t, s, sub)
	out := spans[i]
	for r := i + 1; r < i+len([]rune(sub)); r++ {
		out[0] = min(out[0], spans[r][0])
		out[1] = max(out[1], spans[r][1])
	}
	return out
}

// assertLeftToRight checks that the words of s are drawn in the given visual
// order, from the left, with no overlap.
func assertLeftToRight(t *testing.T, s string, style bellui.TextStyle, words ...string) {
	t.Helper()
	spans := drawnRuneSpans(t, s, style)
	for i := 1; i < len(words); i++ {
		a, b := wordSpan(t, spans, s, words[i-1]), wordSpan(t, spans, s, words[i])
		assert.LessOrEqualf(t, a[1], b[0]+0.01, "%q: %q (x %.1f-%.1f) should be left of %q (x %.1f-%.1f)",
			s, words[i-1], a[0], a[1], words[i], b[0], b[1])
	}
}

// TestWalkStringBidiRunOrder pins the run order rule L2 of the Unicode
// Bidirectional Algorithm (UAX #9) gives the examples of #341.
func TestWalkStringBidiRunOrder(t *testing.T) {
	rtl := bellui.TextStyle{Direction: bellui.TextDirectionRTL}
	ltr := bellui.TextStyle{Direction: bellui.TextDirectionLTR}

	t.Run("latin name in an RTL line", func(t *testing.T) {
		s := "ليلى Haddad"
		assertLeftToRight(t, s, rtl, "Haddad", " ", "ليلى")
		spans := drawnRuneSpans(t, s, rtl)
		gap := wordSpan(t, spans, s, "ليلى")[0] - wordSpan(t, spans, s, "Haddad")[1]
		assert.Greater(t, gap, float32(1), "the space between the words is kept")
	})
	t.Run("final punctuation of an RTL line", func(t *testing.T) {
		assertLeftToRight(t, "مرحبا بالعالم!", rtl, "!", "بالعالم", "مرحبا")
	})
	t.Run("digits in an RTL line", func(t *testing.T) {
		assertLeftToRight(t, "إصدار Bellui 1.0 من 1024", rtl, "1024", "من", "Bellui", "إصدار")
		// W7 makes 1.0 take Bellui's direction: one left-to-right unit.
		assertLeftToRight(t, "إصدار Bellui 1.0 من 1024", rtl, "من", "Bellui", "1.0", "إصدار")
	})
	t.Run("hebrew around latin", func(t *testing.T) {
		assertLeftToRight(t, "שלום Bellui עולם", rtl, "עולם", "Bellui", "שלום")
		assertLeftToRight(t, "שלום Bellui עולם.", rtl, ".", "עולם", "Bellui", "שלום")
	})
	t.Run("LTR line", func(t *testing.T) {
		assertLeftToRight(t, "ABC 123 ابجد", ltr, "ABC", "123", "ابجد")
		// Digits after Arabic are a number inside the Arabic phrase (level 2).
		assertLeftToRight(t, "ابجد 123", ltr, "123", "ابجد")
		// ... and the Latin after it is back at level 0, right of both. A
		// bidi pass that merges levels 0 and 2 into one run puts it leftmost.
		assertLeftToRight(t, "ليلى 123 abc", ltr, "123", "ليلى", "abc")
	})
	t.Run("tab in an RTL line", func(t *testing.T) {
		assertLeftToRight(t, "אב\tגד", rtl, "גד", "אב")
	})
}

// TestLineVisualSeqRunOrder is #341's comment case: the carets ranked the runs
// of a right-to-left line in logical order, with שלום on the left.
func TestLineVisualSeqRunOrder(t *testing.T) {
	s := "שלום Bellui עולם"
	seq, anyRTL := lineVisualSeq([]rune(s), bellui.TextStyle{Direction: bellui.TextDirectionRTL}, nil)
	require.True(t, anyRTL)
	rank := func(sub string) int { return seq[runeIndex(t, s, sub)] }
	assert.Less(t, rank("עולם"), rank("Bellui"))
	assert.Less(t, rank("Bellui"), rank("שלום"))

	face := CachedFontFace(bellui.TextStyle{}, nil, nil)
	l := LineVisualLayout(face.Fonts, []rune(s), 14, bellui.TextStyle{Direction: bellui.TextDirectionRTL})
	ext := func(sub string) [2]float32 {
		i := runeIndex(t, s, sub)
		out := l.extents[i]
		for r := i + 1; r < i+len([]rune(sub)); r++ {
			out[0], out[1] = min(out[0], l.extents[r][0]), max(out[1], l.extents[r][1])
		}
		return out
	}
	assert.LessOrEqual(t, ext("עולם")[1], ext("Bellui")[0]+0.01)
	assert.LessOrEqual(t, ext("Bellui")[1], ext("שלום")[0]+0.01)
}

func TestVisualOrder(t *testing.T) {
	for _, tc := range []struct {
		levels []bidi.Level
		want   []int
	}{
		{nil, []int{}},
		{[]bidi.Level{0, 0, 0}, []int{0, 1, 2}},
		{[]bidi.Level{1, 1, 1}, []int{2, 1, 0}},
		{[]bidi.Level{0, 1, 0}, []int{0, 1, 2}},
		{[]bidi.Level{1, 2, 1}, []int{2, 1, 0}},
		{[]bidi.Level{1, 2, 2, 1}, []int{3, 1, 2, 0}},
		{[]bidi.Level{0, 1, 2, 0}, []int{0, 2, 1, 3}},
		// UAX #9's nested example, as upstream go-text tests it.
		{[]bidi.Level{0, 2, 2, 1, 1, 1, 0}, []int{0, 5, 4, 3, 1, 2, 6}},
		{[]bidi.Level{0, 2, 0}, []int{0, 1, 2}},
	} {
		got := visualOrder(len(tc.levels), func(i int) bidi.Level { return tc.levels[i] })
		assert.Equal(t, tc.want, got, "levels %v", tc.levels)
	}
}

// TestLineVisualLayoutMatchesDrawnGlyphs checks the caret layout against the
// glyphs walkString draws, rune by rune: the carets of a mixed-direction line
// land on its glyphs, tabs and letter spacing included.
func TestLineVisualLayoutMatchesDrawnGlyphs(t *testing.T) {
	forEachLineStyle(t, func(style bellui.TextStyle, what string) {
		face := CachedFontFace(style, nil, nil)
		for _, s := range bidiLines {
			drawn := drawnRuneSpans(t, s, style)
			l := LineVisualLayout(face.Fonts, []rune(s), 14, style)
			size, _ := MeasureString(face.Fonts, s, 14, style)
			assert.InDeltaf(t, size.Width, l.Width, 0.01, "%q %s: width", s, what)
			for i, r := range []rune(s) {
				if r == '\t' {
					continue // walkString draws no glyph for a tab
				}
				assert.InDeltaf(t, drawn[i][0], l.extents[i][0], 0.01, "%q %s: rune %d left", s, what, i)
				assert.InDeltaf(t, drawn[i][1], l.extents[i][1], 0.01, "%q %s: rune %d right", s, what, i)
			}
		}
	})
}

// TestStyledLineVisualLayoutMatchesDrawnRuns checks the multi-style caret
// layout against how each run is drawn: as one run it is LineVisualLayout,
// and a run of a line cut in two has its glyphs where walkString draws that
// run's text on its own, tab stops counted from the run's start. The cuts are
// ones where a run's own bidi resolution is the one it has in the line: each
// run is drawn as its own text, so a neutral at a cut can resolve otherwise
// on its own, which this test leaves to #1444.
func TestStyledLineVisualLayoutMatchesDrawnRuns(t *testing.T) {
	cuts := [][2]string{
		{"ab\t", "cd\tef"},
		{"ab", "\tcd\tef"},
		{"abc\t", "שלום\tdef"},
		{"שלום ", "Bellui"},
		{"abc\t", "def"},
		{"שלום\t", "Bellui"},
	}
	forEachLineStyle(t, func(style bellui.TextStyle, what string) {
		face := CachedFontFace(style, nil, nil)
		for _, s := range bidiLines {
			rs := []rune(s)
			one := StyledLineVisualLayout([]StyledRun{{Runes: rs, TextSize: 14, Style: style}})
			want := LineVisualLayout(face.Fonts, rs, 14, style)
			assert.InDeltaf(t, want.Width, one.Width, 0.01, "%q %s: one run, width", s, what)
			for i := range rs {
				assert.InDeltaf(t, want.extents[i][0], one.extents[i][0], 0.01, "%q %s: one run, rune %d", s, what, i)
				assert.InDeltaf(t, want.extents[i][1], one.extents[i][1], 0.01, "%q %s: one run, rune %d", s, what, i)
			}
		}
		for _, cut := range cuts {
			a, b := []rune(cut[0]), []rune(cut[1])
			two := StyledLineVisualLayout([]StyledRun{
				{Runes: a, TextSize: 14, Style: style},
				{Runes: b, TextSize: 14, Style: style},
			})
			off := 0
			for _, part := range [][]rune{a, b} {
				drawn := drawnRuneSpans(t, string(part), style)
				size, _ := MeasureString(face.Fonts, string(part), 14, style)
				left, right := float32(1e9), float32(-1e9)
				for i := range part {
					left, right = min(left, two.extents[off+i][0]), max(right, two.extents[off+i][1])
				}
				assert.InDeltaf(t, size.Width, right-left, 0.01, "%q %s: run %q is drawn whole", cut, what, string(part))
				for i, r := range part {
					if r == '\t' {
						continue
					}
					assert.InDeltaf(t, drawn[i][0], two.extents[off+i][0]-left, 0.01, "%q %s: run %q rune %d", cut, what, string(part), i)
				}
				off += len(part)
			}
		}
	})
}

var bidiLines = []string{
	"ليلى Haddad",
	"مرحبا بالعالم!",
	"إصدار Bellui 1.0 من 1024",
	"שלום Bellui עולם.",
	"ABC 123 ابجد",
	"ليلى 123 abc",
	"Hello!",
	"Hello world ",
	"ab\tcd\tef",
	"אב\tגד",
	"abc\tשלום\tdef",
	"\tשלום",
}

// forEachLineStyle calls f with each base direction, with and without letter
// spacing, proportional and monospace.
func forEachLineStyle(t *testing.T, f func(style bellui.TextStyle, what string)) {
	t.Helper()
	for _, dir := range []bellui.TextDirection{bellui.TextDirectionLTR, bellui.TextDirectionRTL} {
		for _, spacing := range []float32{0, 2} {
			for _, mono := range []bool{false, true} {
				style := bellui.TextStyle{Direction: dir, Monospace: mono}
				if spacing != 0 {
					style.LetterSpacing = bellui.Ptr(spacing)
				}
				f(style, fmt.Sprintf("dir %v spacing %v mono %v", dir, spacing, mono))
			}
		}
	}
}

// TestDrawStringBidiRunOrderPixels is #341's rendered check: drawn, the line
// starts on the left with the pixels of the run rule L2 puts there, as that
// run's text draws on its own.
func TestDrawStringBidiRunOrderPixels(t *testing.T) {
	for _, tc := range []struct {
		line, left string
		dir        bellui.TextDirection
	}{
		{"ليلى Haddad", "Haddad", bellui.TextDirectionRTL},
		{"مرحبا بالعالم!", "!", bellui.TextDirectionRTL},
		{"ABC 123 ابجد", "ABC 123", bellui.TextDirectionLTR},
		{"ابجد 123", "123", bellui.TextDirectionLTR},
	} {
		style := bellui.TextStyle{Direction: tc.dir}
		face := CachedFontFace(style, nil, nil)
		draw := func(s string) *image.NRGBA {
			size, _ := MeasureString(face.Fonts, s, 14, style)
			img := image.NewNRGBA(image.Rect(0, 0, int(size.Width*2)+2, int(size.Height*2)+2))
			DrawString(img, s, color.Black, face.Fonts, 14, 2, style)
			return img
		}
		line, left := draw(tc.line), draw(tc.left)
		// Up to a pixel short of where the left text's advance ends: the
		// glyph after it in the line may shade that pixel.
		w, _ := MeasureString(face.Fonts, tc.left, 14, style)
		ink := 0
		for x := 0; x < int(w.Width*2)-1; x++ {
			for y := 0; y < left.Bounds().Dy(); y++ {
				want := left.NRGBAAt(x, y).A
				if want != 0 {
					ink++
				}
				if got := line.NRGBAAt(x, y).A; got != want {
					t.Errorf("%q: pixel (%d,%d) alpha %d, %q alone draws %d", tc.line, x, y, got, tc.left, want)
					goto next
				}
			}
		}
		assert.Positive(t, ink, "%q draws ink", tc.left)
	next:
	}
}

// TestStyledLineVisualLayoutCutsAtLineLevels: a line cut into two runs at
// any point is laid out as the uncut line, each rune within a kern of where
// the one-run layout puts it. A run resolved with its own bidi alone put
// "ليلى " + "123 abc" with " abc" left of the Arabic (#1444).
func TestStyledLineVisualLayoutCutsAtLineLevels(t *testing.T) {
	compared := 0
	forEachLineStyle(t, func(style bellui.TextStyle, what string) {
		if style.LetterSpacing != nil {
			return // a run drawn on its own ends with no gap (#1453)
		}
		face := CachedFontFace(style, nil, nil)
		for _, s := range bidiLines {
			rs := []rune(s)
			whole := LineVisualLayout(face.Fonts, rs, 14, style)
			for cut := 1; cut < len(rs); cut++ {
				if MayContainRTL(rs[:cut]) && MayContainRTL(rs[cut:]) {
					continue // shaped as one run, for cursive joining (#26)
				}
				if slices.Contains(rs, '\t') {
					continue // a run's tab stops count from its own start
				}
				two := StyledLineVisualLayout([]StyledRun{
					{Runes: rs[:cut], TextSize: 14, Style: style},
					{Runes: rs[cut:], TextSize: 14, Style: style},
				})
				compared++
				for i := range rs {
					if !assert.InDeltaf(t, whole.extents[i][0], two.extents[i][0], 1, "%q cut %d %s: rune %d", s, cut, what, i) {
						break
					}
				}
				runs := two.Runs()
				require.NotEmpty(t, runs)
				assert.Equal(t, 0, runs[0].Start)
				assert.Equal(t, len(rs), runs[len(runs)-1].End)
			}
		}
	})
	assert.Greater(t, compared, 150, "cuts compared")
}
