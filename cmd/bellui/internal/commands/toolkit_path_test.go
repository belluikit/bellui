package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
)

const (
	v1Path = "github.com/belluikit/bellui"
	v2Path = "github.com/belluikit/bellui/v2"
)

// The metadata file imports the bellui the app is written against: a v2 app
// used to build without its ID, version and icon, with only a logged error to
// say so (#2151).
func TestMetadataInitImportsTheAppsBellui(t *testing.T) {
	for name, tt := range map[string]struct{ json, want string }{
		"v1": {`{"Module":{"Path":"example.com/app"},"Require":[{"Path":"` + v1Path + `","Version":"v1.20.0"}]}`, v1Path},
		"v2": {`{"Module":{"Path":"example.com/app"},"Require":[{"Path":"` + v2Path + `","Version":"v2.0.0"}]}`, v2Path},
		"v2, and a dependency on v1": {`{"Module":{"Path":"example.com/app"},"Require":[` +
			`{"Path":"` + v1Path + `","Version":"v1.20.0","Indirect":true},{"Path":"` + v2Path + `","Version":"v2.0.0"}]}`, v2Path},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			r := &testCommandRuns{t: t, runs: []mockRunner{{
				expectedValue: expectedValue{args: []string{"mod", "edit", "-json"}},
				mockReturn:    mockReturn{ret: []byte(tt.json)},
			}}}
			cleanup, err := injectMetadataIfPossible(r, dir, &appData{}, createMetadataInitFile)
			require.NoError(t, err)
			defer cleanup()

			src, err := os.ReadFile(filepath.Join(dir, "bellui_metadata_init.go"))
			require.NoError(t, err)
			assert.Contains(t, string(src), "\t\""+tt.want+"\"")
			assert.Contains(t, string(src), "\t\""+tt.want+"/app\"")
		})
	}
}

// A bundle imports the bellui of the module it is written into, which need
// not be the working directory's.
func TestBundleImportsTheModulesBellui(t *testing.T) {
	write := func(dir, name, body string) {
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	}
	root := t.TempDir()
	v1App, v2App, noApp := filepath.Join(root, "one"), filepath.Join(root, "two"), filepath.Join(root, "none")
	write(v1App, "go.mod", "module example.com/one\n\nrequire "+v1Path+" v1.20.0\n")
	write(v2App, "go.mod", "module example.com/two\n\nrequire "+v2Path+" v2.0.0\n")
	write(noApp, "file.txt", "x")
	write(filepath.Join(v2App, "assets"), "file.txt", "x")
	t.Chdir(noApp)

	for out, want := range map[string]string{
		filepath.Join(v1App, "bundled.go"):           v1Path,
		filepath.Join(v2App, "bundled.go"):           v2Path,
		filepath.Join(v2App, "assets", "bundled.go"): v2Path,
		"bundled.go": toolkit.Default,
	} {
		app := &cli.App{Name: "bellui", Commands: []*cli.Command{Bundle()}}
		require.NoError(t, app.Run([]string{"bellui", "bundle", "-o", out, "file.txt"}))
		src, err := os.ReadFile(out)
		require.NoError(t, err)
		assert.True(t, bytes.Contains(src, []byte("\t\""+want+"\"\n")), "%s should import %s:\n%s", out, want, src)
	}
}
