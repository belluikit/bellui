package dialog

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain gives the tests a home folder of their own. The canvas file
// dialog lists the home folder and its favorites, so with the real one the
// suite's result depended on what the developer keeps there: a cloud-drive
// shortcut hung it for ten minutes (#1889).
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "bellui-dialog-home")
	if err != nil {
		fmt.Fprintln(os.Stderr, "dialog tests: no temporary home folder:", err)
		os.Exit(1)
	}
	os.Setenv("HOME", home)        // Unix, macOS
	os.Setenv("USERPROFILE", home) // Windows
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func TestMain_HomeIsTemporary(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(home) != filepath.Clean(os.TempDir()) {
		t.Errorf("home folder %q is not the suite's own temporary one", home)
	}
}
