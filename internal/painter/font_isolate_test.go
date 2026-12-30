package painter

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
)

// isolateRuns builds a line's styled runs from (text, isolate) pairs, all in
// one face.
func isolateRuns(style bellui.TextStyle, parts ...any) []StyledRun {
	var runs []StyledRun
	for i := 0; i < len(parts); i += 2 {
		runs = append(runs, StyledRun{
			Runes: []rune(parts[i].(string)), TextSize: 14, Style: style,
			Isolate: parts[i+1].(bellui.TextDirection),
		})
	}
	return runs
}

// visualString returns a line's runes read left to right as layout places
// them.
func visualString(t *testing.T, layout LineLayout, text string) string {
	t.Helper()
	runes := []rune(text)
	idx := make([]int, len(runes))
	lefts := make([]float32, len(runes))
	for i := range runes {
		l, _, ok := layout.RuneExtent(i)
		require.True(t, ok, "rune %d has no extent", i)
		idx[i], lefts[i] = i, l
	}
	sort.SliceStable(idx, func(a, b int) bool { return lefts[idx[a]] < lefts[idx[b]] })
	out := make([]rune, len(runes))
	for k, i := range idx {
		out[k] = runes[i]
	}
	return string(out)
}

// A run with an Isolate reorders on its own (#1760). In `f("مرحبا ", 2)` the
// string's trailing space belongs at the Arabic's end, its left, and the code
// after the string stays after it. As part of the line, the string's Arabic
// takes ", 2" into its right-to-left run instead.
func TestStyledLineVisualLayout_IsolateKeepsTheLineAround(t *testing.T) {
	ltr := bellui.TextStyle{Direction: bellui.TextDirectionLTR}
	auto, fs := bellui.TextDirectionAuto, bellui.TextDirectionFirstStrong
	const line = `f("مرحبا ", 2)`

	plain := StyledLineVisualLayout(isolateRuns(ltr, `f(`, auto, `"مرحبا "`, auto, `, 2)`, auto))
	assert.Equal(t, `f("2 ," ابحرم)`, visualString(t, plain, line), "without an isolate")

	isolated := StyledLineVisualLayout(isolateRuns(ltr, `f(`, auto, `"مرحبا "`, fs, `, 2)`, auto))
	assert.Equal(t, `f(" ابحرم", 2)`, visualString(t, isolated, line), "the string an isolate")
	assert.Equal(t, plain.Width, isolated.Width, "an isolate moves glyphs, it adds none")
	assert.True(t, isolated.HasRTL())

	// A fixed direction: the same Arabic in a left-to-right isolate keeps its
	// letters right to left but its neutrals left to right.
	fixed := StyledLineVisualLayout(isolateRuns(ltr, `f(`, auto, `"مرحبا "`, bellui.TextDirectionLTR, `, 2)`, auto))
	assert.Equal(t, `f("ابحرم ", 2)`, visualString(t, fixed, line), "a left-to-right isolate")
}

// Consecutive runs with the same Isolate are one isolate: a string that
// semantic colouring cuts in two reads as it does whole. One isolate per run
// would put the second piece's letters after the first's, on their right.
func TestStyledLineVisualLayout_ConsecutiveIsolatesJoin(t *testing.T) {
	ltr := bellui.TextStyle{Direction: bellui.TextDirectionLTR}
	auto, fs := bellui.TextDirectionAuto, bellui.TextDirectionFirstStrong
	const line = `f("مرحبا ", 2)`

	whole := StyledLineVisualLayout(isolateRuns(ltr, `f(`, auto, `"مرحبا "`, fs, `, 2)`, auto))
	split := StyledLineVisualLayout(isolateRuns(ltr, `f(`, auto, `"مرح`, fs, `با "`, fs, `, 2)`, auto))
	assert.Equal(t, `f(" ابحرم", 2)`, visualString(t, split, line))
	assert.Equal(t, whole.Carets, split.Carets, "a split string lays out as the whole one")

	// Different faces are shaped apart but still share the isolate.
	bold := ltr
	bold.Bold = true
	runs := isolateRuns(ltr, `f(`, auto, `"مرح`, fs, `با "`, fs, `, 2)`, auto)
	runs[2].Style = bold
	assert.Equal(t, `f(" ابحرم", 2)`, visualString(t, StyledLineVisualLayout(runs), line), "a split across faces")
}

// The line's own direction comes from its first strong letter outside any
// isolate (UAX #9 P2), so a line opening with an Arabic string is still
// left to right when its code is.
func TestStyledLineVisualLayout_IsolateSkippedForBaseDirection(t *testing.T) {
	first := bellui.TextStyle{Direction: bellui.TextDirectionFirstStrong}
	auto, fs := bellui.TextDirectionAuto, bellui.TextDirectionFirstStrong
	const line = `"مرحبا" + x`

	isolated := StyledLineVisualLayout(isolateRuns(first, `"مرحبا"`, fs, ` + x`, auto))
	assert.Equal(t, `"ابحرم" + x`, visualString(t, isolated, line), "base from x: left to right")

	plain := StyledLineVisualLayout(isolateRuns(first, `"مرحبا"`, auto, ` + x`, auto))
	assert.Equal(t, `x + "ابحرم"`, visualString(t, plain, line), "base from the Arabic: right to left")
}

// A plain line's layout records its bidi level runs, which a highlighted row
// is drawn by (#1760), and LineVisualLayout agrees with the styled layout.
func TestLineVisualLayout_Runs(t *testing.T) {
	ltr := bellui.TextStyle{Direction: bellui.TextDirectionLTR}
	runes := []rune(`ab مرحبا cd`)
	face := CachedFontFace(ltr, nil, nil)
	layout := LineVisualLayout(face.Fonts, runes, 14, ltr)
	assert.Equal(t, []LineRun{{0, 3, false}, {3, 8, true}, {8, 11, false}}, layout.Runs())
	styled := StyledLineVisualLayout(isolateRuns(ltr, string(runes), bellui.TextDirectionAuto))
	assert.Equal(t, styled.Runs(), layout.Runs())
}

// An isolated run is not joined to a neighbour outside its isolate, even one
// in the same face holding right-to-left text, as neighbours of one face
// otherwise are for cursive joining (joinAdjacentStyledRuns).
func TestStyledLineVisualLayout_IsolateNotJoinedToTheLine(t *testing.T) {
	ltr := bellui.TextStyle{Direction: bellui.TextDirectionLTR}
	auto, fs := bellui.TextDirectionAuto, bellui.TextDirectionFirstStrong
	const line = `x مرحبا "سلام!"`
	layout := StyledLineVisualLayout(isolateRuns(ltr, `x مرحبا `, auto, `"سلام!"`, fs))
	bang, _, _ := layout.RuneExtent(runeIndex(t, line, "!"))
	seen, _, _ := layout.RuneExtent(runeIndex(t, line, "س"))
	assert.Less(t, bang, seen, `the "!" ends the isolated Arabic, on its left`)
}
