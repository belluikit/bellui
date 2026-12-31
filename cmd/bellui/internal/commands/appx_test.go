package commands

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/metadata"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

// appxManifest is the part of an appxmanifest.xml these tests read.
type appxManifest struct {
	Identity struct {
		Name      string `xml:"Name,attr"`
		Version   string `xml:"Version,attr"`
		Publisher string `xml:"Publisher,attr"`
		Arch      string `xml:"ProcessorArchitecture,attr"`
	}
	Logo         string `xml:"Properties>Logo"`
	Applications []struct {
		ID             string `xml:"Id,attr"`
		Executable     string `xml:"Executable,attr"`
		EntryPoint     string `xml:"EntryPoint,attr"`
		VisualElements struct {
			DisplayName string `xml:"DisplayName,attr"`
			Square150   string `xml:"Square150x150Logo,attr"`
			Square44    string `xml:"Square44x44Logo,attr"`
		} `xml:"VisualElements"`
		Extensions []struct {
			Category  string `xml:"Category,attr"`
			FileTypes *struct {
				Name        string `xml:"Name,attr"`
				DisplayName string `xml:"DisplayName"`
				Types       []struct {
					ContentType string `xml:"ContentType,attr"`
					Ext         string `xml:",chardata"`
				} `xml:"SupportedFileTypes>FileType"`
			} `xml:"FileTypeAssociation"`
			Protocol *struct {
				Name string `xml:"Name,attr"`
			} `xml:"Protocol"`
		} `xml:"Extensions>Extension"`
	} `xml:"Applications>Application"`
	Capabilities []struct {
		Name string `xml:"Name,attr"`
	} `xml:"Capabilities>Capability"`
}

func appxTestReleaser(exe string) *Releaser {
	return &Releaser{
		Packager: Packager{
			appData: &appData{
				Name:       "My & App",
				AppID:      "com.example.myapp",
				AppVersion: "1.2",
				AppBuild:   7,
				FileAssociations: []metadata.FileAssociation{
					{Extensions: []string{".TXT", "text"}, MimeType: "text/plain", Description: "Text <doc>"},
					{Extensions: []string{"txt"}},
					{Extensions: []string{""}},
				},
				URLSchemes: []string{"MyApp", ""},
			},
			exe: exe,
		},
		developer: "CN=Example & Co, O=Example, C=US",
	}
}

func renderAppxManifest(t *testing.T, r *Releaser) appxManifest {
	t.Helper()
	var b bytes.Buffer
	require.NoError(t, templates.AppxManifestWindows.Execute(&b, r.appxManifestData()))
	var m appxManifest
	require.NoError(t, xml.Unmarshal(b.Bytes(), &m), b.String())
	return m
}

// The package declares the app to start, as a full-trust desktop app, and
// what manifest.pxf says it opens (#1662).
func TestAppxManifest(t *testing.T) {
	t.Setenv("GOARCH", "arm64")
	m := renderAppxManifest(t, appxTestReleaser(filepath.Join("build", "My & App.exe")))

	assert.Equal(t, "com.example.myapp", m.Identity.Name)
	assert.Equal(t, "1.2.0.7", m.Identity.Version)
	assert.Equal(t, "CN=Example & Co, O=Example, C=US", m.Identity.Publisher)
	assert.Equal(t, "arm64", m.Identity.Arch)
	assert.Equal(t, `Assets\StoreLogo.png`, m.Logo)
	assert.Equal(t, []struct {
		Name string `xml:"Name,attr"`
	}{{Name: "runFullTrust"}}, m.Capabilities)

	require.Len(t, m.Applications, 1)
	app := m.Applications[0]
	assert.Equal(t, "App", app.ID)
	assert.Equal(t, "My & App.exe", app.Executable)
	assert.Equal(t, "Windows.FullTrustApplication", app.EntryPoint)
	assert.Equal(t, "My & App", app.VisualElements.DisplayName)
	assert.Equal(t, `Assets\Square150x150Logo.png`, app.VisualElements.Square150)
	assert.Equal(t, `Assets\Square44x44Logo.png`, app.VisualElements.Square44)

	require.Len(t, app.Extensions, 3)
	text := app.Extensions[0]
	assert.Equal(t, "windows.fileTypeAssociation", text.Category)
	require.NotNil(t, text.FileTypes)
	assert.Equal(t, "txt", text.FileTypes.Name)
	assert.Equal(t, "Text <doc>", text.FileTypes.DisplayName)
	require.Len(t, text.FileTypes.Types, 2)
	assert.Equal(t, ".txt", text.FileTypes.Types[0].Ext)
	assert.Equal(t, "text/plain", text.FileTypes.Types[0].ContentType)
	assert.Equal(t, ".text", text.FileTypes.Types[1].Ext)

	// A second association for the same extension gets a name of its own,
	// and Windows goes by extension, so one without a MIME type is kept.
	plain := app.Extensions[1]
	require.NotNil(t, plain.FileTypes)
	assert.Equal(t, "txt-2", plain.FileTypes.Name)
	assert.Empty(t, plain.FileTypes.DisplayName)
	assert.Equal(t, ".txt", plain.FileTypes.Types[0].Ext)
	assert.Empty(t, plain.FileTypes.Types[0].ContentType)

	scheme := app.Extensions[2]
	assert.Equal(t, "windows.protocol", scheme.Category)
	require.NotNil(t, scheme.Protocol)
	assert.Equal(t, "myapp", scheme.Protocol.Name)
}

// An app that opens nothing has no Extensions element, which Windows
// refuses empty.
func TestAppxManifestNoExtensions(t *testing.T) {
	r := appxTestReleaser("app.exe")
	r.FileAssociations, r.URLSchemes = nil, nil
	var b bytes.Buffer
	require.NoError(t, templates.AppxManifestWindows.Execute(&b, r.appxManifestData()))
	assert.NotContains(t, b.String(), "Extensions")
	assert.NotContains(t, b.String(), "<!--")
}

func TestAppxArch(t *testing.T) {
	for goarch, want := range map[string]string{"amd64": "x64", "386": "x86", "arm64": "arm64"} {
		t.Setenv("GOARCH", goarch)
		assert.Equal(t, want, appxArch(), goarch)
	}
}

// The payload holds the manifest, the executable itself (by its path, not
// the app's name: the package used to carry no executable at all) and the
// logos the manifest names, at their sizes (#1662).
func TestWriteAppxPayload(t *testing.T) {
	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })

	build := t.TempDir()
	exe := filepath.Join(build, "My App.exe")
	require.NoError(t, os.WriteFile(exe, []byte("MZ not really"), 0o755))
	icon := filepath.Join(build, "Icon.png")
	require.NoError(t, os.WriteFile(icon, templates.DefaultIcon, 0o644))

	r := appxTestReleaser(exe)
	r.icon = icon
	payload := t.TempDir()
	require.NoError(t, r.writeAppxPayload(payload))

	data, err := os.ReadFile(filepath.Join(payload, "My App.exe"))
	require.NoError(t, err)
	assert.Equal(t, "MZ not really", string(data))
	assert.FileExists(t, filepath.Join(payload, "appxmanifest.xml"))
	for name, size := range appxLogos {
		f, err := os.Open(filepath.Join(payload, "Assets", name))
		require.NoError(t, err, name)
		img, err := png.Decode(f)
		f.Close()
		require.NoError(t, err, name)
		assert.Equal(t, size, img.Bounds().Dx(), name)
		assert.Equal(t, size, img.Bounds().Dy(), name)
	}
	entries, err := os.ReadDir(payload)
	require.NoError(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.ElementsMatch(t, []string{"appxmanifest.xml", "My App.exe", "Assets"}, names)
}

// A Windows release refuses an app ID no package can be named by before it
// builds anything: makeappx would refuse it after the build.
func TestReleaserValidateWindowsAppID(t *testing.T) {
	assert.True(t, appxIdentityName.MatchString("com.example.my-app"))
	for _, id := range []string{"", "ab", "com.example.my_app", "com example"} {
		assert.False(t, appxIdentityName.MatchString(id), id)
	}

	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.25.0\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	t.Chdir(dir)
	for id, ok := range map[string]bool{"com.example.my_app": false, "com.example.my-app": true} {
		r := &Releaser{
			Packager: Packager{
				appData: &appData{Name: "App", AppID: id, AppVersion: "1.0.0", AppBuild: 1},
				os:      "windows", srcDir: dir, certificate: "cert.pfx",
			},
			developer: "CN=Example", password: "pw",
		}
		err := r.validate()
		if ok {
			assert.NoError(t, err, id)
		} else {
			assert.ErrorContains(t, err, "cannot name a Windows package", id)
		}
	}
}
