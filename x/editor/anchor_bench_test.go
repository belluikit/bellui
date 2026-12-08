package editor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/belluikit/bellui/test"
)

// benchDoc is #1823's measured document: 50,000 lines, about 2.1 MB.
func benchDoc() string {
	var b strings.Builder
	for i := 0; i < 50_000; i++ {
		fmt.Fprintf(&b, "func example%05d() int { return value + %05d }\n", i, i)
	}
	return b.String()
}

// benchRanges is n one-line ranges spread through the document.
func benchRanges(n int) []TextRange {
	out := make([]TextRange, n)
	for i := range out {
		row := 100 + i*(49_000/max(n, 1))
		out[i] = TextRange{StartRow: row, StartCol: 5, EndRow: row, EndCol: 12}
	}
	return out
}

// BenchmarkTrackAnchors is one typed character with n anchored ranges of
// each kind the editor tracks (protected, redaction, fold).
func BenchmarkTrackAnchors(b *testing.B) {
	test.NewTempApp(b)
	doc := benchDoc()
	typed := doc[:1000] + "x" + doc[1000:]
	for _, n := range []int{0, 1, 10, 100} {
		b.Run(fmt.Sprintf("ranges=%d", n), func(b *testing.B) {
			e := NewEditor()
			e.SetText(doc)
			e.SetProtectedRanges(benchRanges(n))
			e.SetRedactions(benchRanges(n))
			folds := make([]FoldRegion, n)
			for i, r := range benchRanges(n) {
				folds[i] = FoldRegion{Range: TextRange{StartRow: r.StartRow, EndRow: r.StartRow + 3}}
			}
			e.SetFoldRegions(folds)
			e.anchorText = doc
			texts := [2]string{typed, doc}
			i := 0
			for b.Loop() {
				e.trackAnchors(texts[i%2]) // type the character, then take it back
				i++
			}
		})
	}
}

// BenchmarkApplyEdits is n one-character inserts spread through the document,
// applied as one batch.
func BenchmarkApplyEdits(b *testing.B) {
	test.NewTempApp(b)
	doc := benchDoc()
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprintf("edits=%d", n), func(b *testing.B) {
			edits := make([]TextEdit, n)
			for i := range edits {
				row := i * (49_000 / n)
				edits[i] = TextEdit{Range: TextRange{StartRow: row, StartCol: 4, EndRow: row, EndCol: 4}, Text: "x"}
			}
			e := NewEditor()
			for b.Loop() {
				b.StopTimer()
				e.SetText(doc)
				b.StartTimer()
				if !e.ApplyEdits(edits) {
					b.Fatal("edits not applied")
				}
			}
		})
	}
}

// BenchmarkWordBeforeCursor is the completion's lookup on each keystroke.
func BenchmarkWordBeforeCursor(b *testing.B) {
	test.NewTempApp(b)
	e := NewEditor()
	e.SetText(benchDoc())
	e.entry.CursorRow, e.entry.CursorColumn = 25_000, 10
	for b.Loop() {
		if p, _, _, _, _ := e.wordBeforeCursor(); p != "examp" {
			b.Fatalf("prefix %q", p)
		}
	}
}
