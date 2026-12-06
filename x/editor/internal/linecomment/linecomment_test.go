package linecomment

import "testing"

func TestSplit(t *testing.T) {
	for _, tc := range []struct {
		comment    string
		n          int
		marker, tx string
	}{
		{"# تحية!", 1, "# ", "تحية!"},
		{"//\t  note", 2, "//\t  ", "note"},
		{"#الاسم", 1, "#", "الاسم"},
		{"#", 1, "#", ""},
		{"//   ", 2, "//   ", ""},
		{"/", 2, "/", ""},
	} {
		m, x := Split(tc.comment, tc.n)
		if m != tc.marker || x != tc.tx {
			t.Errorf("Split(%q, %d) = %q, %q; want %q, %q", tc.comment, tc.n, m, x, tc.marker, tc.tx)
		}
	}
}
