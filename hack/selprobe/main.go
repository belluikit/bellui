// selprobe changes controls that have the focus, one step each, for a screen
// reader's speech log (#2022). Throwaway.
package main

import (
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

func main() {
	a := app.NewWithID("io.bellui.selprobe")
	w := a.NewWindow("selprobe")
	first := widget.NewButton("First", nil)
	check := widget.NewCheck("Agree", nil)
	radio := widget.NewRadioGroup([]string{"Small", "Large"}, nil)
	seg := widget.NewSegmentedButton([]string{"Day", "Week"}, nil)
	chips := widget.NewChipGroup([]string{"Rock", "Jazz", "Pop"}, true, nil)
	one := widget.NewChipGroup([]string{"Hot", "Cold"}, false, nil)
	list := widget.NewList(func() int { return 3 }, func() core.CanvasObject { return widget.NewLabel("") },
		func(i int, o core.CanvasObject) { o.(*widget.Label).SetText(fmt.Sprint("Row ", i)) })
	w.SetContent(container.NewBorder(container.NewVBox(first, check, radio, seg, one, chips), nil, nil, nil, list))
	w.Resize(geo.NewSize(400, 500))
	next := func() { w.Canvas().FocusNext() }
	steps := []struct {
		name string
		do   func()
	}{
		{"focus First", func() { w.Canvas().Focus(first) }},
		{"focus check", next},
		{"check it", func() { check.SetChecked(true) }},
		{"uncheck it", func() { check.SetChecked(false) }},
		{"focus radio", next},
		{"select Small", func() { radio.SetSelected("Small") }},
		{"focus chips", func() { w.Canvas().Focus(list); w.Canvas().FocusPrevious() }},
		{"select Rock", func() { chips.SetSelected([]string{"Rock"}) }},
		{"deselect Rock", func() { chips.SetSelected(nil) }},
		{"select Rock again", func() { chips.SetSelected([]string{"Rock"}) }},
		{"focus the single choice", func() { w.Canvas().FocusPrevious() }},
		{"select Hot", func() { one.SetSelected([]string{"Hot"}) }},
		{"deselect Hot", func() { one.SetSelected(nil) }},
		{"focus list", func() { w.Canvas().Focus(list) }},
		{"select row 1", func() { list.Select(1) }},
		{"select row 2", func() { list.Select(2) }},
		{"end", func() {}},
	}
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			time.Sleep(12 * time.Second)
			for _, s := range steps {
				bellui.DoAndWait(s.do)
				var at any
				bellui.DoAndWait(func() { at = w.Canvas().Focused() })
				fmt.Printf("%d\tMARK\t%s (%T)\n", time.Now().UnixMilli(), s.name, at)
				time.Sleep(3 * time.Second)
			}
			bellui.Do(a.Quit)
		}()
	})
	bellui.ShowAndRun(w)
}
