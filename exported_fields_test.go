//go:build !js

// It reads the source of all platforms itself, so a browser would find the same, only
// a minute later.

package bellui_test

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const modulePath = "github.com/belluikit/bellui/v2"

// plainData are types with methods such as Refresh or SetStartNumber that keep their
// exported fields: an app fills them in and hands them over.
var plainData = map[string]bool{
	"bellui.MainMenu":    true,
	"bellui.Menu":        true,
	"widget.ListSegment": true, // as all segments of a RichText
}

// notConverted are types that still have fields they shouldn't have.
var notConverted = map[string]bool{
	"webview.WebView": true, // #2252
}

// State is read and changed through methods (#2126): a field that anyone can write
// changes without the object knowing. This finds the types itself, so a new one can't be
// left out: every canvas object, and what else can be shown, refreshed or set, as the
// dialogs.
func TestNoExportedFields(t *testing.T) {
	seen, withFields := map[string]bool{}, map[string]bool{}
	for _, c := range []struct {
		goos string
		tags []string
	}{
		{"darwin", nil},
		{"windows", []string{"ci"}},
		{"linux", []string{"gl", "accessibility"}},
		{"android", []string{"mobile"}},
		{"js", nil},
	} {
		s := newSourceImporter(c.goos, c.tags)
		object := s.lookup(t, "core", "CanvasObject").Underlying().(*types.Interface)
		for _, dir := range publicPackages(t) {
			pkg := s.load(dir)
			for _, name := range pkg.Scope().Names() {
				// An alias of an internal type, as container.Scroll is one, is as public.
				tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
				if !ok || !tn.Exported() {
					continue
				}
				st, ok := tn.Type().Underlying().(*types.Struct)
				if !ok || !hasState(tn.Type(), object) {
					continue
				}
				full := pkg.Name() + "." + name
				seen[full] = true
				fields := exportedFields(st)
				if len(fields) > 0 {
					withFields[full] = true
				}
				if plainData[full] || notConverted[full] {
					continue
				}
				for _, f := range fields {
					assert.Fail(t, full+"."+f+" is a field; make it a method", "on %s with tags %v", c.goos, c.tags)
				}
			}
		}
	}
	// One of each kind, or the search looks in the wrong place.
	for _, name := range []string{
		"bellui.Container", "canvas.Path", "container.Scroll", "container.Split", "dialog.ColorPickerDialog",
		"dialog.FileDialog", "layout.Spacer", "widget.BaseWidget", "widget.Entry", "widget.ListEditor", "widget.ToolbarAction",
	} {
		assert.True(t, seen[name], "%s was not looked at", name)
	}
	assert.Greater(t, len(seen), 110)
	for _, exceptions := range []map[string]bool{plainData, notConverted} {
		for name := range exceptions {
			assert.True(t, withFields[name], "%s is no exception any more", name)
		}
	}
}

// hasState reports whether a type is a canvas object, or has a method that shows, hides,
// redraws or sets something.
func hasState(typ types.Type, object *types.Interface) bool {
	if types.Implements(typ, object) || types.Implements(types.NewPointer(typ), object) {
		return true
	}
	methods := types.NewMethodSet(types.NewPointer(typ))
	for i := range methods.Len() {
		m := methods.At(i).Obj()
		if m.Exported() && (slices.Contains([]string{"Show", "Hide", "Refresh"}, m.Name()) || strings.HasPrefix(m.Name(), "Set")) {
			return true
		}
	}
	return false
}

// exportedFields are the fields an app can write, with those of embedded types.
func exportedFields(st *types.Struct) (names []string) {
	for f := range st.Fields() {
		if !f.Embedded() {
			if f.Exported() {
				names = append(names, f.Name())
			}
			continue
		}
		typ := f.Type()
		if p, ok := typ.Underlying().(*types.Pointer); ok {
			typ = p.Elem()
		}
		if inner, ok := typ.Underlying().(*types.Struct); ok {
			names = append(names, exportedFields(inner)...)
		}
	}
	return names
}

func publicPackages(t *testing.T) (dirs []string) {
	t.Helper()
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		p = filepath.ToSlash(p)
		// cmd and x are modules of their own, and hack holds programs.
		if p != "." && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"cmd", "x", "hack", "internal", "tools", "testdata"}, d.Name())) {
			return filepath.SkipDir
		}
		if found, _ := filepath.Glob(filepath.Join(p, "*.go")); len(found) > 0 {
			dirs = append(dirs, p)
		}
		return nil
	})
	require.NoError(t, err)
	return dirs
}

// sourceImporter reads the declarations of this module's packages from their source, as
// one platform builds them. Other modules and the standard library are empty to it, as
// no fields of theirs count: what is made of their types has errors, which it ignores.
type sourceImporter struct {
	ctx  build.Context
	fset *token.FileSet
	pkgs map[string]*types.Package // by directory
}

func newSourceImporter(goos string, tags []string) *sourceImporter {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.BuildTags, ctx.CgoEnabled = goos, "arm64", tags, goos != "js"
	if goos == "js" {
		ctx.GOARCH = "wasm"
	}
	return &sourceImporter{ctx: ctx, fset: token.NewFileSet(), pkgs: map[string]*types.Package{}}
}

func (s *sourceImporter) Import(importPath string) (*types.Package, error) {
	if importPath == modulePath {
		return s.load("."), nil
	}
	if dir, ok := strings.CutPrefix(importPath, modulePath+"/"); ok {
		return s.load(dir), nil
	}
	pkg := types.NewPackage(importPath, path.Base(importPath))
	pkg.MarkComplete()
	return pkg, nil
}

func (s *sourceImporter) load(dir string) *types.Package {
	if pkg := s.pkgs[dir]; pkg != nil {
		return pkg
	}
	var files []*ast.File
	entries, _ := os.ReadDir(filepath.FromSlash(dir))
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		if match, err := s.ctx.MatchFile(filepath.FromSlash(dir), e.Name()); err != nil || !match {
			continue
		}
		if f, err := parser.ParseFile(s.fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution); err == nil {
			files = append(files, f)
		}
	}
	conf := types.Config{IgnoreFuncBodies: true, FakeImportC: true, Importer: s, Error: func(error) {}}
	pkg, _ := conf.Check(path.Join(modulePath, dir), s.fset, files, nil)
	s.pkgs[dir] = pkg
	return pkg
}

func (s *sourceImporter) lookup(t *testing.T, dir, name string) types.Type {
	t.Helper()
	o := s.load(dir).Scope().Lookup(name)
	require.NotNil(t, o, "%s.%s", dir, name)
	return o.Type()
}
