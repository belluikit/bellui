package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/tools/go/packages"
)

type edit struct {
	start, end int
	text       string
}

// result collects what every configuration found. Most files are in several,
// and give the same edits in each.
type result struct {
	options

	mu     sync.Mutex
	edits  map[string]map[edit]bool // by file
	manual map[string]bool          // what a person has to change
	loaded map[string]bool
	failed []string
}

func newResult(o options) *result {
	return &result{options: o, edits: map[string]map[edit]bool{}, manual: map[string]bool{}, loaded: map[string]bool{}}
}

func (r *result) load(env, tags string) {
	name := strings.TrimSpace(env + " tags=" + tags)
	cfg := &packages.Config{
		Dir:   r.dir,
		Tests: true,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
		Env:        append(os.Environ(), strings.Fields(env)...),
		BuildFlags: []string{"-tags=" + tags},
	}
	pkgs, err := packages.Load(cfg, "./...")
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.failed = append(r.failed, name+": "+err.Error())
		return
	}
	errs := 0
	for _, p := range pkgs {
		for _, e := range p.Errors {
			// Without a C compiler for the target its cgo packages have
			// errors; the types of everything else are still known.
			if errs++; r.verbose && errs <= 3 {
				fmt.Fprintln(os.Stderr, "  ", name, p.ID, e)
			}
		}
		for _, f := range p.Syntax {
			fn := p.Fset.Position(f.Package).Filename
			if strings.HasPrefix(fn, r.dir+string(filepath.Separator)) {
				r.loaded[fn] = true
				(&visitor{result: r, p: p, file: fn, inside: p.PkgPath == r.pkg}).visit(f)
			}
		}
	}
	if r.verbose {
		fmt.Fprintf(os.Stderr, "%s: %d packages, %d errors\n", name, len(pkgs), errs)
	}
}

func (r *result) put(file string, e edit) {
	if r.edits[file] == nil {
		r.edits[file] = map[edit]bool{}
	}
	r.edits[file][e] = true
}

// apply makes the edits, and writes the files if write is set.
func (r *result) apply(write bool) (files, edits int, err error) {
	for file, found := range r.edits {
		src, err := os.ReadFile(file)
		if err != nil {
			return files, edits, err
		}
		var list []edit
		for e := range found {
			list = append(list, e)
		}
		sort.Slice(list, func(i, j int) bool {
			a, b := list[i], list[j]
			if a.start != b.start {
				return a.start < b.start
			}
			if a.end != b.end {
				return a.end < b.end
			}
			return a.text == "()" && b.text != "()" // a read closes before the setter around it does
		})
		var out strings.Builder
		pos := 0
		for _, e := range list {
			if e.start < pos {
				r.manual[fmt.Sprintf("%s: overlapping change %q, run again", r.rel(file), e.text)] = true
				continue
			}
			out.Write(src[pos:e.start])
			out.WriteString(e.text)
			pos = e.end
			edits++
		}
		out.Write(src[pos:])
		files++
		if write {
			if err := os.WriteFile(file, []byte(addImport(out.String())), 0o644); err != nil {
				return files, edits, err
			}
		}
	}
	return files, edits, nil
}

func (r *result) rel(file string) string {
	return strings.TrimPrefix(file, r.dir+string(filepath.Separator))
}

// notLoaded lists the module's Go files that no configuration has, and that are
// in the package of the types or import it.
func (r *result) notLoaded() []string {
	var out []string
	_ = filepath.WalkDir(r.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			_, noModule := os.Stat(filepath.Join(path, "go.mod"))
			if path != r.dir && (noModule == nil || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || r.loaded[path] {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(src), `"`+r.pkg+`"`) || strings.HasSuffix(r.pkg, "/"+filepath.ToSlash(filepath.Dir(r.rel(path)))) {
			out = append(out, r.rel(path))
		}
		return nil
	})
	return out
}

// visitor looks at one file as one configuration sees it.
type visitor struct {
	*result
	p      *packages.Package
	file   string
	inside bool // the file is in the package of the types
	stack  []ast.Node
}

func (v *visitor) visit(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			v.stack = v.stack[:len(v.stack)-1]
			return true
		}
		v.stack = append(v.stack, n)
		switch n := n.(type) {
		case *ast.TypeSpec:
			v.declaration(n)
		case *ast.CompositeLit:
			v.literal(n)
		case *ast.KeyValueExpr:
			v.key(n)
		case *ast.SelectorExpr:
			v.selector(n)
		}
		return true
	})
}

func (v *visitor) off(p token.Pos) int { return v.p.Fset.PositionFor(p, false).Offset }

func (v *visitor) edit(start, end token.Pos, text string) {
	v.put(v.file, edit{v.off(start), v.off(end), text})
}

func (v *visitor) byHand(n ast.Node, why string) {
	v.manual[fmt.Sprintf("%s:%d: %s", v.rel(v.file), v.p.Fset.Position(n.Pos()).Line, why)] = true
}

func (v *visitor) parent() ast.Node {
	for i := len(v.stack) - 2; i >= 0; i-- {
		if _, paren := v.stack[i].(*ast.ParenExpr); !paren {
			return v.stack[i]
		}
	}
	return nil
}

// owner is the type to convert that t is, or points to.
func (v *visitor) owner(t types.Type) (*types.Named, bool) {
	if t == nil {
		return nil, false
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != v.pkg {
		return nil, false
	}
	return n, len(v.types) == 0 || v.types[n.Obj().Name()]
}

// accessor is the state id names: an exported field of a type to convert, or a
// method that reads an unexported field of its name, where the conversion is
// done already.
func (v *visitor) accessor(id *ast.Ident) (typ string, method, ok bool) {
	switch o := v.p.TypesInfo.Uses[id].(type) {
	case *types.Var:
		if !o.IsField() || !o.Exported() || o.Pkg() == nil || o.Pkg().Path() != v.pkg {
			return "", false, false
		}
		for name := range v.types {
			tn, _ := o.Pkg().Scope().Lookup(name).(*types.TypeName)
			if tn == nil {
				continue
			}
			if st, isStruct := tn.Type().Underlying().(*types.Struct); isStruct && fieldNamed(st, o.Name()) == o.Origin() && !o.Embedded() {
				return name, false, true
			}
		}
	case *types.Func:
		sig := o.Signature()
		if sig.Recv() == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 || !o.Exported() {
			return "", false, false
		}
		named, want := v.owner(sig.Recv().Type())
		if !want {
			return "", false, false
		}
		if st, isStruct := named.Underlying().(*types.Struct); isStruct && fieldNamed(st, unexported(o.Name())) != nil {
			return named.Obj().Name(), true, true
		}
	}
	return "", false, false
}

func fieldNamed(st *types.Struct, name string) *types.Var {
	for f := range st.Fields() {
		if f.Name() == name {
			return f
		}
	}
	return nil
}

// unexported is name with its first word in lower case: "text" for "Text", "url" for
// "URL" and "urlPath" for "URLPath".
func unexported(name string) string {
	n := 1
	for n < len(name) && unicode.IsUpper(rune(name[n])) && (n+1 == len(name) || unicode.IsUpper(rune(name[n+1]))) {
		n++
	}
	return strings.ToLower(name[:n]) + name[n:]
}

// declaration unexports the fields where the type is declared.
func (v *visitor) declaration(t *ast.TypeSpec) {
	st, ok := t.Type.(*ast.StructType)
	if !ok || !v.inside || v.literals || !v.types[t.Name.Name] {
		return
	}
	for _, f := range st.Fields.List {
		changed := false
		for _, id := range f.Names {
			if id.IsExported() {
				v.edit(id.Pos(), id.End(), unexported(id.Name))
				changed = true
			}
		}
		if changed && f.Tag != nil {
			v.edit(f.Type.End(), f.Tag.End(), "")
		}
	}
}

func (v *visitor) key(kv *ast.KeyValueExpr) {
	id, ok := kv.Key.(*ast.Ident)
	if !ok || v.literals || !v.inside {
		return
	}
	if _, method, ok := v.accessor(id); ok && !method {
		v.edit(id.Pos(), id.End(), unexported(id.Name))
	}
}

func (v *visitor) selector(s *ast.SelectorExpr) {
	typ, method, ok := v.accessor(s.Sel)
	if !ok || v.literals {
		return
	}
	parent := v.parent()
	call, _ := parent.(*ast.CallExpr)
	called := call != nil && ast.Unparen(call.Fun) == ast.Expr(s)
	if method && called {
		return
	}
	if v.inside {
		if method && !v.mistaken(s, parent) {
			return
		}
		v.edit(s.Sel.Pos(), s.Sel.End(), unexported(s.Sel.Name))
		return
	}
	switch p := parent.(type) {
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if ast.Unparen(l) == ast.Expr(s) {
				v.assignment(p, s, typ)
				return
			}
		}
	case *ast.IncDecStmt:
		v.byHand(s, s.Sel.Name+p.Tok.String())
		return
	case *ast.UnaryExpr:
		if p.Op == token.AND {
			v.byHand(s, "address of "+s.Sel.Name)
			return
		}
	case *ast.SelectorExpr, *ast.IndexExpr:
		if x, ok := p.(*ast.IndexExpr); ok && ast.Unparen(x.Index) == ast.Expr(s) {
			break // m[label.Text] = x only reads it
		}
		if v.written(parent) {
			v.byHand(s, "part of "+s.Sel.Name+" is written")
			return
		}
	}
	if method && !v.mistaken(s, parent) {
		return
	}
	if name := renamed[typ+"."+s.Sel.Name]; name != "" && !method {
		v.edit(s.Sel.Pos(), s.Sel.End(), name+"()")
		return
	}
	v.edit(s.Sel.End(), s.Sel.End(), "()")
}

// renamed are the fields whose method has another name. The theme of a ThemeOverride
// matters most: Theme() compiles, and is the theme around it.
var renamed = map[string]string{
	"ThemeOverride.Theme":           "ContentTheme",
	"StaticSpanDecorator.SpansList": "Spans",
}

// together are the fields that are set with others, by one method.
var together = map[string]string{
	"RangeSlider.LowValue":  "SetValuesSilently(low, high)",
	"RangeSlider.HighValue": "SetValuesSilently(low, high)",
}

// written reports whether e, a part of a field such as label.TextStyle.Bold, is
// assigned to.
func (v *visitor) written(e ast.Node) bool {
	for i := len(v.stack) - 1; i > 0; i-- {
		if v.stack[i] != e {
			continue
		}
		a, ok := v.stack[i-1].(*ast.AssignStmt)
		if !ok {
			return false
		}
		for _, l := range a.Lhs {
			if ast.Node(l) == e {
				return true
			}
		}
	}
	return false
}

func (v *visitor) assignment(a *ast.AssignStmt, s *ast.SelectorExpr, typ string) {
	if len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Tok != token.ASSIGN {
		v.byHand(s, "assignment to "+s.Sel.Name+" with "+a.Tok.String())
		return
	}
	if call := together[typ+"."+s.Sel.Name]; call != "" {
		v.byHand(s, s.Sel.Name+" is set with "+call)
		return
	}
	v.edit(s.Sel.Pos(), a.Rhs[0].Pos(), v.setter(typ, s.Sel.Name)+"(")
	v.edit(a.Rhs[0].End(), a.Rhs[0].End(), ")")
}

func (v *visitor) setter(typ, field string) string {
	if name := renamed[typ+"."+field]; name != "" {
		field = name
	}
	if v.silent[typ+"."+field] {
		return "Set" + field + "Silently"
	}
	return "Set" + field
}

// mistaken reports whether the method s names, not called, was meant to be. It
// was where any type is taken, such as in assert.Equal(t, "x", b.Text): the
// compiler accepts that. Where it takes a function, it is one.
func (v *visitor) mistaken(s *ast.SelectorExpr, parent ast.Node) bool {
	info := v.p.TypesInfo
	switch p := parent.(type) {
	case *ast.CallExpr:
		sig, ok := types.Unalias(info.TypeOf(p.Fun)).Underlying().(*types.Signature)
		if !ok {
			return true // a conversion
		}
		for i, a := range p.Args {
			if ast.Unparen(a) != ast.Expr(s) {
				continue
			}
			var t types.Type
			if last := sig.Params().Len() - 1; sig.Variadic() && i >= last {
				t = sig.Params().At(last).Type().(*types.Slice).Elem()
			} else if i <= last {
				t = sig.Params().At(i).Type()
			}
			return !isFunc(t)
		}
	case *ast.AssignStmt:
		for i, r := range p.Rhs {
			if ast.Unparen(r) == ast.Expr(s) && len(p.Lhs) == len(p.Rhs) {
				return p.Tok != token.DEFINE && !isFunc(info.TypeOf(p.Lhs[i]))
			}
		}
		return true // written
	case *ast.KeyValueExpr:
		if id, ok := p.Key.(*ast.Ident); ok {
			if f, ok := info.Uses[id].(*types.Var); ok {
				return !isFunc(f.Type())
			}
		}
	case *ast.CompositeLit:
		switch t := info.TypeOf(p).Underlying().(type) {
		case *types.Slice:
			return !isFunc(t.Elem())
		case *types.Array:
			return !isFunc(t.Elem())
		case *types.Struct:
			for i, e := range p.Elts {
				if ast.Unparen(e) == ast.Expr(s) {
					return !isFunc(t.Field(i).Type())
				}
			}
		}
	case *ast.ReturnStmt, *ast.ValueSpec:
		v.byHand(s, s.Sel.Name+" is used as a function; is that meant?")
		return false
	}
	return true
}

func isFunc(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Signature)
	return ok
}
