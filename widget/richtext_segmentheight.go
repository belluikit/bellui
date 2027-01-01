package widget

import (
	"strings"

	"github.com/belluikit/bellui/v2/internal/cache"
	paint "github.com/belluikit/bellui/v2/internal/painter"
)

// segmentHeights remembers how tall a segment of several lines is, so that an edit
// measures only the lines it changed. Any line may hold a letter of another, taller
// font. Measuring the whole text for
// it took longer the longer the text was, for each letter typed in a right-to-left
// row (#2323).
type segmentHeights struct {
	key    segmentHeightKey
	text   string
	lines  map[paint.LineReach]int // how many lines reach that far
	height float32                 // at a line height scale of 1

	letters int // measured so far, in bytes, which a test reads
}

// segmentHeightKey is what the heights were measured for, besides the text.
type segmentHeightKey struct {
	style    rtHeightKey
	language string
	scope    string // the theme override the text is in
	gen      uint64 // of the fonts and the theme
}

// linesHeight returns the height of a segment that has, or had when it was first
// asked, several lines and letters outside ASCII.
func (t *RichText) linesHeight(text *TextSegment) float32 {
	style := text.Style.TextStyle
	key := segmentHeightKey{
		style:    styleHeightKey(text.size(), style, text.Style.FontSource),
		language: style.Language,
		scope:    cache.WidgetScopeID(t),
		gen:      cache.ThemeCacheGeneration(),
	}
	h := t.segmentHeights[text]
	if h == nil {
		// No more than one for each segment, or the text of segments that were
		// replaced would stay.
		if len(t.segmentHeights) >= len(t.segments) {
			clear(t.segmentHeights)
		}
		if t.segmentHeights == nil {
			t.segmentHeights = make(map[*TextSegment]*segmentHeights)
		}
		h = &segmentHeights{}
		t.segmentHeights[text] = h
	}
	var ascii paint.LineReach // the same for any such text
	measure := func(line string) paint.LineReach {
		if !isASCII(line) {
			h.letters += len(line)
			return paint.MeasureLineReach(t, line, text.size(), style, text.Style.FontSource)
		}
		if ascii == (paint.LineReach{}) {
			ascii = paint.MeasureLineReach(t, "M", text.size(), style, text.Style.FontSource)
		}
		return ascii
	}
	if h.lines == nil || h.key != key || !h.edit(text.Text, measure) {
		h.key = key
		h.reset(text.Text, measure)
	}
	return h.height * style.ResolvedLineHeightScale()
}

// reset measures every line of text.
func (h *segmentHeights) reset(text string, measure func(string) paint.LineReach) {
	h.text, h.lines = text, make(map[paint.LineReach]int)
	for line := range strings.SplitSeq(text, "\n") {
		h.lines[measure(line)]++
	}
	h.tallest()
}

// edit measures the lines in which text differs from the text there was. It
// returns false if it can't tell what the lines that went away measured.
func (h *segmentHeights) edit(text string, measure func(string) paint.LineReach) bool {
	if text == h.text {
		return true
	}
	was := h.text
	start := commonPrefix(was, text)
	start = strings.LastIndexByte(was[:start], '\n') + 1
	rest := commonSuffix(was[start:], text[start:])
	if i := strings.IndexByte(was[len(was)-rest:], '\n'); i >= 0 {
		rest -= i
	} else {
		rest = 0
	}

	for line := range strings.SplitSeq(was[start:len(was)-rest], "\n") {
		m := measure(line)
		if h.lines[m] == 0 {
			return false
		}
		h.lines[m]--
	}
	for line := range strings.SplitSeq(text[start:len(text)-rest], "\n") {
		h.lines[measure(line)]++
	}
	h.text = text
	h.tallest()
	return true
}

func (h *segmentHeights) tallest() {
	var most paint.LineReach
	for m, n := range h.lines {
		if n > 0 {
			most = most.Union(m)
		}
	}
	h.height = most.Height()
}

// compareStep is how many bytes commonPrefix and commonSuffix compare at once, as
// comparing a large text byte by byte takes milliseconds.
const compareStep = 1024

// commonPrefix returns how many bytes a and b have in common at the start.
func commonPrefix(a, b string) int {
	n, limit := 0, min(len(a), len(b))
	for n+compareStep <= limit && a[n:n+compareStep] == b[n:n+compareStep] {
		n += compareStep
	}
	for n < limit && a[n] == b[n] {
		n++
	}
	return n
}

// commonSuffix returns how many bytes a and b have in common at the end.
func commonSuffix(a, b string) int {
	n, limit := 0, min(len(a), len(b))
	for n+compareStep <= limit && a[len(a)-n-compareStep:len(a)-n] == b[len(b)-n-compareStep:len(b)-n] {
		n += compareStep
	}
	for n < limit && a[len(a)-n-1] == b[len(b)-n-1] {
		n++
	}
	return n
}
