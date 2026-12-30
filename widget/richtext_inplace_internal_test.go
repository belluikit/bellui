package widget

import (
	"net/url"
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
)

// Narrow and wide texts of the same byte length: an in-place edit from one to
// the other changes no length the content checks see, only where lines break
// or truncate.
const (
	inplaceNarrow = "iiii iiii iiii iiii iiii iiii"
	inplaceWide   = "WWWW WWWW WWWW WWWW WWWW WWWW"
)

// drawnRows returns the text of each row a RichText's renderer draws.
func drawnRows(rt *RichText) []string {
	var rows []string
	for _, txt := range richTextRenderTexts(rt) {
		rows = append(rows, txt.Text())
	}
	return rows
}

func rowLens(rows []string) []int {
	lens := make([]int, len(rows))
	for i, r := range rows {
		lens[i] = len(r)
	}
	return lens
}

// A widget that edits its RichText segment in place to same-length text of other
// widths must lay it out as a fresh widget showing that text would (#1305).
func TestRichText_InPlaceSameLengthEdit_Relayouts(t *testing.T) {
	u, _ := url.Parse("https://example.com")
	for name, tc := range map[string]struct {
		build func(text string) core.CanvasObject // a widget showing text
		set   func(obj core.CanvasObject, text string)
		rich  func(obj core.CanvasObject) *RichText
	}{
		"Hyperlink.SetText": {
			build: func(text string) core.CanvasObject {
				hl := NewHyperlink(text, u)
				hl.wrapping = bellui.TextWrapWord
				return hl
			},
			set:  func(obj core.CanvasObject, text string) { obj.(*Hyperlink).SetText(text) },
			rich: func(obj core.CanvasObject) *RichText { return &obj.(*Hyperlink).provider },
		},
		"Entry.SetPlaceHolder": {
			build: func(text string) core.CanvasObject {
				e := NewMultiLineEntry()
				e.wrapping = bellui.TextWrapWord
				e.SetPlaceHolder(text)
				return e
			},
			set:  func(obj core.CanvasObject, text string) { obj.(*Entry).SetPlaceHolder(text) },
			rich: func(obj core.CanvasObject) *RichText { return obj.(*Entry).placeholderProvider() },
		},
		// The exported field, applied by Refresh through Entry.syncSegments rather
		// than SetPlaceHolder.
		"Entry.PlaceHolder field": {
			build: func(text string) core.CanvasObject {
				e := NewMultiLineEntry()
				e.wrapping = bellui.TextWrapWord
				e.placeHolder = text
				return e
			},
			set: func(obj core.CanvasObject, text string) {
				e := obj.(*Entry)
				e.placeHolder = text
				e.Refresh()
			},
			rich: func(obj core.CanvasObject) *RichText { return obj.(*Entry).placeholderProvider() },
		},
		"Select.SetSelected": {
			build: func(text string) core.CanvasObject {
				s := NewSelect([]string{inplaceNarrow, inplaceWide}, nil)
				s.SetSelected(text)
				return s
			},
			set:  func(obj core.CanvasObject, text string) { obj.(*Select).SetSelected(text) },
			rich: func(obj core.CanvasObject) *RichText { return cache.Renderer(obj.(*Select)).(*selectRenderer).label },
		},
		"SearchSelect.SetSelected": {
			build: func(text string) core.CanvasObject {
				s := NewSearchSelect([]string{inplaceNarrow, inplaceWide}, nil)
				s.SetSelected(text)
				return s
			},
			set: func(obj core.CanvasObject, text string) { obj.(*SearchSelect).SetSelected(text) },
			rich: func(obj core.CanvasObject) *RichText {
				return cache.Renderer(obj.(*SearchSelect)).(*searchSelectRenderer).label
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			show := func(obj core.CanvasObject) {
				w := test.NewTempWindow(t, obj)
				w.SetPadded(false)
				w.Resize(geo.NewSize(120, 300))
				obj.Refresh()
			}

			fresh := tc.build(inplaceWide)
			show(fresh)
			want := drawnRows(tc.rich(fresh))

			edited := tc.build(inplaceNarrow)
			show(edited)
			before := drawnRows(tc.rich(edited))
			tc.set(edited, inplaceWide)
			tree.CatchUpAll()

			// A stale layout keeps the old row lengths, so they must differ or a
			// stale and a fresh layout would look the same.
			assert.NotEqual(t, rowLens(want), rowLens(before), "narrow and wide text break alike; this proves nothing")
			assert.Equal(t, want, drawnRows(tc.rich(edited)))
		})
	}
}

// Entry.syncSegments restyles the placeholder segment in place too, so a style
// that changes glyph widths must re-lay it out like a fresh placeholder (#1305).
func TestEntry_PlaceHolderRestyle_Relayouts(t *testing.T) {
	test.NewTempApp(t)
	build := func(style bellui.TextStyle) *Entry {
		e := NewMultiLineEntry()
		e.wrapping = bellui.TextWrapWord
		e.textStyle = style
		e.placeHolder = inplaceNarrow
		w := test.NewTempWindow(t, e)
		w.SetPadded(false)
		w.Resize(geo.NewSize(120, 300))
		e.Refresh()
		return e
	}
	bold := bellui.TextStyle{Bold: true}

	want := drawnRows(build(bold).placeholderProvider())

	edited := build(bellui.TextStyle{})
	before := drawnRows(edited.placeholderProvider())
	edited.textStyle = bold
	edited.Refresh()
	tree.CatchUpAll()

	assert.NotEqual(t, rowLens(want), rowLens(before), "regular and bold text break alike; this proves nothing")
	assert.Equal(t, want, drawnRows(edited.placeholderProvider()))
}

// The TextSegment and RichText.Segments docs tell apps to replace a segment to
// change it, because an in-place same-length edit is not seen (#1305, option E).
// These pin both halves of that contract.
func TestRichText_SegmentChangeContract(t *testing.T) {
	bold := RichTextStyleInline
	bold.TextStyle.Bold = true
	for name, tc := range map[string]struct {
		from, to TextSegment
	}{
		"text":  {from: TextSegment{Style: RichTextStyleInline, Text: inplaceNarrow}, to: TextSegment{Style: RichTextStyleInline, Text: inplaceWide}},
		"style": {from: TextSegment{Style: RichTextStyleInline, Text: inplaceNarrow}, to: TextSegment{Style: bold, Text: inplaceNarrow}},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			show := func(seg TextSegment) *RichText {
				rt := NewRichText(&seg)
				rt.wrapping = bellui.TextWrapWord
				w := test.NewTempWindow(t, rt)
				w.SetPadded(false)
				w.Resize(geo.NewSize(120, 300))
				rt.Refresh()
				return rt
			}
			want := drawnRows(show(tc.to))

			replaced := show(tc.from)
			before := drawnRows(replaced)
			require.NotEqual(t, rowLens(want), rowLens(before), "old and new content break alike; this proves nothing")
			next := tc.to
			replaced.segments[0] = &next
			replaced.Refresh()
			assert.Equal(t, want, drawnRows(replaced), "a replaced segment must be laid out afresh")

			// The documented gap. If this starts re-laying out, in-place edits are
			// covered after all: update the TextSegment and RichText.Segments docs
			// and the #1305 changelog advice, then drop this half.
			edited := show(tc.from)
			seg := edited.segments[0].(*TextSegment)
			seg.Text, seg.Style = tc.to.Text, tc.to.Style
			edited.Refresh()
			assert.Equal(t, rowLens(before), rowLens(drawnRows(edited)), "in-place edits now re-lay out; the docs say they don't")
		})
	}
}
