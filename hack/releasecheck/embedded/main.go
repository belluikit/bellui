// Command embedded is the release check for the embedded driver, the one for
// devices with no windowing system (GOOS=tamago and the like). It runs the real
// driver with a screen in memory, taps and types through the driver's event
// queue, and checks what the app then holds and what the last frame shows:
//
//	go run -tags no_animations ./hack/releasecheck/embedded DIR
//
// It writes DIR/*.png, prints a line per check and exits 1 if one failed. It
// opens no window and needs no display. The tag is what a build for a device
// has: that driver runs no animations.
//
// It does not show that bellui builds for a device, which needs that device's
// own Go toolchain, nor anything about a real screen or touch panel.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/internal/driver"
	intembedded "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// deviceApp is a real app on the embedded driver. A device build sets the
// driver with app.SetDriverDetails, which builds for a computer leave out.
type deviceApp struct {
	bellui.App
	driver bellui.Driver
}

func (a *deviceApp) Driver() bellui.Driver            { return a.driver }
func (a *deviceApp) NewWindow(t string) bellui.Window { return a.driver.CreateWindow(t) }
func (a *deviceApp) Run()                             { a.driver.Run() }
func (a *deviceApp) Quit()                            { a.driver.Quit() }

// device is the host's side: a screen and an input queue.
type device struct {
	events chan embedded.Event
	mu     sync.Mutex
	frame  image.Image // the last one drawn
	dir    string
	fails  int
}

func (d *device) render(img image.Image) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.frame = img
}

func (d *device) screen() image.Image {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.frame
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run -tags no_animations ./hack/releasecheck/embedded DIR")
		os.Exit(2)
	}
	if !build.NoAnimations {
		fmt.Fprintln(os.Stderr, "build it with -tags no_animations, as a device build is")
		os.Exit(2)
	}
	d := &device{events: make(chan embedded.Event), dir: os.Args[1]}
	if err := os.MkdirAll(d.dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// A driver fault can stop the loop, and then nothing below returns.
	time.AfterFunc(10*time.Second, func() {
		fmt.Println("FAIL: the walk did not end in 10 seconds")
		os.Exit(1)
	})

	size := geo.NewSize(480, 320)
	a := &deviceApp{App: app.NewWithID("io.bellui.releasecheck.embedded")}
	a.driver = intembedded.NewNoOSDriver(d.render, func(loop func()) { loop() }, d.events, func() geo.Size { return size })
	bellui.SetCurrentApp(a)
	a.Settings().SetTheme(theme.DefaultTheme())
	a.Settings().SetThemeVariant(theme.VariantLight)

	p := newPage(a)
	p.w.Show()
	walked := make(chan struct{})
	go func() {
		defer close(walked)
		d.walk(a, p)
	}()
	a.Run() // returns once the walk has closed the last window
	<-walked
	d.expect(true, "closing the last window ends the app", "Run returned")
	fmt.Printf("%d failed. Pictures: %s\n", d.fails, d.dir)
	if d.fails > 0 {
		os.Exit(1)
	}
}

// page is the first window and what the walk reads back from it.
type page struct {
	w      bellui.Window
	status *widget.Label
	choice *widget.Select
	entry  *widget.Entry
}

func newPage(a bellui.App) *page {
	p := &page{w: a.NewWindow("Device"), status: widget.NewLabel("Nothing tapped"), entry: widget.NewEntry()}
	p.choice = widget.NewSelect([]string{"One", "Two", "Three"}, nil)
	p.w.SetContent(container.NewVBox(
		p.status, p.choice, p.entry,
		widget.NewButton("Tap", func() { p.status.SetText("Tapped") }),
		widget.NewButton("Ask", func() {
			dialog.ShowConfirm("Confirm", "Does the dialog open?", func(ok bool) { p.status.SetText(fmt.Sprintf("Answered %v", ok)) }, p.w)
		}),
		widget.NewButton("Second window", func() {
			w := a.NewWindow("Second")
			w.SetContent(widget.NewButton("Close this window", w.Close))
			w.Show()
		}),
	))
	return p
}

func (d *device) walk(a bellui.App, p *page) {
	status := func() (s string) { bellui.DoAndWait(func() { s = p.status.Text() }); return s }

	d.tap(p.w, "Tap")
	d.expect(status() == "Tapped", "a tap reaches a button", status())
	d.shot("1-page")

	d.tapObject(p.w, "the select", func(o core.CanvasObject) bool { return o == core.CanvasObject(p.choice) })
	d.expect(overlays(p.w) == 1, "a tap on a Select opens its list (#2063)", fmt.Sprintf("%d open", overlays(p.w)))
	d.shot("2-select")
	d.tapText(p.w, "Two")
	var chosen string
	bellui.DoAndWait(func() { chosen = p.choice.Selected() })
	d.expect(chosen == "Two" && overlays(p.w) == 0, "a tap on an option picks it and closes the list (#2063)", chosen)

	d.tap(p.w, "Ask")
	d.expect(overlays(p.w) == 1, "a dialog opens (#2063)", fmt.Sprintf("%d open", overlays(p.w)))
	d.shot("3-dialog")
	d.tap(p.w, "Yes")
	d.expect(status() == "Answered true" && overlays(p.w) == 0, "its button answers it and closes it (#2063)", status())

	d.tapObject(p.w, "the entry", func(o core.CanvasObject) bool { return o == core.CanvasObject(p.entry) })
	for _, r := range "ok" {
		d.send(&embedded.CharacterEvent{Rune: r})
	}
	d.send(&embedded.KeyEvent{Name: event.KeyBackspace, Direction: embedded.KeyPressed})
	var typed string
	bellui.DoAndWait(func() { typed = p.entry.Text() })
	d.expect(typed == "o", "typed letters and Backspace reach the field", fmt.Sprintf("%q", typed))

	bellui.DoAndWait(func() { a.Settings().SetThemeVariant(theme.VariantDark) })
	bg := color.NRGBAModel.Convert(d.screen().At(470, 310)).(color.NRGBA)
	d.expect(bg.R < 80 && bg.G < 80 && bg.B < 80, "a theme change is drawn at once (#2060)", fmt.Sprintf("background %v", bg))
	d.shot("4-dark")

	d.tap(p.w, "Second window")
	windows := func() (n int) { bellui.DoAndWait(func() { n = len(a.Driver().AllWindows()) }); return n }
	d.expect(windows() == 2, "a second window opens", fmt.Sprintf("%d windows", windows()))
	d.shot("5-second")
	if windows() == 2 {
		var second bellui.Window
		bellui.DoAndWait(func() { second = a.Driver().AllWindows()[1] })
		d.tap(second, "Close this window")
		var left bool
		bellui.DoAndWait(func() { ws := a.Driver().AllWindows(); left = len(ws) == 1 && ws[0] == p.w })
		d.expect(left, "Close closes its own window, not the one behind (#2061)", fmt.Sprintf("%d windows", windows()))
		d.shot("6-first-again")
	}
	bellui.DoAndWait(p.w.Close)
}

func overlays(w bellui.Window) (n int) {
	bellui.DoAndWait(func() { n = len(w.Canvas().Overlays().List()) })
	return n
}

// send queues an event and waits until the loop has handled it.
func (d *device) send(e embedded.Event) {
	d.events <- e
	bellui.DoAndWait(func() {})
}

func (d *device) tap(w bellui.Window, button string) {
	d.tapObject(w, "the "+button+" button", func(o core.CanvasObject) bool {
		b, ok := o.(*widget.Button)
		return ok && b.Text() == button
	})
}

// tapText taps a menu item by the name a screen reader gives it.
func (d *device) tapText(w bellui.Window, text string) {
	d.tapObject(w, text, func(o core.CanvasObject) bool {
		a, ok := o.(core.Accessible)
		return ok && a.AccessibleRole() == core.RoleMenuItem && a.AccessibleLabel() == text
	})
}

// tapObject taps the middle of the first visible object match accepts, looking
// in the overlays and then the content.
func (d *device) tapObject(w bellui.Window, what string, match func(core.CanvasObject) bool) {
	var at geo.Position
	found := false
	bellui.DoAndWait(func() {
		for _, root := range append(w.Canvas().Overlays().List(), w.Canvas().Content()) {
			driver.WalkVisibleObjectTree(root, func(o core.CanvasObject, pos, _ geo.Position, _ geo.Size) bool {
				if !found && match(o) {
					found = true
					at = pos.AddXY(o.Size().Width/2, o.Size().Height/2)
				}
				return found
			}, nil)
			if found {
				return
			}
		}
	})
	if !found {
		d.expect(false, what+" is on screen", "not found")
		return
	}
	d.send(&embedded.TouchDownEvent{Position: at})
	d.send(&embedded.TouchUpEvent{Position: at})
}

func (d *device) expect(ok bool, what, got string) {
	mark := "PASS"
	if !ok {
		mark = "FAIL"
		d.fails++
	}
	fmt.Printf("%s: %s (read: %s)\n", mark, what, got)
}

func (d *device) shot(name string) {
	f, err := os.Create(filepath.Join(d.dir, name+".png"))
	if err == nil {
		err = png.Encode(f, d.screen())
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		d.expect(false, "write "+name+".png", err.Error())
	}
}
