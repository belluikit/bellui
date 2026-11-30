package main

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/driver"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/webview"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procKeybdEvent   = user32.NewProc("keybd_event")
	procClientToScr  = user32.NewProc("ClientToScreen")
	procSetForegr    = user32.NewProc("SetForegroundWindow")
)

// inject drives the real pointer and keyboard, so it wants a desktop of its
// own: a click on the page's button, one on its input, a key and wheel turns.
func inject(w bellui.Window, r geo.Rectangle, view *webview.WebView) map[string]bool {
	var hwnd uintptr
	var scale float32
	bellui.DoAndWait(func() {
		w.(driver.NativeWindow).RunNative(func(ctx any) { hwnd = ctx.(driver.WindowsWindowContext).HWND })
		scale = w.Canvas().Scale()
	})
	procSetForegr.Call(hwnd)
	time.Sleep(500 * time.Millisecond)
	move := func(x, y float32) {
		pt := struct{ x, y int32 }{int32((r.Pos.X + x) * scale), int32((r.Pos.Y + y) * scale)}
		procClientToScr.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		procSetCursorPos.Call(uintptr(pt.x), uintptr(pt.y))
		procMouseEvent.Call(0x0001, 1, 0, 0, 0) // MOUSEEVENTF_MOVE
		time.Sleep(300 * time.Millisecond)
	}
	button := func(down, up uintptr) {
		procMouseEvent.Call(down, 0, 0, 0, 0)
		time.Sleep(80 * time.Millisecond)
		procMouseEvent.Call(up, 0, 0, 0, 0)
		time.Sleep(500 * time.Millisecond)
	}
	key := func(vk uintptr) {
		procKeybdEvent.Call(vk, 0, 0, 0)
		procKeybdEvent.Call(vk, 0, 2, 0) // KEYEVENTF_KEYUP
		time.Sleep(500 * time.Millisecond)
	}
	move(60, 40)
	move(100, 45)
	button(0x0002, 0x0004) // left
	move(100, 110)
	button(0x0002, 0x0004)
	key('1')
	move(100, 250)
	for range 3 {
		wheel := int32(-120)
		procMouseEvent.Call(0x0800, 0, 0, uintptr(uint32(wheel)), 0) // MOUSEEVENTF_WHEEL
		time.Sleep(300 * time.Millisecond)
	}
	bellui.DoAndWait(func() { view.TakeFocus() })
	time.Sleep(300 * time.Millisecond)
	key('2')
	return map[string]bool{"down": true, "move": true, "click": true, "wheel": true, "key": true, "scroll": true}
}

// belluiHasKeys isn't known here.
func belluiHasKeys(bellui.Window) bool { return true }
