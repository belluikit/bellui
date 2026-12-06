package commands

import (
	"debug/pe"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

const requireWindowsPackageEnv = "BELLUI_REQUIRE_WINDOWS_PACKAGE"

// unexpectedDLLs returns the imported DLLs a packaged Windows executable
// can't load on a clean machine: neither in the package (bundled) nor part
// of Windows (isSystem). Names compare case-insensitively, as Windows does.
func unexpectedDLLs(imports []string, bundled map[string]bool, isSystem func(string) bool) []string {
	var out []string
	for _, name := range imports {
		lower := strings.ToLower(name)
		if bundled[lower] || isSystem(lower) {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// isWindowsSystemDLL reports whether Windows itself provides the DLL: an
// API set (api-ms-win-*, ext-ms-*) or a file in System32.
func isWindowsSystemDLL(lower string) bool {
	if strings.HasPrefix(lower, "api-ms-win-") || strings.HasPrefix(lower, "ext-ms-") {
		return true
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(root, "System32", lower))
	return err == nil
}

func TestUnexpectedDLLs(t *testing.T) {
	system := map[string]bool{"kernel32.dll": true, "user32.dll": true}
	got := unexpectedDLLs(
		[]string{"KERNEL32.dll", "libunwind.dll", "avcodec-goffmpeg-63.dll", "USER32.dll", "libwinpthread-1.dll"},
		map[string]bool{"avcodec-goffmpeg-63.dll": true},
		func(n string) bool { return system[n] },
	)
	assert.Equal(t, []string{"libunwind.dll", "libwinpthread-1.dll"}, got)
}

// A packaged Windows app imports only DLLs that Windows has or that the
// package carries next to the executable. An app built with llvm-mingw
// imported the toolchain's libunwind.dll, which neither does, and didn't
// start on a machine without llvm-mingw (#1723). This packages a real app
// with the default (WebGPU) painter using the C compiler on the PATH.
func TestPackageWindowsImportsOnlySystemOrBundledDLLs(t *testing.T) {
	if runtime.GOOS != "windows" {
		if os.Getenv(requireWindowsPackageEnv) == "1" {
			t.Fatalf("%s=1 but this is %s, not Windows", requireWindowsPackageEnv, runtime.GOOS)
		}
		t.Skip("packages a Windows app with the host's C compiler")
	}
	prevUtil := util
	util = defaultUtil{}
	t.Cleanup(func() { util = prevUtil })
	prevExiter := cli.OsExiter
	cli.OsExiter = func(int) {}
	t.Cleanup(func() { cli.OsExiter = prevExiter })

	dir := ownManifestApp(t, "")
	app := &cli.App{Name: "bellui", Commands: []*cli.Command{Package()}}
	require.NoError(t, app.Run([]string{
		"bellui", "package", "-os", "windows", "--app-id", "com.example.imports", "--name", "Imports",
	}))

	exe := filepath.Join(dir, "Imports.exe")
	f, err := pe.Open(exe)
	require.NoError(t, err)
	defer f.Close()
	// debug/pe's ImportedLibraries returns nothing for a PE file; each
	// imported symbol comes as "name:library".
	syms, err := f.ImportedSymbols()
	require.NoError(t, err)
	seen := map[string]bool{}
	var imports []string
	for _, s := range syms {
		_, lib, ok := strings.Cut(s, ":")
		if ok && !seen[strings.ToLower(lib)] {
			seen[strings.ToLower(lib)] = true
			imports = append(imports, lib)
		}
	}
	require.NotEmpty(t, imports, "the executable imports nothing: not a cgo build?")
	t.Logf("imports: %v", imports)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	bundled := map[string]bool{}
	for _, e := range entries {
		if strings.EqualFold(filepath.Ext(e.Name()), ".dll") {
			bundled[strings.ToLower(e.Name())] = true
		}
	}
	assert.Empty(t, unexpectedDLLs(imports, bundled, isWindowsSystemDLL),
		"DLLs the packaged app imports that neither Windows nor the package provides")
}
