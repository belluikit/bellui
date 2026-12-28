package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeMod(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The gallery is pointed at the checkout under the paths the checkout's
// modules declare. One still on another major version can't use the checkout,
// so it stays at its release (#2151).
func TestReplacesFollowTheGoMods(t *testing.T) {
	const v1 = "github.com/belluikit/bellui"
	dir := t.TempDir()
	writeMod(t, dir, "module "+v1+"/v2\n")
	writeMod(t, filepath.Join(dir, "x", "charts"), "module "+v1+"/x/charts/v2\n\nrequire "+v1+"/v2 v2.0.0\n")
	writeMod(t, filepath.Join(dir, "x", "dag"), "module "+v1+"/x/dag/v2\n\nrequire (\n\texample.com/a v1.0.0\n\t"+v1+"/v2 v2.0.0\n)\n")
	for _, m := range []string{"editor", "mmedia", "tables"} {
		writeMod(t, filepath.Join(dir, "x", m), "module "+v1+"/x/"+m+"\n\nrequire "+v1+" v1.20.0\n")
	}
	got, err := replaces(dir)
	want := []string{
		"-replace=" + v1 + "/v2=" + dir,
		"-replace=" + v1 + "/x/charts/v2=" + filepath.Join(dir, "x", "charts"),
		"-replace=" + v1 + "/x/dag/v2=" + filepath.Join(dir, "x", "dag"),
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v\nwant %q", got, err, want)
	}
}

func TestReleaseTags(t *testing.T) {
	for path, want := range map[string]string{
		"github.com/belluikit/bellui":     "v1.*",
		"github.com/belluikit/bellui/v2":  "v2.*",
		"github.com/belluikit/bellui/v12": "v12.*",
	} {
		if got := releaseTags(path); got != want {
			t.Errorf("%s: got %s, want %s", path, got, want)
		}
	}
}
