// Package linecomment splits a line comment into its marker and its text,
// for the highlighters' bidi runs (#1760).
package linecomment

// Split returns a line comment's marker, with the blanks after it, and its
// text. n is the marker's length in bytes: 1 for "#", 2 for "//".
//
// A highlighter leaves the marker in the line's direction, as code, and makes
// only the text a bidi isolate. A comment written in a right-to-left language
// then reads right to left with its punctuation at its own end, while its
// marker stays on the left where the code puts it. Isolating the marker too
// would move it to the comment's right end.
func Split(comment string, n int) (marker, text string) {
	if n > len(comment) {
		n = len(comment)
	}
	i := n
	for i < len(comment) && (comment[i] == ' ' || comment[i] == '\t') {
		i++
	}
	return comment[:i], comment[i:]
}
