//go:build !(darwin && !ios) && !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver"
)

// ICCCM: mapping a window withdrawn while iconic brings it back normal.
var (
	showRestores = []bool{false}
	showLeaves   []bool
)

func platformCanMinimize(w bellui.Window) (x11 bool) {
	native(w, func(ctx any) { _, x11 = ctx.(driver.X11WindowContext) })
	return x11
}

func xdotool(w bellui.Window, cmd string) {
	native(w, func(ctx any) {
		id := strconv.FormatUint(uint64(ctx.(driver.X11WindowContext).WindowHandle), 10)
		if out, err := exec.Command("xdotool", cmd, id).CombinedOutput(); err != nil {
			fmt.Printf("    xdotool %s: %v %s\n", cmd, err, out)
		}
	})
}

func minimize(w bellui.Window) { xdotool(w, "windowminimize") }
func restore(w bellui.Window)  { xdotool(w, "windowactivate") }

// focusAnotherApp opens a window of another client for a moment and activates
// it, as a window manager may not focus it by itself.
func focusAnotherApp() {
	const title = "apphiddenprobe other"
	other := exec.Command("timeout", "2", "zenity", "--info", "--title", title, "--text", title)
	other.Env = append(os.Environ(), "GDK_BACKEND=x11")
	if err := other.Start(); err != nil {
		fmt.Println("    zenity:", err)
		return
	}
	go func() {
		_ = other.Wait()
	}()
	go func() {
		out, err := exec.Command("timeout", "2", "xdotool", "search", "--sync", "--onlyvisible",
			"--name", title, "windowactivate").CombinedOutput()
		if err != nil {
			fmt.Printf("    xdotool: %v %s\n", err, out)
		}
	}()
}

func (p *probe) platformSteps() {}
