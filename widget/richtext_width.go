package widget

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/textdir"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// askedWrap is the wrap a RichText made to answer its height at a width it does
// not have. It is kept beside the wrap on screen, for the Resize to that width
// that usually follows: making it twice nearly doubled what a resize of wrapped
// text cost (#2161).
type askedWrap struct {
	key    askedWrapKey
	leaves []wrapLeaf // the content it was made from

	height float32
	build  *denseBuildCtx
	cps    []denseCheckpoint // nil unless the incremental build wants them
}

// askedWrapKey is what a wrap depends on beside the content.
type askedWrapKey struct {
	width    float32
	version  int
	wrapping bellui.TextWrap
	textDir  bellui.TextDirection
	inset    geo.Size
	measure  rowMeasure
}

// rowMeasure is what the measures of rows depend on beside the text.
type rowMeasure struct {
	generation uint64 // of the fonts and the theme
	// The sizes too: a theme scope around the text can change them with no
	// change of the app's theme.
	innerPad, lineSpacing, textSize float32
}

func rowMeasureOf(th bellui.Theme) rowMeasure {
	return rowMeasure{
		generation:  cache.ThemeCacheGeneration(),
		innerPad:    th.Size(theme.SizeNameInnerPadding),
		lineSpacing: th.Size(theme.SizeNameLineSpacing),
		textSize:    th.Size(theme.SizeNameText),
	}
}

// wrapLeaf is one segment as a wrap saw it. The row model is told of a change by
// version, which an in-place edit does not move, so the wrap is checked against
// the content itself before it is used.
type wrapLeaf struct {
	seg      RichTextSegment
	text     string
	style    RichTextStyle
	textSize float32
	min      geo.Size // of an object: an image has none until it is on a canvas
}

func (l *wrapLeaf) equal(o *wrapLeaf) bool {
	return l.seg == o.seg && l.text == o.text && l.textSize == o.textSize && l.min == o.min &&
		richStyleEqual(l.style, o.style) && l.style.FontSource == o.style.FontSource
}

// eachWrapLeaf gives f the segments a wrap of segs reads, until f returns false.
// It reports whether f took them all.
func (t *RichText) eachWrapLeaf(segs []RichTextSegment, f func(wrapLeaf) bool) bool {
	for _, seg := range segs {
		var ok bool
		switch s := seg.(type) {
		case *TextSegment:
			ok = f(wrapLeaf{seg: s, text: s.Text, style: s.Style, textSize: s.size()})
		case *ListSegment:
			// Its Segments are made anew at each call, bullets included, so
			// compare what they are made from.
			from := strconv.Itoa(s.StartNumber()) + "/" + strconv.Itoa(s.indentationLevel) + "/" + strconv.FormatBool(s.Ordered)
			ok = f(wrapLeaf{seg: s, text: from}) && t.eachWrapLeaf(s.Items, f)
		case RichTextBlock:
			ok = f(wrapLeaf{seg: seg}) && t.eachWrapLeaf(s.Segments(), f)
		default:
			ok = f(wrapLeaf{seg: seg, min: t.cachedSegmentVisual(seg, 0).MinSize()})
		}
		if !ok {
			return false
		}
	}
	return true
}

func (t *RichText) askedKey(width float32, th bellui.Theme) askedWrapKey {
	return askedWrapKey{
		width: width, version: t.rowBoundsVersion, wrapping: t.Wrapping,
		textDir: textdir.Effective(bellui.TextDirectionAuto), inset: t.inset,
		measure: rowMeasureOf(th),
	}
}

// askedWrapFor returns the kept wrap if it is the one for width, or nil.
func (t *RichText) askedWrapFor(width float32) *askedWrap {
	a := t.asked
	if a == nil || a.key != t.askedKey(width, t.Theme()) {
		return nil
	}
	i := 0
	same := t.eachWrapLeaf(t.Segments, func(now wrapLeaf) bool {
		i++
		return i <= len(a.leaves) && now.equal(&a.leaves[i-1])
	})
	if !same || i != len(a.leaves) {
		return nil
	}
	return a
}

// takeAskedWrap makes the wrap kept for width the row model, and reports whether
// there was one.
func (t *RichText) takeAskedWrap(width float32) bool {
	if t.asked == nil {
		return false
	}
	a := t.askedWrapFor(width)
	if a == nil || t.Truncation != bellui.TextTruncateOff {
		return false
	}
	t.asked = nil // its rows are the model's now, which edits them in place
	t.lazy = false
	t.lineRowCount = nil
	t.updateRowBoundsBlockLazyReset()
	t.rowBounds = a.build.bounds
	if a.cps != nil {
		t.denseIncrRecord(a.build, a.cps, width)
	} else {
		t.denseIncr = nil
	}
	t.rowHeightCacheVer = -1
	t.rowBoundsCacheStamp(width)
	return true
}

// measuredByRows reports whether the text is as tall as its rows, all of them.
func (t *RichText) measuredByRows() bool {
	switch {
	case t.Truncation != bellui.TextTruncateOff, // one line, or as many as it is given
		t.Scroll == widget.ScrollBoth, t.Scroll == widget.ScrollVerticalOnly, // a fixed height
		t.virtualize || t.canVirtualize(),                   // scrolls, inside itself or in its Entry
		len(t.hiddenRanges) > 0 || len(t.hiddenLogical) > 0: // folds, which only an Entry has
		return false
	}
	return true
}

// heightVariesWithWidth reports whether the text can have another height at
// another width.
func (t *RichText) heightVariesWithWidth() bool {
	if !t.measuredByRows() {
		return false
	}
	if t.Wrapping == bellui.TextWrapOff {
		_, plain := t.singleSegment()
		return !plain
	}
	return true
}

// HeightForWidth wraps the text at width and measures its rows, aside from the
// ones it shows.
func (r *textRenderer) HeightForWidth(width float32) float32 {
	t := r.obj
	if !t.measuredByRows() || r.shown == rowMeasureOf(t.Theme()) && (width == t.Size().Width || !t.heightVariesWithWidth()) {
		return r.MinSize().Height
	}
	if a := t.askedWrapFor(width); a != nil {
		return a.height
	}

	th := t.Theme()
	a := &askedWrap{leaves: make([]wrapLeaf, 0, len(t.Segments)), build: t.newDenseBuild(th, width)}
	t.eachWrapLeaf(t.Segments, func(l wrapLeaf) bool {
		a.leaves = append(a.leaves, l)
		return true
	})
	if t.denseIncrEligible() {
		a.cps = a.build.iterate(t.Segments, 0, len(t.Segments), make([]denseCheckpoint, 0, len(t.Segments)), true)
	} else {
		a.build.iterate(t.Segments, 0, len(t.Segments), nil, false)
	}
	resolveParagraphDirs(a.build.bounds, 0, len(a.build.bounds))
	a.height = t.rowsHeight(a.build.bounds, width, th)
	a.key = t.askedKey(width, th)
	t.asked = a
	return a.height
}

// rowsHeight is the height of the text in rows, at width: what calculateMin
// makes of them once they are the ones shown.
func (t *RichText) rowsHeight(rows []rowBoundary, width float32, th bellui.Theme) float32 {
	lineSpacing := th.Size(theme.SizeNameLineSpacing)
	contentWidth := t.contentWidth(width, th)

	// Rows of one segment follow each other, so one segment's runes are enough.
	var lastSeg *TextSegment
	var lastRunes []rune

	height := float32(0)
	for row := range rows {
		bound := &rows[row]
		rowHeight := float32(0)
		for i, seg := range bound.segments {
			text, ok := seg.(*TextSegment)
			if !ok {
				last := i == len(bound.segments)-1
				rowHeight = max(rowHeight, rowObjectHeight(t.cachedSegmentVisual(seg, 0), last, contentWidth))
				continue
			}
			if text != lastSeg {
				lastSeg, lastRunes = text, []rune(text.Text)
			}
			// The text the row will show, not the segment's: a letter from a
			// fallback font makes the rows it is on taller, and no other.
			size, _ := bellui.MeasureTextFull(bound.text(i, text, lastRunes), text.size(), bound.textStyle(text), text.Style.FontSource)
			rowHeight = max(rowHeight, size.Height)
		}
		height += rowHeight

		lastSeg := bound.segments[len(bound.segments)-1]
		if !lastSeg.Inline() && row < len(rows)-1 && rows[row+1].segments[0] != lastSeg {
			height += lineSpacing
		}
	}
	if height == 0 {
		height = t.charMinSize(false, bellui.TextStyle{}, th.Size(theme.SizeNameText)).Height
	}
	return height + (th.Size(theme.SizeNameInnerPadding)*2 - t.inset.Height - t.inset.Height)
}

// contentWidth is the width of the rows in a text of the given width.
func (t *RichText) contentWidth(width float32, th bellui.Theme) float32 {
	return width - (th.Size(theme.SizeNameInnerPadding)-t.inset.Width)*2
}

// rowObjectHeight is the height of an object in a row. The last one of a row is
// given all of the width, as layoutOneRow does, and the others their own.
func rowObjectHeight(obj core.CanvasObject, last bool, width float32) float32 {
	if last && width > 0 {
		return obj.HeightForWidth(width)
	}
	return obj.MinSize().Height
}

// text is what the row shows of its segment i, whose text is runes.
func (b *rowBoundary) text(i int, seg *TextSegment, runes []rune) string {
	// Clamp stale layout bounds to the current text length to avoid
	// panics when text changed between Layout and Refresh.
	begin := min(b.begin, len(runes))
	end := min(b.end, len(runes))

	last := i == len(b.segments)-1
	s := seg.Text
	switch {
	case i == 0 && last:
		s = string(runes[begin:end])
	case i == 0:
		s = string(runes[begin:])
	case last:
		s = string(runes[:end])
	}
	if concealed(seg) {
		// One dot per character of this row's part only (#1950).
		s = strings.Repeat(passwordChar, utf8.RuneCountInString(s))
	}
	if b.ellipsis && last {
		s += "…"
	}
	return s
}
