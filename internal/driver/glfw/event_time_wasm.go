//go:build wasm

package glfw

import (
	"syscall/js"
	"time"
)

// domEventTime is when the browser saw ev. A busy app may get to it much later,
// so what depends on the time between two events is measured on this (#2081).
func domEventTime(ev js.Value) time.Time {
	now := time.Now()
	stamp := ev.Get("timeStamp").Float()
	age := js.Global().Get("performance").Call("now").Float() - stamp
	if stamp <= 0 || age < 0 {
		return now // not a time on the page's clock
	}
	return now.Add(-time.Duration(age * float64(time.Millisecond)))
}

// mouseButtonAt is when the browser saw the last mouse button event, until
// takeMouseButtonTime takes it.
var mouseButtonAt time.Time

var notingMouseButtons bool

// noteMouseButtonTimes keeps the time of each mouse button event for
// mouseClicked, because glfw-js's callback carries none. The listeners are in
// the capture phase, so they run before glfw-js's on the same node, and its
// callback runs before the browser can send another event.
func noteMouseButtonTimes() {
	if notingMouseButtons {
		return // once for all windows
	}
	notingMouseButtons = true
	note := js.FuncOf(func(_ js.Value, args []js.Value) any {
		mouseButtonAt = domEventTime(args[0])
		return nil
	})
	doc := js.Global().Get("document")
	doc.Call("addEventListener", "mousedown", note, true)
	doc.Call("addEventListener", "mouseup", note, true)
}

// takeMouseButtonTime is the time of the mouse button event glfw-js is
// reporting, or zero if none was noted.
func takeMouseButtonTime() time.Time {
	at := mouseButtonAt
	mouseButtonAt = time.Time{}
	return at
}
