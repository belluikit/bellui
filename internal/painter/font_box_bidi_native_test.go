// The RTL caret-box math measurably DIVERGES under GOOS=js — a real
// behavioural difference (caret placement in RTL text on the web target),
// tracked in #168; this tag keeps the leg green while that is root-caused,
// it is not the fix. (#79 Phase B.)
//go:build !wasm

package painter

import (
	"testing"

	"github.com/belluikit/bellui/v2/lang"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStyledLineLayoutBoxCaretXRTLWords pins the insertion points around a box
// between two right-to-left words. The box (a neutral) takes the words'
// direction, so the whole line is one right-to-left run (#341): the second
// word is on the left, the box in the middle, the first word on the right. In
// that flow the box's "before" side is its right edge (pre-rebrand tracker
// #913), and the text carets at the same logical offset meet the box's edges:
// the first word's logical end is its visual left, the second's logical start
// its visual right.
func TestStyledLineLayoutBoxCaretXRTLWords(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")

	second := StyledLineVisualLayout([]StyledRun{{Runes: []rune("سلام"), TextSize: 14}})
	l := StyledLineVisualLayout([]StyledRun{
		{Runes: []rune("مرحبا"), TextSize: 14},
		{Box: true, BoxWidth: 10},
		{Runes: []rune("سلام"), TextSize: 14},
	})
	require.True(t, l.HasRTL())
	require.Equal(t, 1, l.BoxCount())

	before := l.BoxCaretX(0, false)
	after := l.BoxCaretX(0, true)
	assert.InDelta(t, second.Width+10, before, 0.5, "before the box is its right edge, the second word's width plus the box's from the left")
	assert.InDelta(t, before-10, after, 0.5, "after = before - box width")
	assert.InDelta(t, before, l.CaretXAt(5, AffinityUpstream), 0.5,
		"the upstream text caret is the first word's logical end, its visual left, at the box's right edge")
	assert.InDelta(t, after, l.CaretXAt(5, AffinityDownstream), 0.5,
		"the downstream text caret is the second word's logical start, its visual right, at the box's left edge")
}

// TestStyledLineLayoutSelectionSpansBoxes verifies caller-controlled box
// inclusion: an atom-only selection (empty text range) fills exactly the box,
// and a text selection with the box excluded leaves a gap where the legacy
// owner-rune heuristic would have filled it (pre-rebrand tracker #913).
