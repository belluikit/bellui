package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/textdir"
	"github.com/belluikit/bellui/v2/lang"
)

// A RichText paragraph whose text takes its direction from its letters
// (bellui.TextDirectionFirstStrong) has one direction for all its rows and
// segments, from the first strong letter of all its text (UAX #9 P2), even
// when a wrapped row starts with a letter of the other direction (#1721).
// resolveParagraphDirs records it on each row (rowBoundary.dir), where the
// row's text objects, caret layout and alignment take it.

// textStyle returns the style a row draws ts with: ts's own, with
// TextDirectionFirstStrong resolved to its paragraph's direction.
func (b *rowBoundary) textStyle(ts *TextSegment) bellui.TextStyle {
	style := ts.Style.TextStyle
	if textdir.Effective(style.Direction) == bellui.TextDirectionFirstStrong {
		style.Direction = b.dir
	}
	return style
}

// resolveAlign returns align as the edge the row is aligned to: leading and
// trailing resolved for the UI's direction, or for the paragraph's when the
// row's first text takes its direction from its letters.
func (b *rowBoundary) resolveAlign(align bellui.TextAlign) bellui.TextAlign {
	for _, seg := range b.segments {
		if ts, ok := seg.(*TextSegment); ok {
			if textdir.Effective(ts.Style.TextStyle.Direction) == bellui.TextDirectionFirstStrong {
				return textdir.Align(align, textdir.RTL(b.dir, ""))
			}
			break
		}
	}
	return lang.ResolveAlign(align)
}

// rowResolveAlign is resolveAlign for row.
func (t *RichText) rowResolveAlign(row int, align bellui.TextAlign) bellui.TextAlign {
	if bound := t.rowBoundary(row); bound != nil {
		return bound.resolveAlign(align)
	}
	return lang.ResolveAlign(align)
}

// segmentRange returns the runes [start, end) of the row's segment i, whose
// text holds n runes: the first segment starts at begin, the last ends at end.
func (b *rowBoundary) segmentRange(i, n int) (start, end int) {
	end = n
	if i == 0 {
		start = b.begin
	}
	if i == len(b.segments)-1 && b.end <= n && (b.end > 0 || b.begin >= b.end) {
		end = b.end
	}
	return min(start, end), end
}

// resolveParagraphDirs sets the dir of the rows of every paragraph that has
// a row in [lo, hi) and a segment taking its direction from its letters.
func resolveParagraphDirs(bounds []rowBoundary, lo, hi int) {
	if lo >= hi || hi > len(bounds) {
		return
	}
	runes := map[*TextSegment][]rune{}
	runesOf := func(ts *TextSegment) []rune {
		rs, ok := runes[ts]
		if !ok {
			rs = []rune(ts.Text)
			runes[ts] = rs
		}
		return rs
	}
	start := lo
	for start > 0 && !paragraphStarts(bounds, start, runesOf) {
		start--
	}
	for start < hi {
		end := start + 1
		for end < len(bounds) && !paragraphStarts(bounds, end, runesOf) {
			end++
		}
		var scan textdir.Scanner
		opted := false
		for r := start; r < end; r++ {
			for i, seg := range bounds[r].segments {
				ts, ok := seg.(*TextSegment)
				if !ok {
					continue
				}
				opted = opted || textdir.Effective(ts.Style.TextStyle.Direction) == bellui.TextDirectionFirstStrong
				rs := runesOf(ts)
				a, b := bounds[r].segmentRange(i, len(rs))
				scan.ScanRunes(rs[a:b])
			}
		}
		dir := bellui.TextDirectionAuto
		if opted {
			dir = scan.Direction()
		}
		for r := start; r < end; r++ {
			bounds[r].dir = dir
		}
		start = end
	}
}

// paragraphStarts reports whether row r starts a paragraph: it follows a
// block segment, or a newline in the segment it goes on with.
func paragraphStarts(bounds []rowBoundary, r int, runesOf func(*TextSegment) []rune) bool {
	if r == 0 {
		return true
	}
	prev, cur := bounds[r-1].segments, bounds[r].segments
	if len(prev) == 0 || len(cur) == 0 {
		return true
	}
	last := prev[len(prev)-1]
	if last != cur[0] {
		return !last.Inline()
	}
	ts, ok := cur[0].(*TextSegment)
	if !ok {
		return true
	}
	begin := bounds[r].begin
	rs := runesOf(ts)
	return begin > 0 && begin <= len(rs) && rs[begin-1] == '\n'
}
