package commands

import (
	"bytes"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
)

// requireAndroidNDKEnv, set to 1 where CI promises an Android SDK and NDK,
// turns the skip of a test that needs them into a failure, so the leg that
// is meant to run it cannot pass by skipping.
const requireAndroidNDKEnv = "BELLUI_REQUIRE_ANDROID_NDK"

// androidNDKOrSkip skips t unless an Android build can run here: ANDROID_HOME
// and an NDK where bellui looks for one ($ANDROID_NDK_HOME, or
// $ANDROID_HOME/ndk-bundle). Under BELLUI_REQUIRE_ANDROID_NDK=1 it fails
// instead.
func androidNDKOrSkip(t *testing.T) {
	t.Helper()
	missing := func(msg string) {
		t.Helper()
		if os.Getenv(requireAndroidNDKEnv) == "1" {
			t.Fatalf("%s=1 but %s", requireAndroidNDKEnv, msg)
		}
		t.Skipf("%s (set %s=1 to make this a failure)", msg, requireAndroidNDKEnv)
	}
	home := os.Getenv("ANDROID_HOME")
	if home == "" {
		missing("ANDROID_HOME is not set")
	}
	for _, ndk := range []string{os.Getenv("ANDROID_NDK_HOME"), filepath.Join(home, "ndk-bundle")} {
		if ndk == "" {
			continue
		}
		if _, err := os.Stat(ndk); err == nil {
			return
		}
	}
	missing("no Android NDK in $ANDROID_NDK_HOME or $ANDROID_HOME/ndk-bundle")
}

// ownAndroidManifest is an app's own AndroidManifest.xml: it names the
// library and the activity, and carries no icon credit.
const ownAndroidManifest = `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="com.example.credit"
	android:versionCode="1" android:versionName="1.0.0">
	<application android:label="Credit" android:debuggable="true">
		<activity android:name="org.golang.app.GoNativeActivity" android:label="Credit"
			android:exported="true" android:theme="@android:style/Theme">
			<meta-data android:name="android.app.lib_name" android:value="credit" />
			<intent-filter>
				<action android:name="android.intent.action.MAIN" />
				<category android:name="android.intent.category.LAUNCHER" />
			</intent-filter>
		</activity>
	</application>
</manifest>
`

// anyVersion is a version a go.mod may require the module path at, for a
// requirement that a replace answers: its major must match the path's.
func anyVersion(t *testing.T, path string) string {
	t.Helper()
	_, major, ok := module.SplitPathVersion(path)
	require.True(t, ok, path)
	if major == "" {
		return "v0.0.0"
	}
	return strings.TrimPrefix(major, "/") + ".0.0"
}

// ownManifestApp writes an app with its own AndroidManifest.xml (manifest;
// none when it is "") that builds against the toolkit in this checkout, and
// makes it the working directory with the environment an Android build needs.
// It returns the app's directory.
func ownManifestApp(t *testing.T, manifest string) string {
	t.Helper()
	// The app builds against the toolkit in this checkout, as the CLI does.
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	require.NoError(t, err)
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	path := modfile.ModulePath(goMod)
	require.True(t, toolkit.Is(path), "%s is not the toolkit checkout", path)
	goSum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)

	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	}
	write("main.go", `package main

import (
	"`+path+`/app"
	"`+path+`/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Credit")
	w.SetContent(widget.NewLabel("Credit"))
	w.Show()
	a.Run()
}
`)
	write("go.mod", "module example.com/credit\n\ngo 1.25.0\n\nrequire "+path+" "+anyVersion(t, path)+"\n\n"+
		"replace "+path+" => \""+filepath.ToSlash(root)+"\"\n")
	write("go.sum", string(goSum))
	if manifest != "" {
		write("AndroidManifest.xml", manifest)
	}

	// The app's go.mod lists only the toolkit, so the build fills in the
	// rest from the toolkit's go.sum. Host cgo flags (a Homebrew -L, a macOS
	// linker option) would reach the NDK's clang and break the link.
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("CGO_CFLAGS", "")
	t.Setenv("CGO_LDFLAGS", "")
	t.Chdir(dir)

	return dir
}

// `bellui package -os android` of an app with its own AndroidManifest.xml and
// no Icon.png says the default icon's credit is not in the package: the
// credit goes into the manifest bellui generates, and this app's manifest is
// used as it is, apart from its version (#362, #714, #1114). TestOwnAndroidManifestWarnsTheCreditIsMissing
// covers the helper's cases; this covers that packageAndroid calls it, which
// takes a real Android build.
func TestPackageAndroidOwnManifestWarnsTheCreditIsMissing(t *testing.T) {
	androidNDKOrSkip(t)

	dir := ownManifestApp(t, ownAndroidManifest)

	var out bytes.Buffer
	log.SetOutput(io.MultiWriter(&out, os.Stderr))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	app := &cli.App{Name: "bellui", Commands: []*cli.Command{Package()}}
	require.NoError(t, app.Run([]string{
		"bellui", "package", "-os", "android/arm64", "--app-id", "com.example.credit", "--name", "Credit",
	}))
	assert.FileExists(t, filepath.Join(dir, "Credit.apk"))
	assert.NoFileExists(t, filepath.Join(dir, "Icon.png"))
	assert.Contains(t, out.String(), "The app's own AndroidManifest.xml is used, so the default icon's credit is not added to it.")
	assert.Contains(t, out.String(), templates.GopherCredit)
}
