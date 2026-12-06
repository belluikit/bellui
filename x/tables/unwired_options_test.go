package tables

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// optionTypes are the structs an app configures the grid with. Every
// exported field on them should do something.
var optionTypes = []string{
	"GridOptions", "ColumnDef", "DefaultColumnDef", "MasterDetailConfig", "RowSwipeAction",
}

// unwiredAllowed lists the option fields that are documented as not
// implemented yet (#1732, #1737). Making one work removes it from here.
var unwiredAllowed = map[string]bool{
	"ColumnDef.HeaderComponent":    true,
	"ColumnDef.RowSpan":            true,
	"ColumnDef.OpenByDefault":      true,
	"GridOptions.PinnedTopRows":    true,
	"GridOptions.PinnedBottomRows": true,
}

// An option field that no code in the package reads does nothing, however
// its doc reads (#1732, #1737: eight such fields were ported and sat
// unwired). This fails for a new one, and for an allowed one that starts
// being read, so the list above stays true.
//
// A field counts as read when a selector names it anywhere outside an
// assignment's left side. That matches by name, not by type, so a field
// that shares its name with another type's field can be missed (#1737:
// ColumnState.Index would have been).
func TestOptionFieldsAreRead(t *testing.T) {
	fset := token.NewFileSet()
	files := parsePackageFiles(t, fset, ".")

	declared := map[string]bool{} // "Type.Field"
	var fields []string
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok || !isOptionType(ts.Name.Name) {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return false
			}
			for _, fld := range st.Fields.List {
				for _, name := range fld.Names {
					if name.IsExported() {
						key := ts.Name.Name + "." + name.Name
						declared[key] = true
						fields = append(fields, key)
					}
				}
			}
			return false
		})
	}
	if len(fields) < 50 {
		t.Fatalf("found %d option fields; the option types moved or the parse missed them", len(fields))
	}

	read := map[string]bool{}
	for _, f := range files {
		written := map[*ast.SelectorExpr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if as, ok := n.(*ast.AssignStmt); ok {
				for _, lhs := range as.Lhs {
					if sel, ok := lhs.(*ast.SelectorExpr); ok {
						written[sel] = true
					}
				}
			}
			if sel, ok := n.(*ast.SelectorExpr); ok && !written[sel] {
				read[sel.Sel.Name] = true
			}
			return true
		})
	}

	var unread, nowRead []string
	for _, key := range fields {
		name := key[strings.IndexByte(key, '.')+1:]
		switch {
		case !read[name] && !unwiredAllowed[key]:
			unread = append(unread, key)
		case read[name] && unwiredAllowed[key]:
			nowRead = append(nowRead, key)
		}
	}
	for key := range unwiredAllowed {
		if !declared[key] {
			nowRead = append(nowRead, key+" (no longer declared)")
		}
	}
	sort.Strings(unread)
	sort.Strings(nowRead)
	if len(unread) > 0 {
		t.Errorf("option fields that no code reads, so they do nothing: %v\n"+
			"wire each one, or document it as not implemented and add it to unwiredAllowed", unread)
	}
	if len(nowRead) > 0 {
		t.Errorf("unwiredAllowed lists fields that are now read or gone: %v\n"+
			"remove them from the list (and from the 'not implemented' docs)", nowRead)
	}
}

func isOptionType(name string) bool {
	for _, t := range optionTypes {
		if t == name {
			return true
		}
	}
	return false
}

// parsePackageFiles parses the package's non-test Go files in dir.
func parsePackageFiles(t *testing.T, fset *token.FileSet, dir string) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return files
}
