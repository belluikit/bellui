package editor

import (
	"encoding/json"
	"errors"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every public widget, gutter and decorator of this module is read and changed through methods
// (#2126, #2255): a field anyone can write changes without the editor knowing. The
// test finds them itself, so a new one is checked too.
func TestAccessors_NoExportedFields(t *testing.T) {
	seen := exportedFields(t, "github.com/belluikit/bellui/x/editor/v2")
	assert.Contains(t, seen, "v2.Editor", "the search found no widgets")
	assert.Contains(t, seen, "v2.BreakpointGutter")
	assert.Contains(t, seen, "v2.CurrentLineDecorator")
	assert.Contains(t, seen, "v2.StaticSpanDecorator")
	for name, fields := range seen {
		assert.Empty(t, fields, "%s has fields; make them methods", name)
	}
}

// exportedFields lists the public canvas objects, gutters and decorators of a module, by the name an app
// uses for them, each with its exported fields. Those of an embedded struct count,
// and an alias is followed to its type.
func exportedFields(t *testing.T, module string) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Export,Name", module+"/...")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		t.Skip("needs the go command")
	}
	require.NoError(t, err, stderr.String())

	files := map[string]string{}
	var public []string
	for dec := json.NewDecoder(strings.NewReader(string(out))); ; {
		var p struct{ ImportPath, Export, Name string }
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else {
			require.NoError(t, err)
		}
		files[p.ImportPath] = p.Export
		inside := p.ImportPath == module || strings.HasPrefix(p.ImportPath, module+"/")
		if inside && p.Name != "main" && !strings.Contains(p.ImportPath+"/", "/internal/") {
			public = append(public, p.ImportPath)
		}
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(p string) (io.ReadCloser, error) {
		return os.Open(files[p])
	})
	core, err := imp.Import("github.com/belluikit/bellui/v2/core")
	require.NoError(t, err)
	object := core.Scope().Lookup("CanvasObject").Type().Underlying().(*types.Interface)

	pkg, err := imp.Import(module)
	require.NoError(t, err)
	drawn := []*types.Interface{object}
	for _, name := range []string{"GutterProvider", "RowDecorator", "SpanDecorator"} {
		drawn = append(drawn, pkg.Scope().Lookup(name).Type().Underlying().(*types.Interface))
	}

	found := map[string][]string{}
	for _, p := range public {
		pkg, err := imp.Import(p)
		require.NoError(t, err)
		for _, name := range pkg.Scope().Names() {
			tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
			if !ok || !tn.Exported() {
				continue
			}
			typ := types.Unalias(tn.Type())
			st, ok := typ.Underlying().(*types.Struct)
			if !ok || !slices.ContainsFunc(drawn, func(i *types.Interface) bool { return types.Implements(types.NewPointer(typ), i) }) {
				continue
			}
			found[path.Base(p)+"."+name] = fieldsOf(st)
		}
	}
	return found
}

func fieldsOf(st *types.Struct) (names []string) {
	for f := range st.Fields() {
		if f.Embedded() {
			typ := types.Unalias(f.Type())
			if p, ok := typ.(*types.Pointer); ok {
				typ = p.Elem()
			}
			if inner, ok := typ.Underlying().(*types.Struct); ok {
				names = append(names, fieldsOf(inner)...)
			}
		} else if f.Exported() {
			names = append(names, f.Name())
		}
	}
	return names
}
