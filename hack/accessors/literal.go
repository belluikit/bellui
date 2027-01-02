package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"strings"
)

// constructor is the function that replaces a struct literal, and the fields
// whose values it takes.
type constructor struct {
	name   string
	fields []string
}

// parseConstructors reads "Slider=NewSlider(Min,Max);Switch=NewSwitch(OnChanged)".
func parseConstructors(s string) (map[string]constructor, error) {
	out := map[string]constructor{}
	for _, one := range strings.Split(s, ";") {
		if one = strings.TrimSpace(one); one == "" {
			continue
		}
		typ, call, ok := strings.Cut(one, "=")
		name, args, ok2 := strings.Cut(strings.TrimSuffix(call, ")"), "(")
		if !ok || !ok2 {
			return nil, fmt.Errorf("constructor %q is not Type=NewType(Field,...)", one)
		}
		c := constructor{name: name}
		for _, a := range strings.Split(args, ",") {
			if a = strings.TrimSpace(a); a != "" {
				c.fields = append(c.fields, a)
			}
		}
		out[typ] = c
	}
	return out, nil
}

// literal turns &widget.Slider{Max: 10, Step: 2} into a constructor call, with
// bellui.With around it for the fields the constructor doesn't take.
func (v *visitor) literal(lit *ast.CompositeLit) {
	named, ok := v.owner(v.p.TypesInfo.TypeOf(lit))
	if !ok || v.inside || len(v.types) == 0 || len(lit.Elts) == 0 {
		return
	}
	typ := named.Obj().Name()
	ref, isRef := v.parent().(*ast.UnaryExpr)
	c, known := v.ctors[typ]
	if !v.literals || !known || !isRef || ref.Op != token.AND {
		v.byHand(lit, "literal of "+typ)
		return
	}
	src, err := os.ReadFile(v.file)
	if err != nil {
		v.byHand(lit, err.Error())
		return
	}
	text := func(n ast.Node) string { return string(src[v.off(n.Pos()):v.off(n.End())]) }

	values := map[string]string{}
	var order []string
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			v.byHand(lit, "literal of "+typ+" without field names")
			return
		}
		name := kv.Key.(*ast.Ident).Name
		if call := together[typ+"."+name]; call != "" {
			v.byHand(lit, "literal of "+typ+": "+name+" is set with "+call)
			return
		}
		values[name] = text(kv.Value)
		order = append(order, name)
	}
	pkg := strings.TrimSuffix(text(lit.Type), typ)
	st := named.Underlying().(*types.Struct)
	var args []string
	for _, f := range c.fields {
		arg, given := values[f]
		if !given {
			arg = zero(fieldNamed(st, f))
		}
		args = append(args, arg)
		delete(values, f)
	}
	out := pkg + c.name + "(" + strings.Join(args, ", ") + ")"
	if len(values) > 0 {
		short := strings.ToLower(typ[:1])
		out = "bellui.With(" + out + ", func(" + short + " *" + pkg + typ + ") {\n"
		for _, name := range order {
			if value, left := values[name]; left {
				out += short + "." + v.setter(typ, name) + "(" + value + ")\n"
			}
		}
		out += "})"
	}
	v.edit(ref.Pos(), ref.End(), out)
}

func zero(f *types.Var) string {
	if f != nil {
		if b, ok := f.Type().Underlying().(*types.Basic); ok {
			switch {
			case b.Info()&types.IsString != 0:
				return `""`
			case b.Info()&types.IsBoolean != 0:
				return "false"
			}
			return "0"
		}
	}
	return "nil"
}

// toolkit is the root package, also for the types of a nested module such as x/dag.
const toolkit = "github.com/belluikit/bellui/v2"

// addImport imports the root package, for bellui.With, where a file uses it and
// has not imported it. An app that is not on v2 yet has the root of v1: its import
// path changes with the others, so a second import would be one too many.
func addImport(src string) string {
	root := `"` + toolkit + `"`
	if !strings.Contains(src, "bellui.With(") || strings.Contains(src, root) ||
		strings.Contains(src, `"`+strings.TrimSuffix(toolkit, "/v2")+`"`) {
		return src
	}
	return strings.Replace(src, "import (\n", "import (\n\t"+root+"\n", 1)
}
