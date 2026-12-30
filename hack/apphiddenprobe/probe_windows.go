package main

import (
	"golang.org/x/sys/windows"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	showWindow          = user32.NewProc("ShowWindow")
	getShellWindow      = user32.NewProc("GetShellWindow")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")

	showRestores []bool
	showLeaves   = []bool{false}
)

const (
	swMinimize = 6
	swRestore  = 9
)

func platformCanMinimize(bellui.Window) bool { return true }

func show(w bellui.Window, cmd uintptr) {
	native(w, func(ctx any) {
		_, _, _ = showWindow.Call(ctx.(driver.WindowsWindowContext).HWND, cmd)
	})
}

func minimize(w bellui.Window) { show(w, swMinimize) }
func restore(w bellui.Window)  { show(w, swRestore) }

func focusAnotherApp() {
	shell, _, _ := getShellWindow.Call()
	_, _, _ = setForegroundWindow.Call(shell)
}

func (p *probe) platformSteps() {}
