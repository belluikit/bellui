package export

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"testing"
)

type label string

// A text cell that a spreadsheet app would run as a formula gets a leading
// '; numbers never do, so -5 stays -5 (#1828).
func TestDelimited_EscapesFormulaText(t *testing.T) {
	cells := []struct {
		value any
		want  string
	}{
		{"=1+1", "'=1+1"},
		{"+1", "'+1"},
		{"-1", "'-1"},
		{"@SUM(A1)", "'@SUM(A1)"},
		{"\tx", "'\tx"},
		{"\rx", "'\rx"},
		{label("=HYPERLINK(\"x\")"), "'=HYPERLINK(\"x\")"},
		{"plain", "plain"},
		{"a=b", "a=b"},
		{"", ""},
		{-5, "-5"},
		{-2.5, "-2.5"},
		{int64(-1), "-1"},
		{nil, ""},
	}
	rows := make([]map[string]any, len(cells))
	for i, c := range cells {
		rows[i] = map[string]any{"v": c.value, "i": i}
	}
	data := &testData{rows: rows}
	// The header is the developer's, not data, and is left alone. The second
	// column keeps a row with an empty cell from being a blank line, which
	// csv.Reader skips.
	cols := []Column{{Header: "=Header", Field: "v"}, {Header: "I", Field: "i"}}

	for _, tc := range []struct {
		name  string
		comma rune
		write func(io.Writer, []Column, DataAccess) error
	}{
		{"CSV", ',', CSV},
		{"TSV", '\t', TSV},
	} {
		var buf bytes.Buffer
		if err := tc.write(&buf, cols, data); err != nil {
			t.Fatal(err)
		}
		r := csv.NewReader(&buf)
		r.Comma = tc.comma
		records, err := r.ReadAll()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if records[0][0] != "=Header" {
			t.Errorf("%s header = %q, want it unchanged", tc.name, records[0][0])
		}
		for i, c := range cells {
			if got := records[i+1][0]; got != c.want {
				t.Errorf("%s: %#v wrote %q, want %q", tc.name, c.value, got, c.want)
			}
		}
	}
}

// Whether a cell is text is decided on the raw value, before the
// Formatter: a formatted number is not escaped, formatted text is.
func TestDelimited_EscapeDecidedOnRawValue(t *testing.T) {
	data := &testData{rows: []map[string]any{{"n": 5, "s": "x"}}}
	cols := []Column{
		{Header: "N", Field: "n", Formatter: func(v any) string { return "-" + formatAny(v) }},
		{Header: "S", Field: "s", Formatter: func(v any) string { return "=" + formatAny(v) }},
	}
	var buf bytes.Buffer
	if err := CSV(&buf, cols, data); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "N,S\n-5,'=x\n"; got != want {
		t.Errorf("wrote %q, want %q", got, want)
	}
}

// KeepFormulas writes text cells as they are.
func TestDelimited_KeepFormulas(t *testing.T) {
	data := &testData{rows: []map[string]any{{"v": "=1+1"}}}
	cols := []Column{{Header: "V", Field: "v"}}
	opts := DelimitedOptions{KeepFormulas: true}

	var buf bytes.Buffer
	if err := CSVWithOptions(&buf, cols, data, opts); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "V\n=1+1\n"; got != want {
		t.Errorf("CSV wrote %q, want %q", got, want)
	}
	buf.Reset()
	if err := TSVWithOptions(&buf, cols, data, opts); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "V\n=1+1\n"; got != want {
		t.Errorf("TSV wrote %q, want %q", got, want)
	}
}

// failAfter accepts n bytes, then fails every write.
type failAfter struct{ n int }

var errDiskFull = errors.New("disk full")

func (w *failAfter) Write(p []byte) (int, error) {
	if len(p) > w.n {
		k := w.n
		w.n = 0
		return k, errDiskFull
	}
	w.n -= len(p)
	return len(p), nil
}

// A write that fails while the zip is being finished is reported: the file
// it leaves is corrupt. It used to be dropped by a deferred Close (#1828).
func TestExcel_ReportsWriteFailure(t *testing.T) {
	data := &testData{rows: []map[string]any{{"name": "Alice"}}}
	cols := []Column{{Header: "Name", Field: "name"}}

	var full bytes.Buffer
	if err := Excel(&full, cols, data); err != nil {
		t.Fatal(err)
	}
	// Fail near the end, where only Close is still writing (the zip's
	// directory), and at the start.
	for _, n := range []int{full.Len() - 10, 0} {
		err := Excel(&failAfter{n: n}, cols, data)
		if !errors.Is(err, errDiskFull) {
			t.Errorf("failing after %d of %d bytes: err = %v, want %v", n, full.Len(), err, errDiskFull)
		}
	}
}
