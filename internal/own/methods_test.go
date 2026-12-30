//go:build !wasm

package own_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every exported method of the base types starts with the check, or passes the
// call on to one that does.
func TestCheck_IsInEveryMethodOfTheBaseTypes(t *testing.T) {
	passOn := map[string]bool{
		"TreeNode": true, "HeightForWidth": true, // Bellui's own, and MinSize
		"Circle.MinSize": true, "Line.MinSize": true, // a constant
		"Circle.Refresh": true, "Line.Refresh": true, // canvas.Refresh
	}
	for file, types := range map[string][]string{
		"../../container.go":            {"Container"},
		"../../canvas/base.go":          {"baseObject"},
		"../../canvas/circle.go":        {"Circle"},
		"../../canvas/line.go":          {"Line"},
		"../../widget/widget.go":        {"BaseWidget", "DisableableWidget"},
		"../../internal/widget/base.go": {"Base"},
	} {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		require.NoError(t, err)
		found := map[string]int{}
		for _, d := range parsed.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Recv == nil || !f.Name.IsExported() {
				continue
			}
			star, ok := f.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			name := star.X.(*ast.Ident).Name
			if !slices.Contains(types, name) {
				continue
			}
			found[name]++
			if passOn[f.Name.Name] || passOn[name+"."+f.Name.Name] {
				continue
			}
			assert.True(t, startsWithCheck(f.Body), "%s: (*%s).%s does not call own.Check first", file, name, f.Name.Name)
		}
		for _, name := range types {
			assert.NotZero(t, found[name], "%s has no method of %s: it moved", file, name)
		}
	}
}

// Every setter of a widget whose state is reached through methods (#2126), the
// getter of the same name, and what adds a listener start with the check too.
func TestCheck_IsInEveryAccessor(t *testing.T) {
	for file, name := range map[string]string{
		"../../widget/button.go": "Button",
		"../../widget/label.go":  "Label",
	} {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		require.NoError(t, err)
		bodies := map[string]*ast.BlockStmt{}
		for _, d := range parsed.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Recv == nil || !f.Name.IsExported() {
				continue
			}
			if star, ok := f.Recv.List[0].Type.(*ast.StarExpr); ok && star.X.(*ast.Ident).Name == name {
				bodies[f.Name.Name] = f.Body
			}
		}
		pairs := 0
		for method, body := range bodies {
			getter, isSetter := strings.CutPrefix(method, "Set")
			if strings.HasPrefix(getter, "Accessible") {
				continue // for screen readers, which call from their own goroutine
			}
			if isSetter && bodies[getter] != nil {
				pairs++
				assert.True(t, startsWithCheck(bodies[getter]), "(*%s).%s does not call own.Check first", name, getter)
			}
			if isSetter && bodies[getter] != nil || strings.HasPrefix(method, "Add") {
				assert.True(t, startsWithCheck(body), "(*%s).%s does not call own.Check first", name, method)
			}
		}
		assert.Greater(t, pairs, 5, "%s has fewer accessors than it should: they moved", file)
	}
}

// So do the setters and getters of every canvas shape (#2209), and what adds to one.
func TestCheck_IsInEveryAccessorOfAShape(t *testing.T) {
	files, err := filepath.Glob("../../canvas/*.go")
	require.NoError(t, err)
	builds := []string{"MoveTo", "LineTo", "QuadTo", "CubicTo", "Close", "Reset", "AddMesh"}
	setters := map[string]int{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		require.NoError(t, err)
		bodies := map[string]*ast.BlockStmt{}
		for _, d := range parsed.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv != nil {
				if star, ok := f.Recv.List[0].Type.(*ast.StarExpr); ok {
					bodies[star.X.(*ast.Ident).Name+"."+f.Name.Name] = f.Body
				}
			}
		}
		for name, body := range bodies {
			shape, method, _ := strings.Cut(name, ".")
			getter, isSetter := strings.CutPrefix(method, "Set")
			if getter == "MinSize" || !isSetter && !slices.Contains(builds, method) {
				continue // MinSize goes on to that of baseObject
			}
			setters[shape]++
			assert.True(t, startsWithCheck(body), "(*%s).%s does not call own.Check first", shape, method)
			if b := bodies[shape+"."+getter]; isSetter && b != nil {
				assert.True(t, startsWithCheck(b), "(*%s).%s does not call own.Check first", shape, getter)
			}
		}
	}
	assert.Len(t, setters, 18, "the 17 shapes and baseObject: %v", setters)
}

func startsWithCheck(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	st, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := st.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "own" && sel.Sel.Name == "Check"
}
