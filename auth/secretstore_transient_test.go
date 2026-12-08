// These assert token files on disk, which the browser does not have
// (#77's split, as in secretstore_file_test.go).
//go:build !wasm

package auth

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #1811: a keyring that fails for a while, a Keychain locked in an SSH
// session say, does not sign the user out. The token was read with the file
// key instead, failed to decrypt, and was deleted.
func TestLoadToken_StoreFailsForAWhile(t *testing.T) {
	dir := redirectStorage(t)
	store := newFakeStore()
	useStore(t, store)
	require.NoError(t, SaveToken("google", "refresh-xyz", "user@example.com"))
	path := filepath.Join(dir, "bellui-auth", "com.example.test", "google.enc")

	store.failGet = true
	refresh, _, err := LoadToken("google")
	assert.Error(t, err, "a token that cannot be read now is an error, not a sign-out")
	assert.Empty(t, refresh)
	_, statErr := os.Stat(path)
	require.NoError(t, statErr, "the token file is kept")

	store.failGet = false
	refresh, email, err := LoadToken("google")
	require.NoError(t, err)
	assert.Equal(t, "refresh-xyz", refresh)
	assert.Equal(t, "user@example.com", email)
}

// #1811: a token saved while the keyring failed, under the file key, still
// opens once the keyring works again, and moves to the keyring's secret.
func TestLoadToken_SavedWhileStoreFailed(t *testing.T) {
	redirectStorage(t)
	store := newFakeStore()
	useStore(t, store)
	_, err := masterSecret() // the keyring has its secret already
	require.NoError(t, err)

	store.failGet = true
	require.NoError(t, SaveToken("google", "refresh-xyz", "user@example.com"))

	store.failGet = false
	refresh, _, err := LoadToken("google")
	require.NoError(t, err)
	assert.Equal(t, "refresh-xyz", refresh)

	require.NoError(t, os.Remove(machineKeyPath(t)))
	refresh, _, err = LoadToken("google")
	require.NoError(t, err)
	assert.Equal(t, "refresh-xyz", refresh, "the token was saved again under the keyring's secret")
}

// #1811: a 0-byte machine.key, left by a crash between creating the file and
// writing it, is replaced. Every later call failed with "corrupt machine
// key", in every bellui app of the user, until someone deleted the file.
func TestMachineKey_EmptyFileIsReplaced(t *testing.T) {
	redirectStorage(t)
	path := machineKeyPath(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, nil, 0o600))

	key, err := machineKey()
	require.NoError(t, err)
	assert.Len(t, key, 32)
	onDisk, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, key, onDisk)

	again, err := machineKey()
	require.NoError(t, err)
	assert.Equal(t, key, again)

	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	for _, e := range entries {
		assert.Contains(t, []string{"machine.key"}, e.Name(), "no temporary file is left")
	}
}

func machineKeyPath(t *testing.T) string {
	t.Helper()
	dir, err := tokenDir()
	require.NoError(t, err)
	return filepath.Join(dir, "machine.key")
}
