package editor

// The text conversions as they were before the line index (#1823): each one
// walks the whole text. They are the reference the index is checked against.

import "strings"

// spliceBounds recovers the single contiguous splice turning old into new: old
// runes [start, oldEnd) were replaced by new runes [start, newEnd). changed is
// false when the texts are identical. Offsets are rune indices.
func refSpliceBounds(old, new []rune) (start, oldEnd, newEnd int, changed bool) {
	lo, ln := len(old), len(new)
	max := lo
	if ln < max {
		max = ln
	}
	p := 0
	for p < max && old[p] == new[p] {
		p++
	}
	if p == lo && p == ln {
		return 0, 0, 0, false
	}
	s := 0
	for s < max-p && old[lo-1-s] == new[ln-1-s] {
		s++
	}
	return p, lo - s, ln - s, true
}

// rowColToOffset converts a 0-based (row, col) to a rune offset into text.
func refRowColToOffset(text string, row, col int) int {
	lines := strings.Split(text, "\n")
	off := 0
	for i := 0; i < row && i < len(lines); i++ {
		off += len([]rune(lines[i])) + 1 // +1 for the newline
	}
	return off + col
}

// offsetToRowCol converts a rune offset into text to a 0-based (row, col).
func refOffsetToRowCol(text string, off int) (row, col int) {
	runes := []rune(text)
	if off > len(runes) {
		off = len(runes)
	}
	for i := 0; i < off; i++ {
		if runes[i] == '\n' {
			row++
			col = 0
		} else {
			col++
		}
	}
	return row, col
}

// rangeToOffsets flattens a (row, col) TextRange into the half-open rune offsets
// [start, end) into text that the fork's edit gate operates on. It mirrors the
// fork's unexported textPosFromRowCol (rowBoundary(row).begin + col): a row's
// begin is the running sum of preceding lines' rune lengths plus one rune per
// newline. Out-of-range rows and columns are clamped to the text.
func refRangeToOffsets(text string, r TextRange) (start, end int) {
	lines := strings.Split(text, "\n")
	return refOffsetAt(lines, r.StartRow, r.StartCol), refOffsetAt(lines, r.EndRow, r.EndCol)
}

// offsetAt returns the flat rune offset of (row, col) within lines (the text
// split on "\n"). lines always has at least one element.
func refOffsetAt(lines []string, row, col int) int {
	if row < 0 {
		row, col = 0, 0
	}
	if row >= len(lines) {
		row = len(lines) - 1
		col = len([]rune(lines[row]))
	}
	off := 0
	for i := 0; i < row; i++ {
		off += len([]rune(lines[i])) + 1 // +1 for the newline joining the rows
	}
	n := len([]rune(lines[row]))
	if col < 0 {
		col = 0
	}
	if col > n {
		col = n
	}
	return off + col
}
