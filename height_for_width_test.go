package bellui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A type with a MinSize of its own and an embedded HeightForWidth answers with
// the height of the embedded object, which does not know of that MinSize. The
// compiler accepts it, so look for it here, in all code whatever its build tags.
func TestHeightForWidth_DeclaredWithMinSize(t *testing.T) {
	type key struct{ dir, typ string }
	minSize, height := map[key]string{}, map[key]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// cmd and x are modules of their own
			if path != "." && (strings.HasPrefix(d.Name(), ".") || path == "cmd" || path == "x" || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			typ := fn.Recv.List[0].Type
			if star, ok := typ.(*ast.StarExpr); ok {
				typ = star.X
			}
			if generic, ok := typ.(*ast.IndexExpr); ok {
				typ = generic.X
			}
			name, ok := typ.(*ast.Ident)
			// A renderer answers only when it lays out others: core.WidthRenderer.
			if !ok || strings.HasSuffix(name.Name, "Renderer") {
				continue
			}
			k := key{filepath.ToSlash(filepath.Dir(path)), name.Name}
			switch {
			case fn.Name.Name == "MinSize" && fn.Type.Results.NumFields() == 1:
				minSize[k] = fset.Position(fn.Pos()).String()
			case fn.Name.Name == "HeightForWidth":
				height[k] = true
			}
		}
		return nil
	})
	require.NoError(t, err)
	// These stand for an app's widgets of a fixed size, which write nothing.
	for _, typ := range []string{"plainDisableable", "ownMin", "bigLabel"} {
		delete(minSize, key{"widget", typ})
	}
	for _, k := range []key{ // no canvas objects
		{"dialog", "dialog"},
		{"dialog", "FileDialog"},
		{"internal/driver/glfw", "glCanvas"},
		{"internal/driver/mobile", "canvas"},
	} {
		require.Contains(t, minSize, k)
		delete(minSize, k)
	}
	require.Greater(t, len(minSize), 100, "the types with a MinSize were not found")
	for k, pos := range minSize {
		assert.True(t, height[k], "%s: %s has a MinSize and no HeightForWidth", pos, k.typ)
	}
}
