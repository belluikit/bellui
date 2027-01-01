package main

import (
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/webview"
	"github.com/belluikit/bellui/v2/widget"
)

// fieldPage is all field at its top, so that a tap needs no exact place.
const fieldPage = `data:text/html,<meta name=viewport content="width=device-width,initial-scale=1">` +
	`<body style="margin:0;background:rgb(255,0,170)">` +
	`<input id="in" style="display:block;box-sizing:border-box;width:100%25;height:300px;font-size:24px" placeholder="page input">`

// handback shows a page's field and an Entry. Each time a tap gives the field the
// focus it gives the focus to the Entry, and looks whether the Entry keeps it
// (#2302). handback.sh makes the taps. It ends after rounds taps.
func handback(w bellui.Window, rounds int) {
	host, view := webview.NewHost(fieldPage)
	host.SetMinSize(geo.NewSize(300, 380))
	entry := widget.NewEntry()
	entry.SetPlaceHolder("bellui Entry")
	w.SetContent(container.NewVBox(host, entry))

	go func() {
		lost := 0
		for i := 1; i <= rounds; i++ {
			if !waitFor(time.Minute, func() bool {
				var in bool
				bellui.DoAndWait(func() { in = host.NativeViewFocused() && view.HasFocus() && w.Canvas().Focused() == nil })
				return in
			}) {
				fmt.Printf("HANDBACK FAIL no tap reached the page's field in round %d\n", i)
				return
			}
			time.Sleep(250 * time.Millisecond) // the page's keyboard comes up
			bellui.DoAndWait(func() { w.Canvas().Focus(entry) })
			time.Sleep(400 * time.Millisecond)
			var page, has, kept bool
			bellui.DoAndWait(func() {
				page, has, kept = host.NativeViewFocused(), view.HasFocus(), w.Canvas().Focused() == entry
			})
			if page || has || !kept {
				lost++
			}
			fmt.Printf("HANDBACK %d kept=%v page=%v,%v\n", i, kept, page, has)
			bellui.DoAndWait(func() { w.Canvas().Unfocus() })
		}
		fmt.Printf("HANDBACK DONE the Entry lost the focus in %d of %d\n", lost, rounds)
	}()
	bellui.ShowAndRun(w)
}
