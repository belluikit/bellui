package commands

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

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

// needsInstallD skips a test that runs the generated Makefile where install
// has no -D, which its install steps use: BSD install, as on macOS. GNU's
// and uutils' have it, so the probe tries the flag rather than read a name.
func needsInstallD(t *testing.T) {
	t.Helper()
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
	default:
		// The Makefile ships in Linux and BSD packages only. Windows runners
		// have make and a GNU install, but not the paths it is written for.
		t.Skip("the generated Makefile is for Linux and BSD")
	}
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("needs make")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(src, nil, 0o644))
	if err := exec.Command("install", "-Dm00644", src, filepath.Join(dir, "a", "b", "f")).Run(); err != nil {
		t.Skip("needs an install with -D")
	}
}

// stageCEFApp writes what `bellui package` puts in a CEF-bundling app's
// archive, in dir: the Makefile, the binary, its CEF payload under bin/cef,
// the desktop entry and the icon.
func stageCEFApp(t *testing.T, dir, appID, exe string) {
	t.Helper()
	files := map[string]string{
		"usr/bin/" + exe:                               "#!/bin/sh\n",
		"usr/bin/cef/libcef.so":                        appID,
		"usr/bin/cef/chrome-sandbox":                   appID,
		"usr/share/applications/" + appID + ".desktop": "[Desktop Entry]\nExec=" + exe + "\n",
		"usr/share/pixmaps/" + exe + ".png":            "png",
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o755))
	}
	var mk bytes.Buffer
	require.NoError(t, templates.MakefileUNIX.Execute(&mk, unixData{
		Name: exe, AppID: appID, Exec: exe, Icon: exe + ".png", BundleCEF: true,
	}))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Makefile"), mk.Bytes(), 0o644))
}

func runMake(t *testing.T, dir string, env []string, target string) {
	t.Helper()
	cmd := exec.Command("make", target)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "make %s: %s", target, out)
}

// assertInstalled checks that bin/<exe> under root links to the binary in
// lib/<appID>, with that app's own CEF payload beside it.
func assertInstalled(t *testing.T, root, appID, exe string) {
	t.Helper()
	link := filepath.Join(root, "bin", exe)
	target, err := os.Readlink(link)
	require.NoError(t, err, "bin/%s is not a link", exe)
	assert.Equal(t, "../lib/"+appID+"/"+exe, target)
	real, err := filepath.EvalSymlinks(link)
	require.NoError(t, err, "bin/%s points at no file", exe)
	payload, err := os.ReadFile(filepath.Join(filepath.Dir(real), "cef", "libcef.so"))
	require.NoError(t, err, "no CEF payload beside %s's binary", appID)
	assert.Equal(t, appID, string(payload), "%s found another app's CEF payload", appID)
}

// Two CEF-bundling apps installed into one prefix each keep their own
// payload, and uninstalling one leaves the other's in place (#432). Before,
// both installed to bin/cef, and either uninstall removed it.
func TestMakefileTwoCEFAppsInstallAndUninstall(t *testing.T) {
	needsInstallD(t)
	for _, mode := range []struct {
		name, install, uninstall string
		root                     func(destdir, home string) string
	}{
		{"system", "install", "uninstall", func(destdir, _ string) string { return filepath.Join(destdir, "usr") }},
		{"user", "user-install", "user-uninstall", func(destdir, home string) string {
			return filepath.Join(destdir, home, ".local")
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			destdir, home := t.TempDir(), "/home/someone"
			env := []string{"DESTDIR=" + destdir, "PREFIX=/usr", "HOME=" + home}
			a, b := t.TempDir(), t.TempDir()
			stageCEFApp(t, a, "com.example.a", "a")
			stageCEFApp(t, b, "com.example.b", "b")
			root := mode.root(destdir, home)
			// An install made by an earlier package left a's binary itself in
			// bin; the link replaces it.
			require.NoError(t, os.MkdirAll(filepath.Join(root, "bin"), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(root, "bin", "a"), []byte("old"), 0o755))

			runMake(t, a, env, mode.install)
			runMake(t, b, env, mode.install)
			assertInstalled(t, root, "com.example.a", "a")
			assertInstalled(t, root, "com.example.b", "b")
			assert.NoDirExists(t, filepath.Join(root, "bin", "cef"), "a payload still went to the shared bin/cef")

			runMake(t, a, env, mode.uninstall)
			assertInstalled(t, root, "com.example.b", "b")
			assert.NoFileExists(t, filepath.Join(root, "bin", "a"))
			assert.NoDirExists(t, filepath.Join(root, "lib", "com.example.a"))
		})
	}
}

// A CEF-bundling app is run through its bin link, from lib/<AppID>. It finds
// its bundled libraries there through the $ORIGIN entry unixLibsRpath adds,
// and os.Executable, where gocef looks for the payload, names the real path
// past the link (#432). The control shows the $ORIGIN entry is what does it:
// the archive's rpath alone finds nothing from lib/<AppID>.
func TestCEFAppRunsThroughItsLink(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("links and runs an ELF program")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("needs a C compiler")
	}
	set := fakeModuleSet(t)
	require.NoError(t, os.MkdirAll(set, 0o755))
	src := filepath.Join(t.TempDir(), "probe.c")
	require.NoError(t, os.WriteFile(src, []byte("int probe(void) { return 42; }\n"), 0o644))
	out, err := exec.Command("cc", "-shared", "-fPIC", "-o", filepath.Join(set, "libprobe-goffmpeg.so"), src).CombinedOutput()
	require.NoError(t, err, string(out))
	lib, err := os.ReadFile(filepath.Join(set, "libprobe-goffmpeg.so"))
	require.NoError(t, err)

	build := func(t *testing.T) string {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/p\n\ngo 1.25\n"), 0o644))
		main := "package main\n\n// int probe(void);\nimport \"C\"\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\n" +
			"func main() {\n\texe, _ := os.Executable()\n\tfmt.Println(int(C.probe()), exe)\n}\n"
		require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0o644))
		exe := filepath.Join(dir, "p")
		cmd := exec.Command("go", "build", "-o", exe, ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "GOWORK=off", "GOFLAGS=",
			"CGO_LDFLAGS=-L"+set+" -lprobe-goffmpeg -Wl,-rpath,"+set)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return exe
	}
	// install lays exe out as `make install` does for a CEF app, and runs it
	// through the link.
	install := func(t *testing.T, exe string) (string, error) {
		root := t.TempDir()
		libDir := filepath.Join(root, "lib", "com.example.app")
		require.NoError(t, os.MkdirAll(libDir, 0o755))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "bin"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(libDir, "libprobe-goffmpeg.so"), lib, 0o755))
		require.NoError(t, os.Rename(exe, filepath.Join(libDir, "p")))
		require.NoError(t, os.Symlink("../lib/com.example.app/p", filepath.Join(root, "bin", "p")))
		out, err := exec.Command(filepath.Join(root, "bin", "p")).CombinedOutput()
		return strings.TrimSpace(string(out)) + "\n" + filepath.Join(libDir, "p"), err
	}
	// hide moves the library away from the path the build linked, so the
	// program can only find it where it was bundled.
	hide := func(t *testing.T) {
		require.NoError(t, os.Rename(set, set+".moved"))
		t.Cleanup(func() { _ = os.Rename(set+".moved", set) })
	}

	t.Run("with $ORIGIN", func(t *testing.T) {
		exe := build(t)
		require.NoError(t, relinkELF(exe, []string{set}, unixLibsRpath("com.example.app", true)))
		hide(t)
		got, err := install(t, exe)
		require.NoError(t, err, got)
		lines := strings.Split(got, "\n")
		require.Len(t, lines, 2, got)
		assert.Equal(t, "42 "+lines[1], lines[0], "the bundled library loaded, and os.Executable names the real path")
	})
	t.Run("control: the archive's rpath alone", func(t *testing.T) {
		exe := build(t)
		require.NoError(t, relinkELF(exe, []string{set}, unixLibsRpath("com.example.app", false)))
		hide(t)
		got, err := install(t, exe)
		require.Error(t, err, "found the library without $ORIGIN: %s", got)
		assert.Contains(t, got, "libprobe-goffmpeg.so")
	})
}

func TestUnixLibsRpath(t *testing.T) {
	assert.Equal(t, "$ORIGIN/../lib/com.example.app", unixLibsRpath("com.example.app", false))
	assert.Equal(t, "$ORIGIN/../lib/com.example.app:$ORIGIN", unixLibsRpath("com.example.app", true))
}
