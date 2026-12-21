package mobile

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// localizedTestInfoPlist is an app's Info.plist: one usage description from
// the manifest, and NSUserTrackingUsageDescription from ios/Info.plist.
func localizedTestInfoPlist(t *testing.T) []byte {
	t.Helper()
	data := iosInfoPlistData("com.example.t", "T", "1.0", 1, map[string]string{
		"NSCameraUsageDescription": "Scan documents.",
	})
	frag, err := parsePlist([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>NSUserTrackingUsageDescription</key><string>Ads that fit you.</string>
</dict></plist>`))
	require.NoError(t, err)
	buf := &bytes.Buffer{}
	require.NoError(t, infoplistTmpl.Execute(buf, data))
	merged, err := mergeInfoPlist(buf.Bytes(), frag, data)
	require.NoError(t, err)
	return merged
}

func TestIOSLocalizedInfoStrings(t *testing.T) {
	info := localizedTestInfoPlist(t)
	files, locs, err := iosLocalizedInfoStrings(info, map[string]map[string]string{
		"pt-BR": {"NSCameraUsageDescription": "Digitalize documentos."},
		"de": {
			"NSCameraUsageDescription": "Das \"freie\" Angebot \\ L'offre\nzweite Zeile\x01",
			// A key from ios/Info.plist can be translated too.
			"NSUserTrackingUsageDescription": "Werbung, die passt.",
		},
	})
	require.NoError(t, err)
	// Language order, each with its own file reference.
	require.Len(t, locs, 2)
	assert.Equal(t, "de", locs[0].Lang)
	assert.Equal(t, "pt-BR", locs[1].Lang)
	assert.NotEqual(t, locs[0].FileRef, locs[1].FileRef)
	assert.Len(t, locs[0].FileRef, 24)

	de := string(files["de"])
	// Sorted by key, escaped so the text cannot end its string or line.
	assert.Contains(t, de, `"NSCameraUsageDescription" = "Das \"freie\" Angebot \\ L'offre\nzweite Zeile\U0001";`)
	assert.Contains(t, de, `"NSUserTrackingUsageDescription" = "Werbung, die passt.";`)
	assert.Less(t, strings.Index(de, "NSCamera"), strings.Index(de, "NSUserTracking"))
	assert.Equal(t, 3, strings.Count(de, "\n"), "a comment line and one line per key")
	assert.Contains(t, string(files["pt-BR"]), `"NSCameraUsageDescription" = "Digitalize documentos.";`)

	// Apple's own parser reads the files back to the texts given.
	if _, err := exec.LookPath("plutil"); err == nil && runtime.GOOS == "darwin" {
		p := filepath.Join(t.TempDir(), "InfoPlist.strings")
		require.NoError(t, os.WriteFile(p, files["de"], 0o644))
		out, err := exec.Command("plutil", "-extract", "NSCameraUsageDescription", "raw", "-o", "-", p).CombinedOutput()
		require.NoError(t, err, string(out))
		assert.Equal(t, "Das \"freie\" Angebot \\ L'offre\nzweite Zeile\x01", strings.TrimSuffix(string(out), "\n"))
	}

	none, noLocs, err := iosLocalizedInfoStrings(info, nil)
	assert.NoError(t, err)
	assert.Nil(t, none)
	assert.Nil(t, noLocs)
}

func TestIOSLocalizedInfoStringsRefuses(t *testing.T) {
	info := localizedTestInfoPlist(t)
	for name, tc := range map[string]struct {
		loc  map[string]map[string]string
		want string
	}{
		"key not in Info.plist": {
			map[string]map[string]string{"de": {"NSMicrophoneUsageDescription": "Mikrofon."}},
			"de translates NSMicrophoneUsageDescription, which the app's Info.plist does not have",
		},
		"path in the tag": {
			map[string]map[string]string{"../de": {"NSCameraUsageDescription": "x"}},
			`"../de" is not a language tag`,
		},
		"underscore tag": {
			map[string]map[string]string{"pt_BR": {"NSCameraUsageDescription": "x"}},
			`"pt_BR" is not a language tag`,
		},
		"no texts": {
			map[string]map[string]string{"de": {}},
			"de has no texts",
		},
		"same language twice": {
			map[string]map[string]string{"pt-BR": {"NSCameraUsageDescription": "x"}, "pt-br": {"NSCameraUsageDescription": "y"}},
			"pt-BR and pt-br are the same language",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := iosLocalizedInfoStrings(info, tc.loc)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestPbxprojLocalizations(t *testing.T) {
	render := func(locs []iosLocalization) string {
		buf := &bytes.Buffer{}
		require.NoError(t, projPbxprojTmpl.Execute(buf, projPbxprojTmplData{
			BundleID: "com.example.t", Type: "Auto", TeamID: "TEAM", DeploymentTarget: "15.0", Localizations: locs,
		}))
		return buf.String()
	}
	without := render(nil)
	assert.NotContains(t, without, "InfoPlist.strings")
	assert.NotContains(t, without, "PBXVariantGroup")

	_, locs, err := iosLocalizedInfoStrings(localizedTestInfoPlist(t), map[string]map[string]string{
		"de":      {"NSCameraUsageDescription": "x"},
		"en":      {"NSCameraUsageDescription": "y"},
		"zh-Hans": {"NSCameraUsageDescription": "z"},
	})
	require.NoError(t, err)
	with := render(locs)
	assert.Contains(t, with, "isa = PBXVariantGroup;")
	assert.Contains(t, with, `path = "zh-Hans.lproj/InfoPlist.strings";`)
	assert.Contains(t, with, `name = "de"; path = "de.lproj/InfoPlist.strings";`)
	// The group is in the main group, and its file in the Resources phase.
	assert.Contains(t, with, "B5E1F0E00000000000000000 /* InfoPlist.strings */,\n        254BB8411B1FD08900C56DE9 /* Supporting Files */,")
	assert.Contains(t, with, "B5E1F0E20000000000000000 /* InfoPlist.strings in Resources */,\n      );")
	// Each language is a known region, en once.
	assert.Contains(t, with, "knownRegions = (\n        en,\n        Base,\n        \"de\",\n        \"zh-Hans\",\n      );")
	plutilLint(t, []byte(with))
}

// The files land where the project's variant group finds them.
func TestWriteIOSLocalizations(t *testing.T) {
	dir := t.TempDir()
	locs, err := writeIOSLocalizations(dir, localizedTestInfoPlist(t), map[string]map[string]string{
		"de": {"NSCameraUsageDescription": "Dokumente scannen."},
	})
	require.NoError(t, err)
	require.Len(t, locs, 1)
	got, err := os.ReadFile(filepath.Join(dir, "de.lproj", "InfoPlist.strings"))
	require.NoError(t, err)
	assert.Contains(t, string(got), `"NSCameraUsageDescription" = "Dokumente scannen.";`)

	_, err = writeIOSLocalizations(t.TempDir(), localizedTestInfoPlist(t), map[string]map[string]string{
		"de": {"NSMicrophoneUsageDescription": "Mikrofon."},
	})
	assert.Error(t, err, "a refused manifest writes nothing and stops the build")
}

// Xcode builds the generated project with the languages, and the app carries
// each one's InfoPlist.strings at its root, where iOS reads it (bellui#2048).
// The app's binary is a stand-in and nothing is signed: what is checked is
// the project and the bundle Xcode makes from it. CI runs it on macOS.
func TestIOSProjectBuildsLocalizations(t *testing.T) {
	if runtime.GOOS != "darwin" || !xcodeAvailable() {
		t.Skip("needs Xcode")
	}
	prevTmp := tmpdir
	tmpdir = t.TempDir()
	t.Cleanup(func() { tmpdir = prevTmp })

	info := localizedTestInfoPlist(t)
	privacy, err := iosPrivacyInfo(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, writeProjectFiles([]projectFile{
		{tmpdir + "/main/Info.plist", info},
		{tmpdir + "/main/" + iosPrivacyManifest, privacy},
		{tmpdir + "/main/main", []byte("stand-in for the app's binary")},
		{tmpdir + "/main/assets/README", []byte("assets")},
	}))
	require.NoError(t, writeIOSAppIcon("", tmpdir+"/main/Images.xcassets/AppIcon.appiconset"))
	locs, err := writeIOSLocalizations(tmpdir+"/main", info, map[string]map[string]string{
		"de":      {"NSCameraUsageDescription": `Das "freie" Angebot, L'offre.`},
		"zh-Hans": {"NSUserTrackingUsageDescription": "用于个性化广告。"},
	})
	require.NoError(t, err)
	data := iosProjectData("com.example.localized", "", "", "TEAM", true)
	data.Localizations = locs
	require.NoError(t, writeIOSProject(data, nil))

	out, err := exec.Command("xcrun", "xcodebuild", "-configuration", "Release",
		"-project", tmpdir+"/main.xcodeproj", "CODE_SIGNING_ALLOWED=NO").CombinedOutput()
	require.NoError(t, err, "%s", lastLines(string(out), 30))

	app := filepath.Join(tmpdir, "build", "Release-iphoneos", "main.app")
	for lang, want := range map[string][2]string{
		"de":      {"NSCameraUsageDescription", `Das "freie" Angebot, L'offre.`},
		"zh-Hans": {"NSUserTrackingUsageDescription", "用于个性化广告。"},
	} {
		p := filepath.Join(app, lang+".lproj", "InfoPlist.strings")
		got, err := exec.Command("plutil", "-extract", want[0], "raw", "-o", "-", p).CombinedOutput()
		require.NoError(t, err, "%s: %s", p, got)
		assert.Equal(t, want[1], strings.TrimSuffix(string(got), "\n"), lang)
	}
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
