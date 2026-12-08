package editor

import (
	"strings"
	"unicode/utf8"
)

// lineIndex is where each line of a text starts, counted in runes, so a
// (row, col) and a rune offset convert into each other without walking the
// text. Every conversion used to split or decode the whole document, once
// per range on every keystroke and once per edit in ApplyEdits (#1823).
// Lines are what strings.Split(text, "\n") gives, and a rune is what
// []rune(text) gives: an invalid byte counts as one.
type lineIndex struct {
	starts []int // the rune offset of each line's first rune
	lens   []int // each line's length in runes, without its newline
}

func newLineIndex(text string) *lineIndex {
	idx := &lineIndex{}
	start := 0
	for {
		nl := strings.IndexByte(text, '\n')
		line := text
		if nl >= 0 {
			line = text[:nl]
		}
		n := utf8.RuneCountInString(line)
		idx.starts = append(idx.starts, start)
		idx.lens = append(idx.lens, n)
		if nl < 0 {
			return idx
		}
		start += n + 1
		text = text[nl+1:]
	}
}

// runes is the text's length in runes.
func (x *lineIndex) runes() int {
	last := len(x.starts) - 1
	return x.starts[last] + x.lens[last]
}

// offsetAt is the rune offset of (row, col), clamped to the text: a row past
// the end is the end of the text, and a column past its line is the line's
// end.
func (x *lineIndex) offsetAt(row, col int) int {
	if row < 0 {
		row, col = 0, 0
	}
	if row >= len(x.starts) {
		row = len(x.starts) - 1
		col = x.lens[row]
	}
	return x.starts[row] + min(max(col, 0), x.lens[row])
}

// rowColToOffset is the rune offset of (row, col) without clamping the
// column: a row past the end counts from just past the last line.
func (x *lineIndex) rowColToOffset(row, col int) int {
	switch {
	case row <= 0:
		return col
	case row < len(x.starts):
		return x.starts[row] + col
	default:
		return x.runes() + 1 + col
	}
}

// rowCol is the (row, col) of a rune offset, clamped to the text.
func (x *lineIndex) rowCol(off int) (row, col int) {
	if off <= 0 {
		return 0, 0
	}
	off = min(off, x.runes())
	// The last line starting at or before off.
	lo, hi := 0, len(x.starts)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if x.starts[mid] <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo, off - x.starts[lo]
}

// rangeOffsets is r as half-open rune offsets, clamped to the text.
func (x *lineIndex) rangeOffsets(r TextRange) (start, end int) {
	return x.offsetAt(r.StartRow, r.StartCol), x.offsetAt(r.EndRow, r.EndCol)
}

// rangeAt is the (row, col) range of the rune offsets [start, end).
func (x *lineIndex) rangeAt(start, end int) TextRange {
	sr, sc := x.rowCol(start)
	er, ec := x.rowCol(end)
	return TextRange{StartRow: sr, StartCol: sc, EndRow: er, EndCol: ec}
}

// lineIndexFor is text's line index, rebuilt only when text is not the
// string it was last built for. The Entry hands back the same string until
// the text changes, so comparing is a pointer check in the common case.
func (e *Editor) lineIndexFor(text string) *lineIndex {
	if e.lineIdx == nil || e.lineIdxText != text {
		e.lineIdx, e.lineIdxText = newLineIndex(text), text
	}
	return e.lineIdx
}

// splice is the single contiguous edit turning one text into another: runes
// [start, oldEnd) of the old text became runes [start, newEnd) of the new.
type splice struct{ start, oldEnd, newEnd int }

// spliceOf finds the splice from old to new by comparing bytes, without
// converting either text to runes: the common prefix and suffix stop at rune
// boundaries, and only the bytes up to and inside the splice are counted. It
// gives spliceBounds' answer for valid UTF-8; around invalid bytes, which
// []rune makes all alike, it can report a wider splice, never a narrower one.
// changed is false when the texts are identical.
func spliceOf(old, new string) (sp splice, changed bool) {
	if old == new {
		return splice{}, false
	}
	n := min(len(old), len(new))
	p := 0
	for p < n && old[p] == new[p] {
		p++
	}
	// Back the prefix up to a rune boundary. Its bytes are the same in both
	// texts, so for valid UTF-8 it ends inside a rune of both or of neither;
	// checking both also covers invalid text.
	for p > 0 && (p < len(old) && !utf8.RuneStart(old[p]) || p < len(new) && !utf8.RuneStart(new[p])) {
		p--
	}
	s := 0
	for s < n-p && old[len(old)-1-s] == new[len(new)-1-s] {
		s++
	}
	// The suffix starts on a rune boundary in both texts (its bytes are the
	// same, so one check covers both).
	for s > 0 && !utf8.RuneStart(old[len(old)-s]) {
		s--
	}
	start := utf8.RuneCountInString(old[:p])
	return splice{
		start:  start,
		oldEnd: start + utf8.RuneCountInString(old[p:len(old)-s]),
		newEnd: start + utf8.RuneCountInString(new[p:len(new)-s]),
	}, true
}

// rowColToOffset converts a 0-based (row, col) to a rune offset into text.
func rowColToOffset(text string, row, col int) int {
	return newLineIndex(text).rowColToOffset(row, col)
}

// offsetToRowCol converts a rune offset into text to a 0-based (row, col).
func offsetToRowCol(text string, off int) (row, col int) {
	return newLineIndex(text).rowCol(off)
}

// rangeToOffsets flattens a (row, col) TextRange into the half-open rune
// offsets [start, end) into text that the fork's edit gate operates on: a
// row's begin is the running sum of preceding lines' rune lengths plus one
// rune per newline, as the fork's unexported textPosFromRowCol has it.
// Out-of-range rows and columns are clamped to the text.
func rangeToOffsets(text string, r TextRange) (start, end int) {
	return newLineIndex(text).rangeOffsets(r)
}

// lineOf is row's line of text, without splitting the rest of the text, and
// whether text has that row.
func lineOf(text string, row int) (string, bool) {
	if row < 0 {
		return "", false
	}
	for ; row > 0; row-- {
		nl := strings.IndexByte(text, '\n')
		if nl < 0 {
			return "", false
		}
		text = text[nl+1:]
	}
	if nl := strings.IndexByte(text, '\n'); nl >= 0 {
		text = text[:nl]
	}
	return text, true
}
