package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// xModules are the modules under x/ that the gallery uses.
var xModules = []string{"charts", "dag", "editor", "mmedia", "tables"}

var majorSuffix = regexp.MustCompile(`/(v[0-9]+)$`)

// modulePath is the path the go.mod in dir declares.
func modulePath(dir string) (string, error) {
	path, _, err := readGoMod(dir)
	return path, err
}

// readGoMod returns the module path of the go.mod in dir and the paths it
// requires.
func readGoMod(dir string) (path string, require []string, err error) {
	file := filepath.Join(dir, "go.mod")
	b, err := os.ReadFile(file)
	if err != nil {
		return "", nil, err
	}
	block := false
	for line := range strings.Lines(string(b)) {
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
		case f[0] == ")":
			block = false
		case len(f) > 1 && f[0] == "module":
			path = f[1]
		case len(f) > 1 && f[0] == "require" && f[1] == "(":
			block = true
		case len(f) > 1 && f[0] == "require":
			require = append(require, f[1])
		case block:
			require = append(require, f[0])
		}
	}
	if path == "" {
		return "", nil, fmt.Errorf("%s declares no module", file)
	}
	return path, require, nil
}

// releaseTags is the git pattern for the tags of the major version of the
// module at path. A release is compared with the last one of its own major
// version: the one before cannot build this checkout's companion app, whose
// imports carry the major version.
func releaseTags(path string) string {
	if m := majorSuffix.FindStringSubmatch(path); m != nil {
		return m[1] + ".*"
	}
	return "v1.*"
}
