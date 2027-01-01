package widget

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// Split at any rune, inside a word or not, two inline segments lay out the
// rows the unsplit text does: a word the split cuts in two still wraps whole,
// never at the split ("Twinkle t" / "winkle"). Player lights a sung lyric line
// this way, splitting it at a letter (#1536).
func TestRichText_WrapSplitInsideWordMatchesOneSegment(t *testing.T) {
	test.NewTempApp(t)
	for _, text := range []string{
		"Twinkle twinkle little star how I wonder what you are",
		"Select a word and make it bold, italic or code.",
	} {
		seg := func(s string, c bellui.ThemeColorName) *TextSegment {
			return &TextSegment{Text: s, Style: RichTextStyle{Inline: true, ColorName: c, SizeName: theme.SizeNameHeadingText}}
		}
		whole := NewRichText(seg(text, theme.ColorNameForeground))
		whole.wrapping = bellui.TextWrapWord
		w := test.NewWindow(whole)
		runes := []rune(text)
		bad, total := 0, 0
		for width := float32(120); width <= 340; width += 4 {
			w.Resize(geo.NewSize(width+20, 600))
			whole.Resize(geo.NewSize(width, 500))
			want := trimRows(richRowStrings(whole))
			for cut := 1; cut < len(runes); cut++ {
				split := NewRichText(seg(string(runes[:cut]), theme.ColorNameWarning), seg(string(runes[cut:]), theme.ColorNameForeground))
				split.wrapping = bellui.TextWrapWord
				split.Resize(geo.NewSize(width, 500))
				got := trimRows(richRowStrings(split))
				total++
				if fmt.Sprint(got) != fmt.Sprint(want) {
					bad++
					if bad <= 6 {
						t.Errorf("width %v, split %q | %q: rows %q, unsplit %q", width, string(runes[:cut]), string(runes[cut:]), got, want)
					}
				}
			}
		}
		w.Close()
		assert.Zero(t, bad, "%q: %d of %d split layouts differ from the unsplit rows", text, bad, total)
	}
}

// Split into three runs at any two runes, the rows still match the unsplit
// text. A middle run that holds no space and continues a row ("… little " |
// "st" | "ar how …") moves down whole with the rest of its word when that
// does not fit, though the run before it ended at a space (#1536).
func TestRichText_WrapThreeWaySplitMatchesOneSegment(t *testing.T) {
	test.NewTempApp(t)
	const text = "Twinkle twinkle little star how I wonder what you are"
	seg := func(s string, c bellui.ThemeColorName) *TextSegment {
		return &TextSegment{Text: s, Style: RichTextStyle{Inline: true, ColorName: c}}
	}
	whole := NewRichText(seg(text, theme.ColorNameForeground))
	whole.wrapping = bellui.TextWrapWord
	w := test.NewWindow(whole)
	defer w.Close()
	runes := []rune(text)
	type unsplit struct {
		width float32
		rows  []string
	}
	var wants []unsplit
	for width := float32(80); width <= 240; width += 8 {
		w.Resize(geo.NewSize(width+20, 600))
		whole.Resize(geo.NewSize(width, 500))
		wants = append(wants, unsplit{width, trimRows(richRowStrings(whole))})
	}
	bad, total := 0, 0
	for a := 1; a < len(runes)-1; a++ {
		for b := a + 1; b < len(runes); b++ {
			// One text for all the widths: a new one for each took most of the time.
			split := NewRichText(
				seg(string(runes[:a]), theme.ColorNameWarning),
				seg(string(runes[a:b]), theme.ColorNamePrimary),
				seg(string(runes[b:]), theme.ColorNameForeground),
			)
			split.wrapping = bellui.TextWrapWord
			for _, want := range wants {
				split.Resize(geo.NewSize(want.width, 500))
				got := trimRows(richRowStrings(split))
				total++
				if !slices.Equal(got, want.rows) {
					bad++
					if bad <= 6 {
						t.Errorf("width %v, split %q | %q | %q: rows %q, unsplit %q", want.width, string(runes[:a]), string(runes[a:b]), string(runes[b:]), got, want.rows)
					}
				}
			}
		}
	}
	require.Equal(t, 21*1326, total)
	assert.Zero(t, bad, "%d of %d three-way splits differ from the unsplit rows", bad, total)
}

// trimRows drops the trailing spaces a row may end with: where a row breaks
// at a space is the same either way, and which row holds the space is not.
func trimRows(rows []string) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r = strings.TrimRight(r, " "); r != "" {
			out = append(out, r)
		}
	}
	return out
}

// splitWordSegments builds n lyric lines, each split inside a word into two
// inline runs of different colours, the first ending the word partway
// ("… little st" | "ar how I …\n"), the shape Player's Lyrics gives a sung
// line.
func splitWordSegments(n int) []RichTextSegment {
	segs := make([]RichTextSegment, 0, 2*n)
	for i := 0; i < n; i++ {
		segs = append(segs,
			&TextSegment{Style: RichTextStyle{Inline: true, ColorName: theme.ColorNameWarning}, Text: fmt.Sprintf("Twinkle %d twinkle little st", i)},
			&TextSegment{Style: RichTextStyle{Inline: true}, Text: "ar how I wonder what you are\n"},
		)
	}
	return segs
}

// An edit to the run that finishes a split word changes where the run before
// it wraps, though that run is unchanged: the incremental rebuild starts at
// it, and the rows match a from-scratch build (#1536).
func TestRichTextIncremental_SplitWordEdit(t *testing.T) {
	test.NewTempApp(t)
	for name, edit := range map[string]func(rt *RichText){
		// "st" + "ar…" becomes a word too long for what is left of the row.
		"second half grows": func(rt *RichText) {
			rt.segments[7].(*TextSegment).Text = "arararararar how I wonder\n"
		},
		// The first half changes: its own last row reads the unchanged next run.
		"first half grows": func(rt *RichText) {
			rt.segments[6].(*TextSegment).Text = "Twinkle 3 twinkle little ststststst"
		},
	} {
		t.Run(name, func(t *testing.T) {
			// Many widths, so the split word lands at the end of a row at
			// some of them.
			for width := float32(120); width <= 320; width += 5 {
				runIncrOracle(t, bellui.TextWrapWord, width, splitWordSegments(10), true, edit)
			}
		})
	}
}

// The windowed block build wraps a split word whole too: each paragraph,
// split inside a word, lays out the rows of the same paragraph unsplit
// (#1536).
func TestRichText_BlockLazy_SplitWordMatchesOneSegment(t *testing.T) {
	test.NewTempApp(t)
	const paras = 1500
	build := func(split bool) *RichText {
		segs := make([]RichTextSegment, 0, 2*paras)
		for i := 0; i < paras; i++ {
			line := fmt.Sprintf("Twinkle %d twinkle little star how I wonder what you are", repeating(i))
			if !split {
				segs = append(segs, &TextSegment{Style: RichTextStyleParagraph, Text: line})
				continue
			}
			cut := strings.Index(line, "tle st") + len("tle st")
			segs = append(segs,
				&TextSegment{Style: RichTextStyle{Inline: true, ColorName: theme.ColorNameWarning}, Text: line[:cut]},
				&TextSegment{Style: RichTextStyleParagraph, Text: line[cut:]},
			)
		}
		rt := NewRichText(segs...)
		rt.wrapping = bellui.TextWrapWord
		rt.windowed = true
		return rt
	}
	for _, width := range []float32{150, 170, 190, 230} {
		whole, split := build(false), build(true)
		whole.Resize(geo.NewSize(width, 600))
		split.Resize(geo.NewSize(width, 600))
		whole.updateRowBounds()
		split.updateRowBounds()
		require.True(t, split.blockLazy, "the split document must build block-lazy")
		for b := range split.blocks {
			split.ensureBlockMeasured(b)
		}
		for b := range whole.blocks {
			whole.ensureBlockMeasured(b)
		}
		assert.Equal(t, trimRows(richRowStrings(whole)), trimRows(richRowStrings(split)), "width %v", width)
	}
}
