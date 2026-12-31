package mobile

import (
	"debug/buildinfo"
	"debug/elf"
	"fmt"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
)

// checkActivityNatives refuses an app library that lacks a JNI function this
// command's activity calls (activityNatives). The command writes the
// activity's Java; the app's go.mod picks the library that answers it. A
// library from an older bellui lacks the functions added since, and the
// activity would fail on the first call: on Android 14 onTrimMemory runs each
// time the app leaves the screen (#1992).
func checkActivityNatives(lib string) error {
	f, err := elf.Open(lib)
	if err != nil {
		return err
	}
	defer f.Close()
	syms, err := f.DynamicSymbols()
	if err != nil {
		return fmt.Errorf("%s: reading its exported functions: %w", filepath.Base(lib), err)
	}
	have := make(map[string]bool, len(syms))
	for _, s := range syms {
		if s.Section != elf.SHN_UNDEF {
			have[s.Name] = true
		}
	}
	missing := missingNatives(have, activityNatives)
	if len(missing) == 0 {
		return nil
	}
	path, version := library(lib)
	return fmt.Errorf("%s, built with %s, lacks %s, which this bellui command's Android activity calls: "+
		"move the app to %s, or package it with the bellui command of its library's release (#1992)",
		filepath.Base(lib), version, strings.Join(missing, ", "), libraryToMoveTo(path))
}

// libraryToMoveTo names a bellui with the functions this command needs, for
// an app now built with the one at path. The command's version says nothing
// about a library of another major version.
func libraryToMoveTo(path string) string {
	if path != "" && path != toolkit.Default {
		return "a newer " + path
	}
	return toolkit.Default + " " + commandVersion()
}

// missingNatives returns the method name of each function in want that have
// lacks.
func missingNatives(have map[string]bool, want []string) []string {
	var missing []string
	for _, w := range want {
		if !have[w] {
			missing = append(missing, strings.TrimPrefix(w, "Java_org_golang_app_GoNativeActivity_"))
		}
	}
	return missing
}

// library returns the module path of the bellui library lib was built with,
// and a name for its version, from the module record Go keeps in it.
func library(lib string) (path, version string) {
	info, err := buildinfo.ReadFile(lib)
	if err != nil {
		return "", "an unknown bellui library"
	}
	for _, d := range info.Deps {
		if !toolkit.Is(d.Path) {
			continue
		}
		if d.Replace != nil {
			return d.Path, "bellui " + d.Version + " replaced by " + d.Replace.Path + " " + d.Replace.Version
		}
		return d.Path, "bellui " + d.Version
	}
	return "", "an unknown bellui library"
}

// commandVersion is this command's version, which a library of the same
// release matches.
func commandVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(info.Main.Version, "v") {
		return info.Main.Version + " or later"
	}
	return "from the same commit as this command"
}
