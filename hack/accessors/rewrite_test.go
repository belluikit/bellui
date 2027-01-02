package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// app is an app on v1, with a toolkit of its own in the folders toolkit would have.
const app = `package main

import "example.com/app/kit"

func main() {
	th := kit.Theme("th")
	o, s, l := &kit.ThemeOverride{}, &kit.RangeSlider{}, &kit.ListEditor[int]{}
	o.Theme = th
	_ = o.Theme
	s.LowValue = 2
	_ = s.LowValue
	l.EditOnActivate = true
	m := map[string]int{}
	t := &kit.Label{}
	m[t.Text] = 1
	t.Style.Bold = true
}
`

const kit = `package kit

type Theme string
type ThemeOverride struct{ Theme Theme }
type RangeSlider struct{ LowValue, HighValue float64 }
type ListEditor[T any] struct{ EditOnActivate bool }
type Style struct{ Bold bool }
type Label struct {
	Text  string
	Style Style
}
`

func TestConvertApp(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"go.mod": "module example.com/app\n\ngo 1.24\n", "main.go": app, "kit/kit.go": kit} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOWORK", "off")
	r := newResult(options{dir: dir, pkg: "example.com/app/kit", types: set("ThemeOverride,RangeSlider,ListEditor,Label")})
	r.load("", "")
	if _, _, err := r.apply(true); err != nil || len(r.failed) > 0 {
		t.Fatal(err, r.failed)
	}
	src, err := os.ReadFile(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"o.SetContentTheme(th)", "_ = o.ContentTheme()", // Theme() compiles and is another theme
		"s.LowValue = 2", "_ = s.LowValue()", // there is no SetLowValue
		"l.SetEditOnActivate(true)", // a generic type
		"m[t.Text()] = 1",
		"t.Style.Bold = true",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("no %q in\n%s", want, src)
		}
	}
	hand := strings.Join(sorted(r.manual), "\n")
	for _, want := range []string{"LowValue is set with SetValuesSilently(low, high)", "part of Style is written"} {
		if !strings.Contains(hand, want) {
			t.Errorf("no %q among what is left by hand:\n%s", want, hand)
		}
	}
	if strings.Contains(hand, "part of Text") {
		t.Errorf("m[t.Text] only reads Text:\n%s", hand)
	}
}
