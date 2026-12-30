//go:build wasm || js

package glfw

import (
	"runtime"
	"syscall/js"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubNativeRoot stands in for the web driver's root window. Only the
// driver.NativeWindow delegation is exercised; no other bellui.Window method
// is called.
type stubNativeRoot struct {
	bellui.Window
	ctx driver.BrowserWindowContext
}

func (r *stubNativeRoot) RunNative(f func(any)) {
	f(r.ctx)
}

// An emulated extra window must keep the web driver's identity seam (#257):
// embedding the bellui.Window interface promotes only that interface's
// methods, so without wrapInner's explicit RunNative the extra window would
// fail the driver.NativeWindow assertion and lose the browser picker. This
// locks in both the assertion and the delegation to the embedded root.
func TestWrapInner_RunNativeDelegatesToRoot(t *testing.T) {
	sentinel := js.ValueOf("wrapinner-canvas-sentinel")
	root := &stubNativeRoot{ctx: driver.BrowserWindowContext{Canvas: sentinel}}

	w := wrapInnerWindow(container.NewInnerWindow("t", canvas.NewRectangle(nil)), root, nil)

	native, ok := w.(driver.NativeWindow)
	require.True(t, ok, "an emulated extra window must satisfy driver.NativeWindow")

	var got any
	native.RunNative(func(ctx any) { got = ctx })

	bctx, ok := got.(driver.BrowserWindowContext)
	require.True(t, ok, "the delegated context must be the root's BrowserWindowContext")
	assert.True(t, bctx.Canvas.Equal(sentinel), "the extra window must report the root window's canvas")
}

// usePageInput puts the hidden input of the page template in the page, with the
// driver's listeners on it, for the length of the test.
func usePageInput(t *testing.T) {
	t.Helper()
	oldEntry, oldPassword := dummyEntry, passwordEntry
	doc := js.Global().Get("document")
	dummyEntry, passwordEntry = doc.Call("createElement", "input"), js.Undefined()
	dummyEntry.Set("id", "dummyEntry")
	doc.Get("body").Call("append", dummyEntry)
	connectComposition(dummyEntry)
	connectInput(dummyEntry)
	t.Cleanup(func() {
		dummyEntry.Call("remove")
		for _, entry := range []js.Value{spareEntry, passwordEntry} {
			if entry.Truthy() {
				entry.Call("remove")
			}
		}
		dummyEntry, passwordEntry, spareEntry, useSpare = oldEntry, oldPassword, js.Undefined(), false
		composeOwner, composeText, imeComposing = nil, "", false
		composeInput, endedInput = js.Undefined(), js.Undefined()
	})
}

// runQueued runs what the input listeners queued for the main goroutine.
func runQueued() {
	for {
		select {
		case f := <-funcQueue.Out():
			f.f()
			funcQueue.pending.Add(-1)
			continue
		default:
		}
		if funcQueue.pending.Load() == 0 {
			return
		}
		runtime.Gosched()
	}
}

func activeInput() js.Value {
	return js.Global().Get("document").Get("activeElement")
}

// A focused read-only input still focuses the page's hidden input, which a
// hardware keyboard needs, but asks for no soft keyboard (#1922).
func TestHandleKeyboard_ReadOnly(t *testing.T) {
	usePageInput(t)
	d := &glDevice{}
	for _, e := range []*widget.Entry{widget.NewEntry(), widget.NewPasswordEntry()} {
		for _, readOnly := range []bool{true, false} {
			e.SetReadOnly(readOnly)
			d.handleKeyboard(e)
			mode := ""
			if readOnly {
				mode = "none"
			}
			assert.Equal(t, "INPUT", activeInput().Get("nodeName").String())
			assert.Equal(t, mode, activeInput().Get("inputMode").String())
		}
	}
}

// A password field gets an input of its own, whose keyboard knows that the text
// is secret, also while the password is shown.
func TestHandleKeyboard_Password(t *testing.T) {
	usePageInput(t)
	d := &glDevice{}
	text, password, multi := widget.NewEntry(), widget.NewPasswordEntry(), widget.NewMultiLineEntry()
	shown := widget.NewPasswordEntry()
	shown.SetPassword(false)
	multi.SetPassword(true)

	for _, tt := range []struct {
		name  string
		entry *widget.Entry
		kind  string
	}{
		{"text first", text, "text"},
		{"password", password, "password"},
		{"text after a password", text, "text"},
		{"shown password", shown, "password"},
		{"multi-line password", multi, "password"},
		{"text again", text, "text"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d.handleKeyboard(tt.entry)
			active := activeInput()
			assert.Equal(t, tt.kind, active.Get("type").String())
			assert.Equal(t, tt.kind == "text", active.Equal(dummyEntry), "text keeps the input that was never a password")
			assert.Equal(t, 0, active.Get("tabIndex").Int())
			for _, entry := range []js.Value{dummyEntry, passwordEntry} {
				if entry.Truthy() && !entry.Equal(active) {
					assert.Equal(t, -1, entry.Get("tabIndex").Int(), "the phone's Enter key can't move to the other input")
				}
			}
		})
	}
	assert.Equal(t, "one-time-code", passwordEntry.Get("autocomplete").String())
	assert.Equal(t, 2, js.Global().Get("document").Call("querySelectorAll", "input").Length(), "the password input is made once")

	d.handleKeyboard(password)
	d.hideVirtualKeyboard()
	assert.Equal(t, "BODY", activeInput().Get("nodeName").String(), "no input keeps the focus")
}

// A calendar takes keys but never text, so it gets the page's input without a
// soft keyboard, and the next field gets one again (#2121).
func TestHandleKeyboard_Calendar(t *testing.T) {
	usePageInput(t)
	d := &glDevice{}
	d.handleKeyboard(widget.NewDatePicker(time.Time{}, nil))
	assert.Equal(t, "INPUT", activeInput().Get("nodeName").String(), "a hardware keyboard needs the input focused")
	assert.Equal(t, "none", activeInput().Get("inputMode").String())
	d.handleKeyboard(widget.NewEntry())
	assert.Empty(t, activeInput().Get("inputMode").String())
}

// The text a soft keyboard enters without composing it reaches the focused
// field, and the page keeps no copy of it.
func TestInputEvent(t *testing.T) {
	usePageInput(t)
	text, password := widget.NewEntry(), widget.NewPasswordEntry()
	w := keyWindow(container.NewVBox(text, password))
	oldWindow := curWindow
	curWindow = w
	t.Cleanup(func() { curWindow = oldWindow })
	d := &glDevice{}

	input := func(kind any, value string) {
		entry := activeInput()
		entry.Set("value", value)
		entry.Call("dispatchEvent", js.Global().Get("InputEvent").New("input", map[string]any{"inputType": kind}))
		assert.Empty(t, entry.Get("value").String())
		runQueued()
	}

	for _, e := range []*widget.Entry{text, password} {
		w.canvas.Focus(e)
		d.handleKeyboard(e)
		input("insertText", "a")
		input("insertText", "é😀")
		assert.Equal(t, "aé😀", e.Text())
		input("deleteContentBackward", "")
		assert.Equal(t, "aé😀", e.Text(), "Backspace is a key press")
		input("insertFromPaste", "b")
		assert.Equal(t, "aé😀b", e.Text())
	}

	input("", "saved") // as Chrome fills in a saved password
	assert.Equal(t, "saved", password.Text(), "in place of what was typed")
	dummyEntry.Set("value", "user")
	dummyEntry.Call("dispatchEvent", js.Global().Get("Event").New("input"))
	assert.Empty(t, dummyEntry.Get("value").String())
	assert.Zero(t, funcQueue.pending.Load(), "the user name filled in with it is not for this field")

	w.canvas.Focus(text)
	d.handleKeyboard(text)
	text.SetText("")
	input("insertText", "ab")
	input("", "c")
	assert.Equal(t, "abc", text.Text(), "only a password takes the place of what is there")

	// A word being composed comes from the composition events alone.
	imeComposing = true
	t.Cleanup(func() { imeComposing = false })
	entry := activeInput()
	entry.Set("value", "word")
	entry.Call("dispatchEvent", js.Global().Get("InputEvent").New("input", map[string]any{"inputType": "insertCompositionText"}))
	assert.Equal(t, "word", entry.Get("value").String(), "or the keyboard loses its place")
	assert.Zero(t, funcQueue.pending.Load())
}

// A word still being composed when the focus moves stays in the field it was
// typed in, and the keyboard starts a new one in the next field (#1976).
func TestComposition_FocusMoves(t *testing.T) {
	usePageInput(t)
	first, second, password := widget.NewEntry(), widget.NewEntry(), widget.NewPasswordEntry()
	deferred := widget.NewMultiLineEntry()
	deferred.SetDeferTextSync(true)
	w := keyWindow(first, second, password, deferred)
	oldWindow := curWindow
	curWindow = w
	t.Cleanup(func() { curWindow = oldWindow })
	d := &glDevice{}

	focus := func(e *widget.Entry) {
		w.canvas.Focus(e)
		e.TypedKey(&event.KeyEvent{Name: event.KeyEnd}) // as a tap after the text would
		d.handleKeyboard(e)
	}
	send := func(entry js.Value, name, data string) {
		entry.Call("dispatchEvent", js.Global().Get("CompositionEvent").New(name, map[string]any{"data": data}))
		runQueued()
	}
	compose := func(data ...string) js.Value {
		entry := activeInput()
		send(entry, "compositionstart", "")
		for _, d := range data {
			send(entry, "compositionupdate", d)
		}
		return entry
	}

	focus(first)
	typedIn := compose("S")
	d.handleKeyboard(first) // a tap on the field the word is typed in
	assert.True(t, activeInput().Equal(typedIn), "the word goes on")
	send(typedIn, "compositionupdate", "Sd")
	assert.Empty(t, first.Text(), "not finished yet")
	focus(second)
	assert.Equal(t, "Sd", first.Text(), "the word stays where it was typed")
	assert.False(t, activeInput().Equal(typedIn), "the keyboard ends its word when its input loses the focus")
	assert.Equal(t, "text", activeInput().Get("type").String())
	assert.Equal(t, 0, activeInput().Get("tabIndex").Int())
	assert.Equal(t, -1, typedIn.Get("tabIndex").Int(), "the phone's Enter key can't move back to it")
	send(typedIn, "compositionupdate", "Sd") // the browser ends it late
	send(typedIn, "compositionend", "Sd")
	assert.Equal(t, "Sd", first.Text())
	assert.Empty(t, second.Text(), "the late end is not for this field")
	assert.Nil(t, composeOwner, "nor is the late update")

	typedIn = compose("D", "Ds")
	focus(first)
	assert.Equal(t, "Ds", second.Text())
	assert.False(t, activeInput().Equal(typedIn), "back to the first input")
	send(compose("x"), "compositionend", "x")
	assert.Equal(t, "Sdx", first.Text(), "a word finished in place is typed once")

	finished := compose("y")
	send(finished, "compositionend", "y")
	focus(second)
	assert.True(t, activeInput().Equal(finished), "a finished word needs no other input")
	assert.Equal(t, "Sdxy", first.Text())
	assert.Equal(t, "Ds", second.Text())

	compose("z")
	focus(password)
	assert.Equal(t, "Dsz", second.Text(), "also when a password field comes next")
	assert.Equal(t, "password", activeInput().Get("type").String())

	focus(deferred)
	compose("w")
	w.canvas.Unfocus()
	hideVirtualKeyboard()
	assert.Equal(t, "w", deferred.Text(), "nothing focused next, and a field that syncs on focus loss is synced")
	assert.Equal(t, 3, js.Global().Get("document").Call("querySelectorAll", "input").Length(), "two text inputs and a password one")
}

// A browser that fills in an input sends key events without a key, which must
// not reach glfw-js: it panics on them, and that ends the app.
func TestInputKeyEventWithoutKey(t *testing.T) {
	usePageInput(t)
	(&glDevice{}).handleKeyboard(widget.NewPasswordEntry())
	var got []string
	doc := js.Global().Get("document")
	listener := js.FuncOf(func(_ js.Value, args []js.Value) any {
		got = append(got, args[0].Get("type").String()+" "+args[0].Get("constructor").Get("name").String())
		return nil
	})
	defer listener.Release()
	for _, name := range []string{"keydown", "keyup"} {
		doc.Call("addEventListener", name, listener)
		defer doc.Call("removeEventListener", name, listener)
		for _, kind := range []string{"Event", "KeyboardEvent"} {
			for _, entry := range []js.Value{dummyEntry, passwordEntry} {
				entry.Call("dispatchEvent", js.Global().Get(kind).New(name, map[string]any{"bubbles": true}))
			}
		}
	}
	assert.Equal(t, []string{"keydown KeyboardEvent", "keydown KeyboardEvent", "keyup KeyboardEvent", "keyup KeyboardEvent"}, got)
}
