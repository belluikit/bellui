//go:build windows

package webview

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// The WebView2 loader is loaded from the executable's directory only. A
// WebView2Loader.dll in the current directory or on PATH, where the ordinary
// search goes when the app ships none, is not loaded (#1830).
func TestLoadAppDLL_IgnoresTheCurrentDirectoryAndPath(t *testing.T) {
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	real, err := os.ReadFile(filepath.Join(sys, "version.dll")) // any loadable DLL
	if err != nil {
		t.Fatal(err)
	}
	planted := t.TempDir()
	if err := os.WriteFile(filepath.Join(planted, "WebView2Loader.dll"), real, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(planted)
	t.Setenv("PATH", planted+string(os.PathListSeparator)+os.Getenv("PATH"))

	exe, _ := os.Executable()
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "WebView2Loader.dll")); err == nil {
		t.Skip("the test binary's directory holds a loader")
	}
	if mod, err := loadAppDLL("WebView2Loader.dll"); err == nil {
		windows.FreeLibrary(mod)
		t.Fatal("loaded the planted WebView2Loader.dll")
	}
}
