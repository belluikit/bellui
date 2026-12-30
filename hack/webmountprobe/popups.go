//go:build wasm

package main

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// opener is a small mounted widget that shows pop-ups larger than itself.
type opener struct {
	win      func() bellui.Window
	choice   *widget.Select
	name     *widget.Entry
	inside   *widget.Label // what the last sheet, drawer or window shows
	list     *container.Scroll
	taps     int
	picked   string
	answered string
}

func newOpener(kind string, win func() bellui.Window) (*opener, core.CanvasObject) {
	o := &opener{win: win, name: widget.NewEntry()}
	switch kind {
	case "select":
		o.choice = widget.NewSelect([]string{"one", "two", "three"}, func(s string) { o.picked = s })
		return o, o.choice
	case "confirm":
		return o, widget.NewButton("Delete", func() {
			dialog.ShowConfirm("Delete it?", "This dialog is wider than its button.", func(yes bool) {
				o.answered = map[bool]string{true: "yes", false: "no"}[yes]
			}, win())
		})
	case "form":
		return o, widget.NewButton("Rename", func() {
			dialog.ShowForm("Rename", "Save", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", o.name)}, func(bool) {}, win())
		})
	}
	return o, widget.NewButton("Tap", func() { o.taps++ })
}

func (o *opener) content() core.CanvasObject {
	o.inside = widget.NewLabel("inside")
	return container.NewVBox(o.inside, widget.NewButton("Pick", func() { o.picked = "inside" }))
}

// show opens what a page can't ask for by a click on the opener itself.
func (o *opener) show(what string) {
	c := o.win().Canvas()
	switch what {
	case "toast":
		widget.ShowToast("Saved to the list", c)
	case "snackbar":
		widget.NewSnackbar("One file deleted", "Undo", func() { o.picked = "undo" }).ShowOn(c)
	case "bottom", "bottom-modal":
		s := widget.NewBottomSheet(o.content())
		s.SetModal(what == "bottom-modal")
		s.ShowOn(c)
	case "list":
		rows := container.NewVBox()
		for i := range 40 {
			rows.Add(widget.NewLabel(fmt.Sprint("Row ", i)))
		}
		o.list = container.NewVScroll(rows)
		o.list.SetMinSize(geo.NewSize(200, 200))
		widget.ShowModalPopUp(o.list, c)
	case "side":
		s := widget.NewSideSheet(o.content())
		s.SetModal(true)
		s.ShowOn(c)
	case "drawer":
		d := widget.NewNavigationDrawer([]*widget.NavigationDrawerItem{{Label: "First"}, {Label: "Second"}}, nil)
		d.SetModal(true)
		d.ShowOn(c)
	case "menu":
		more := bellui.NewMenuItem("More", nil)
		more.ChildMenu = bellui.NewMenu("", bellui.NewMenuItem("Deep", func() { o.picked = "deep" }), bellui.NewMenuItem("Other", nil))
		widget.ShowPopUpMenuAtPosition(bellui.NewMenu("", bellui.NewMenuItem("Plain", func() { o.picked = "plain" }), more), c, geo.NewPos(0, c.Size().Height))
	case "window":
		w := bellui.CurrentApp().NewWindow("Extra")
		w.SetContent(o.content())
		w.CenterOnScreen()
		w.Show()
	}
}

func (o *opener) state() map[string]any {
	d := bellui.CurrentApp().Driver()
	at := func(obj core.CanvasObject) [4]float32 {
		p, s := d.AbsolutePositionForObject(obj), obj.Size()
		return [4]float32{p.X, p.Y, s.Width, s.Height}
	}
	s := map[string]any{"popups": len(o.win().Canvas().Overlays().List()), "taps": o.taps, "picked": o.picked, "answered": o.answered, "text": o.name.Text(), "name": at(o.name)}
	if o.list != nil {
		s["scroll"] = o.list.Offset().Y
	}
	if o.inside != nil {
		s["inside"] = at(o.inside)
	}
	return s
}
