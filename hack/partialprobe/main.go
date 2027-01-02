// partialprobe runs scenes for the check that partial repaint draws what a full
// repaint does (#648), on the desktop and in a browser. On the desktop:
//
//	BELLUI_PARTIAL_VERIFY=1 go run ./hack/partialprobe
//
// In a browser it is driven by run.mjs, which says how.
//
// The check's summary must have no mismatches. PROBE_FAULT=1 is the control: a
// widget comes to show without telling anybody, while something else repaints.
// Partial repaint leaves it out for one frame, and the check must say so.
//
// PROBE_SECS is how long the two perf scenes run each (default 4).
package main

import (
	"fmt"
	"image/color"
	"os"
	"strconv"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// lateBox is a widget that is shown once on is set, and reports nothing.
type lateBox struct {
	widget.BaseWidget
	on bool
}

func newLateBox() *lateBox {
	b := &lateBox{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *lateBox) Visible() bool { return b.on }

func (b *lateBox) CreateRenderer() core.WidgetRenderer {
	r := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
	r.SetMinSize(geo.NewSize(120, 60))
	return widget.NewSimpleRenderer(r)
}

// step runs f on the main goroutine and gives the window time to paint.
func step(f func()) {
	bellui.DoAndWait(f)
	time.Sleep(60 * time.Millisecond)
}

func main() {
	a := app.NewWithID("io.bellui.partialprobe")
	w := a.NewWindow("partialprobe")
	w.Resize(geo.NewSize(900, 700))
	w.SetContent(widget.NewLabel("partialprobe"))
	a.Lifecycle().SetOnStarted(func() {
		ready()
		go func() {
			time.Sleep(time.Second)
			if os.Getenv("PROBE_FAULT") != "" {
				fault(w)
			} else {
				widgets(w)
				perf(w, false)
				perf(w, true)
			}
			fmt.Println("PROBE done")
			bellui.Do(a.Quit)
		}()
	})
	bellui.ShowAndRun(w)
}

// fault shows a widget that does not tell, ten times. Each is a new one: a widget
// that was drawn before is looked at again when it comes back.
func fault(w bellui.Window) {
	for i := range 10 {
		status := widget.NewLabel("waiting")
		late := newLateBox()
		step(func() { w.SetContent(container.NewBorder(status, nil, nil, nil, container.NewCenter(late))) })
		time.Sleep(150 * time.Millisecond)
		step(func() { late.on = true; status.SetText(fmt.Sprint("shown ", i)) })
		time.Sleep(150 * time.Millisecond)
	}
}

// widgets uses ordinary widgets as a person would.
func widgets(w bellui.Window) {
	entry := widget.NewEntry()
	check := widget.NewCheck("Check", nil)
	slider := widget.NewSlider(0, 100)
	card := widget.NewCard("Card", "with a shadow", widget.NewLabel("Its content"))
	kept := container.NewRepaintBoundary(widget.NewCard("Kept", "as an image", widget.NewLabel("Boundary")))
	hidden := widget.NewLabel("Shown and hidden")
	list := widget.NewList(func() int { return 300 },
		func() core.CanvasObject { return widget.NewLabel("row") },
		func(i int, o core.CanvasObject) { o.(*widget.Label).SetText(fmt.Sprint("Row ", i)) })
	round := canvas.NewRectangle(color.NRGBA{G: 120, B: 200, A: 160})
	round.SetCornerRadius(18)
	round.SetMinSize(geo.NewSize(80, 80))
	free := container.NewWithoutLayout(round)
	round.Resize(geo.NewSize(80, 80))
	tabs := container.NewAppTabs(
		container.NewTabItem("Form", container.NewVBox(entry, check, slider, hidden, card, kept)),
		container.NewTabItem("Move", free))
	step(func() { w.SetContent(container.NewHSplit(list, tabs)) })

	for _, r := range "Partial repaint" {
		step(func() { w.Canvas().Focus(entry); entry.TypedRune(r) })
	}
	for i := range 20 {
		step(func() {
			check.SetChecked(i%2 == 0)
			slider.SetValue(float64(i * 5))
			if i%2 == 0 {
				hidden.Hide()
			} else {
				hidden.Show()
			}
			card.SetTitle(fmt.Sprint("Card ", i))
		})
		step(func() { list.ScrollTo(i * 13) })
	}
	var pop *widget.PopUp
	step(func() {
		pop = widget.NewPopUp(widget.NewLabel("An overlay"), w.Canvas())
		pop.ShowAtPosition(geo.NewPos(300, 200))
	})
	step(func() { slider.SetValue(3) })
	step(func() { pop.Hide() })
	step(func() { tabs.SelectIndex(1) })
	for i := range 40 {
		step(func() { round.Move(geo.NewPos(float32(i)*7.3, float32(i)*5.1)) })
	}
	step(func() { tabs.SelectIndex(0) })
}

// perf runs a scene of cards: with one spinner turning, or with all updated.
func perf(w bellui.Window, all bool) {
	secs := 4.0
	if s, err := strconv.ParseFloat(os.Getenv("PROBE_SECS"), 64); err == nil {
		secs = s
	}
	grid := container.NewGridWithColumns(6)
	var bars []*widget.ProgressBar
	var labels []*widget.Label
	for i := range 48 {
		l, b := widget.NewLabel(fmt.Sprint("Tile ", i)), widget.NewProgressBar()
		labels, bars = append(labels, l), append(bars, b)
		grid.Add(widget.NewCard("", "", container.NewVBox(l, b, widget.NewButton("Go", nil))))
	}
	spin := widget.NewProgressBarInfinite()
	step(func() { w.SetContent(container.NewBorder(spin, nil, nil, nil, container.NewVScroll(grid))) })
	end := time.Now().Add(time.Duration(secs * float64(time.Second)))
	for n := 0; time.Now().Before(end); n++ {
		step(func() {
			if !all {
				return
			}
			for i := range bars {
				bars[i].SetValue(float64((n+i)%20) / 20)
				labels[i].SetText(fmt.Sprint("Tile ", i+n))
			}
		})
	}
	step(func() { spin.Stop() })
}
