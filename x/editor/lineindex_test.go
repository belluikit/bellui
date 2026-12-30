package editor

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/belluikit/bellui/v2/test"
)

// indexTexts are texts with every line shape the index must get right: empty
// lines, a trailing newline, runes of each UTF-8 length and invalid bytes.
func indexTexts(r *rand.Rand) []string {
	texts := []string{"", "\n", "\n\n", "a", "a\n", "\nb", "héllo\nwörld\n", "日本\n\n🙂x", "a\xffb\n\xc3", "\xe2\x82\n"}
	alphabet := []string{"a", "b", " ", "\n", "\n", "é", "日", "🙂", "\xff"}
	for i := 0; i < 200; i++ {
		var b strings.Builder
		for n := r.IntN(40); n > 0; n-- {
			b.WriteString(alphabet[r.IntN(len(alphabet))])
		}
		texts = append(texts, b.String())
	}
	return texts
}

// The index converts exactly as the whole-text walks it replaces (#1823),
// including out-of-range rows, columns and offsets.
func TestLineIndex_MatchesReference(t *testing.T) {
	for _, text := range indexTexts(rand.New(rand.NewPCG(1, 1823))) {
		idx := newLineIndex(text)
		lines := strings.Split(text, "\n")
		widest := 0
		for _, l := range lines {
			widest = max(widest, len([]rune(l)))
		}
		for row := -2; row <= len(lines)+2; row++ {
			for col := -2; col <= widest+2; col++ {
				if got, want := idx.offsetAt(row, col), refOffsetAt(lines, row, col); got != want {
					t.Fatalf("%q: offsetAt(%d, %d) = %d, want %d", text, row, col, got, want)
				}
				if got, want := idx.rowColToOffset(row, col), refRowColToOffset(text, row, col); got != want {
					t.Fatalf("%q: rowColToOffset(%d, %d) = %d, want %d", text, row, col, got, want)
				}
				r := TextRange{StartRow: row, StartCol: col, EndRow: row + 1, EndCol: col - 1}
				gs, ge := idx.rangeOffsets(r)
				if ws, we := refRangeToOffsets(text, r); gs != ws || ge != we {
					t.Fatalf("%q: rangeOffsets(%+v) = (%d, %d), want (%d, %d)", text, r, gs, ge, ws, we)
				}
			}
		}
		for off := -2; off <= len([]rune(text))+2; off++ {
			gr, gc := idx.rowCol(off)
			wr, wc := refOffsetToRowCol(text, off)
			if gr != wr || gc != wc {
				t.Fatalf("%q: rowCol(%d) = (%d, %d), want (%d, %d)", text, off, gr, gc, wr, wc)
			}
		}
	}
}

// spliceOf finds the splice spliceBounds finds on runes, from the bytes, for
// any edit of valid text; around invalid bytes it may only find a wider one.
func TestSpliceOf_MatchesReference(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 1823))
	// Pairs that share a lead byte (é è, 日 旦, 🙂 🙃) end a common prefix
	// inside a rune; pairs that share trailing bytes (é ʩ, 日 痥, 日 春) end a
	// common suffix inside one. 日 and 春 differ only in their middle byte, so
	// a splice that did not stop at rune boundaries would hold two of a rune's
	// bytes and count them as two runes.
	alphabet := []string{"a", "b", "\n", "é", "è", "ʩ", "日", "旦", "痥", "春", "🙂", "🙃"}
	randText := func(n int) string {
		var b strings.Builder
		for ; n > 0; n-- {
			b.WriteString(alphabet[r.IntN(len(alphabet))])
		}
		return b.String()
	}
	for i := 0; i < 5000; i++ {
		old := []rune(randText(r.IntN(30)))
		lo := r.IntN(len(old) + 1)
		hi := lo + r.IntN(len(old)-lo+1)
		edited := string(old[:lo]) + randText(r.IntN(4)) + string(old[hi:])

		sp, changed := spliceOf(string(old), edited)
		s, oe, ne, wantChanged := refSpliceBounds(old, []rune(edited))
		if changed != wantChanged || (changed && (sp != splice{s, oe, ne})) {
			t.Fatalf("spliceOf(%q, %q) = %+v %v, want {%d %d %d} %v", string(old), edited, sp, changed, s, oe, ne, wantChanged)
		}
	}

	// Two different invalid bytes are one U+FFFD to []rune, so the rune
	// splice skips them; the byte splice includes them.
	old, edited := "ab\xffcd", "ab\xfecd"
	sp, changed := spliceOf(old, edited)
	if !changed || sp != (splice{2, 3, 3}) {
		t.Errorf("spliceOf over differing invalid bytes = %+v %v, want {2 3 3} true", sp, changed)
	}
	if !utf8.ValidString(edited) {
		if _, _, _, refChanged := refSpliceBounds([]rune(old), []rune(edited)); refChanged {
			t.Errorf("reference splice saw a change it cannot see")
		}
	}
}

func TestLineOf(t *testing.T) {
	for _, text := range []string{"", "a", "a\n", "a\nbé\n\nc", "\n\n"} {
		lines := strings.Split(text, "\n")
		for row := -1; row <= len(lines); row++ {
			got, ok := lineOf(text, row)
			wantOK := row >= 0 && row < len(lines)
			if ok != wantOK || (ok && got != lines[row]) {
				t.Errorf("lineOf(%q, %d) = %q %v, want %v", text, row, got, ok, wantOK)
			}
		}
	}
}

// lineIndexFor builds an index once per text and again only when it changes.
func TestLineIndexFor_ReusesTheIndexOfTheSameText(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	text := "one\ntwo"
	first := e.lineIndexFor(text)
	if e.lineIndexFor(text) != first {
		t.Error("the same text built its index again")
	}
	if e.lineIndexFor(text+"\nthree") == first {
		t.Error("a changed text kept the old index")
	}
}

// One edit costs the same however many ranges are anchored: each range used
// to decode the whole document again, so 100 ranges allocated 50 times what
// one did (#1823).
func TestTrackAnchors_CostDoesNotGrowWithRanges(t *testing.T) {
	test.NewTempApp(t)
	var b strings.Builder
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&b, "line %04d of the document\n", i)
	}
	doc := b.String()
	typed := doc[:100] + "x" + doc[100:]

	allocated := func(n int) uint64 {
		e := NewEditor()
		e.SetText(doc)
		ranges := make([]TextRange, n)
		for i := range ranges {
			row := 10 + i*40
			ranges[i] = TextRange{StartRow: row, StartCol: 0, EndRow: row, EndCol: 4}
		}
		e.SetProtectedRanges(ranges)
		e.anchorText = doc
		e.lineIdx = nil
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		e.trackAnchors(typed)
		runtime.ReadMemStats(&after)
		if got := e.ProtectedRanges(); len(got) != n {
			t.Fatalf("%d ranges after the edit, want %d", len(got), n)
		}
		return after.TotalAlloc - before.TotalAlloc
	}
	one, hundred := allocated(1), allocated(100)
	if hundred > 2*one {
		t.Errorf("one edit allocated %d KB with 100 ranges and %d KB with 1", hundred>>10, one>>10)
	}
}
