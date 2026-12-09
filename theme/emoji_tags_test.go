//go:build !wasm

package theme

import (
	"go/build"
	"strings"
	"testing"
)

// TestEmojiFontBuildTags pins where the bundled emoji font is embedded
// (#1806): every build compiles exactly one of bundled-emoji.go and
// unbundled-emoji.go, and the bundled one only with bundled_emoji, ci and
// on WebAssembly. A platform moved from one list to the other
// changes a row here on purpose.
func TestEmojiFontBuildTags(t *testing.T) {
	for _, c := range []struct {
		goos, goarch, tags string
		bundled            bool
	}{
		{"darwin", "arm64", "", false},
		{"linux", "amd64", "", false},
		{"windows", "amd64", "", false},
		{"freebsd", "amd64", "", false},
		{"ios", "arm64", "mobile", false},
		{"android", "arm64", "mobile", false},
		{"android", "arm64", "mobile,bundled_emoji", true},
		{"js", "wasm", "", true},
		{"wasip1", "wasm", "", true},
		{"darwin", "arm64", "ci", true},
		{"linux", "amd64", "ci,migrated_belluido", true},
		{"windows", "amd64", "bundled_emoji", true},
		{"ios", "arm64", "mobile,bundled_emoji", true},
		// no_emoji leaves the font out where it would be embedded, and
		// changes nothing where it is not.
		{"android", "arm64", "mobile,no_emoji", false},
		{"js", "wasm", "no_emoji", false},
		{"darwin", "arm64", "ci,no_emoji", false},
		{"darwin", "arm64", "no_emoji", false},
	} {
		name := c.goos + "/" + c.goarch + "+" + c.tags
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = c.goos, c.goarch, false
		ctx.BuildTags = nil
		if c.tags != "" {
			ctx.BuildTags = strings.Split(c.tags, ",")
		}
		bundled, err := ctx.MatchFile(".", "bundled-emoji.go")
		if err != nil {
			t.Fatal(err)
		}
		unbundled, err := ctx.MatchFile(".", "unbundled-emoji.go")
		if err != nil {
			t.Fatal(err)
		}
		if bundled == unbundled {
			t.Errorf("%s: bundled-emoji.go %v and unbundled-emoji.go %v; want exactly one", name, bundled, unbundled)
			continue
		}
		if bundled != c.bundled {
			t.Errorf("%s: bundled emoji font embedded = %v, want %v", name, bundled, c.bundled)
		}
	}
}
