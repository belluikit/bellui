//go:build wasm

// Probe for several canvases on one page (#2129). The page picks the canvases;
// run.mjs drives it with real browser input.
package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"syscall/js"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/dialog"
	"github.com/belluikit/bellui/internal/driver/glfw"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"
)

type light struct{ bellui.Theme }

func (d light) Color(n bellui.ThemeColorName, _ bellui.ThemeVariant) color.Color {
	return d.Theme.Color(n, theme.VariantLight)
}

type pane struct {
	win    bellui.Window
	entry  *widget.Entry
	pass   *widget.Entry
	button *widget.Button
	sel    *widget.Select
	list   *container.Scroll
	taps   int
	spin   *widget.Label
	beats  int
}

type driver interface {
	CreateWindowFor(js.Value, string) bellui.Window
	V2Options(oneFrame, oneDevice bool)
	V2Counts() (int, int)
	V2DropFrames()
	Mount(js.Value, core.CanvasObject) *glfw.Mounted
}

func main() {
	a := app.NewWithID("probe.v2web")
	d := a.Driver().(driver)
	q := js.Global().Get("location").Get("search").String()
	d.V2Options(!strings.Contains(q, "perwindow"), !strings.Contains(q, "devices"))
	if strings.Contains(q, "drop") {
		d.V2DropFrames()
	}
	fg, bg := 0, 0
	a.Lifecycle().SetOnEnteredForeground(func() { fg++ })
	a.Lifecycle().SetOnExitedForeground(func() { bg++ })

	panes := map[string]*pane{}
	doc := js.Global().Get("document")
	els := doc.Call("querySelectorAll", "canvas.bellui")
	for i := range els.Length() {
		id := els.Index(i).Get("id").String()
		p := &pane{win: d.CreateWindowFor(els.Index(i), id)}
		p.entry, p.pass, p.spin = widget.NewEntry(), widget.NewPasswordEntry(), widget.NewLabel("0")
		p.button = widget.NewButton("Tap "+id, func() { p.taps++ })
		p.sel = widget.NewSelect([]string{"one", "two", "three"}, nil)
		rows := container.NewVBox()
		for n := range 40 {
			rows.Add(widget.NewLabel(fmt.Sprint("row ", n)))
		}
		p.list = container.NewVScroll(rows)
		var content core.CanvasObject = container.NewBorder(
			container.NewVBox(widget.NewLabel("Canvas "+id), p.entry, p.button, p.sel, p.pass, p.spin), nil, nil, nil, p.list)
		if id == "b" {
			content = container.NewThemeOverride(content, light{theme.DefaultTheme()})
		}
		switch els.Index(i).Get("dataset").Get("widget").String() { // one widget, as a page would place it
		case "select":
			content = p.sel
		case "button":
			content = p.button
		case "entry":
			content = p.entry
		case "label":
			content = p.spin
		case "form":
			p.button.OnTapped = func() {
				dialog.ShowForm("Rename", "Save", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", p.entry)}, func(bool) {}, p.win)
			}
			content = p.button
		case "dialog":
			p.button.OnTapped = func() {
				dialog.ShowConfirm("Delete it?", "This dialog is wider than its button.", func(yes bool) {
					if yes {
						p.taps++
					}
				}, p.win)
			}
			content = p.button
		}
		if els.Index(i).Get("dataset").Get("widget").Truthy() {
			p.win.SetPadded(false)
			if els.Index(i).Get("dataset").Get("theme").String() == "light" {
				content = container.NewThemeOverride(content, light{theme.DefaultTheme()})
			}
		}
		p.win.SetContent(content)
		p.win.Show()
		panes[id] = p
	}

	exposeMount(a, d)
	where := func(o core.CanvasObject) string { // the canvas bellui says o is on
		c := a.Driver().CanvasForObject(o)
		for id, p := range panes {
			if p.win.Canvas() == c {
				return id
			}
		}
		return "none"
	}
	reply := func(f func() any) any {
		return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, r []js.Value) any {
			resolve := r[0]
			bellui.Do(func() {
				b, _ := json.Marshal(f())
				resolve.Invoke(string(b))
			})
			return nil
		}))
	}
	js.Global().Set("v2state", js.FuncOf(func(js.Value, []js.Value) any {
		return reply(func() any {
			out := map[string]any{}
			for id, p := range panes {
				name := func(o any) string {
					switch o {
					case nil:
						return ""
					case p.entry:
						return "entry"
					case p.pass:
						return "pass"
					case p.button:
						return "button"
					case p.sel:
						return "select"
					case p.list:
						return "list"
					}
					return fmt.Sprintf("%T", o)
				}
				f := ""
				if o := p.win.Canvas().Focused(); o != nil {
					f = name(o)
				}
				pos := map[string][4]float32{}
				for n, o := range map[string]core.CanvasObject{"entry": p.entry, "button": p.button, "select": p.sel, "pass": p.pass, "list": p.list} {
					at := a.Driver().AbsolutePositionForObject(o)
					pos[n] = [4]float32{at.X, at.Y, o.Size().Width, o.Size().Height}
				}
				s := p.win.Canvas().Size()
				out[id] = map[string]any{
					"focus": f, "text": p.entry.Text, "pass": p.pass.Text, "taps": p.taps, "selected": p.sel.Selected,
					"popups": len(p.win.Canvas().Overlays().List()), "scroll": p.list.Offset.Y,
					"size": [2]float32{s.Width, s.Height}, "scale": p.win.Canvas().Scale(), "frames": glfw.V2Frames[id], "beats": p.beats, "at": pos, "textures": glfw.V2Textures(p.win),
				}
			}
			dev, waits := d.V2Counts()
			out["openMS"] = glfw.V2PopUpOpenMS
			out["devices"], out["waits"], out["fg"], out["bg"] = dev, waits, fg, bg
			return out
		})
	}))
	// Is a widget's canvas known the moment it is added?
	js.Global().Set("v2added", js.FuncOf(func(js.Value, []js.Value) any {
		return reply(func() any {
			out := map[string]string{}
			for id, p := range panes {
				l := widget.NewLabel("new")
				p.list.Content.(*bellui.Container).Add(l)
				out[id] = where(l)
			}
			return out
		})
	}))
	js.Global().Set("v2newwindow", js.FuncOf(func(js.Value, []js.Value) any {
		return reply(func() any {
			w := a.NewWindow("extra")
			w.SetContent(widget.NewLabel("extra window"))
			w.Show()
			return true
		})
	}))
	js.Global().Set("v2close", js.FuncOf(func(_ js.Value, args []js.Value) any {
		id := args[0].String()
		return reply(func() any { panes[id].win.Close(); return true })
	}))
	// v2animate repaints the named canvases every frame until told otherwise.
	moving := ""
	js.Global().Set("v2animate", js.FuncOf(func(_ js.Value, args []js.Value) any { moving = args[0].String(); return nil }))
	anim := bellui.NewAnimation(time.Hour, func(float32) {
		for _, id := range strings.Fields(moving) {
			if p := panes[id]; p != nil {
				p.beats++
				p.spin.SetText(fmt.Sprint(p.beats))
			}
		}
	})
	a.Lifecycle().SetOnStarted(func() {
		anim.Start()
		js.Global().Set("v2ready", true)
	})
	a.Run()
}
