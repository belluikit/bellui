//go:build !wasm

package own_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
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
