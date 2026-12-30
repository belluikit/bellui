package widget

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
)

// drawnPasswordRows returns the text of each row the entry's text provider
// draws, top to bottom, and the right edge of the last one.
func drawnPasswordRows(t *testing.T, e *Entry) (rows []string, lastRight float32) {
	t.Helper()
	tree.CatchUpAll()
	for _, o := range test.TempWidgetRenderer(t, e.textProvider()).Objects() {
		txt, ok := o.(*canvas.Text)
		if !ok || !txt.Visible() {
			continue
		}
		rows = append(rows, txt.Text())
		lastRight = txt.Position().X + txt.MinSize().Width
	}
	return rows, lastRight
}

func dots(n int) string { return strings.Repeat(passwordChar, n) }

// Each row of a multi-line password draws one dot per character of its own,
// on the windowed path a scrolling field takes and on the dense one (#1950).
func TestEntry_MultiLinePassword_DotsPerRow(t *testing.T) {
	for _, c := range []struct {
		name string
		// scroll is false for a field that neither wraps nor scrolls, which
		// the dense path draws.
		scroll bool
		lazy   bool
	}{
		{name: "windowed", scroll: true, lazy: true},
		{name: "dense", scroll: false, lazy: false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := &Entry{password: true, multiLine: true}
			if !c.scroll {
				e.scroll = bellui.ScrollNone
			}
			e.ExtendBaseWidget(e)
			w := test.NewTempWindow(t, e)
			w.Resize(geo.NewSize(300, 200))

			e.SetText("ab\ncde")
			rows, _ := drawnPasswordRows(t, e)
			assert.Equal(t, []string{dots(2), dots(3)}, rows, "after SetText")
			require.Equal(t, c.lazy, e.textProvider().lazy, "the path the case is meant to take")

			e.SetText("a\nb\nc")
			rows, _ = drawnPasswordRows(t, e)
			assert.Equal(t, []string{dots(1), dots(1), dots(1)}, rows, "after SetText")

			e.SetText("")
			w.Canvas().Focus(e)
			test.Type(e, "ab")
			test.Type(e, "\n")
			test.Type(e, "cde")
			rows, right := drawnPasswordRows(t, e)
			assert.Equal(t, []string{dots(2), dots(3)}, rows, "after typing")

			assert.Equal(t, 1, e.cursorRow)
			assert.Equal(t, 3, e.cursorColumn)
			assert.InDelta(t, right, e.CursorPosition().X, 1, "the caret sits after the last dot of its row")
		})
	}
}

// A wrapped password row draws the dots of its own part of the line.
func TestEntry_MultiLinePassword_WrappedRows(t *testing.T) {
	e := &Entry{password: true, multiLine: true, wrapping: bellui.TextWrapBreak}
	e.ExtendBaseWidget(e)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(120, 300))

	const text = "abcdefghijklmnopqrstuvwxyz"
	e.SetText(text)
	rows, _ := drawnPasswordRows(t, e)
	require.Greater(t, len(rows), 1, "the line wraps")
	total := 0
	for i, r := range rows {
		n := utf8.RuneCountInString(r)
		assert.Equal(t, dots(n), r, "row %d is all dots", i)
		total += n
	}
	assert.Equal(t, utf8.RuneCountInString(text), total, "one dot per character in all, %q", rows)
}

// The dense path's incremental render, which redraws only the rows an edit
// touched, draws a concealed row's own dots too (#1950). An Entry holds one
// segment and never takes it, so the test builds the RichText directly.
func TestRichText_ConcealedRowsIncremental(t *testing.T) {
	secret := &TextSegment{Text: "ab\ncde", Style: RichTextStyle{Inline: true, concealed: true}}
	// Enough plain segments after it that the document records the state
	// the incremental render needs (denseIncrMinSegments).
	segs := []RichTextSegment{secret}
	for range denseIncrMinSegments {
		segs = append(segs, &TextSegment{Text: "x", Style: RichTextStyleInline})
	}
	rt := NewRichText(segs...)
	test.TempWidgetRenderer(t, rt)
	rt.Resize(geo.NewSize(300, 600))
	rt.Refresh()
	require.NotNil(t, rt.denseIncr, "the document can take the incremental render")

	rows := func() (out []string) {
		for _, o := range test.TempWidgetRenderer(t, rt).Objects() {
			if txt, ok := o.(*canvas.Text); ok {
				out = append(out, txt.Text())
			}
		}
		return out
	}
	xs := strings.Repeat("x", denseIncrMinSegments)
	assert.Equal(t, []string{dots(2), dots(3) + xs}, joinRows(rows()), "the full render")

	before := denseIncrRenders
	secret.Text = "ab\ncdef"
	rt.Refresh()
	require.Equal(t, before+1, denseIncrRenders, "the edit took the incremental render")
	assert.Equal(t, []string{dots(2), dots(4) + xs}, joinRows(rows()), "the incremental render")
}

// joinRows joins the drawn texts that continue a row: the first text of a
// row starts with a dot, the plain segments that follow it are "x".
func joinRows(texts []string) (rows []string) {
	for _, t := range texts {
		if len(rows) > 0 && t == "x" {
			rows[len(rows)-1] += t
			continue
		}
		rows = append(rows, t)
	}
	return rows
}
