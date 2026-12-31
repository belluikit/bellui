package commands

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/metadata"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

// logged is what f logs.
func logged(t *testing.T, f func()) string {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	f()
	return out.String()
}

func writeFile(t *testing.T, content string, path ...string) {
	t.Helper()
	name := filepath.Join(path...)
	require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(t, os.WriteFile(name, []byte(content), 0o644))
}

// Every platform that routes files by MIME type says which associations it
// leaves out; the ones that go by extension have nothing to say (#1661).
func TestDroppedAssociationsAreReported(t *testing.T) {
	for _, tc := range []struct {
		os, platform string
	}{
		{"linux", "linux"},
		{"freebsd", "freebsd"},
		{"openbsd", "openbsd"},
		{"netbsd", "netbsd"},
		{"android", "android"},
		{"android/arm64", "android"},
		{"ios", "ios"},
		{"iossimulator", "iossimulator"},
		{"darwin", ""},
		{"windows", ""},
		{"web", ""},
	} {
		t.Run(tc.os, func(t *testing.T) {
			dir := t.TempDir()
			p := &Packager{os: tc.os, srcDir: dir, appData: &appData{FileAssociations: []metadata.FileAssociation{
				{Extensions: []string{"note", "notes"}},
				{Extensions: []string{"txt"}, MimeType: "text/plain"},
				{Description: "Sketch"},
			}}}
			out := logged(t, p.warnDroppedAssociations)
			if tc.platform == "" {
				assert.Empty(t, out)
				return
			}
			assert.Contains(t, out, `"note, notes" has no mime_type, so the `+tc.platform+` package leaves it out`)
			assert.Contains(t, out, `"Sketch" has no mime_type`)
			assert.NotContains(t, out, "txt")
		})
	}

	t.Run("own AndroidManifest.xml", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, "<manifest/>", dir, "AndroidManifest.xml")
		p := &Packager{os: "android", srcDir: dir, appData: &appData{FileAssociations: []metadata.FileAssociation{{Extensions: []string{"note"}}}}}
		assert.Empty(t, logged(t, p.warnDroppedAssociations))
		p.os = "ios"
		assert.Contains(t, logged(t, p.warnDroppedAssociations), `"note"`)
	})
	for key, warns := range map[string]bool{"CFBundleDocumentTypes": false, "UIBackgroundModes": true} {
		t.Run("ios/Info.plist with "+key, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, `<?xml version="1.0"?><plist version="1.0"><dict><key>`+key+`</key><array/></dict></plist>`, dir, "ios", "Info.plist")
			p := &Packager{os: "ios", srcDir: dir, appData: &appData{FileAssociations: []metadata.FileAssociation{{Extensions: []string{"note"}}}}}
			assert.Equal(t, warns, logged(t, p.warnDroppedAssociations) != "")
		})
	}
}

// Packaging reports them: a Linux-style package, whose desktop entry has the
// association with a MIME type alone, and a mobile one before its build starts.
func TestPackagingReportsDroppedAssociations(t *testing.T) {
	if _, err := exec.LookPath("tar"); err != nil {
		t.Skip("needs tar")
	}
	dir := t.TempDir()
	exe, icon := filepath.Join(dir, "notes"), filepath.Join(dir, "icon.png")
	require.NoError(t, os.WriteFile(exe, []byte("not a real binary"), 0o755))
	require.NoError(t, os.WriteFile(icon, templates.DefaultIcon, 0o644))
	p := &Packager{
		appData: &appData{Name: "Notes", AppID: "com.example.notes", icon: icon, FileAssociations: []metadata.FileAssociation{
			{Extensions: []string{"note"}},
			{Extensions: []string{"txt"}, MimeType: "text/plain"},
		}},
		os: "freebsd", dir: dir, srcDir: dir, exe: exe,
	}
	out := logged(t, func() { require.NoError(t, p.doPackage(nil)) })
	assert.Contains(t, out, `"note" has no mime_type`)
	var desktop bytes.Buffer
	cmd := exec.Command("tar", "-xOJf", filepath.Join(dir, "Notes.tar.xz"), "notes/usr/local/share/applications/com.example.notes.desktop")
	if _, err := os.Stat("/usr/local"); err != nil {
		cmd = exec.Command("tar", "-xOJf", filepath.Join(dir, "Notes.tar.xz"), "notes/usr/share/applications/com.example.notes.desktop")
	}
	cmd.Stdout = &desktop
	require.NoError(t, cmd.Run())
	assert.Contains(t, desktop.String(), "MimeType=text/plain;\n")

	p.os, p.androidMinSDK = "android", 1 // refused before anything is built
	out = logged(t, func() { require.Error(t, p.doPackage(nil)) })
	assert.Contains(t, out, `"note" has no mime_type, so the android package leaves it out`)
}
