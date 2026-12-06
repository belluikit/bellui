package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The built executable takes the app's name, and the caller is handed its new
// path: `bellui release` packs the file at that path into the .appx (#1770).
func TestRenameWindowsExe(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"Renamed", "Renamed.exe"},
		{"Renamed.exe", "Renamed.exe"},
		{"credit", "credit.exe"}, // already the module's name: left alone
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			exe := filepath.Join(dir, "credit.exe")
			require.NoError(t, os.WriteFile(exe, []byte("MZ"), 0o755))

			got, err := renameWindowsExe(exe, tc.name)
			require.NoError(t, err)
			assert.Equal(t, filepath.Join(dir, tc.want), got)
			assert.FileExists(t, got)
			if tc.want != "credit.exe" {
				assert.NoFileExists(t, exe)
			}
		})
	}
}

// A rename that fails is an error, not a package without its executable.
func TestRenameWindowsExeFails(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "missing.exe")
	got, err := renameWindowsExe(exe, "Renamed")
	assert.ErrorContains(t, err, "Renamed.exe")
	assert.Equal(t, exe, got)
}
