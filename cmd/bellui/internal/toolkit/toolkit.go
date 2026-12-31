// Package toolkit knows the module paths bellui has had. The command builds
// apps of more than one major version, so nothing else in it compares a module
// path with a fixed one or writes one into an app's source (#2151).
package toolkit

import (
	"reflect"
	"regexp"

	"golang.org/x/mod/modfile"

	"github.com/belluikit/bellui/v2"
)

// Paths are the module paths of the bellui versions this command builds apps
// for, newest first.
var Paths = []string{
	"github.com/belluikit/bellui/v2",
	"github.com/belluikit/bellui",
}

// Default is the path for source written where no go.mod says which bellui the
// app uses: the one this command is itself built with. It is read from the
// import, so it follows when the command moves to another major version.
var Default = reflect.TypeFor[bellui.StaticResource]().PkgPath()

// Is reports whether path is one of bellui's module paths.
func Is(path string) bool {
	for _, p := range Paths {
		if p == path {
			return true
		}
	}
	return false
}

// Module is a module a go.mod names.
type Module struct {
	Path     string
	Indirect bool
}

// Used returns the path of the bellui that the module main, with these
// requirements, is written against, or "" when there is none. An app may name
// two: a dependency still on the other major version brings its own, which go
// mod tidy marks as indirect. One the app imports itself wins over that, and
// then the newer one.
func Used(main string, require []Module) string {
	if Is(main) {
		return main
	}
	for _, indirect := range []bool{false, true} {
		for _, p := range Paths {
			for _, r := range require {
				if r.Path == p && r.Indirect == indirect {
					return p
				}
			}
		}
	}
	return ""
}

// UsedBy is Used for the contents of a go.mod, and Default when it names no
// bellui or can't be read.
func UsedBy(goMod []byte) string {
	f, err := modfile.ParseLax("go.mod", goMod, nil)
	if err != nil || f.Module == nil {
		return Default
	}
	var require []Module
	for _, r := range f.Require {
		require = append(require, Module{Path: r.Mod.Path, Indirect: r.Indirect})
	}
	if p := Used(f.Module.Mod.Path, require); p != "" {
		return p
	}
	return Default
}

var packageRE = regexp.MustCompile(`^(?:.*/vendor/)?github\.com/belluikit/bellui(?:/v[0-9]+)?/(internal/.*)$`)

// InternalPackage returns the part of a package path below bellui's root, for
// a package under bellui's internal directory in any major version, and ""
// for any other.
func InternalPackage(path string) string {
	if m := packageRE.FindStringSubmatch(path); m != nil {
		return m[1]
	}
	return ""
}
