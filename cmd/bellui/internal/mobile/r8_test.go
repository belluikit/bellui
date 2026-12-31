package mobile

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The activity reaches Google sign-in's classes by reflection, which R8 can't
// see: without a rule it renames or drops them, and sign-in fails in a release
// build (bellui#2099, measured on DaySong's libraries). So each class the
// activity's Java loads by name has a rule keeping it whole, and each class
// name it compares an object's with keeps its name.
func TestEveryClassTheActivityLoadsByNameIsKept(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "driver", "mobile", "app", "GoNativeActivity.java"))
	require.NoError(t, err)
	// A Windows checkout may write the rules with CRLF line ends, where $
	// would not match before the \r (bellui#2100's first Windows run).
	rules := strings.ReplaceAll(r8Rules, "\r\n", "\n")

	loaded := regexp.MustCompile(`Class\.forName\(\s*"([\w.$]+)"`).FindAllSubmatch(src, -1)
	require.GreaterOrEqual(t, len(loaded), 7, "found %d Class.forName calls in GoNativeActivity.java; the pattern no longer reads it", len(loaded))
	for _, m := range loaded {
		name := string(m[1])
		rule := regexp.MustCompile(`(?m)^-keep (class|interface) ` + regexp.QuoteMeta(name) + ` \{ \*; \}$`)
		assert.Regexp(t, rule, rules, "GoNativeActivity.java loads %s by name: r8-rules.pro needs -keep class %s { *; }", name, name)
	}

	compared := regexp.MustCompile(`\.equals\("((?:androidx|com\.google)\.[\w.$]+)"\)`).FindAllSubmatch(src, -1)
	require.NotEmpty(t, compared, "found no class name compared in GoNativeActivity.java; the pattern no longer reads it")
	for _, m := range compared {
		name := string(m[1])
		rule := regexp.MustCompile(`(?m)^-keep(names)? class ` + regexp.QuoteMeta(name) + `( |$)`)
		assert.Regexp(t, rule, rules, "GoNativeActivity.java compares a class name with %s: r8-rules.pro needs -keepnames class %s", name, name)
	}
}

// A release build shrinks with R8 and the others dex with d8 (bellui#2099).
// The release one takes the libraries' rules: each AAR's proguard.txt and
// aapt2's.
func TestOnlyAReleaseBuildShrinks(t *testing.T) {
	prevTmp, prevN := tmpdir, buildN
	tmpdir, buildN = t.TempDir(), false
	t.Cleanup(func() { tmpdir, buildN = prevTmp, prevN })

	aapt2Rules := filepath.Join(t.TempDir(), aapt2RulesFile)
	require.NoError(t, os.WriteFile(aapt2Rules, []byte("-keep class a.B"), 0o644))
	libs := &preparedLibs{
		libs: &androidLibs{aars: []*aarLib{
			{name: "with.aar", rules: "/x/with/proguard.txt"},
			{name: "without.aar"},
		}},
		linked: &linkedResources{rules: aapt2Rules},
	}

	assert.Nil(t, javaShrink(false, libs), "a debug build dexes with d8")
	shrink := javaShrink(true, libs)
	require.NotNil(t, shrink, "a release build shrinks with R8")
	assert.Equal(t, []string{"/x/with/proguard.txt", aapt2Rules}, shrink.rules)
	assert.Equal(t, filepath.Join(tmpdir, "mapping.txt"), shrink.mapping)

	buildN = true
	assert.Nil(t, javaShrink(true, libs), "-n runs nothing")
	assert.Equal(t, "out/Daysong.mapping.txt", filepath.ToSlash(mappingPath("out/Daysong.aab")))
}

// TestReleaseBuildShrinksWithR8 runs a release build's Java step with the real
// R8, and reads the dex it writes: what Go calls by name and what a rule
// keeps is there with its name, what nothing uses is gone, and R8 wrote its
// mapping (bellui#2099).
func TestReleaseBuildShrinksWithR8(t *testing.T) {
	androidJar, buildTools := sdkTools(t)
	if _, err := r8Jar(); err != nil {
		t.Skip(err)
	}
	if _, err := exec.LookPath("java"); err != nil {
		t.Skip("java not on PATH")
	}
	prevTmp := tmpdir
	tmpdir = spacedDir(t)
	t.Cleanup(func() { tmpdir = prevTmp })

	app := spacedDir(t)
	libDir := filepath.Join(app, "android", "libs")
	writeZip(t, filepath.Join(libDir, "plain.jar"), javacJar(t, androidJar, nil, map[string]string{
		"com/example/plain/Used.java":      `package com.example.plain; public class Used { public static String hi() { return "plain" + System.nanoTime(); } }`,
		"com/example/plain/Unused.java":    `package com.example.plain; public class Unused { public static String no() { return "unused"; } }`,
		"com/example/plain/Reflected.java": `package com.example.plain; public class Reflected { public static String byName() { return "reflected"; } }`,
	}, ""))

	aarClasses := javacJar(t, androidJar, nil, map[string]string{
		"com/example/aar/Kept.java":         `package com.example.aar; public class Kept { public void viaRule() {} }`,
		"com/example/aar/Provider.java":     `package com.example.aar; public class Provider extends android.content.ContentProvider { public boolean onCreate() { return true; } public android.database.Cursor query(android.net.Uri u, String[] p, String s, String[] a, String o) { return null; } public String getType(android.net.Uri u) { return null; } public android.net.Uri insert(android.net.Uri u, android.content.ContentValues v) { return null; } public int delete(android.net.Uri u, String s, String[] a) { return 0; } public int update(android.net.Uri u, android.content.ContentValues v, String s, String[] a) { return 0; } }`,
		"com/example/aar/Unreferenced.java": `package com.example.aar; public class Unreferenced { public void nobody() {} }`,
	}, "")
	var classesJar bytes.Buffer
	zw := zip.NewWriter(&classesJar)
	for name, data := range aarClasses {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, _ = w.Write(data)
	}
	require.NoError(t, zw.Close())
	writeZip(t, filepath.Join(libDir, "greeter.aar"), map[string][]byte{
		"AndroidManifest.xml":   []byte(testAARManifest), // declares com.example.aar.Provider
		"classes.jar":           classesJar.Bytes(),
		"proguard.txt":          []byte("-keep class com.example.aar.Kept { *; }\n"),
		"res/values/values.xml": []byte(`<resources><string name="aar_greeting">hello from aar</string></resources>`),
	})

	// The app's Java: a method nothing in Java calls, as Go calls a bridge's,
	// and a rule of the app's own for a class it would load by name.
	require.NoError(t, os.WriteFile(filepath.Join(app, "android", "Bridge.java"), []byte(
		`package com.example.app; public class Bridge { public static String calledFromGo() { return com.example.plain.Used.hi(); } }`,
	), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "android", appRulesFile), []byte(
		"-keep class com.example.plain.Reflected { *; }\n",
	), 0o644))

	libs, err := prepareAndroidLibs(app, []byte(testAppManifest), nil, []string{"arm64"}, "app", "", "", "", "", 35, 7, "1.2")
	require.NoError(t, err)
	require.NotNil(t, libs.linked)
	shrink := &r8Inputs{rules: libs.r8Rules(), mapping: filepath.Join(tmpdir, "mapping.txt")}
	require.Len(t, shrink.rules, 2, "the AAR's proguard.txt and aapt2's rules")
	aapt2, err := os.ReadFile(libs.linked.rules)
	require.NoError(t, err)
	assert.Contains(t, string(aapt2), "com.example.aar.Provider", "aapt2 keeps the provider the merged manifest names")

	dex, err := mergeAppJavaDex(app, libs.libs.jars, libs.rJava(), shrink)
	require.NoError(t, err)
	require.NotEmpty(t, dex)

	var dump strings.Builder
	for _, d := range dex {
		out, err := exec.Command(filepath.Join(buildTools, util.BuildToolFile("dexdump")), d).CombinedOutput()
		require.NoError(t, err, string(out))
		dump.Write(out)
	}
	classes := regexp.MustCompile(`Class descriptor\s*: '([^']+)'`).FindAllStringSubmatch(dump.String(), -1)
	have := map[string]bool{}
	for _, c := range classes {
		have[c[1]] = true
	}
	t.Logf("R8 wrote %d classes in %d dex files", len(have), len(dex))
	require.NotEmpty(t, have, "dexdump listed no classes: the pattern no longer reads it")

	for _, class := range []string{
		"Lorg/golang/app/GoNativeActivity;", // bellui's rules
		"Lcom/example/app/Bridge;",          // the app's own Java
		"Lcom/example/aar/Kept;",            // the AAR's proguard.txt
		"Lcom/example/aar/Provider;",        // aapt2's rules, from the manifest
		"Lcom/example/plain/Reflected;",     // the app's proguard-rules.pro
	} {
		assert.True(t, have[class], "%s is in the dex by name", class)
	}
	for _, class := range []string{"Lcom/example/plain/Unused;", "Lcom/example/aar/Unreferenced;"} {
		assert.False(t, have[class], "%s, which nothing uses, is shrunk away", class)
	}
	assert.Contains(t, dump.String(), "'calledFromGo'", "the method only Go calls keeps its name")
	for _, native := range activityNatives[:3] {
		method := strings.TrimPrefix(native, "Java_org_golang_app_GoNativeActivity_")
		assert.Contains(t, dump.String(), "'"+method+"'", "the activity's native %s keeps its name", method)
	}

	mapping, err := os.ReadFile(shrink.mapping)
	require.NoError(t, err)
	assert.Contains(t, string(mapping), "com.example.app.Bridge -> com.example.app.Bridge:")
}

// A store bundle carries R8's mapping where Play reads it, so its crash
// reports show the code's own names (bellui#2099).
func TestBundleCarriesTheMapping(t *testing.T) {
	sdkTools(t)
	if _, err := exec.LookPath("bundletool"); err != nil {
		t.Skip("bundletool not on PATH")
	}
	prevTmp, prevO := tmpdir, buildO
	tmpdir = spacedDir(t)
	t.Cleanup(func() { tmpdir, buildO = prevTmp, prevO })

	app := spacedDir(t)
	libs, err := prepareAndroidLibs(app, []byte(testAppManifest), nil, []string{"arm64"}, "app", "", "", "", "", 35, 7, "1.2")
	require.NoError(t, err)
	goLib := "lib/arm64-v8a/libapp.so"
	require.NoError(t, os.MkdirAll(filepath.Join(tmpdir, "lib", "arm64-v8a"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmpdir, goLib), []byte("go"), 0o644))

	out := spacedDir(t)
	buildO = filepath.Join(out, "app.aab")
	f, err := os.Create(filepath.Join(out, "app.apk"))
	require.NoError(t, err)
	apkw, err := buildAPK(f, nil, []string{goLib}, []string{"arm64"}, nil)
	require.NoError(t, err)
	require.NoError(t, addAssets(apkw, []byte(testAppManifest), app, "", 35, 7, "1.2", "", "", "", libs))
	require.NoError(t, apkw.Close())
	require.NoError(t, f.Close())

	mapping := filepath.Join(spacedDir(t), "mapping.txt")
	const content = "com.example.app.Bridge -> com.example.app.Bridge:\n"
	require.NoError(t, os.WriteFile(mapping, []byte(content), 0o644))
	require.NoError(t, convertAPKToAAB(buildO, mapping))

	zr, err := zip.OpenReader(buildO)
	require.NoError(t, err)
	defer zr.Close()
	var found bool
	for _, e := range zr.File {
		if e.Name == "BUNDLE-METADATA/"+obfuscationMapMetadata {
			found = true
			assert.Equal(t, content, readZipEntry(t, e))
		}
	}
	assert.True(t, found, "the bundle has BUNDLE-METADATA/%s", obfuscationMapMetadata)
}
