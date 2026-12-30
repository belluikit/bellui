package proto3

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2"
)

// Strings and comment text take their direction from their own letters, so
// one written in a right-to-left language reads right to left; the code, and a
// comment's marker, keep the line's (#1760).
func TestHighlight_StringAndCommentDirection(t *testing.T) {
	runs, _ := New().Highlight(`option (a) = "قيمة"; // تعليق`, 0)
	isolated := 0
	for _, r := range runs {
		want := bellui.TextDirectionAuto
		if strings.HasPrefix(r.Text, "\"") || r.Text == "تعليق" {
			want = bellui.TextDirectionFirstStrong
			isolated++
		}
		if r.Direction != want {
			t.Errorf("run %q: Direction %v, want %v", r.Text, r.Direction, want)
		}
	}
	if isolated != 2 {
		t.Errorf("%d string and comment runs, want 2: %+v", isolated, runs)
	}
}
