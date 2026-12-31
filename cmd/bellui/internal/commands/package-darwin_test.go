package commands

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/metadata"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDarwinLangs(t *testing.T) {
	langs := darwinLangs([]string{"en-GB", "de-CH"})

	assert.Equal(t, 2, len(langs))
	assert.Equal(t, "en_GB", langs[0])
	assert.Equal(t, "de_CH", langs[1])
}

func TestDarwinFileAssociations(t *testing.T) {
	assocs := darwinFileAssociations([]metadata.FileAssociation{
		{Extensions: []string{"txt"}, MimeType: "text/plain", Description: "Text Document"},
		{Extensions: []string{"md"}}, // no description/role -> defaults
	})

	assert.Len(t, assocs, 2)
	assert.Equal(t, "Text Document", assocs[0].Name)
	assert.Equal(t, "Editor", assocs[0].Role)
	assert.Equal(t, []string{"text/plain"}, assocs[0].MimeTypes)

	// falls back to the first extension as the type name, Editor role, no mime types
	assert.Equal(t, "md", assocs[1].Name)
	assert.Equal(t, "Editor", assocs[1].Role)
	assert.Nil(t, assocs[1].MimeTypes)

	assert.Nil(t, darwinFileAssociations(nil))
}

func TestInfoPlistFileHandlers(t *testing.T) {
	tplData := darwinData{
		Name:  "Testing",
		AppID: "com.example.testing",
		FileAssociations: darwinFileAssociations([]metadata.FileAssociation{
			{Extensions: []string{"txt", "text"}, MimeType: "text/plain", Description: "Text Document"},
		}),
		URLSchemes: []string{"testing", "testing-alt"},
	}
	buf := &bytes.Buffer{}
	assert.NoError(t, templates.InfoPlistDarwin.Execute(buf, tplData))
	out := buf.String()

	assert.Contains(t, out, "<key>CFBundleDocumentTypes</key>")
	assert.Contains(t, out, "<string>Text Document</string>")
	assert.Contains(t, out, "<string>text/plain</string>")
	assert.Contains(t, out, "<string>text</string>")
	assert.Contains(t, out, "<key>CFBundleURLTypes</key>")
	assert.Contains(t, out, "<string>testing-alt</string>")
	assert.Contains(t, out, "<string>com.example.testing</string>")

	// no associations => neither block is emitted
	empty := &bytes.Buffer{}
	assert.NoError(t, templates.InfoPlistDarwin.Execute(empty, darwinData{Name: "Bare"}))
	assert.False(t, strings.Contains(empty.String(), "CFBundleDocumentTypes"))
	assert.False(t, strings.Contains(empty.String(), "CFBundleURLTypes"))
}

func TestDarwinUsageDescriptions(t *testing.T) {
	// Sorted by key for deterministic output; a map with two entries round-trips.
	entries := darwinUsageDescriptions(map[string]string{
		"NSMicrophoneUsageDescription":        "Record audio.",
		"NSLocationWhenInUseUsageDescription": "Report GPS position.",
	})
	assert.Len(t, entries, 2)
	assert.Equal(t, "NSLocationWhenInUseUsageDescription", entries[0].Key) // sorted
	assert.Equal(t, "NSMicrophoneUsageDescription", entries[1].Key)
	assert.Nil(t, darwinUsageDescriptions(nil))
}

func TestInfoPlistUsageDescriptions(t *testing.T) {
	// The darwin bundle reuses the app's IOSUsageDescriptions (same NS* keys), so
	// a packaged macOS app that uses GPS gets the system location prompt and real
	// fixes (pre-rebrand appviewer tracker #157).
	tplData := darwinData{
		Name:  "Testing",
		AppID: "com.example.testing",
		UsageDescriptions: darwinUsageDescriptions(map[string]string{
			"NSLocationWhenInUseUsageDescription": "Report GPS position, speed, and bearing.",
		}),
	}
	buf := &bytes.Buffer{}
	assert.NoError(t, templates.InfoPlistDarwin.Execute(buf, tplData))
	out := buf.String()
	assert.Contains(t, out, "<key>NSLocationWhenInUseUsageDescription</key>")
	assert.Contains(t, out, "<string>Report GPS position, speed, and bearing.</string>")

	// no usage descriptions => no NS* keys leak into the plist
	empty := &bytes.Buffer{}
	assert.NoError(t, templates.InfoPlistDarwin.Execute(empty, darwinData{Name: "Bare"}))
	assert.False(t, strings.Contains(empty.String(), "UsageDescription"))
}

// Manifest text reaches the plist escaped: a raw & or < made it unparseable.
func TestInfoPlistDarwinEscapesValues(t *testing.T) {
	buf := &bytes.Buffer{}
	assert.NoError(t, templates.InfoPlistDarwin.Execute(buf, darwinData{
		Name:              "Tom & Jerry",
		UsageDescriptions: []darwinUsageDescription{{Key: "NSCameraUsageDescription", Value: "Scan <docs>"}},
		FileAssociations: darwinFileAssociations([]metadata.FileAssociation{
			{Extensions: []string{"tj"}, Description: "Cat & Mouse"},
		}),
	}))
	d := xml.NewDecoder(bytes.NewReader(buf.Bytes()))
	for {
		_, err := d.Token()
		if err == io.EOF {
			break
		}
		if !assert.NoError(t, err, buf.String()) {
			return
		}
	}
	assert.Contains(t, buf.String(), "<string>Tom &amp; Jerry</string>")
	assert.Contains(t, buf.String(), "<string>Scan &lt;docs&gt;</string>")
	assert.Contains(t, buf.String(), "<string>Cat &amp; Mouse</string>")
}

// An app with no category gets no LSApplicationCategoryType: the key used to
// be written unconditionally as the invalid "public.app-category." (#361).
func TestInfoPlistDarwinCategory(t *testing.T) {
	render := func(category string) string {
		buf := &bytes.Buffer{}
		assert.NoError(t, templates.InfoPlistDarwin.Execute(buf, darwinData{Name: "Testing", Category: category}))
		return buf.String()
	}

	none := render("")
	assert.NotContains(t, none, "LSApplicationCategoryType")
	assert.NotContains(t, none, "public.app-category.")
	assert.Contains(t, none, "<key>LSMinimumSystemVersion</key>", "the keys around it are still written")

	// The template is checked out with CRLF line endings on Windows.
	withCategory := strings.ReplaceAll(render("utilities"), "\r\n", "\n")
	assert.Contains(t, withCategory,
		"<key>LSApplicationCategoryType</key>\n\t<string>public.app-category.utilities</string>")
}

// The usage descriptions in other languages reach a macOS bundle as
// Contents/Resources/<lang>.lproj/InfoPlist.strings (#2049).
func TestDarwinUsageTranslations(t *testing.T) {
	const mic, camera, tracking = "NSMicrophoneUsageDescription", "NSCameraUsageDescription", "NSUserTrackingUsageDescription"
	src, out := t.TempDir(), t.TempDir()
	exe := filepath.Join(src, "app")
	require.NoError(t, os.WriteFile(exe, []byte("binary"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(src, "ios"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(src, "ios", "Info.plist"),
		[]byte(`<plist version="1.0"><dict><key>`+tracking+`</key><string>Ads.</string></dict></plist>`), 0o644))

	pack := func(loc map[string]map[string]string) error {
		p := &Packager{
			appData: &appData{
				Name: "T [1]", AppID: "com.example.t", AppVersion: "1.0", AppBuild: 1, icon: filepath.Join("testdata", "icon.png"),
				IOSUsageDescriptions:          map[string]string{mic: "Record a take."},
				IOSLocalizedUsageDescriptions: loc,
			},
			srcDir: src, dir: out, exe: exe, os: "darwin",
		}
		return p.writeDarwinApp()
	}
	res := filepath.Join(out, "T [1].app", "Contents", "Resources")
	read := func(lang string) string {
		data, err := os.ReadFile(filepath.Join(res, lang+".lproj", "InfoPlist.strings"))
		require.NoError(t, err)
		return string(data)
	}

	require.NoError(t, pack(map[string]map[string]string{
		"de":    {mic: "Nimm einen \"Take\" auf.", tracking: "Werbung."},
		"pt-BR": {mic: "Grave uma tomada."},
		"fr":    {tracking: "Publicités."},
	}))
	assert.Contains(t, read("de"), `"`+mic+`" = "Nimm einen \"Take\" auf.";`)
	assert.Contains(t, read("pt-BR"), `"`+mic+`" = "Grave uma tomada.";`)
	// A key only ios/Info.plist has is an iOS permission.
	assert.NotContains(t, read("de"), tracking)
	assert.NoDirExists(t, filepath.Join(res, "fr.lproj"))
	// The Info.plist's own texts are the ones for every other language.
	info, err := os.ReadFile(filepath.Join(res, "..", "Info.plist"))
	require.NoError(t, err)
	lines := strings.ReplaceAll(string(info), "\r\n", "\n") // a Windows checkout of the template
	assert.Contains(t, lines, "<key>CFBundleDevelopmentRegion</key>\n\t<string>en</string>")

	// Packaged again over the same bundle, a language taken out of the
	// manifest goes, and files bellui did not write stay.
	other := filepath.Join(res, "it.lproj", "InfoPlist.strings")
	require.NoError(t, os.MkdirAll(filepath.Dir(other), 0o755))
	require.NoError(t, os.WriteFile(other, []byte(`"CFBundleName" = "Prova";`), 0o644))
	require.NoError(t, pack(map[string]map[string]string{"de": {mic: "Aufnahme."}}))
	assert.Contains(t, read("de"), "Aufnahme.")
	assert.NoDirExists(t, filepath.Join(res, "pt-BR.lproj"))
	assert.FileExists(t, other)

	require.NoError(t, pack(nil))
	info, err = os.ReadFile(filepath.Join(res, "..", "Info.plist"))
	require.NoError(t, err)
	assert.NotContains(t, string(info), "CFBundleDevelopmentRegion", "unchanged without translations")

	for want, loc := range map[string]map[string]map[string]string{
		"de translates " + camera:   {"de": {camera: "Kamera."}},
		`"../de" is not a language`: {"../de": {mic: "x"}},
		"are the same language":     {"pt-BR": {mic: "x"}, "pt-br": {mic: "y"}},
		"de has no texts":           {"de": {}},
	} {
		assert.ErrorContains(t, pack(loc), want)
	}
}
