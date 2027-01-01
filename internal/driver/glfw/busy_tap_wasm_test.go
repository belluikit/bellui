//go:build wasm

package glfw

import (
	"image/color"
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"

	"github.com/belluikit/glfw-js"
)

// runQueue runs what is posted to the main queue, as the loop does, until the
// test ends.
func runQueue(t *testing.T) {
	stop, stopped := make(chan struct{}), make(chan struct{})
	var was func() bool
	go func() {
		defer close(stopped)
		// This goroutine owns the widgets as the loop does, beside the test's.
		id := thread.GoroutineID()
		was = own.SetRule(func() bool { return thread.GoroutineID() == id || was != nil && was() })
		for {
			select {
			case <-stop:
				return
			case f := <-funcQueue.Out():
				f.f()
				funcQueue.pending.Add(-1)
				if f.done != nil {
					f.done <- struct{}{}
				}
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-stopped
		own.SetRule(was)
	})
}

// A press released while the app was busy is a tap, and a second tap or click
// that came quickly makes a double one, though the browser can hand neither
// over before the work is done (#2081). The events are real ones, sent to the
// driver's own listeners. What waits out the busy spell is sent from a timer of
// the browser's, set for a time within the spell.
func TestBrowser_BusyApp(t *testing.T) {
	runQueue(t)
	const slow = common.TapDoubleDelay + 100*time.Millisecond // for a click too: its delay is shorter
	for name, tt := range map[string]struct {
		double bool          // press a widget that takes double taps
		held   bool          // the press is still down after the busy spell
		apart  time.Duration // between two taps, when there are two
		want   []string
	}{
		"quick tap":        {want: []string{"tap"}},
		"hold":             {held: true, want: []string{"long"}},
		"quick double tap": {double: true, apart: 200 * time.Millisecond, want: []string{"double"}},
		"two slow taps":    {double: true, apart: slow, want: []string{"tap", "tap"}},
	} {
		for _, input := range []string{"touch", "mouse"} {
			t.Run(name+", "+input, func(t *testing.T) {
				b := newBrowserInput(t, input, tt.double)
				spell := 400 * time.Millisecond // longer than a hold
				if tt.apart > 0 {
					spell = tt.apart + common.TapDoubleDelay // the first tap's timer goes off in it
				}

				b.send(true, 0)
				if tt.apart > 0 {
					b.send(false, 0)
					b.sendLater(true, tt.apart)
					b.sendLater(false, tt.apart)
				} else if !tt.held {
					b.sendLater(false, 80*time.Millisecond)
				}
				runOnMain(func() {
					for time.Since(b.start) < spell { // no sleep: that lets the browser go on
					}
				})

				time.Sleep(common.TapDoubleDelay + 200*time.Millisecond) // a second tap waits for a third
				runOnMain(func() { assert.Equal(t, tt.want, b.log.got) })
				if tt.held {
					b.send(false, time.Since(b.start))
				}
			})
		}
	}
}

// Work right after the timer, as when the app repaints after a busy spell,
// leaves the browser no time to hand over what is waiting, so the wait starts
// again.
func TestAfterBrowserTurn_BusyMeanwhile(t *testing.T) {
	var got []string
	done := make(chan struct{})
	js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
		// Input that takes the browser a few timers to hand over. It holds back
		// timers set by one another, so these take about 15 ms (#2251).
		var step js.Func
		left := 3
		step = js.FuncOf(func(js.Value, []js.Value) any {
			if left--; left > 0 {
				js.Global().Call("setTimeout", step, 0)
			} else {
				got = append(got, "input")
			}
			return nil
		})
		js.Global().Call("setTimeout", step, 0)
		return nil
	}), 0)
	afterBrowserTurn(5, func() {
		got = append(got, "after")
		close(done)
	})
	for t := time.Now(); time.Since(t) < 100*time.Millisecond; {
	}
	<-done
	assert.Equal(t, []string{"input", "after"}, got)
}

// browserInput is a window on a DOM element, and a press on it.
type browserInput struct {
	mouse  bool
	target js.Value
	log    *pressLog
	start  time.Time
	origin float64 // start, on the page's clock
}

func newBrowserInput(t *testing.T, input string, double bool) *browserInput {
	doc := js.Global().Get("document")
	b := &browserInput{mouse: input == "mouse", target: doc.Call("createElement", "canvas")}
	b.log = &pressLog{Rectangle: canvas.NewRectangle(color.White)}
	doc.Get("body").Call("append", b.target)
	t.Cleanup(func() { b.target.Call("remove") })

	var obj core.CanvasObject = b.log
	if double {
		obj = &doubleLog{Rectangle: b.log.Rectangle, log: b.log}
	}
	w := keyWindow()
	w.driver = &gLDriver{}
	w.canvas.SetContent(container.NewStack(obj))
	w.canvas.Resize(geo.NewSquareSize(200))
	w.mousePos = geo.NewPos(50, 60)

	if b.mouse {
		noteMouseButtonTimes()
		// What glfw-js does with a mouse button event.
		for name, action := range map[string]glfw.Action{"mousedown": glfw.Press, "mouseup": glfw.Release} {
			f := js.FuncOf(func(js.Value, []js.Value) any {
				go w.mouseClicked(nil, glfw.MouseButton1, action, 0)
				return nil
			})
			doc.Call("addEventListener", name, f)
			t.Cleanup(func() { doc.Call("removeEventListener", name, f) })
		}
	} else {
		w.listenForTouches(b.target)
	}
	b.start = time.Now()
	b.origin = js.Global().Get("performance").Call("now").Float()
	return b
}

// event is a press or release that the browser saw at after the start.
func (b *browserInput) event(down bool, at time.Duration) js.Value {
	names := map[bool]string{true: "pointerdown", false: "pointerup"}
	kind, init := "PointerEvent", map[string]any{"pointerType": "touch", "pointerId": 1, "bubbles": true, "clientX": 50, "clientY": 60}
	if b.mouse {
		names, kind = map[bool]string{true: "mousedown", false: "mouseup"}, "MouseEvent"
	}
	ev := js.Global().Get(kind).New(names[down], init)
	js.Global().Get("Object").Call("defineProperty", ev, "timeStamp",
		map[string]any{"value": b.origin + float64(at.Milliseconds())})
	return ev
}

func (b *browserInput) send(down bool, at time.Duration) {
	b.target.Call("dispatchEvent", b.event(down, at))
}

func (b *browserInput) sendLater(down bool, at time.Duration) {
	var f js.Func
	f = js.FuncOf(func(js.Value, []js.Value) any {
		f.Release()
		b.send(down, at)
		return nil
	})
	js.Global().Call("setTimeout", f, at.Milliseconds())
}
