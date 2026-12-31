package commands

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

func writeTarZst(t *testing.T, entries map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	zw, err := zstd.NewWriter(&buf)
	require.NoError(t, err)
	tw := tar.NewWriter(zw)
	for name, content := range entries {
		require.NoError(t, tw.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(content)),
		}))
		_, err := tw.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, zw.Close())

	path := filepath.Join(t.TempDir(), "payload.tar.zst")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))
	return path
}

func TestExtractTarZst(t *testing.T) {
	archive := writeTarZst(t, map[string]string{
		"libcef.so":         "elf!",
		"locales/en-US.pak": "pak",
	})
	dest := filepath.Join(t.TempDir(), "cef")
	require.NoError(t, extractTarZst(archive, dest))

	got, err := os.ReadFile(filepath.Join(dest, "libcef.so"))
	require.NoError(t, err)
	assert.Equal(t, "elf!", string(got))
	_, err = os.Stat(filepath.Join(dest, "locales", "en-US.pak"))
	assert.NoError(t, err)
}

func TestExtractTarZst_RefusesEscape(t *testing.T) {
	archive := writeTarZst(t, map[string]string{"../evil": "x"})
	dest := filepath.Join(t.TempDir(), "cef")
	err := extractTarZst(archive, dest)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "escapes the payload directory")
	_, statErr := os.Stat(filepath.Join(filepath.Dir(dest), "evil"))
	assert.True(t, os.IsNotExist(statErr), "nothing may be written outside dest")
}

// cefLocaleDir is a locales directory like the payload's.
func cefLocaleDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, l := range []string{"de", "en-GB", "en-US", "es", "es-419", "pt-BR"} {
		for _, variant := range []string{"", "_FEMININE", "_MASCULINE", "_NEUTER"} {
			require.NoError(t, os.WriteFile(filepath.Join(dir, l+variant+".pak"), []byte("pak"), 0o644))
		}
	}
	return dir
}

func cefLocalesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestTrimCEFLocales(t *testing.T) {
	dir := cefLocaleDir(t)
	require.NoError(t, trimCEFLocales(dir, []string{"es", "pt-BR"}))
	assert.Equal(t, []string{
		"en-US.pak", "en-US_FEMININE.pak", "en-US_MASCULINE.pak", "en-US_NEUTER.pak",
		"es.pak", "es_FEMININE.pak", "es_MASCULINE.pak", "es_NEUTER.pak",
		"pt-BR.pak", "pt-BR_FEMININE.pak", "pt-BR_MASCULINE.pak", "pt-BR_NEUTER.pak",
	}, cefLocalesIn(t, dir), "es keeps neither es-419 nor en-GB, and en-US always stays")
}

func TestTrimCEFLocales_NoListKeepsAll(t *testing.T) {
	dir := cefLocaleDir(t)
	require.NoError(t, trimCEFLocales(dir, nil))
	assert.Len(t, cefLocalesIn(t, dir), 24)
}

func TestTrimCEFLocales_UnknownLocale(t *testing.T) {
	for _, bad := range []string{"de-AT", "pt", "pt_BR", "de_FEMININE", ""} {
		dir := cefLocaleDir(t)
		err := trimCEFLocales(dir, []string{"de", bad})
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), "cef_locales")
		assert.Contains(t, err.Error(), "es-419", "the error lists what there is")
		assert.Len(t, cefLocalesIn(t, dir), 24, "nothing is removed on an error")
	}
}

func TestNeedsCEFPayload_SelfBinary(t *testing.T) {
	// The test binary is a real Go binary that does not link gocef: the
	// detection must answer no without error, and still report an arch.
	exe, err := os.Executable()
	require.NoError(t, err)
	needs, arch := needsCEFPayload(exe)
	assert.False(t, needs)
	assert.NotEmpty(t, arch)
}

func TestMakefileTemplate_CEFBlocks(t *testing.T) {
	render := func(bundle bool) string {
		var buf bytes.Buffer
		require.NoError(t, templates.MakefileUNIX.Execute(&buf, unixData{
			Name: "App", AppID: "com.example.app", Exec: "app", Icon: "app.png",
			BundleCEF: bundle,
		}))
		return buf.String()
	}

	with := render(true)
	assert.Contains(t, with, "cp -r usr/bin/cef/. $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef/")
	assert.Contains(t, with, "cp -r usr/bin/cef/. $(DESTDIR)$(HOME)/.local/lib/$(AppID)/cef/")
	assert.Contains(t, with, "ln -sf ../lib/$(AppID)/$(Exec) $(DESTDIR)$(PREFIX)/bin/$(Exec)")
	assert.Contains(t, with, "chmod 4755 $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef/chrome-sandbox", "install must set up the sandbox helper")
	assert.NotContains(t, with, "$(PREFIX)/bin/cef", "a payload in the shared bin/cef is another app's too (#432)")
	assert.NotContains(t, with, ".local/bin/cef")

	without := render(false)
	assert.NotContains(t, without, "bin/cef")
	assert.NotContains(t, without, "chrome-sandbox")
	assert.NotContains(t, without, "ln -sf", "an app without CEF keeps its binary in bin")
}
