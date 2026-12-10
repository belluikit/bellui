package auth

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// platformSecretStore returns a Keychain-backed store via the system "security"
// CLI, or nil if the binary is unavailable (e.g. iOS, where it is excluded).
func platformSecretStore() secretStore {
	bin, err := exec.LookPath("security")
	if err != nil {
		return nil
	}
	return keychainStore{bin: bin}
}

// keychainStore stores secrets as generic passwords in the user's login
// Keychain. The secret is hex-encoded because generic-password values are
// strings.
//
// Note: a generic password added this way is readable by any process running as
// the user while the login Keychain is unlocked, so this is comparable to the
// file scheme for a same-user attacker; the win is at-rest encryption when the
// Keychain is locked (logout / sleep) and removal of the plaintext key file.
//
// keychain names the keychain file to use; empty means the user's default
// keychain, which is what the app always uses. The live test sets it to a
// throwaway keychain so it never touches the login Keychain (#1812). Beware:
// security(1) does not fail when a named keychain file is missing. It writes
// to the default keychain instead, so whoever sets keychain must make sure
// the file exists.
type keychainStore struct {
	bin      string
	keychain string
}

// withKeychain appends the keychain argument, if one is set, to args.
func (k keychainStore) withKeychain(args ...string) []string {
	if k.keychain != "" {
		args = append(args, k.keychain)
	}
	return args
}

// keychainNotFound is the substring the security CLI prints (to stderr) when an
// item does not exist; the process also exits non-zero (44).
const keychainNotFound = "could not be found"

func (k keychainStore) get(account string) ([]byte, error) {
	var out, errb bytes.Buffer
	cmd := exec.Command(k.bin, k.withKeychain("find-generic-password",
		"-a", account, "-s", secretService, "-w")...)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if strings.Contains(errb.String(), keychainNotFound) {
			return nil, errSecretNotFound
		}
		return nil, fmt.Errorf("auth keychain get: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	return decodeSecret(strings.TrimSpace(out.String()))
}

func (k keychainStore) set(account string, secret []byte) error {
	// The secret must not appear in argv, where any process on the machine
	// can read it with ps (#1812). security(1) has no flag that reads the
	// password from a pipe: a trailing -w prompts on the terminal. So the
	// whole command goes to "security -i" on stdin, which runs each line it
	// reads as a command and keeps no history when stdin is not a terminal.
	// It exits with the status of the last command, so one command per
	// process keeps a failed add from looking like success.
	line, err := keychainCommandLine(k.withKeychain("add-generic-password",
		"-a", account, "-s", secretService, "-w", encodeSecret(secret),
		"-U")) // -U updates the item in place if it already exists.
	if err != nil {
		return fmt.Errorf("auth keychain set: %w", err)
	}
	var errb bytes.Buffer
	cmd := exec.Command(k.bin, "-i")
	cmd.Stdin = strings.NewReader(line)
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("auth keychain set: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	return nil
}

// keychainCommandLine joins args into one line for "security -i", each in
// double quotes so a space stays inside its argument. A double quote,
// backslash or control character is refused rather than escaped: nothing
// here needs one, and a stray one could split the line into other commands.
func keychainCommandLine(args []string) (string, error) {
	var b strings.Builder
	for i, a := range args {
		if strings.ContainsFunc(a, func(r rune) bool { return r == '"' || r == '\\' || r < 0x20 || r == 0x7f }) {
			return "", fmt.Errorf("argument %d has a character security -i cannot take: %q", i, a)
		}
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteByte('"')
		b.WriteString(a)
		b.WriteByte('"')
	}
	b.WriteByte('\n')
	return b.String(), nil
}

func (k keychainStore) delete(account string) error {
	var errb bytes.Buffer
	cmd := exec.Command(k.bin, k.withKeychain("delete-generic-password",
		"-a", account, "-s", secretService)...)
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if strings.Contains(errb.String(), keychainNotFound) {
			return nil
		}
		return fmt.Errorf("auth keychain delete: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	return nil
}
