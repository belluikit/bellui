package build

import (
	"go/build/constraint"
	"os"
	"strings"
	"testing"
)

// The embedded driver runs no animations, so its builds, which CI does not
// make, must say that they have none, as no_animations does (#2063).
func TestNoAnimations_Tags(t *testing.T) {
	builds := func(file, tag string) bool {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		line, _, _ := strings.Cut(string(src), "\n")
		expr, err := constraint.Parse(strings.TrimSpace(line))
		if err != nil {
			t.Fatal(file, err)
		}
		return expr.Eval(func(is string) bool { return is == tag })
	}
	for tag, none := range map[string]bool{
		"no_animations": true, "noos": true, "tamago": true, "tinygo": true,
		"linux": false, "ios": false, "wasm": false,
	} {
		if builds("animations_disabled.go", tag) != none || builds("animations_enabled.go", tag) == none {
			t.Errorf("tag %s: want NoAnimations = %v", tag, none)
		}
	}
}
