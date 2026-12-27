package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/trendvidia/protowire-go/encoding/pxf"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/authstore/tokenpb"
	"github.com/belluikit/bellui/v2/internal/pxfmigrate"
)

// ErrNoAppID is returned by SaveToken, LoadToken and ClearToken, and by
// SaveTokenFor, LoadTokenFor and ClearTokenFor, when the running app has no
// unique ID. Tokens are stored per app, so an app that
// signs users in must be created with app.NewWithID (or have an ID in its
// manifest.pxf), as Preferences already require.
var ErrNoAppID = errors.New("auth: storing a sign-in token needs an app ID; create the app with app.NewWithID")

// tokenMu serialises saving, loading and clearing token files. Loading writes
// too, when it rewrites a JSON record as PXF, and a load that read a token
// before a sign-out or a rotation must not write it back after.
var tokenMu sync.Mutex

// legacyToken is a token record as versions before #523 saved it, in JSON.
// Records are PXF now (tokenpb.StoredToken).
type legacyToken struct {
	Provider     string `json:"provider"`
	RefreshToken string `json:"refresh_token"`
	Email        string `json:"email"`
}

// SaveToken encrypts and persists a refresh token for a provider. Tokens are
// stored per app (by the running app's unique ID), so two apps that sign in
// with the same provider keep separate tokens.
//
// One token is kept per provider name. For a provider whose issuer the app
// chooses ("okta", "keycloak", "custom"), use SaveTokenFor, so that two
// issuers under one provider name keep separate tokens.
func SaveToken(provider, refreshToken, email string) error {
	return SaveTokenFor(provider, "", refreshToken, email)
}

// SaveTokenFor is SaveToken for one issuer of a provider: tokens for two
// issuers under the same provider name, such as two Keycloak realms, are kept
// apart (#356). An empty issuer, or the provider preset's own (see
// [Providers]), is the same as SaveToken. widget.AuthButton saves this way,
// with its Issuer.
//
// Since: 1.2
func SaveTokenFor(provider, issuer, refreshToken, email string) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	removeLegacyToken(provider)
	issuer = keyIssuer(provider, issuer)
	path, appID, err := tokenPath(provider, issuer)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	return writeToken(path, appID, provider, issuer, &tokenpb.StoredToken{
		Provider:     provider,
		RefreshToken: refreshToken,
		Email:        email,
	})
}

// writeToken encrypts a token record, encoded as PXF, to path. Strings that are
// not valid UTF-8 are written as JSON wrote them, since PXF would write them as
// they are and then refuse to read the record back.
//
// The record is written beside path and renamed over it, so a write that fails
// or is cut short leaves the token that was there: a partial file would not
// decrypt, and the next load would remove it.
func writeToken(path, appID, provider, issuer string, st *tokenpb.StoredToken) error {
	plaintext, err := pxf.Marshal(&tokenpb.StoredToken{
		Provider:     pxfmigrate.ValidUTF8(st.GetProvider()),
		RefreshToken: pxfmigrate.ValidUTF8(st.GetRefreshToken()),
		Email:        pxfmigrate.ValidUTF8(st.GetEmail()),
	})
	if err != nil {
		return err
	}

	key, err := deriveKey(appID, provider, issuer)
	if err != nil {
		return err
	}
	ciphertext, err := encrypt(plaintext, key)
	if err != nil {
		return err
	}

	return replaceFile(path, ciphertext)
}

// tempSuffix names the file writeToken writes before renaming it into place.
const tempSuffix = ".tmp"

// replaceFile writes data to path+tempSuffix and renames it over path.
func replaceFile(path string, data []byte) error {
	tmp := path + tempSuffix
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// LoadToken reads and decrypts the running app's stored refresh token for a
// provider. Returns empty strings if no token is stored.
func LoadToken(provider string) (refreshToken, email string, err error) {
	return LoadTokenFor(provider, "")
}

// LoadTokenFor reads back the token SaveTokenFor stored for one issuer of a
// provider. An empty issuer, or the provider preset's own, is the same as
// LoadToken.
//
// Since: 1.2
func LoadTokenFor(provider, issuer string) (refreshToken, email string, err error) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	issuer = keyIssuer(provider, issuer)
	path, appID, err := tokenPath(provider, issuer)
	if err != nil {
		return "", "", err
	}

	ciphertext, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", nil // no stored token
		}
		return "", "", err
	}

	secrets, uncertain := tokenSecrets()
	var plaintext []byte
	opened := -1
	for i, secret := range secrets {
		if p, err := decrypt(ciphertext, deriveKeyFrom(secret, appID, provider, issuer)); err == nil {
			plaintext, opened = p, i
			break
		}
	}
	if opened < 0 {
		if uncertain != nil {
			// The secret it may be under could not be read just now, a
			// locked Keychain say. Deleting it signed the user out for good
			// (#1811).
			return "", "", fmt.Errorf("auth: the saved sign-in cannot be read now: %w", uncertain)
		}
		// Corrupted, or under a secret that is gone: remove the file.
		os.Remove(path)
		return "", "", nil
	}

	st, legacy, err := unmarshalToken(plaintext)
	if err != nil {
		os.Remove(path)
		return "", "", nil
	}
	if legacy || opened > 0 {
		// Rewrite a token saved as JSON by an older version as PXF, so the
		// JSON reader can go once those have been read (#523), and one saved
		// under the machine key while the OS store failed under the store's
		// secret. Best effort: the token read is good either way.
		_ = writeToken(path, appID, provider, issuer, st)
	}

	return st.GetRefreshToken(), st.GetEmail(), nil
}

// unmarshalToken decodes a token record: PXF, or JSON as versions before #523
// saved it, which it reports as legacy. A JSON record is an object, so it starts
// with '{'; a PXF one starts with a field name.
func unmarshalToken(plaintext []byte) (st *tokenpb.StoredToken, legacy bool, err error) {
	if pxfmigrate.IsJSON(plaintext, '{') {
		var old legacyToken
		if err := json.Unmarshal(plaintext, &old); err != nil {
			return nil, true, err
		}
		return &tokenpb.StoredToken{Provider: old.Provider, RefreshToken: old.RefreshToken, Email: old.Email}, true, nil
	}
	st = &tokenpb.StoredToken{}
	if err := pxf.Unmarshal(plaintext, st); err != nil {
		return nil, false, err
	}
	return st, false, nil
}

// ClearToken removes the running app's stored token for a provider. It does
// not remove the tokens SaveTokenFor keeps for the provider's issuers: sign
// out of one of those with ClearTokenFor.
func ClearToken(provider string) error {
	return ClearTokenFor(provider, "")
}

// ClearTokenFor removes the token SaveTokenFor stored for one issuer of a
// provider. An empty issuer, or the provider preset's own, is the same as
// ClearToken.
//
// Since: 1.2
func ClearTokenFor(provider, issuer string) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	removeLegacyToken(provider)
	path, _, err := tokenPath(provider, keyIssuer(provider, issuer))
	if err != nil {
		return err
	}
	// A write cut short before its rename leaves the token beside path.
	_ = os.Remove(path + tempSuffix)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// removeLegacyToken deletes the token bellui stored for provider before tokens
// were kept per app: bellui-auth/<provider>.enc, shared by every app. No app
// reads it any more, but it still holds a refresh token that decrypts, so it
// is removed the first time any app saves or clears a token for that provider
// (#355). It runs before anything that can fail, so an app without an ID, or a
// save or clear that fails, still removes it. It is best effort: a file that
// cannot be removed must not fail the sign-in or sign-out that triggered it.
//
// Only a regular file directly inside bellui-auth is removed, as the old code
// named it: a provider name that is not a single path element never stored one
// there, and a directory of that name is an app's token directory under the
// current layout.
func removeLegacyToken(provider string) {
	name := provider + ".enc"
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return
	}
	dir, err := tokenDir()
	if err != nil {
		return
	}
	path := filepath.Join(dir, name)
	if fi, err := os.Lstat(path); err == nil && fi.Mode().IsRegular() {
		// Not os.Remove: it also removes an empty directory, and an app's
		// token directory of this name may have replaced the file since the
		// Lstat.
		_ = removeFile(path)
	}
}

// userConfigDir is the source of the per-user config directory. It is a
// package variable so tests can redirect token storage to a temp dir.
var userConfigDir = os.UserConfigDir

// currentAppID returns the running app's unique ID, or "" when there is no app
// or it has no ID. It is a package variable so tests can set an ID.
var currentAppID = func() string {
	return appIDOf(bellui.CurrentApp())
}

// missingIDPrefix starts the stand-in ID an app created without one reports
// from UniqueID (see belluiApp.UniqueID in the app package). The stand-in
// changes on every launch, so a token stored under it could never be read
// back: it counts as no ID.
const missingIDPrefix = "missing-id-"

// appIDOf returns a's unique ID, or "" when a is nil or has no ID of its own.
func appIDOf(a bellui.App) string {
	if a == nil {
		return ""
	}
	id := a.UniqueID()
	if strings.HasPrefix(id, missingIDPrefix) {
		return ""
	}
	return id
}

// tokenDir returns the bellui-auth directory, which holds the machine key and
// one subdirectory of tokens per app.
func tokenDir() (string, error) {
	configDir, err := userConfigDir()
	if err != nil {
		return "", fmt.Errorf("user config dir: %w", err)
	}
	return filepath.Join(configDir, "bellui-auth"), nil
}

// plainName matches names used as a file or directory name as they are. They
// are lower case, so two names that differ only in case cannot share a file on
// a case-insensitive file system (macOS and Windows by default), and they do
// not end in a dot, which Windows drops.
var plainName = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9_-])?$`)

// windowsDeviceName matches the device names Windows reserves in every
// directory, with or without an extension.
var windowsDeviceName = regexp.MustCompile(`^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)

// storageName returns the file or directory name that stores s: s itself when
// it is a plain name, otherwise its SHA-256 in hex. So an app ID or provider
// can never point outside its directory, collide with another by case, or
// name the machine key.
func storageName(s string) string {
	if plainName.MatchString(s) && !windowsDeviceName.MatchString(s) && s != "machine.key" {
		return s
	}
	return hashedName(s)
}

func hashedName(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// appTokenDir returns the running app's token directory and its app ID.
func appTokenDir() (dir, appID string, err error) {
	appID = currentAppID()
	if appID == "" {
		return "", "", ErrNoAppID
	}
	base, err := tokenDir()
	if err != nil {
		return "", "", err
	}
	return filepath.Join(base, storageName(appID)), appID, nil
}

// keyIssuer is the issuer a token is kept under: "" for a provider preset's
// own issuer, so that a button that names its preset's issuer and one that
// leaves Issuer empty share the provider's token, and the issuer otherwise.
func keyIssuer(provider, issuer string) string {
	if p, ok := Providers[provider]; ok && issuer == p.Issuer {
		return ""
	}
	return issuer
}

// tokenPath returns the file holding the running app's token for provider,
// and the app's ID.
//
// A token for one issuer is kept in the app's issuerDir, named by the SHA-256
// of the provider and the issuer, each length-prefixed. So no two (provider,
// issuer) pairs share a file, whatever characters they contain, and none
// shares a provider's own file, which is never in that directory.
func tokenPath(provider, issuer string) (path, appID string, err error) {
	dir, appID, err := appTokenDir()
	if err != nil {
		return "", "", err
	}
	if issuer != "" {
		sum := sha256.Sum256(lengthPrefixed(provider, issuer))
		return filepath.Join(dir, issuerDir, hex.EncodeToString(sum[:])+".enc"), appID, nil
	}
	return filepath.Join(dir, storageName(provider)+".enc"), appID, nil
}

// issuerDir is the directory, inside an app's token directory, that holds its
// tokens for one issuer. A provider's own token is a file ending in .enc, so it
// is never this directory.
const issuerDir = "issuers"

// lengthPrefixed joins fields, each after its length as 8 big-endian bytes,
// so that no two lists of fields give the same bytes.
func lengthPrefixed(fields ...string) []byte {
	var b []byte
	for _, field := range fields {
		b = binary.BigEndian.AppendUint64(b, uint64(len(field)))
		b = append(b, field...)
	}
	return b
}

// deriveKey produces a 32-byte AES key for an app and provider, bound to a
// per-machine master secret (see masterSecret).
//
// Security model: the master secret is held in the OS secret store
// (Keychain/DPAPI/libsecret), which is process/credential/ACL gated by the OS,
// so reading the *.enc token files alone is not enough to decrypt them. On
// systems with no secret store (headless CI, minimal installs, wasm) the master
// secret falls back to the random, 0600 file-based machineKey — obfuscation /
// defence in depth, where protection reduces to the file permissions. Either
// way the secret is machine-local, so *.enc files do not transfer between
// machines. See [masterSecret] and [secretStore].
//
// A token for one issuer adds the issuer as a third field. Without an issuer
// (issuer == "") the fields, and so the key, are what they were before issuers
// existed, so tokens saved by earlier versions still decrypt.
func deriveKey(appID, provider, issuer string) ([]byte, error) {
	secret, err := masterSecret()
	if err != nil {
		return nil, err
	}
	return deriveKeyFrom(secret, appID, provider, issuer), nil
}

// deriveKeyFrom is deriveKey with the master secret given.
func deriveKeyFrom(secret []byte, appID, provider, issuer string) []byte {
	h := sha256.New()
	h.Write([]byte("bellui-auth-v3:"))
	// Each field is length-prefixed, so no two (appID, provider) pairs hash
	// the same bytes, whatever characters they contain.
	fields := []string{appID, provider}
	if issuer != "" {
		fields = append(fields, issuer)
	}
	h.Write(lengthPrefixed(fields...))
	h.Write(secret)
	return h.Sum(nil)
}

// machineKey returns a persistent, randomly-generated 32-byte secret unique to
// this machine and user. It is created on first use and stored with 0600
// permissions alongside the token files. Because it is random — not derived
// from guessable machine attributes — it is not recomputable by an attacker
// who merely knows the host details.
//
// This is the fallback master secret for systems with no OS secret store; the
// preferred source is [masterSecret] via the OS keyring.
func machineKey() ([]byte, error) {
	dir, err := tokenDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "machine.key")

	// Two tries: a writer that loses the race to create the key reads the
	// winner's rather than persisting a divergent one.
	for range 2 {
		key, err := readMachineKey()
		if err != nil || key != nil {
			return key, err
		}
		key, err = createMachineKey(dir, path)
		if !errors.Is(err, fs.ErrExist) {
			return key, err
		}
	}
	return nil, fmt.Errorf("auth: machine key keeps changing")
}

// readMachineKey returns the machine key, or nil if there is none yet. A
// 0-byte file is none: an older version created the file and then wrote it, so
// a crash in between left it empty, and every bellui app of the user then
// failed on it until someone deleted it (#1811). It is removed here.
func readMachineKey() ([]byte, error) {
	dir, err := tokenDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "machine.key")
	data, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
		return nil, nil
	case err != nil:
		return nil, err
	case len(data) == 0:
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return nil, nil
	case len(data) != 32:
		return nil, fmt.Errorf("auth: corrupt machine key")
	}
	return data, nil
}

// createMachineKey writes a new key to a temporary file and links it into
// place, so the key file is never seen half written. It returns an error
// wrapping fs.ErrExist when another writer got there first.
func createMachineKey(dir, path string) ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, "machine.key.tmp*") // 0600
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(key); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	// A hard link fails if the key exists, as O_EXCL does, but the file it
	// makes is complete.
	if err := os.Link(tmp.Name(), path); err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("auth: machine key: %w", fs.ErrExist)
		}
		return nil, err
	}
	return key, nil
}

// AES-256-GCM encryption.

func encrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
