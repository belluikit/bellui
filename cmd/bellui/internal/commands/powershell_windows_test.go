//go:build windows

package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The administrator steps of an install, run without elevation: paths
// holding what PowerShell or cmd would expand or end a string on are
// created and copied to as they are, and a failure is reported (#1821).
func TestRunPowerShell_OddPaths(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "Bob's App ’ %PATH% $HOME $(x) `(x) [1] & ;")
	if err := runPowerShell(adminMkdirScript(dir), ""); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("the directory was not created as named: %v", err)
	}

	src := filepath.Join(base, "Bob's App.exe")
	if err := os.WriteFile(src, []byte("payload"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "Bob's App.exe")
	if err := runPowerShell(adminCopyScript(src, dst), ""); err != nil {
		t.Fatalf("copy: %v", err)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "payload" {
		t.Fatalf("copied %q, %v", got, err)
	}

	err := runPowerShell(adminCopyScript(filepath.Join(base, "missing.exe"), dst), "")
	if err == nil {
		t.Fatal("a failed copy was reported as success")
	}
	// The elevated step's own message comes back, not just its exit code.
	if !strings.Contains(err.Error(), "missing.exe") {
		t.Errorf("the error does not say what failed: %v", err)
	}
}
