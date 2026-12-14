//go:build wasm

package glfw

import (
	"regexp"
	"strings"
	"syscall/js"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/event"
)

var (
	isMobile bool
	isMacOS  bool

	setCursor func(name string)

	// dummyEntry is the page's hidden input, whose focus brings up the soft
	// keyboard. Undefined on a page without one.
	dummyEntry js.Value

	// passwordEntry is the hidden input for password fields, made from
	// dummyEntry when the first one takes the focus and undefined until then.
	// One input can't serve both: once Chrome has seen it as a password, the
	// keyboard stays the password one after its type is set back to text.
	passwordEntry js.Value

	// imeComposing is true between an IME compositionstart and compositionend.
	// While set, charInput drops glfw-js character events so composed text is
	// not inserted twice (once via the composition events, once as plain runes).
	imeComposing bool
)

func init() {
	navigator := js.Global().Get("navigator")
	isMobile = regexp.MustCompile("Android|iPhone|iPad|iPod").
		MatchString(navigator.Get("userAgent").String())
	isMacOS = strings.Contains(navigator.Get("platform").String(), "Mac")

	document := js.Global().Get("document")
	style := document.Get("body").Get("style")
	setStyleProperty := style.Get("setProperty").Call("bind", style)
	setCursor = func(name string) {
		setStyleProperty.Invoke("cursor", name)
	}

	entry := document.Call("getElementById", "dummyEntry")
	if entry.IsNull() {
		return
	}
	dummyEntry = entry
	connectComposition(dummyEntry)
	connectInput(dummyEntry)
}

// newPasswordEntry adds a copy of the page's hidden input that is a password
// one, so the keyboard knows that the text is secret.
func newPasswordEntry() js.Value {
	entry := dummyEntry.Call("cloneNode")
	entry.Set("id", "dummyPasswordEntry")
	entry.Set("type", "password")
	entry.Set("value", "")
	// Or Chrome takes the two inputs for a sign-in form, and where the user has a
	// password saved for the site, it covers the page with an offer to use it as
	// soon as a field has the focus. It ignores "off", and "new-password" makes
	// Safari offer a password of its own.
	entry.Set("autocomplete", "one-time-code")
	dummyEntry.Call("after", entry)
	connectComposition(entry)
	connectInput(entry)
	return entry
}

// connectInput wires the text a soft keyboard enters without composing it to
// the focused widget. Android's do that in a password input, and the key press
// that goes with it names no key (keyCode 229), so this event alone has the
// text. A key press that does name its key enters nothing here: glfw-js prevents
// that.
func connectInput(entry js.Value) {
	entry.Call("addEventListener", "input", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if imeComposing || len(args) == 0 {
			return nil // the composition events have this text
		}
		text := entry.Get("value").String()
		// The widget holds the text. Emptied, the input keeps no copy of a
		// password, and its Backspace arrives as a key press.
		entry.Set("value", "")
		if text == "" || !entry.Equal(js.Global().Get("document").Get("activeElement")) {
			return nil // a browser also fills in the user name, in the other input
		}
		// Neither typed nor pasted into a password field, it is a saved password
		// the user picked, which takes the place of what is there.
		kind := args[0].Get("inputType").String()
		filled := entry.Equal(passwordEntry) && kind != "insertText" && kind != "insertFromPaste"
		runOnMainAsync(func() {
			if w := composeTargetWindow(); w != nil {
				w.processTextInput(text, filled)
			}
		})
		return nil
	}))

	// A browser that fills in an input also sends key events that are no
	// KeyboardEvent and have none of its fields, which glfw-js would panic on.
	noKey := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if args[0].Get("keyCode").IsUndefined() {
			args[0].Call("stopPropagation")
		}
		return nil
	})
	entry.Call("addEventListener", "keydown", noKey)
	entry.Call("addEventListener", "keyup", noKey)
}

// connectComposition wires the browser IME composition (preedit) events on the
// hidden input to the focused widget via the active window. The browser
// positions the candidate window against the focused input automatically, so no
// caret geometry needs to be exported.
func connectComposition(dummyEntry js.Value) {
	addListener := func(name string, fn func(data string)) {
		cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
			data := ""
			if len(args) > 0 {
				if d := args[0].Get("data"); !d.IsNull() && !d.IsUndefined() {
					data = d.String()
				}
			}
			fn(data)
			return nil
		})
		dummyEntry.Call("addEventListener", name, cb)
	}

	addListener("compositionstart", func(string) {
		imeComposing = true
	})
	addListener("compositionupdate", func(data string) {
		runOnMainAsync(func() {
			if w := composeTargetWindow(); w != nil {
				w.processCompose(&event.PreeditEvent{Text: data, CursorPos: len([]rune(data))})
			}
		})
	})
	addListener("compositionend", func(data string) {
		imeComposing = false
		// Clear the hidden input so the next composition starts empty.
		dummyEntry.Set("value", "")
		runOnMainAsync(func() {
			if w := composeTargetWindow(); w != nil {
				w.processComposeCommit(data)
			}
		})
	})
}

// composeTargetWindow resolves the window IME composition should reach.
// curWindow is set by the browser focus callback — but a page that loads
// already focused never gets a focus transition, leaving curWindow nil until
// the user switches away and back; composition silently dropped its events in
// that state (pre-rebrand tracker #674 wasm leg). The web target has exactly one real window, so
// fall back to it.
func composeTargetWindow() *window {
	if curWindow != nil {
		return curWindow
	}
	d, ok := bellui.CurrentApp().Driver().(*gLDriver)
	if !ok {
		return nil
	}
	if ws := d.windowList(); len(ws) > 0 {
		if w, ok := ws[0].(*window); ok {
			return w
		}
	}
	return nil
}

func (*glDevice) IsMobile() bool {
	return isMobile
}

func (*glDevice) SystemScaleForWindow(w bellui.Window) float32 {
	// Get the scale information from the web browser directly
	return float32(js.Global().Get("devicePixelRatio").Float())
}

func (*glDevice) hideVirtualKeyboard() {
	for _, entry := range []js.Value{dummyEntry, passwordEntry} {
		if entry.Truthy() {
			entry.Call("blur") // does nothing to the one without the focus
		}
	}
}

func (*glDevice) showVirtualKeyboard(readOnly, password bool) {
	if !dummyEntry.Truthy() {
		return
	}
	entry, other := dummyEntry, passwordEntry
	if password {
		if !passwordEntry.Truthy() {
			passwordEntry = newPasswordEntry()
		}
		entry, other = passwordEntry, dummyEntry
	}
	// Only the input in use can be reached from the page. Otherwise a phone's
	// Enter key becomes "next field" and moves to the other input, from a
	// password to the one whose keyboard learns words.
	entry.Set("tabIndex", 0)
	if other.Truthy() {
		other.Set("tabIndex", -1)
	}
	// inputMode "none" focuses the input without a soft keyboard, so a
	// hardware one keeps working on a field the user cannot change (#1922).
	mode := ""
	if readOnly {
		mode = "none"
	}
	entry.Set("inputMode", mode)
	entry.Call("focus")
}

func connectKeyboard(c *glCanvas) {
	c.OnFocus = handleKeyboard
	c.OnUnfocus = hideVirtualKeyboard
}

func isMacOSRuntime() bool {
	return isMacOS // Value depends on which OS the browser is running on.
}
