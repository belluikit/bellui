//go:build wasm

package glfw

import (
	"image/color"
	"log"
	"os"
	"strings"
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/glfw-js"
)

// redrawLog counts how often it is brought up to date.
type redrawLog struct {
	widget.BaseWidget
	redrawn int
}

func (l *redrawLog) CreateRenderer() core.WidgetRenderer {
	return &redrawLogRenderer{WidgetRenderer: widget.NewSimpleRenderer(canvas.NewRectangle(color.White)), l: l}
}

type redrawLogRenderer struct {
	core.WidgetRenderer
	l *redrawLog
}

func (r *redrawLogRenderer) Refresh() { r.l.redrawn++ }

// dragOutLog can be dragged out of the page.
type dragOutLog struct {
	*canvas.Rectangle
	start func()
	data  desktop.DragData
}

func (d *dragOutLog) Dragged(*event.DragEvent) {}
func (d *dragOutLog) DragEnd()                 {}
func (d *dragOutLog) DragOutData() (desktop.DragData, bool) {
	d.start()
	return d.data, true
}

// fromBrowser runs f in a callback of the browser's, with this goroutine as the main
// one, which takes what is posted to it as the loop does. It returns what was logged.
func fromBrowser(f func()) string {
	var logged strings.Builder
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	done := make(chan struct{})
	cb := js.FuncOf(func(js.Value, []js.Value) any {
		defer close(done)
		f()
		return nil
	})
	defer cb.Release()
	js.Global().Call("setTimeout", cb, 0)
	for {
		select {
		case <-done:
			return logged.String()
		case q := <-funcQueue.Out():
			q.f()
			funcQueue.pending.Add(-1)
			if q.done != nil {
				q.done <- struct{}{}
			}
		}
	}
}

// The browser waits for the answer of a listener, so what one asks the object tree
// changes no widget, though some wait to be laid out (#2349). One that did waited for
// the main goroutine, and the app hung.
func TestBrowser_ListenersChangeNoWidget(t *testing.T) {
	was := own.SetRule(nil) // as in an app: the main goroutine alone owns the widgets
	t.Cleanup(func() { own.SetRule(was) })
	thread.AsMain(func() { listenersChangeNoWidget(t) })
}

func listenersChangeNoWidget(t *testing.T) {
	require.NoError(t, glfw.Init(nil))
	el := js.Global().Get("document").Call("createElement", "canvas")
	el.Get("style").Set("cssText", "position:fixed;left:0;top:0;width:200px;height:200px")
	js.Global().Get("document").Get("body").Call("appendChild", el)
	t.Cleanup(func() { el.Call("remove") })

	waiting := &redrawLog{}
	waiting.ExtendBaseWidget(waiting)
	label, fill := widget.NewLabel("here"), canvas.NewRectangle(color.White)
	inGhost := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
	inGhost.SetMinSize(geo.NewSquareSize(20))
	source := &dragOutLog{Rectangle: canvas.NewRectangle(color.White), start: func() {}}
	source.data = desktop.DragData{Text: "out", DragImageObject: container.NewStack(inGhost)}
	last := widget.NewButton("last", nil)
	lower := container.NewVBox(waiting, label, fill, last)
	rows := container.NewGridWithRows(2, source, lower)

	w := keyWindow()
	w.driver = &gLDriver{}
	w.mount = &mounted{canvas: el, w: w}
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	view, err := w.createViewport(200, 200)
	require.NoError(t, err)
	w.viewport = view
	w.canvas.SetContent(rows)
	w.canvas.Resize(geo.NewSquareSize(200))
	installNativeDragOut(w)

	// during sends an event while widgets wait to be brought up to date.
	during := func(what string, send func()) {
		waiting.Refresh()
		lower.Refresh()
		before := waiting.redrawn
		logged := fromBrowser(send)
		assert.Equal(t, before, waiting.redrawn, "%s redrew a widget", what)
		assert.NotContains(t, logged, "GUI call thread", what)
		_ = waiting.Size()
		assert.Greater(t, waiting.redrawn, before, "%s: nothing waited, so this showed nothing", what)
	}
	dispatch := func(class, name string, y int, more map[string]any) js.Value {
		init := map[string]any{"clientX": 50, "clientY": y, "bubbles": true, "cancelable": true}
		for k, v := range more {
			init[k] = v
		}
		ev := js.Global().Get(class).New(name, init)
		el.Call("dispatchEvent", ev)
		return ev
	}
	press := func(y int) func() { return func() { dispatch("MouseEvent", "mousedown", y, nil) } }
	startDrag := func() (text string) {
		to := js.Global().Get("DataTransfer").New()
		dispatch("DragEvent", "dragstart", 50, map[string]any{"dataTransfer": to})
		return to.Call("getData", "text/plain").String()
	}

	during("a press", press(50))
	assert.True(t, el.Get("draggable").Bool(), "the press is on what can be dragged out")
	during("the start of a drag", func() { assert.Equal(t, "out", startDrag()) })
	assert.Equal(t, geo.NewSquareSize(20), inGhost.Size(), "the picture of the drag was laid out")

	// What the app does there is its own doing, and it may use widgets.
	source.start = func() {
		label.SetText("dragged")
		fill.SetFillColor(color.Black)
		assert.NotZero(t, label.Size())
	}
	logged := fromBrowser(func() { press(50)(); assert.Equal(t, "out", startDrag()) })
	assert.NotContains(t, logged, "GUI call thread", "the app's DragOutData")
	assert.Equal(t, "dragged", label.Text())

	source.start = func() {}

	// The browser starts no drag from a press that was cancelled, and glfw-js cancels
	// them. It also keeps the release that ends the drag for itself.
	cancelled, ups := true, 0
	release := js.FuncOf(func(js.Value, []js.Value) any { ups++; return nil })
	defer release.Release()
	el.Call("addEventListener", "mouseup", release)
	during("a press that starts a drag", func() {
		cancelled = dispatch("MouseEvent", "mousedown", 50, nil).Get("defaultPrevented").Bool()
	})
	assert.False(t, cancelled)
	during("the end of a drag", func() { startDrag(); dispatch("DragEvent", "dragend", 50, nil) })
	assert.Equal(t, 1, ups, "the button is let go of")

	during("a press elsewhere", press(150))
	during("a press that starts none", func() {
		cancelled = dispatch("MouseEvent", "mousedown", 150, nil).Get("defaultPrevented").Bool()
	})
	assert.True(t, cancelled, "other presses stay the app's alone")
	assert.False(t, el.Get("draggable").Bool())

	asked := false
	during("the wheel", func() {
		ev := dispatch("WheelEvent", "wheel", 50, map[string]any{"deltaY": 100})
		asked = !ev.Get("defaultPrevented").Bool()
	})
	assert.True(t, asked, "nothing scrolls here, so the turn is the page's")
	w.canvas.Focus(last)
	// The page of a test has no focus of its own to give, so no event comes of itself.
	fromBrowser(func() { dispatch("FocusEvent", "focusin", 0, nil) })
	require.Same(t, view, glfw.ActiveWindow())
	during("Tab", func() {
		ev := dispatch("KeyboardEvent", "keydown", 0, map[string]any{"key": "Tab", "code": "Tab", "keyCode": 9})
		assert.False(t, ev.Get("defaultPrevented").Bool(), "the last widget has the focus, so Tab goes on to the page")
	})

	// Nobody has seen the new button, so it can't be what was pressed.
	rows.Add(widget.NewButton("new", nil))
	during("a press before new content is drawn", press(50))
}
