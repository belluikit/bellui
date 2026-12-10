package auth

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSecurity writes a stand-in for security(1) that records its arguments
// and stdin, and exits with status. It returns the store and the two record
// files.
func fakeSecurity(t *testing.T, status int) (store keychainStore, argvFile, stdinFile string) {
	t.Helper()
	dir := t.TempDir()
	argvFile = filepath.Join(dir, "argv")
	stdinFile = filepath.Join(dir, "stdin")
	bin := filepath.Join(dir, "security")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argvFile + "\ncat > " + stdinFile +
		"\nexit " + string(rune('0'+status)) + "\n"
	require.NoError(t, os.WriteFile(bin, []byte(script), 0o700))
	return keychainStore{bin: bin}, argvFile, stdinFile
}

// The secret goes to security on stdin, never in its argv, where ps shows it
// to every process on the machine (#1812).
func TestKeychainSet_SecretNotInArgv(t *testing.T) {
	store, argvFile, stdinFile := fakeSecurity(t, 0)
	secret := bytes.Repeat([]byte{0xab}, 32)

	require.NoError(t, store.set(masterSecretAccount, secret))

	argv, err := os.ReadFile(argvFile)
	require.NoError(t, err)
	assert.Equal(t, "-i\n", string(argv))
	assert.NotContains(t, string(argv), encodeSecret(secret))

	stdin, err := os.ReadFile(stdinFile)
	require.NoError(t, err)
	assert.Equal(t,
		`"add-generic-password" "-a" "master-secret" "-s" "bellui-auth" "-w" "`+
			encodeSecret(secret)+`" "-U"`+"\n",
		string(stdin))
}

func TestKeychainSet_FailureIsAnError(t *testing.T) {
	store, _, _ := fakeSecurity(t, 1)
	assert.Error(t, store.set(masterSecretAccount, make([]byte, 32)))
}

func TestKeychainCommandLine(t *testing.T) {
	line, err := keychainCommandLine([]string{"find", "-a", "two words"})
	require.NoError(t, err)
	assert.Equal(t, `"find" "-a" "two words"`+"\n", line)

	// Each of these could end the quoted argument or the line early and
	// smuggle in another command, so it is refused, not escaped.
	for _, bad := range []string{`a"b`, `a\b`, "a\nb", "a\rb", "a\x00b", "a\x7fb"} {
		_, err := keychainCommandLine([]string{"add-generic-password", "-a", bad})
		assert.Error(t, err, "%q", bad)
	}
}

// The real security(1), against a throwaway keychain file: set, get, update
// in place, delete. A mistaken add-generic-password would otherwise go
// unnoticed, because masterSecret falls back to the file key on any store
// error.
//
// It never touches the login Keychain. That needs care: security(1) given a
// keychain path that does not exist writes to the default keychain instead of
// failing (measured, #1812). So every call is preceded by a check that the
// file is there.
func TestKeychainStore_LiveThrowawayKeychain(t *testing.T) {
	bin, err := exec.LookPath("security")
	if err != nil {
		t.Skip("no security binary")
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command(bin, args...).CombinedOutput()
		require.NoError(t, err, "security %s: %s", strings.Join(args, " "), out)
		return string(out)
	}

	searchList := run("list-keychains", "-d", "user")
	kc := filepath.Join(t.TempDir(), "bellui-1812-test.keychain-db")
	run("create-keychain", "-p", "throwaway", kc)
	t.Cleanup(func() {
		if _, err := os.Stat(kc); err == nil {
			run("delete-keychain", kc)
		}
		assert.Equal(t, searchList, run("list-keychains", "-d", "user"),
			"the user's keychain search list changed")
	})
	store := keychainStore{bin: bin, keychain: kc}
	guard := func() {
		t.Helper()
		_, err := os.Stat(kc)
		require.NoError(t, err, "throwaway keychain is gone; stopping before security falls back to the login Keychain")
	}

	const account = "live test"
	first := bytes.Repeat([]byte{0x11}, 32)
	second := bytes.Repeat([]byte{0x22}, 32)

	guard()
	_, err = store.get(account)
	assert.ErrorIs(t, err, errSecretNotFound)

	guard()
	require.NoError(t, store.set(account, first))
	guard()
	got, err := store.get(account)
	require.NoError(t, err)
	assert.Equal(t, first, got)

	// -U replaces the value rather than failing on the existing item.
	guard()
	require.NoError(t, store.set(account, second))
	guard()
	got, err = store.get(account)
	require.NoError(t, err)
	assert.Equal(t, second, got)

	guard()
	require.NoError(t, store.delete(account))
	guard()
	_, err = store.get(account)
	assert.ErrorIs(t, err, errSecretNotFound)
	guard()
	assert.NoError(t, store.delete(account), "deleting a missing secret is not an error")
}
