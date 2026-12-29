package widget

import (
	"fmt"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// oracleAlign is the alignment that puts text with explicit direction rtl at
// the edge leading puts it when its direction comes from its letters: the
// text's own leading edge, whatever the UI's direction.
func oracleAlign(rtl bool) bellui.TextAlign {
	if rtl == (bellui.CurrentLayoutDirection() == bellui.DirectionRTL) {
		return bellui.TextAlignLeading
	}
	return bellui.TextAlignTrailing
}

// A RichText paragraph that takes its direction from its letters is drawn,
// aligned and given carets as the same text with that direction set, at its
// own leading edge, in either UI direction (#1721). The paragraph's first
// strong letter decides for all of it: a wrapped row starting with a word
// of the other direction, and a segment with no letter, follow it.
func TestRichText_FirstStrongParagraphTakesItsLettersDirection(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	cases := []struct {
		parts []string
		rtl   bool
		width float32
	}{
		{[]string{"هذا يومي!"}, true, 300},
		{[]string{"Hello, عالم!"}, false, 300},
		{[]string{"12 ", "שלום", " world."}, true, 300},
		// Wrapped: the second row starts with Latin.
		{[]string{"שלום עולם Hello world again"}, true, 130},
	}
	for _, ui := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(ui)
		for _, c := range cases {
			where := fmt.Sprintf("%q, ui %v", c.parts, ui)
			mk := func(dir bellui.TextDirection, align bellui.TextAlign) (*RichText, bellui.Window) {
				var segs []RichTextSegment
				for _, p := range c.parts {
					st := RichTextStyleInline
					st.TextStyle.Direction = dir
					st.Alignment = align
					segs = append(segs, &TextSegment{Style: st, Text: p})
				}
				rt := NewRichText(segs...)
				rt.wrapping = bellui.TextWrapWord
				rt.selectable = true
				w := test.NewWindow(rt)
				w.Resize(geo.NewSize(c.width, 100))
				return rt, w
			}
			explicit := bellui.TextDirectionLTR
			if c.rtl {
				explicit = bellui.TextDirectionRTL
			}
			got, gw := mk(bellui.TextDirectionFirstStrong, bellui.TextAlignLeading)
			want, ww := mk(explicit, oracleAlign(c.rtl))
			require.Equal(t, len(want.rowBounds), len(got.rowBounds), where)
			for r := range got.rowBounds {
				assert.Equal(t, explicit, got.rowBounds[r].dir, "%s: row %d direction", where, r)
			}
			assertInkAlignedWithin(t, inkColumns(ww.Canvas().Capture(), 0, 90), inkColumns(gw.Canvas().Capture(), 0, 90), 1, where)

			textSize := got.Theme().Size(theme.SizeNameText)
			pad := got.Theme().Size(theme.SizeNameInnerPadding)
			for r, b := range got.rowBounds {
				n := b.end - b.begin
				if len(b.segments) > 1 {
					n = len([]rune(strings.Join(c.parts, "")))
				}
				for col := 0; col <= n; col++ {
					gx := got.lineSizeToColumn(col, r, textSize, pad, true).Width + got.selection.alignOffsetX(r)
					wx := want.lineSizeToColumn(col, r, textSize, pad, true).Width + want.selection.alignOffsetX(r)
					if !assert.InDelta(t, wx, gx, 0.5, "%s: row %d caret %d", where, r, col) {
						break
					}
				}
			}
			gw.Close()
			ww.Close()
		}
	}
}

// Each paragraph of a Label resolves on its own.
func TestRichText_FirstStrongParagraphsResolveApart(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	l := NewLabel("Hello!\nهذا يومي!\n123\nשלום")
	l.textStyle.Direction = bellui.TextDirectionFirstStrong
	w := test.NewWindow(l)
	defer w.Close()
	w.Resize(geo.NewSize(300, 200))
	rt := l.provider
	require.Len(t, rt.rowBounds, 4)
	want := []bellui.TextDirection{
		bellui.TextDirectionLTR, bellui.TextDirectionRTL,
		bellui.TextDirectionAuto, // no letter: the UI's
		bellui.TextDirectionRTL,
	}
	for r, d := range want {
		assert.Equal(t, d, rt.rowBounds[r].dir, "row %d", r)
	}
	assert.Equal(t, bellui.TextAlignLeading, rt.rowResolveAlign(0, bellui.TextAlignLeading))
	assert.Equal(t, bellui.TextAlignTrailing, rt.rowResolveAlign(1, bellui.TextAlignLeading), "the Arabic line sits at the right")
	assert.Equal(t, bellui.TextAlignLeading, rt.rowResolveAlign(2, bellui.TextAlignLeading))

	// Text left at Auto keeps the UI's direction.
	l.textStyle.Direction = bellui.TextDirectionAuto
	l.Refresh()
	tree.CatchUpAll()
	for r := range rt.rowBounds {
		assert.Equal(t, bellui.TextDirectionAuto, rt.rowBounds[r].dir, "row %d", r)
		assert.Equal(t, bellui.TextAlignLeading, rt.rowResolveAlign(r, bellui.TextAlignLeading), "row %d", r)
	}
}

// A multi-line Entry lays its text out lazily, a line at a time: each line
// resolves on its own there too, and its caret follows the line's edge.
func TestEntry_FirstStrongLinesResolveInTheLazyModel(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	mk := func(dir bellui.TextDirection, align bellui.TextAlign) (*Entry, bellui.Window) {
		e := NewMultiLineEntry()
		e.TextStyle.Direction = dir
		e.Alignment = align
		e.SetText("Hello!\nهذا يومي!")
		w := test.NewWindow(e)
		w.Resize(geo.NewSize(300, 200))
		return e, w
	}
	e, w := mk(bellui.TextDirectionFirstStrong, bellui.TextAlignLeading)
	defer w.Close()
	rt := e.textProvider()
	require.True(t, rt.lazy, "the multi-line Entry takes the lazy model")
	assert.Equal(t, bellui.TextDirectionLTR, rt.rowBoundary(0).dir)
	assert.Equal(t, bellui.TextDirectionRTL, rt.rowBoundary(1).dir)

	o, ow := mk(bellui.TextDirectionRTL, bellui.TextAlignTrailing)
	defer ow.Close()
	for col := 0; col <= len([]rune("هذا يومي!")); col++ {
		assert.InDelta(t, o.caretRect(1, col, true).Pos.X, e.caretRect(1, col, true).Pos.X, 0.5, "line 2 caret %d", col)
	}
}

// A Hyperlink's focus box sits where its text is: at the right edge for an
// Arabic link in a left-to-right UI.
func TestHyperlink_FirstStrongFocusBoxFollowsTheText(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	mk := func(dir bellui.TextDirection, align bellui.TextAlign) (*Hyperlink, bellui.Window) {
		hl := NewHyperlink("هذا رابط", nil)
		hl.textStyle.Direction = dir
		hl.alignment = align
		hl.Refresh()
		w := test.NewWindow(hl)
		w.Resize(geo.NewSize(300, 60))
		return hl, w
	}
	got, gw := mk(bellui.TextDirectionFirstStrong, bellui.TextAlignLeading)
	defer gw.Close()
	want, ww := mk(bellui.TextDirectionRTL, bellui.TextAlignTrailing)
	defer ww.Close()
	assert.Greater(t, want.focusXPos(), float32(50), "the oracle's box is at the right")
	assert.InDelta(t, want.focusXPos(), got.focusXPos(), 0.5)
}
