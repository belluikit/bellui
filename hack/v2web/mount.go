//go:build wasm

package main

import (
	"encoding/json"
	"runtime"
	"sort"
	"syscall/js"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/driver/glfw"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"
)

const long = "A paragraph that Bellui draws. The page decides how wide it is, and it decides how tall it has to be, so the page can flow around it as it does around its own text."

// exposeMount mounts a widget in each [data-mount] element, and gives the page
// m.mount, m.unmount, m.theme, m.content, m.settext and m.state.
func exposeMount(a bellui.App, d driver) {
	doc := js.Global().Get("document")
	on, texts, taps := map[string]*glfw.Mounted{}, map[string]*widget.Label{}, map[string]int{}
	keep := widget.NewButton("Kept", func() { taps["keep"]++ })
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc / 1024
	}
	var heap0 uint64
	make1 := func(id, kind string) core.CanvasObject {
		switch kind {
		case "text":
			l := widget.NewLabel(long)
			l.Wrapping = bellui.TextWrapWord
			texts[id] = l
			return l
		case "select":
			s := widget.NewSelect([]string{"one", "two", "three"}, nil)
			s.PlaceHolder = "Pick one"
			return s
		case "keep":
			return keep
		}
		return widget.NewButton("A mounted button", func() { taps[id]++ })
	}
	mount := func(id, kind string) { on[id] = d.Mount(doc.Call("getElementById", id), make1(id, kind)) }
	setLight := func(id string, yes bool) {
		if yes {
			on[id].SetTheme(light{theme.DefaultTheme()})
		} else {
			on[id].SetTheme(nil)
		}
	}
	els := doc.Call("querySelectorAll", "[data-mount]")
	for i := range els.Length() {
		e := els.Index(i)
		id := e.Get("id").String()
		mount(id, e.Get("dataset").Get("mount").String())
		if e.Get("dataset").Get("light").Truthy() {
			setLight(id, true)
		}
	}
	m := js.Global().Get("Object").New()
	js.Global().Set("m", m)
	add := func(name string, f func(args []js.Value)) {
		m.Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
			return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, r []js.Value) any {
				resolve := r[0]
				bellui.Do(func() {
					f(args)
					out := map[string]any{"taps": taps, "heap0": heap0}
					ids := []string{}
					for id := range on {
						ids = append(ids, id)
					}
					sort.Strings(ids)
					out["ids"] = ids
					out["devices"], _ = d.V2Counts()
					if name == "state" {
						if out["heap"] = heap(); heap0 == 0 {
							heap0 = heap()
						}
						out["mem"] = js.Global().Get("wasm").Get("instance").Get("exports").Get("mem").Get("buffer").Get("byteLength").Int()
					}
					b, _ := json.Marshal(out)
					resolve.Invoke(string(b))
				})
				return nil
			}))
		}))
	}
	add("state", func([]js.Value) {})
	add("mount", func(a []js.Value) { mount(a[0].String(), a[1].String()) })
	add("unmount", func(a []js.Value) { on[a[0].String()].Unmount(); delete(on, a[0].String()) })
	add("theme", func(a []js.Value) { setLight(a[0].String(), a[1].Bool()) })
	add("content", func(a []js.Value) { on[a[0].String()].SetContent(make1(a[0].String(), a[1].String())) })
	add("settext", func(a []js.Value) {
		if s := a[1].String(); s != "" {
			texts[a[0].String()].SetText(s)
		} else {
			texts[a[0].String()].SetText(long)
		}
	})
}
