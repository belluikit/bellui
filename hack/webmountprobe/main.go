//go:build wasm

// Command webmountprobe mounts widgets in elements of an ordinary page (#2129).
// drive.mjs opens page.html and popups.html with it in a headless Chrome and uses it with
// real input. CI runs that.
package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"runtime"
	"syscall/js"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/web"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const long = "A paragraph that Bellui draws. The page decides how wide it is, and it decides how tall it has to be, so the page can flow around it as it does around its own text."

type light struct{ bellui.Theme }

func (l light) Color(n bellui.ThemeColorName, _ bellui.ThemeVariant) color.Color {
	return l.Theme.Color(n, theme.VariantLight)
}

// pane is a mounted form with one of each kind of input.
type pane struct {
	entry, pass *widget.Entry
	button      *widget.Button
	choice      *widget.Select
	list        *container.Scroll
	beat        *widget.Label
	taps, beats int
}

func newPane(name string) (*pane, core.CanvasObject) {
	p := &pane{entry: widget.NewEntry(), pass: widget.NewPasswordEntry(), beat: widget.NewLabel("0")}
	p.button = widget.NewButton("Tap "+name, func() { p.taps++ })
	p.choice = widget.NewSelect([]string{"one", "two", "three"}, nil)
	rows := container.NewVBox()
	for n := range 40 {
		rows.Add(widget.NewLabel(fmt.Sprint("row ", n)))
	}
	p.list = container.NewVScroll(rows)
	p.list.SetMinSize(geo.NewSize(100, 120))
	return p, container.NewVBox(p.entry, p.button, p.choice, p.pass, p.beat, p.list)
}

func (p *pane) parts() map[string]core.CanvasObject {
	return map[string]core.CanvasObject{"entry": p.entry, "pass": p.pass, "button": p.button, "choice": p.choice, "list": p.list}
}

func main() {
	a := app.NewWithID("probe.webmount")
	doc := js.Global().Get("document")
	mounted := map[string]*web.Mounted{}
	panes := map[string]*pane{}
	openers := map[string]*opener{}
	texts := map[string]*widget.Label{}
	taps := map[string]int{}
	entered, exited := 0, 0
	a.Lifecycle().SetOnEnteredForeground(func() { entered++ })
	a.Lifecycle().SetOnExitedForeground(func() { exited++ })

	kept := widget.NewButton("Kept", func() { taps["kept"]++ })
	content := func(id, kind string) core.CanvasObject {
		switch kind {
		case "pane":
			p, o := newPane(id)
			panes[id] = p
			return o
		case "text":
			texts[id] = widget.NewLabel(long)
			texts[id].SetWrapping(bellui.TextWrapWord)
			return texts[id]
		case "kept":
			return kept
		case "select", "confirm", "form", "any":
			o, w := newOpener(kind, func() bellui.Window { return mounted[id].Window() })
			openers[id] = o
			return w
		}
		return widget.NewButton("A mounted button", func() { taps[id]++ })
	}
	mount := func(id, kind string) {
		// Go frees two small values that share a block only together, and a
		// js.Value holds its element until it is freed. These two, used for
		// nothing, keep the element's from sharing with one that stays.
		o := content(id, kind)
		js.ValueOf("before")
		el := doc.Call("getElementById", id)
		js.ValueOf("after")
		mounted[id] = web.Mount(el, o)
	}
	els := doc.Call("querySelectorAll", "[data-mount]")
	for i := range els.Length() {
		mount(els.Index(i).Get("id").String(), els.Index(i).Get("dataset").Get("mount").String())
	}

	// probe.<name>(...) runs on the main goroutine and resolves to the state.
	probe := js.Global().Get("Object").New()
	js.Global().Set("probe", probe)
	state := func() any {
		ps := map[string]any{}
		for id, p := range panes {
			if mounted[id] == nil || mounted[id].Window() == nil {
				continue
			}
			c := mounted[id].Window().Canvas()
			focus, at := "", map[string][4]float32{}
			for name, o := range p.parts() {
				pos := a.Driver().AbsolutePositionForObject(o)
				at[name] = [4]float32{pos.X, pos.Y, o.Size().Width, o.Size().Height}
				if f, ok := o.(event.Focusable); ok && c.Focused() == f {
					focus = name
				}
			}
			ps[id] = map[string]any{
				"focus": focus, "at": at, "text": p.entry.Text(), "pass": p.pass.Text(), "taps": p.taps, "beats": p.beats,
				"popups": len(c.Overlays().List()), "scroll": p.list.Offset().Y, "width": c.Size().Width, "height": c.Size().Height,
			}
		}
		os := map[string]any{}
		for id, o := range openers {
			if mounted[id].Window() != nil {
				os[id] = o.state()
			}
		}
		return map[string]any{"panes": ps, "openers": os, "taps": taps, "entered": entered, "exited": exited, "windows": len(a.Driver().AllWindows())}
	}
	expose := func(name string, f func(args []js.Value)) {
		probe.Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
			return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, r []js.Value) any {
				resolve := r[0]
				bellui.Do(func() {
					f(args)
					b, err := json.Marshal(state())
					if err != nil {
						b = []byte(err.Error())
					}
					resolve.Invoke(string(b))
				})
				return nil
			}))
		}))
	}
	id := func(args []js.Value) string { return args[0].String() }
	expose("state", func([]js.Value) {})
	expose("mount", func(args []js.Value) { mount(id(args), args[1].String()) })
	expose("unmount", func(args []js.Value) { mounted[id(args)].Unmount() })
	expose("gc", func([]js.Value) { runtime.GC() })
	expose("close", func(args []js.Value) { mounted[id(args)].Window().Close() })
	expose("content", func(args []js.Value) { mounted[id(args)].SetContent(content(id(args), args[1].String())) })
	expose("text", func(args []js.Value) { texts[id(args)].SetText(args[1].String()) })
	expose("focus", func(args []js.Value) { mounted[id(args)].Window().RequestFocus() })
	expose("point", func(args []js.Value) { mounted[id(args)].Window().Canvas().Focus(panes[id(args)].entry) })
	expose("light", func(args []js.Value) {
		if args[1].Bool() {
			mounted[id(args)].SetTheme(light{theme.DefaultTheme()})
		} else {
			mounted[id(args)].SetTheme(nil)
		}
	})
	expose("show", func(args []js.Value) { openers[id(args)].show(args[1].String()) })
	expose("forget", func(args []js.Value) { openers[id(args)].picked = "" })
	expose("missing", func([]js.Value) {
		m := web.Mount(js.Null(), widget.NewLabel("nowhere"))
		m.SetContent(widget.NewLabel("still nowhere"))
		m.SetTheme(nil)
		m.Unmount()
	})

	// probe.animate("a b") changes a label of those panes in every frame.
	moving := map[string]bool{}
	expose("animate", func(args []js.Value) {
		clear(moving)
		for _, x := range args {
			moving[x.String()] = true
		}
	})
	beat := bellui.NewAnimation(time.Hour, func(float32) {
		for name, p := range panes {
			if moving[name] {
				p.beats++
				p.beat.SetText(fmt.Sprint(p.beats))
			}
		}
	})
	a.Lifecycle().SetOnStarted(func() {
		beat.Start()
		js.Global().Set("ready", true)
	})
	a.Run()
}
