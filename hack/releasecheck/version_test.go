package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewestRelease(t *testing.T) {
	got := newestRelease("# Changelog\n\n## Unreleased\n\ntext\n\n## v1.20.0-rc.1 — 2027-01-02\n\n## v1.19.0 — 2026-12-23\n")
	if got != "v1.20.0-rc.1" {
		t.Errorf("got %q", got)
	}
	if got := newestRelease("# Changelog\n\n## Unreleased\n"); got != "" {
		t.Errorf("no release: got %q", got)
	}
}

// The repository's own changelog has the heading the reports and the Makefile
// read the version from.
func TestNewestRelease_ThisChangelog(t *testing.T) {
	log, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	if v := newestRelease(string(log)); strings.Count(v, ".") < 2 {
		t.Errorf("newest release %q", v)
	}
}

func TestVersionName(t *testing.T) {
	const a, b = "aaaaaaaaaa", "bbbbbbbbbb"
	for _, c := range []struct{ name, tagged, head, want string }{
		{"not tagged yet", "", a, "v1.2.0"},
		{"the tagged commit", a, a, "v1.2.0"},
		{"past the tag", a, b, "v1.2.0+bbbbbbbb"},
		{"no git", "", "", "v1.2.0"},
	} {
		if got := versionName("v1.2.0", c.tagged, c.head); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
