// Command decideprobe live-verifies that sliders, carousels and scrolls still
// follow the finger on a touch device now that a drag's direction is decided
// after 10 pt rather than 4 (#1589).
//
// The window has, from the top: a three-page carousel, a slider on its own,
// and a vertical scroll whose first row is a second slider. That second
// slider is the case the rule is about: a sideways drag on it must move the
// slider, and a vertical drag must scroll the list, even when the finger
// drifts the other way first.
//
// Every change is printed as a machine-greppable line (logcat tag Bellui on
// Android), t in milliseconds since launch:
//
//	decideprobe ready scale=2.500 content=0,32 carousel=0,0+432x200pt slider=0,200+432x40pt inner=0,248+432x40pt scroll=0,240+432x600pt
//	decideprobe carousel pos t=1234 cur=0 x=[-57 375 off]
//	decideprobe carousel changed cur=1 t=1300
//	decideprobe slider v=42.0 t=1400
//	decideprobe slider ended v=55.0 t=1500
//	decideprobe inner v=10.0 t=1600
//	decideprobe inner ended v=10.0 t=1700
//	decideprobe scroll y=120 t=1800
//
// Positions are in points relative to the window content. On a phone the
// content starts below the status bar, at content= (points); a touch at
// screen pixels (px, py) is at ((px/scale)-content.x, (py/scale)-content.y).
//
// With a finger: drag each slider slowly and fast, from a standing start and
// with a slight vertical wobble first; swipe the carousel slowly and with a
// flick; scroll the list by dragging on the inner slider's row vertically.
// The slider's first change should land where the finger is, not 10 pt
// behind, and nothing should jump.
//
// Scripted over adb, `input motionevent DOWN/MOVE/UP` gives a drift before
// the sideways move, which `input swipe` cannot. Start every gesture at least
// 150 px from the screen's left and right edges: Android takes a drag that
// starts at the edge as the system Back gesture, and the probe leaves the
// screen.
//
// It quits by itself after fifteen minutes.
//
// Android: package with `bellui package --target android/arm64 --app-id
// com.trendvidia.decideprobe` from this directory, install, launch, then
// `adb logcat -s 'Bellui:*' | grep decideprobe`. iOS: `bellui package -os ios
// --app-id com.trendvidia.decideprobe` from this directory, install with
// devicectl, and launch it. On iOS every line is also appended to
// Documents/decideprobe.log in the app's container, since a console capture
// ends with the process; copy it off with `xcrun devicectl device copy from
// --domain-type appDataContainer --domain-identifier com.trendvidia.decideprobe
// --source Documents/decideprobe.log --destination decideprobe.log`. The
// ready line carries the process id, so a relaunch shows in the file.
package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

func page(name string, c color.Color) core.CanvasObject {
	bg := canvas.NewRectangle(c)
	t := canvas.NewText(name, color.White)
	t.SetTextSize(36)
	t.SetAlignment(bellui.TextAlignCenter)
	return container.NewStack(bg, container.NewCenter(t))
}

// sized holds obj at least h tall, as wide as its container.
func sized(obj core.CanvasObject, h float32) core.CanvasObject {
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(geo.NewSize(0, h))
	return container.NewStack(spacer, obj)
}

func main() {
	start := time.Now()
	ms := func() int64 { return time.Since(start).Milliseconds() }
	a := app.New()
	w := a.NewWindow("decideprobe")

	car := widget.NewCarousel(
		page("one", color.NRGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff}),
		page("two", color.NRGBA{R: 0x1e, G: 0x6b, B: 0xb3, A: 0xff}),
		page("three", color.NRGBA{R: 0x2e, G: 0x7d, B: 0x32, A: 0xff}),
	)
	car.SetOnChanged(func(i int) { logf("decideprobe carousel changed cur=%d t=%d\n", i, ms()) })

	slider := widget.NewSlider(0, 100)
	slider.SetOnChanged(func(v float64) { logf("decideprobe slider v=%.1f t=%d\n", v, ms()) })
	slider.SetOnChangeEnded(func(v float64) { logf("decideprobe slider ended v=%.1f t=%d\n", v, ms()) })

	inner := widget.NewSlider(0, 100)
	inner.SetOnChanged(func(v float64) { logf("decideprobe inner v=%.1f t=%d\n", v, ms()) })
	inner.SetOnChangeEnded(func(v float64) { logf("decideprobe inner ended v=%.1f t=%d\n", v, ms()) })

	rows := []core.CanvasObject{inner}
	for i := range 40 {
		rows = append(rows, widget.NewLabel(fmt.Sprintf("row %d: drag up or down to scroll", i)))
	}
	list := container.NewVScroll(container.NewVBox(rows...))
	list.SetOnScrolled(func(o geo.Position) { logf("decideprobe scroll y=%.0f t=%d\n", o.Y, ms()) })

	top := container.NewVBox(sized(car, 200), slider)
	w.SetContent(container.NewBorder(top, nil, nil, nil, list))
	w.Resize(geo.NewSize(412, 900))

	go func() {
		time.Sleep(2 * time.Second)
		bellui.Do(func() {
			d := bellui.CurrentApp().Driver()
			rect := func(o core.CanvasObject) string {
				p := d.AbsolutePositionForObject(o)
				return fmt.Sprintf("%.0f,%.0f+%.0fx%.0fpt", p.X, p.Y, o.Size().Width, o.Size().Height)
			}
			c := w.Canvas()
			cp := c.Content().Position()
			logf("decideprobe ready pid=%d scale=%.3f content=%.0f,%.0f carousel=%s slider=%s inner=%s scroll=%s\n",
				os.Getpid(), c.Scale(), cp.X, cp.Y, rect(car), rect(slider), rect(inner), rect(list))
		})
		last := ""
		tick := time.NewTicker(8 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			bellui.Do(func() {
				xs := make([]string, len(car.Items()))
				for i, it := range car.Items() {
					if it.Visible() {
						xs[i] = fmt.Sprintf("%.0f", it.Position().X)
					} else {
						xs[i] = "off"
					}
				}
				line := fmt.Sprintf("cur=%d x=[%s]", car.CurrentItem(), strings.Join(xs, " "))
				if line != last {
					last = line
					logf("decideprobe carousel pos t=%d %s\n", ms(), line)
				}
			})
		}
	}()
	// App.Quit does nothing on a phone, so the self-stop exits the process
	// (#1045).
	go func() {
		time.Sleep(15 * time.Minute)
		logf("decideprobe done\n")
		os.Exit(0)
	}()

	bellui.ShowAndRun(w)
}

// logf prints a line and, on iOS, appends it to Documents/decideprobe.log.
func logf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	fmt.Print(line)
	if runtime.GOOS != "ios" {
		return
	}
	f, err := os.OpenFile(filepath.Join(os.Getenv("HOME"), "Documents", "decideprobe.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s", time.Now().Format("15:04:05.000"), line)
}
