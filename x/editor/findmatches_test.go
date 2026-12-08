package editor

import (
	"strings"
	"testing"
)

// Case-insensitive find counts columns in runes of the lowered line. It
// sliced the original line with the lowered line's byte offsets, which ran
// past the line for 'Ⱥ' (2 bytes, lowered to 3) and moved matches for 'İ'
// and 'ẞ' (lowered to fewer bytes) (#1822).
func TestFindMatches_LoweringChangesByteLength(t *testing.T) {
	for _, tc := range []struct {
		name, text, query string
		cols              []int
	}{
		{"Ⱥ grows when lowered", "ȺȺȺx", "x", []int{3}},
		{"Ⱥ before every match", "ȺxȺx", "X", []int{1, 3}},
		{"İ shrinks when lowered", "İİİx", "x", []int{3}},
		{"ẞ shrinks when lowered", "ẞẞ ab ẞ ab", "AB", []int{3, 8}},
		{"the query itself changes length", "aȺb ȺB", "ⱥb", []int{1, 4}},
		{"ascii", "Hello hello", "HELLO", []int{0, 6}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cols []int
			for _, m := range findMatches(tc.text, tc.query, false) {
				cols = append(cols, m.col)
			}
			if len(cols) != len(tc.cols) {
				t.Fatalf("matches at %v, want %v", cols, tc.cols)
			}
			for i := range cols {
				if cols[i] != tc.cols[i] {
					t.Fatalf("matches at %v, want %v", cols, tc.cols)
				}
			}
			assertMatchesAreQuery(t, tc.text, tc.query, false)
		})
	}
}

func TestFindMatches_CaseSensitive(t *testing.T) {
	text := "ȺbȺ ⱥb\nİx ix"
	got := findMatches(text, "Ⱥ", true)
	if len(got) != 2 || got[0].col != 0 || got[1].col != 2 {
		t.Errorf("Ⱥ matches = %+v, want cols 0 and 2 on row 0", got)
	}
	assertMatchesAreQuery(t, text, "Ⱥ", true)
	assertMatchesAreQuery(t, text, "x", true)
}

// assertMatchesAreQuery checks each match against the text itself: the runes
// at its row, column and length are the query, lowered unless caseSensitive.
func assertMatchesAreQuery(t *testing.T, text, query string, caseSensitive bool) {
	t.Helper()
	fold := func(s string) string {
		if caseSensitive {
			return s
		}
		return strings.ToLower(s)
	}
	lines := strings.Split(text, "\n")
	for _, m := range findMatches(text, query, caseSensitive) {
		line := []rune(lines[m.row])
		if m.col+m.length > len(line) {
			t.Fatalf("match %+v runs past its %d-rune line", m, len(line))
		}
		if got := string(line[m.col : m.col+m.length]); fold(got) != fold(query) {
			t.Errorf("match %+v covers %q, not %q", m, got, query)
		}
	}
}

// BenchmarkFindMatches_LongLine is a 200 KB line with 100,000 matches. Each
// match's column was counted from the line's start again: 2.86 s (#1822).
func BenchmarkFindMatches_LongLine(b *testing.B) {
	text := strings.Repeat("ab", 100_000)
	for b.Loop() {
		if n := len(findMatches(text, "A", false)); n != 100_000 {
			b.Fatalf("%d matches", n)
		}
	}
}
