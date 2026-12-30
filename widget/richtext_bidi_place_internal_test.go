package widget

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// inkColumns reports, for each column of img, whether rows [y0, y1) hold
// clear ink there: a pixel at least a sixth of full intensity from the
// background, so the faint edge of a glyph is left out.
func inkColumns(img image.Image, y0, y1 int) []bool {
	bgR, _, _, _ := img.At(0, 0).RGBA()
	b := img.Bounds()
	cols := make([]bool, b.Dx())
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := y0; y < y1 && y < b.Max.Y; y++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if d := int(r>>8) - int(bgR>>8); d > 42 || d < -42 {
				cols[x-b.Min.X] = true
				break
			}
		}
	}
	return cols
}

// assertInkAligned checks that got and want hold ink in the same columns, give
// or take a pixel: each segment is placed at a fractional x of its own, which
// the painter rounds apart from the one-segment text's. A word drawn elsewhere,
// or a space lost or added, leaves columns of ink with none beside them in the
// other.
func assertInkAligned(t *testing.T, want, got []bool, msg string) bool {
	t.Helper()
	return assertInkAlignedWithin(t, want, got, 1, msg)
}

// assertInkAlignedWithin is assertInkAligned with ink allowed slack columns
// away. The software painter rounds each text's x up to a pixel
// (scale.ToScreenCoordinate), so a row drawn as several texts can land a
// column further right than the same row drawn as one.
func assertInkAlignedWithin(t *testing.T, want, got []bool, slack int, msg string) bool {
	t.Helper()
	near := func(cols []bool, x int) bool {
		for d := -slack; d <= slack; d++ {
			if x+d >= 0 && x+d < len(cols) && cols[x+d] {
				return true
			}
		}
		return false
	}
	any := false
	var stray []int
	for x := range want {
		any = any || want[x]
		if got[x] && !near(want, x) || want[x] && !near(got, x) {
			stray = append(stray, x)
		}
	}
	return assert.True(t, any, "%s: the oracle draws nothing", msg) &&
		assert.Empty(t, stray, "%s: columns with ink in only one of the two", msg)
}

// A row of several segments holding right-to-left text is drawn in the row's
// bidi visual order, as the same text in one segment is, in either window
// direction and at every alignment (#1441). Drawn side by side, the segments
// read in logical order from the left: "שלום עולם " + "זה טקסט" drew its second
// half on the right, where a reader starts, and the carets, which already
// followed the visual order, sat on the other half's glyphs. Ink extents alone
// hid it: the swapped halves cover nearly the same span.
//
// The texts are right-to-left only. With a Latin word in the row, the
// one-segment text is no oracle: a segment measured on its own is a fraction
// of a pixel wider or narrower than inside the longer run (0.5–0.9 px for
// "Bellui" after "שלום "), with or without this placement, and in a
// right-to-left base both the painter and the caret layout order the runs
// logically (#341).
func TestRichText_RTLSegmentsDrawnInVisualOrder(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	texts := []struct {
		name  string
		parts []string
	}{
		{"two segments", []string{"שלום עולם ", "זה טקסט"}},
		{"three segments", []string{"שלום ", "עולם זה", " טקסט"}},
		{"split inside a word", []string{"שלום עו", "לם זה טקסט"}},
	}
	for _, dir := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(dir)
		for _, tx := range texts {
			for _, align := range []bellui.TextAlign{bellui.TextAlignLeading, bellui.TextAlignTrailing, bellui.TextAlignCenter} {
				where := fmt.Sprintf("%s, window direction %v, align %v", tx.name, dir, align)
				st := RichTextStyleInline
				st.Alignment = align
				mk := func(parts ...string) (*RichText, bellui.Window) {
					var segs []RichTextSegment
					for _, p := range parts {
						segs = append(segs, &TextSegment{Style: st, Text: p})
					}
					rt := NewRichText(segs...)
					rt.selectable = true
					w := test.NewWindow(rt)
					w.Resize(geo.NewSize(400, 60))
					return rt, w
				}
				split, sw := mk(tx.parts...)
				_, ww := mk(strings.Join(tx.parts, ""))
				require.Len(t, split.rowBounds, 1, where)

				assertInkAligned(t, inkColumns(ww.Canvas().Capture(), 0, 40), inkColumns(sw.Canvas().Capture(), 0, 40), where)
				sw.Close()
				ww.Close()
			}
		}
	}
}

// The order holds when the row wraps: each wrapped row of a right-to-left
// paragraph split into segments is drawn as the one-segment paragraph's row.
// The paragraph has no closing full stop: a neutral mark at the end of a line
// becomes a run of its own, which both the painter and the caret layout place
// in logical order (#341), so the one-segment line is no oracle for it.
func TestRichText_RTLSegmentsDrawnInVisualOrderWrapped(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	parts := []string{"שלום עולם זה ", "טקסט ארוך מאוד", " שעובר לשורה הבאה בסוף"}
	mk := func(parts ...string) (*RichText, bellui.Window) {
		var segs []RichTextSegment
		for _, p := range parts {
			segs = append(segs, &TextSegment{Style: RichTextStyleInline, Text: p})
		}
		rt := NewRichText(segs...)
		rt.wrapping = bellui.TextWrapWord
		return rt, test.NewWindow(rt)
	}
	split, sw := mk(parts...)
	whole, ww := mk(strings.Join(parts, ""))
	defer sw.Close()
	defer ww.Close()
	compared := 0
	for width := float32(150); width <= 360; width += 3 {
		sw.Resize(geo.NewSize(width, 200))
		ww.Resize(geo.NewSize(width, 200))
		if !slices.Equal(richRowStrings(split), richRowStrings(whole)) {
			continue // rows broken elsewhere: not the same picture
		}
		compared++
		si, wi := sw.Canvas().Capture(), ww.Canvas().Capture()
		for row := range len(split.rowBounds) {
			y0, h := split.RowGeometry(row)
			msg := fmt.Sprintf("width %v, row %d %q", width, row, richRowStrings(split)[row])
			if !assertInkAligned(t, inkColumns(wi, int(y0), int(y0+h)), inkColumns(si, int(y0), int(y0+h)), msg) {
				break
			}
		}
	}
	assert.Greater(t, compared, 20, "the split and whole paragraphs must wrap alike at many widths")
}

// An inline non-text segment in a right-to-left row is drawn where the caret
// layout puts its box, so a tap on the link lands on the link's slot (#1441).
// Which slot that is follows the caret layout's run order, which #341 covers.
func TestRichText_RTLRowPlacesLinkAtItsBox(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	for _, dir := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		bellui.SetLayoutDirection(dir)
		for _, align := range []bellui.TextAlign{bellui.TextAlignLeading, bellui.TextAlignTrailing, bellui.TextAlignCenter} {
			where := fmt.Sprintf("window direction %v, align %v", dir, align)
			st := RichTextStyleInline
			st.Alignment = align
			rt := NewRichText(
				&TextSegment{Style: st, Text: "שלום "},
				&HyperlinkSegment{Text: "קישור", Alignment: align},
				&TextSegment{Style: st, Text: " עולם"},
			)
			rt.selectable = true
			w := test.NewWindow(rt)
			w.Resize(geo.NewSize(400, 60))
			require.Len(t, rt.rowBounds, 1, where)

			layout, ok := rt.rowVisualLayout(0)
			require.True(t, ok, where)
			boxLeft, _, ok := layout.BoxExtent(0)
			require.True(t, ok, where)
			pad := rt.Theme().Size(theme.SizeNameInnerPadding)
			want := boxLeft + pad - rt.inset.Width + rt.selection.alignOffsetX(0)

			var link core.CanvasObject
			for _, o := range test.TempWidgetRenderer(t, rt).Objects() {
				if c, ok := o.(*bellui.Container); ok && len(c.Objects()) > 0 {
					if _, ok := c.Objects()[0].(*Hyperlink); ok {
						link = o
					}
				}
			}
			require.NotNil(t, link, where)
			assert.InDelta(t, want, link.Position().X, 0.05, "%s: the link is drawn at its box", where)
			w.Close()
		}
	}
}

// A segment whose letters a neighbour's split in the bidi order is drawn in
// pieces, one per level run of the row (#1444); kept apart, the same words
// are placed whole.
func TestRichText_BidiPlacementDrawsInterleavedSegmentsInPieces(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	rt := NewRichText(
		&TextSegment{Style: RichTextStyleInline, Text: "abc שלום"},
		&TextSegment{Style: RichTextStyleInline, Text: " עולם def"},
	)
	w := test.NewWindow(rt)
	defer w.Close()
	w.Resize(geo.NewSize(400, 60))
	require.Len(t, rt.rowBounds, 1)
	objs := rt.rowTextObjects(t)
	require.Len(t, objs, 2)
	place := rt.bidiRowPlacement(&rt.rowBounds[0], objs, bellui.TextAlignLeading, 380, 0, false)
	require.NotNil(t, place.xs)
	require.Len(t, place.frags, 2)
	var texts []string
	for _, fs := range place.frags {
		for _, f := range fs {
			texts = append(texts, f.text)
		}
	}
	// The space before "def" is between Hebrew and Latin in a left-to-right
	// row: level 0, with "def".
	assert.Equal(t, []string{"abc ", "שלום", " עולם", " def"}, texts)
	for _, o := range objs {
		assert.False(t, o.Visible(), "a segment drawn in pieces hides its own object")
	}

	// Kept apart, the same words are placed whole.
	rt.segments = []RichTextSegment{
		&TextSegment{Style: RichTextStyleInline, Text: "abc "},
		&TextSegment{Style: RichTextStyleInline, Text: "שלום עולם"},
	}
	rt.Refresh()
	objs = rt.rowTextObjects(t)
	require.Len(t, objs, 2)
	place = rt.bidiRowPlacement(&rt.rowBounds[0], objs, bellui.TextAlignLeading, 380, 0, false)
	assert.NotNil(t, place.xs)
	assert.Nil(t, place.frags)
	for _, o := range objs {
		assert.True(t, o.Visible())
	}
	assert.Empty(t, rt.bidiFrags, "no pieces are left from the interleaved row")
}

// rowTextObjects returns the text objects t's renderer draws its rows with.
func (t *RichText) rowTextObjects(tb *testing.T) []core.CanvasObject {
	tb.Helper()
	var objs []core.CanvasObject
	for _, o := range test.TempWidgetRenderer(tb, t).Objects() {
		if _, ok := o.(*canvas.Text); ok {
			objs = append(objs, o)
		}
	}
	return objs
}

// A row whose segments interleave in the bidi order is drawn as the same text
// in one segment is, in either window direction and at every alignment, and
// its carets land on its glyphs (#1444). Each row interleaves: a neighbour's
// text is drawn between two runs of one segment.
func TestRichText_InterleavedSegmentsDrawnInVisualOrder(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	rows := []struct {
		dir   bellui.Direction
		parts []string
	}{
		{bellui.DirectionLTR, []string{"abc שלום", " עולם def"}},
		{bellui.DirectionLTR, []string{"ليلى ", "123 abc"}},
		{bellui.DirectionRTL, []string{"Hello ", "world!"}},
		{bellui.DirectionRTL, []string{"שלום Bellui", " 1.0 עולם."}},
	}
	compared := 0
	for _, row := range rows {
		bellui.SetLayoutDirection(row.dir)
		for _, align := range []bellui.TextAlign{bellui.TextAlignLeading, bellui.TextAlignTrailing, bellui.TextAlignCenter} {
			where := fmt.Sprintf("%q, window direction %v, align %v", row.parts, row.dir, align)
			st := RichTextStyleInline
			st.Alignment = align
			mk := func(parts ...string) (*RichText, bellui.Window) {
				var segs []RichTextSegment
				for _, p := range parts {
					segs = append(segs, &TextSegment{Style: st, Text: p})
				}
				rt := NewRichText(segs...)
				rt.selectable = true
				w := test.NewWindow(rt)
				w.Resize(geo.NewSize(400, 60))
				return rt, w
			}
			split, sw := mk(row.parts...)
			whole, ww := mk(strings.Join(row.parts, ""))
			require.Len(t, split.rowBounds, 1, where)
			require.NotEmpty(t, split.bidiFrags, "%s: drawn in pieces", where)
			compared++

			// Each piece is a text of its own, so it snaps to a pixel where
			// the one text does not; a wrong order is off by a word.
			assertInkAlignedWithin(t, inkColumns(ww.Canvas().Capture(), 0, 40), inkColumns(sw.Canvas().Capture(), 0, 40), 2, where)

			textSize := split.Theme().Size(theme.SizeNameText)
			pad := split.Theme().Size(theme.SizeNameInnerPadding)
			for col := 0; col <= len([]rune(strings.Join(row.parts, ""))); col++ {
				sx := split.lineSizeToColumn(col, 0, textSize, pad, true).Width + split.selection.alignOffsetX(0)
				wx := whole.lineSizeToColumn(col, 0, textSize, pad, true).Width + whole.selection.alignOffsetX(0)
				if !assert.InDelta(t, wx, sx, 1, "%s: caret x of column %d", where, col) {
					break
				}
			}
			sw.Close()
			ww.Close()
		}
	}
	assert.Equal(t, 12, compared)
}

// rtlSegmentDoc is a right-to-left document of 200 paragraphs, each three
// segments, for the placement benchmarks.
func rtlSegmentDoc() []RichTextSegment {
	var segs []RichTextSegment
	for range 200 {
		segs = append(segs,
			&TextSegment{Style: RichTextStyleInline, Text: "שלום עולם זה טקסט "},
			&TextSegment{Style: RichTextStyleStrong, Text: "מודגש"},
			&TextSegment{Style: RichTextStyleParagraph, Text: " שעובר לשורה הבאה בסוף הפסקה"},
		)
	}
	return segs
}

// Laying out again at the same width reuses each row's placement
// (cachedBidiPlacement): shaping every row again made this 26.9 ms against
// 0.06 ms without placement; cached it is 0.16 ms.
func BenchmarkRichTextRTLSegmentsLayout(b *testing.B) {
	test.NewTempApp(b)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	rt := NewRichText(rtlSegmentDoc()...)
	rt.wrapping = bellui.TextWrapWord
	w := test.NewWindow(rt)
	defer w.Close()
	w.Resize(geo.NewSize(400, 600))
	r := cache.Renderer(rt)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Layout(geo.NewSize(380, 20000))
	}
}

// A resize wraps the rows again, so each is placed afresh: 2.4 ms against
// 1.05 ms without placement.
func BenchmarkRichTextRTLSegmentsResize(b *testing.B) {
	test.NewTempApp(b)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	rt := NewRichText(rtlSegmentDoc()...)
	rt.wrapping = bellui.TextWrapWord
	w := test.NewWindow(rt)
	defer w.Close()
	w.Resize(geo.NewSize(400, 600))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.Resize(geo.NewSize(float32(300+i%40), 20000))
	}
}

// A row placed in one window direction is placed again when the direction
// changes: the cached placement (cachedBidiPlacement) is only reused in the
// direction it was computed in.
func TestRichText_RTLSegmentsFollowADirectionChange(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	parts := []string{"שלום עולם ", "זה טקסט"}
	split := NewRichText(&TextSegment{Style: RichTextStyleInline, Text: parts[0]}, &TextSegment{Style: RichTextStyleInline, Text: parts[1]})
	whole := NewRichText(&TextSegment{Style: RichTextStyleInline, Text: strings.Join(parts, "")})
	sw, ww := test.NewWindow(split), test.NewWindow(whole)
	defer sw.Close()
	defer ww.Close()
	for _, dir := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL, bellui.DirectionLTR} {
		bellui.SetLayoutDirection(dir)
		sw.Resize(geo.NewSize(400, 60))
		ww.Resize(geo.NewSize(400, 60))
		split.Refresh()
		whole.Refresh()
		assertInkAligned(t, inkColumns(ww.Canvas().Capture(), 0, 40), inkColumns(sw.Canvas().Capture(), 0, 40),
			fmt.Sprintf("window direction %v", dir))
	}
}

// A scrolling RichText draws the pieces of an interleaved row inside its
// scroll content, so they move with the text (#1444).
func TestRichText_InterleavedSegmentsDrawnInScroll(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	mk := func(parts ...string) (*RichText, bellui.Window) {
		var segs []RichTextSegment
		for _, p := range parts {
			segs = append(segs, &TextSegment{Style: RichTextStyleInline, Text: p})
		}
		rt := NewRichText(segs...)
		rt.scroll = bellui.ScrollBoth
		w := test.NewWindow(rt)
		w.Resize(geo.NewSize(400, 60))
		return rt, w
	}
	split, sw := mk("abc שלום", " עולם def")
	defer sw.Close()
	_, ww := mk("abc שלום עולם def")
	defer ww.Close()
	require.NotEmpty(t, split.bidiFrags)
	require.NotNil(t, split.scr)
	box := split.scr.Content().(*bellui.Container).Objects()[1].(*bellui.Container)
	assert.Same(t, split.bidiOverlay, box.Objects()[len(box.Objects())-1], "the pieces are drawn in the scroll content")
	assertInkAlignedWithin(t, inkColumns(ww.Canvas().Capture(), 0, 40), inkColumns(sw.Canvas().Capture(), 0, 40), 2, "scrolling")

	// Once the row no longer interleaves, the overlay goes.
	split.segments = []RichTextSegment{&TextSegment{Style: RichTextStyleInline, Text: "abc def"}}
	split.Refresh()
	tree.CatchUpAll()
	box = split.scr.Content().(*bellui.Container).Objects()[1].(*bellui.Container)
	assert.NotContains(t, box.Objects(), core.CanvasObject(split.bidiOverlay))
	assert.Empty(t, split.bidiFrags)
}

// A tab in a segment drawn in pieces starts a piece of its own: the row's
// layout puts a tab at a stop counted from where its segment starts, which a
// piece drawn on its own would count from itself, so the text after the tab
// would not be where the caret puts it (#1444).
func TestRichText_InterleavedSegmentTabStartsAPiece(t *testing.T) {
	test.NewTempApp(t)
	defer bellui.SetLayoutDirection(bellui.DirectionAuto)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	rt := NewRichText(
		&TextSegment{Style: RichTextStyleInline, Text: "abc שלום"},
		&TextSegment{Style: RichTextStyleInline, Text: " עולם d\tef"},
	)
	rt.selectable = true
	w := test.NewWindow(rt)
	defer w.Close()
	w.Resize(geo.NewSize(400, 60))
	require.NotEmpty(t, rt.bidiFrags)

	textSize := rt.Theme().Size(theme.SizeNameText)
	pad := rt.Theme().Size(theme.SizeNameInnerPadding)
	col := len([]rune("abc שלום עולם d\t")) // the "e"
	caret := rt.lineSizeToColumn(col, 0, textSize, pad, true).Width + rt.selection.alignOffsetX(0)
	var ef *canvas.Text
	for _, e := range rt.bidiFrags {
		for _, txt := range e.texts[:e.n] {
			assert.NotContains(t, txt.Text(), "\t", "a piece draws no tab")
			if txt.Text() == "ef" {
				ef = txt
			}
		}
	}
	require.NotNil(t, ef, "the text after the tab is a piece")
	assert.InDelta(t, caret, ef.Position().X, 0.5, "the piece after the tab starts at its caret")
}
