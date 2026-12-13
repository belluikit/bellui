package mobile

import (
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A release iOS build carries no symbol table of its own (#1958), and the
// stripped binary still runs and names its functions in a panic.
func TestStripIOSBinaries(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs Xcode's strip")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	require.NoError(t, os.WriteFile(src, []byte(`package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
@interface `+iosSceneDelegateClass+` : NSObject
@end
@implementation `+iosSceneDelegateClass+`
@end
static int linked(void) { return NSClassFromString(@"`+iosSceneDelegateClass+`") != nil; }
*/
import "C"

//go:noinline
func fails() { panic("on purpose") }

func main() {
	if C.linked() == 0 {
		return // the class is gone: no panic, so the test fails
	}
	fails()
}
`), 0o644))
	bin := filepath.Join(dir, "app")
	build := exec.Command("go", "build", "-ldflags=-w", "-o", bin, src)
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	// the symbols the binary defines
	defined := func() (names []string) {
		f, err := macho.Open(bin)
		require.NoError(t, err)
		defer f.Close()
		if f.Symtab == nil {
			return nil
		}
		for _, s := range f.Symtab.Syms {
			if s.Sect != 0 {
				names = append(names, s.Name)
			}
		}
		return names
	}
	before := defined()
	require.True(t, slices.Contains(before, "main.fails"), "the input must have a symbol table to remove")
	linked, err := objcClassLinked(bin, iosSceneDelegateClass)
	require.NoError(t, err)
	require.True(t, linked)

	require.NoError(t, stripIOSBinaries([]string{bin}))

	// The linker marks a few C symbols as ones dyld may look up, and strip
	// keeps those.
	after := defined()
	assert.Less(t, len(after), 10)
	assert.False(t, slices.ContainsFunc(after, func(n string) bool { return strings.Contains(n, ".") }),
		"no Go symbol stays")
	// why goIOSBuild strips only after dropUnlinkedSceneManifest
	linked, err = objcClassLinked(bin, iosSceneDelegateClass)
	require.NoError(t, err)
	assert.False(t, linked, "the packager can't see the class once stripped")

	// xcodebuild signs the app after the strip; here the test does.
	out, err = exec.Command("codesign", "--force", "--sign", "-", bin).CombinedOutput()
	require.NoError(t, err, string(out))
	out, err = exec.Command(bin).CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(out), "panic: on purpose")
	assert.Contains(t, string(out), "main.fails", "the stack names its functions")
	t.Logf("%d symbols before the strip, %d after", len(before), len(after))
}
