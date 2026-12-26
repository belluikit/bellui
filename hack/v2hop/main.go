// Command v2hop times a call from a goroutine to the event loop on the real
// desktop driver: a hop per setter, one Do around several, and a plain post.
// Behind docs/design/v2-foundation.md. Not for merge.
package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("v2hop")
	var ls []*widget.Label
	box := container.NewVBox()
	for range 10 {
		l := widget.NewLabel("start")
		ls = append(ls, l)
		box.Add(l)
	}
	w.SetContent(box)
	go func() {
		time.Sleep(1200 * time.Millisecond)
		med := func(name string, n int, f func(i int)) {
			var t []time.Duration
			for i := range n {
				time.Sleep(7 * time.Millisecond) // the loop goes idle, as between events
				s := time.Now()
				f(i)
				t = append(t, time.Since(s))
			}
			slices.Sort(t)
			fmt.Printf("HOP %-34s median %7.3f ms  p90 %7.3f ms  n=%d\n", name, t[n/2].Seconds()*1e3, t[n*9/10].Seconds()*1e3, n)
		}
		med("10 setters, a hop each", 60, func(i int) {
			for _, l := range ls {
				l.SetText(fmt.Sprint(i))
			}
		})
		med("10 setters in one DoAndWait", 150, func(i int) {
			bellui.DoAndWait(func() {
				for _, l := range ls {
					l.SetText(fmt.Sprint(i))
				}
			})
		})
		med("10 setters in one Do (caller)", 150, func(i int) {
			bellui.Do(func() {
				for _, l := range ls {
					l.SetText(fmt.Sprint(i))
				}
			})
		})
		fmt.Println("HOP-DONE")
		bellui.Do(a.Quit)
	}()
	bellui.ShowAndRun(w)
}
