// Command apphiddenprobe checks desktop.AppVisibilityDriver against real
// windows (#2054): it minimizes, hides and restores its own windows through the
// platform, and compares what the listener was told with what it should have
// been. It prints one line per step and ends with PASS or FAIL.
//
//	go run ./hack/apphiddenprobe          # script, then quit
//	go run ./hack/apphiddenprobe -manual  # only log; minimize and hide by hand
//
// It takes the focus and moves windows about for some 45 seconds. On Linux run
// it on X11 (BELLUI_PLATFORM=x11, in a session with a window manager) with
// xdotool installed; on Wayland, which reports no minimizing, only the steps
// with Window.Hide run. Each step also prints how long the event took after the
// platform call: it covers the platform's own animation.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

const settle = 1500 * time.Millisecond

func main() {
	manual := flag.Bool("manual", false, "only log the events")
	flag.Parse()

	a := app.New()
	vis, ok := a.Driver().(desktop.AppVisibilityDriver)
	if !ok {
		fmt.Println("FAIL: the driver is not a desktop.AppVisibilityDriver")
		os.Exit(1)
	}
	p := &probe{app: a, vis: vis}
	vis.AddAppHiddenListener(p.told)
	a.Lifecycle().SetOnExitedForeground(func() {
		p.blurs++
		fmt.Println("    (focus left the app)")
	})

	p.one, p.two = p.window("one", 100), p.window("two", 460)
	p.one.Show()
	p.two.Show()
	if !*manual {
		go p.run()
	}
	a.Run()
	if p.failed > 0 {
		fmt.Println("FAIL:", p.failed, "steps")
		os.Exit(1)
	}
	if !*manual {
		fmt.Println("PASS")
	}
}

type probe struct {
	app      bellui.App
	vis      desktop.AppVisibilityDriver
	one, two bellui.Window

	// Main goroutine only.
	got    []bool
	at     time.Time
	blurs  int
	failed int
}

func (p *probe) window(name string, x int) bellui.Window {
	w := p.app.NewWindow("apphiddenprobe " + name)
	w.SetContent(widget.NewLabel("window " + name))
	w.Resize(geo.NewSize(300, 200))
	if pw, ok := w.(desktop.PositionableWindow); ok {
		pw.RequestPosition(x, 200)
	}
	return w
}

func (p *probe) told(hidden bool) {
	p.got = append(p.got, hidden)
	p.at = time.Now()
	fmt.Println("    hidden =", hidden)
}

// step runs do on the main goroutine and checks that the listener is told
// exactly want.
func (p *probe) step(name string, do func(), want ...bool) {
	fmt.Println("--", name)
	var start time.Time
	bellui.DoAndWait(func() {
		p.got = nil
		start = time.Now()
		do()
	})
	time.Sleep(settle)
	bellui.DoAndWait(func() {
		verdict := "ok  "
		if fmt.Sprint(p.got) != fmt.Sprint(want) {
			verdict = "FAIL"
			p.failed++
		}
		took := ""
		if len(p.got) > 0 {
			took = fmt.Sprintf(", last after %v", p.at.Sub(start).Round(time.Millisecond))
		}
		fmt.Printf("%s %s: told %v, want %v%s\n", verdict, name, p.got, want, took)
	})
}

func (p *probe) run() {
	time.Sleep(2 * time.Second)
	one, two := p.one, p.two
	p.step("two windows open", func() {})

	p.step("hide one window", one.Hide)
	p.step("hide the other", two.Hide, true)
	p.step("show one", one.Show, false)
	p.step("hide one, show the other", func() { one.Hide(); two.Show() })
	p.step("show both", one.Show)

	canMinimize := false
	bellui.DoAndWait(func() { canMinimize = platformCanMinimize(one) })
	if canMinimize {
		p.minimizing()
	} else {
		fmt.Println("SKIPPED: this platform cannot minimize a window, or tell of it")
	}
	p.platformSteps()
	bellui.Do(p.app.Quit)
}

func (p *probe) minimizing() {
	one, two := p.one, p.two
	before := 0
	bellui.DoAndWait(func() { before = p.blurs })
	p.step("another app takes the focus", focusAnotherApp)
	bellui.DoAndWait(func() {
		if p.blurs == before {
			fmt.Println("FAIL the focus never left the app, so that step showed nothing")
			p.failed++
		}
	})

	p.step("minimize one window", func() { minimize(one) })
	p.step("minimize the other", func() { minimize(two) }, true)
	p.step("restore one", func() { restore(one) }, false)
	p.step("minimize it again", func() { minimize(one) }, true)
	p.step("hide it while minimized", one.Hide)
	p.step("show it", one.Show, showRestores...)
	p.step("restore both", func() { restore(one); restore(two) }, showLeaves...)

	p.step("minimize one, hide the other", func() { minimize(one); two.Hide() }, true)
	p.step("restore, show", func() { restore(one); two.Show() }, false)

	var child bellui.Window
	p.step("open a window owned by one", func() {
		child = p.window("child", 280)
		child.(desktop.ChildWindow).SetParent(one)
		child.Show()
	})
	p.step("minimize the unrelated window", func() { minimize(two) })
	p.step("minimize the owner", func() { minimize(one) }, true)
	p.step("restore the owner", func() { restore(one) }, false)
	p.step("close the child, restore the rest", func() { child.Close(); restore(two) })
}

func native(w bellui.Window, fn func(ctx any)) {
	w.(driver.NativeWindow).RunNative(fn)
}
