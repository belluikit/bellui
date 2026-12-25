package commands

import (
	"debug/pe"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The real signtool reads the response file: passwords with every character
// that needs care, and a folder with an accent and a space (#1860).
func TestSigntoolReadsTheResponseFile(t *testing.T) {
	if os.Getenv(requireWindowsPackageEnv) != "1" {
		t.Skip("signs with the Windows SDK's signtool")
	}
	exe, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "whoami.exe"))
	require.NoError(t, err)

	for _, tc := range []struct {
		name, dir, password string
		inFile              bool
	}{
		{"plain", "a", "plain1", true},
		{"spaces and quotes", "a", `sp "q" \"`, true},
		{"trailing backslash", "a", `back\slash\`, true},
		{"option-like", "a", `@x /p %PATH% #`, true},
		{"accents", "José Ç", "ünïcode é", true},
		{"not in the code page", "a", "日本 Жы", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tc.dir)
			require.NoError(t, os.MkdirAll(dir, 0o755))
			pfx, app := filepath.Join(dir, "my cert.pfx"), filepath.Join(dir, "my app.exe")
			makeTestCodeSigningCert(t, "CN=BelluiTest1860", tc.password, pfx)
			require.NoError(t, os.WriteFile(app, exe, 0o755))
			require.Zero(t, signatureSize(t, app), "unsigned before")

			_, cleanup, ok, err := signtoolCommand("signtool.exe", signtoolArgs(pfx, tc.password, app))
			require.NoError(t, err)
			cleanup()
			assert.Equal(t, tc.inFile, ok)

			r := &Releaser{password: tc.password}
			r.certificate = pfx
			require.NoError(t, r.signWindows(app))
			assert.NotZero(t, signatureSize(t, app), "signed after")

			r.password += "x"
			assert.Error(t, r.signWindows(app), "control: a wrong password is refused")
		})
	}
}

func TestQuoteWindowsArgMatchesGo(t *testing.T) {
	for _, s := range []string{"a b", `a "b`, `a b\`, `a \"b\\`, `a\\ "`} {
		assert.Equal(t, syscall.EscapeArg(s), quoteWindowsArg(s))
	}
}

// signatureSize returns the size of the signature in the program at path.
func signatureSize(t *testing.T, path string) uint32 {
	t.Helper()
	f, err := pe.Open(path)
	require.NoError(t, err)
	defer f.Close()
	h, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	require.True(t, ok)
	return h.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_SECURITY].Size
}
