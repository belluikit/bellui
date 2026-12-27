// Command multiwindowprobe verifies mobile multi-window stack UX (pre-rebrand tracker #645, a pre-rebrand tracker #499
// follow-up): opening a second NewWindow().Show() over a visible one pushes a
// child window that covers the parent and carries a titlebar with a close (X)
// button; closing it pops back to the parent.
//
// iOS/Android have no adb-style touch injection, so on mobile the flow is driven
// on a timer: t+2 open a child, t+5 close it (Close() is exactly what the
// titlebar X button invokes via tryClose). The parent's label is updated on
// close so a screenshot confirms the pop-back actually revealed and repainted
// the parent. The "Open Child" / "Close this child" buttons drive it
// interactively.
//
// Then it checks that a closed window's GPU device is released (#1623): a child
// closed on top, one closed while another lies over it, one closed while
// hidden, and one closed by an animation's tick, in the middle of its own
// frame. The garbage collector is off meanwhile, so nothing but Close can
// release a device. It prints one "multiwindowprobe: PASS|FAIL" line per check,
// to stdout (logcat tag Bellui) and to the parent window. Last, it opens and
// closes "loops" more windows, so the process's graphics memory can be read
// from outside (adb shell dumpsys meminfo).
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/widget"
)

// loops is how many windows the memory part opens and closes.
const loops = 30

func openChild(a bellui.App) bellui.Window {
	child := a.NewWindow("Child Window")
	child.SetContent(container.NewVBox(
		widget.NewLabel("CHILD window (over parent)"),
		widget.NewLabel("tap the X in the titlebar to pop back"),
		widget.NewButton("Close this child", func() { child.Close() }),
	))
	child.Resize(geo.NewSize(400, 300))
	child.Show()
	return child
}

func main() {
	a := app.New()
	parent := a.NewWindow("Parent")
	parentLbl := widget.NewLabel("PARENT window (root)")
	parent.SetContent(container.NewVBox(
		parentLbl,
		widget.NewButton("Open Child", func() { openChild(a) }),
	))
	parent.Resize(geo.NewSize(400, 300))

	if runtime.GOOS == "ios" || runtime.GOOS == "android" {
		var child bellui.Window
		time.AfterFunc(2*time.Second, func() {
			bellui.Do(func() { child = openChild(a) })
		})
		time.AfterFunc(5*time.Second, func() {
			bellui.Do(func() {
				if child != nil {
					child.Close() // same path as the titlebar X button
				}
				// Visible proof the pop-back revealed and repainted the parent.
				parentLbl.SetText("PARENT visible again — child was closed")
			})
			go releaseChecks(a, parent, parentLbl)
		})
	}

	bellui.ShowAndRun(parent)
}

// hasDevice reports whether w's painter holds its GPU device: its canvas FBO is
// made with the device and goes with it. ok is false for a painter that can't
// say.
func hasDevice(w bellui.Window) (has, ok bool) {
	c, ok := w.Canvas().(interface{ Painter() gpu.Painter })
	if !ok {
		return false, false
	}
	p, ok := c.Painter().(interface {
		HasCanvasFBO() bool
		Release()
	})
	if !ok {
		return false, false
	}
	return p.HasCanvasFBO(), true
}

// releaseChecks runs the #1623 checks, off the main goroutine.
func releaseChecks(a bellui.App, parent bellui.Window, report *widget.Label) {
	time.Sleep(2 * time.Second)
	debug.SetGCPercent(-1)
	text := "PARENT visible again"
	say := func(line string) {
		fmt.Fprintln(os.Stdout, "multiwindowprobe: "+line)
		text += "\n" + line
		bellui.DoAndWait(func() { report.SetText(text) })
	}
	check := func(name string, want bool, w bellui.Window) {
		var has, ok bool
		bellui.DoAndWait(func() { has, ok = hasDevice(w) })
		switch {
		case !ok:
			say("FAIL " + name + ": the painter can't say (not WebGPU, or no Release)")
		case has != want:
			say(fmt.Sprintf("FAIL %s: holds a device = %v", name, has))
		default:
			say(fmt.Sprintf("PASS %s: holds a device = %v", name, has))
		}
	}
	open := func() (w bellui.Window) {
		bellui.DoAndWait(func() { w = openChild(a) })
		time.Sleep(time.Second) // a few frames
		return w
	}
	closeWin := func(w bellui.Window) {
		bellui.DoAndWait(w.Close)
		time.Sleep(500 * time.Millisecond)
	}

	top := open()
	check("top, open", true, top)
	closeWin(top)
	check("top, closed", false, top)
	check("parent, after the top closed", true, parent)

	under := open()
	over := open()
	check("under, open", true, under)
	closeWin(under)
	check("under, closed", false, under)
	check("over, after the one under it closed", true, over)
	closeWin(over)
	check("over, closed", false, over)

	hidden := open()
	bellui.DoAndWait(hidden.Hide)
	time.Sleep(500 * time.Millisecond)
	check("hidden, open", true, hidden)
	closeWin(hidden)
	check("hidden, closed", false, hidden)

	ticked := open()
	bellui.DoAndWait(func() {
		n := 0
		var anim *bellui.Animation
		anim = bellui.NewAnimation(time.Hour, func(float32) {
			if n++; n == 5 {
				anim.Stop()
				ticked.Canvas().Refresh(ticked.Content())
				ticked.Close()
			}
		})
		anim.Start()
	})
	time.Sleep(time.Second)
	check("closed by a tick in its own frame", false, ticked)
	check("parent, at the end", true, parent)

	say("loop start")
	time.Sleep(3 * time.Second) // read the memory from outside
	for range loops {
		closeWin(open())
	}
	say(fmt.Sprintf("loop done: %d windows opened and closed, no GC", loops))
	time.Sleep(10 * time.Second)
	debug.SetGCPercent(100)
	runtime.GC()
	time.Sleep(time.Second)
	runtime.GC()
	time.Sleep(2 * time.Second)
	check("parent, after GC", true, parent)
	say("end")
}
