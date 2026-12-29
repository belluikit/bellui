// Command accessors turns the exported fields of widgets into methods, and
// finds what such a change left behind (#2126). README.md says how to use it.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// The platforms and build tags the module is built with. A use behind a tag no
// configuration has is not seen, so files none of them loads are reported.
var configs = [][2]string{
	{"", "ci"},
	{"", ""},
	{"", "gl,ci"},
	{"", "gl"},
	{"", "mobile,ci"},
	{"", "gl,mobile,ci"},
	{"", "accessibility,gl,ci,no_glfw"},
	{"", "accessibility"},
	{"", "accessibility,mobile,ci"},
	{"", "debug"},
	{"", "no_glfw,ci,wayland"},
	{"", "flakey"},
	{"", "mobile,flakey"},
	{"", "partialrepaint"},
	{"GOOS=js GOARCH=wasm CGO_ENABLED=0", ""},
	{"GOOS=js GOARCH=wasm CGO_ENABLED=0", "ci"},
	{"GOOS=js GOARCH=wasm CGO_ENABLED=0", "gl"},
	{"GOOS=linux CGO_ENABLED=0", ""},
	{"GOOS=linux CGO_ENABLED=0", "ci"},
	{"GOOS=linux CGO_ENABLED=0", "x11"},
	{"GOOS=linux CGO_ENABLED=0", "accessibility"},
	{"GOOS=windows CGO_ENABLED=0", ""},
	{"GOOS=windows CGO_ENABLED=0", "ci"},
	{"GOOS=windows CGO_ENABLED=0", "gl,accessibility"},
	{"GOOS=android GOARCH=arm64 CGO_ENABLED=0", ""},
	{"GOOS=ios GOARCH=arm64 CGO_ENABLED=0", ""},
}

type options struct {
	dir      string
	pkg      string                 // import path of the package the types are in
	types    map[string]bool        // names of the types; empty for all, in a check
	silent   map[string]bool        // "Select.Selected": written with SetSelectedSilently
	ctors    map[string]constructor // by type name, for struct literals
	literals bool                   // rewrite struct literals, and nothing else
}

func main() {
	var (
		dir      = flag.String("dir", ".", "top directory of the module")
		pkg      = flag.String("pkg", "github.com/belluikit/bellui/v2/widget", "package the types are in")
		names    = flag.String("types", "", "comma-separated types to convert; empty reports what is left for every type")
		silent   = flag.String("silent", "", "comma-separated Type.Field whose writes become Set<Field>Silently")
		ctors    = flag.String("ctors", "", "constructors for struct literals: 'Slider=NewSlider(Min,Max);...'")
		literals = flag.Bool("literals", false, "rewrite only struct literals, which needs a run of its own before the others")
		write    = flag.Bool("write", false, "write the files, not only report")
		jobs     = flag.Int("j", max(1, runtime.NumCPU()/3), "configurations to load at the same time")
	)
	flag.Parse()
	abs, err := filepath.Abs(*dir)
	if err != nil {
		fatal(err)
	}
	o := options{dir: abs, pkg: *pkg, types: set(*names), silent: set(*silent), literals: *literals}
	if o.ctors, err = parseConstructors(*ctors); err != nil {
		fatal(err)
	}

	res := newResult(o)
	slots := make(chan struct{}, *jobs)
	var wg sync.WaitGroup
	for _, c := range configs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			res.load(c[0], c[1])
		})
	}
	wg.Wait()

	files, edits, err := res.apply(*write)
	if err != nil {
		fatal(err)
	}
	what := "would change"
	if *write {
		what = "changed"
	}
	fmt.Printf("%s %d places in %d files\n", what, edits, files)
	for _, m := range sorted(res.manual) {
		fmt.Println("BY HAND", m)
	}
	for _, f := range res.notLoaded() {
		fmt.Println("NOT LOADED", f)
	}
	if len(res.failed) > 0 {
		for _, f := range res.failed {
			fmt.Fprintln(os.Stderr, "FAILED", f)
		}
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "accessors:", err)
	os.Exit(1)
}

func set(list string) map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Split(list, ",") {
		if s = strings.TrimSpace(s); s != "" {
			m[s] = true
		}
	}
	return m
}

func sorted(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
