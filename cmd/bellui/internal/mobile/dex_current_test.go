package mobile

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The activity's Java reaches apps only through dex.go, which go generate
// compiles from it. An edit to the Java with no regenerated dex.go ships the
// old activity, and a Go export the Java now calls is never called (#1980:
// onTrimMemory). So every native method the activity declares is in the dex.
func TestTheDexHasTheActivitysNativeMethods(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "driver", "mobile", "app", "GoNativeActivity.java"))
	if err != nil {
		t.Fatal(err)
	}
	dex, err := base64.StdEncoding.DecodeString(dexStr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(dex, []byte("dex\n")) {
		t.Fatalf("dexStr isn't a dex file: starts %q", dex[:min(8, len(dex))])
	}
	natives := regexp.MustCompile(`(?m)^\s*(?:private |public |protected |static )*native [\w<>\[\]]+ (\w+)\(`).FindAllSubmatch(src, -1)
	if len(natives) < 20 {
		t.Fatalf("found %d native methods in GoNativeActivity.java; the pattern no longer reads it", len(natives))
	}
	for _, m := range natives {
		if !bytes.Contains(dex, m[1]) {
			t.Errorf("GoNativeActivity.java declares native %s, which dex.go lacks: run go generate in cmd/bellui/internal/mobile", m[1])
		}
	}
}
