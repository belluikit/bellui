//go:build wasm

package glfw

import (
	"syscall/js"

	"github.com/belluikit/bellui/v2"
)

// Declare conformity with Clipboard interface
var _ bellui.Clipboard = clipboard{}

func NewClipboard() bellui.Clipboard {
	return clipboard{}
}

// clipboard represents the system clipboard
type clipboard struct{}

// Content returns the clipboard content, or "" where the browser doesn't let
// the page read it. A page that isn't a secure context (plain http from
// anywhere but localhost) has no Clipboard API at all (#1983).
func (c clipboard) Content() string {
	cb := jsClipboard()
	if !cb.Truthy() {
		bellui.LogError("Cannot paste: the browser gives a page that isn't served over https no clipboard", nil)
		return ""
	}

	// The calling goroutine blocks on a buffered channel, which yields to the
	// JS event loop, and the callbacks never block (pre-rebrand tracker #113).
	text := make(chan string, 1)
	read := js.FuncOf(func(_ js.Value, args []js.Value) any {
		s := ""
		if len(args) > 0 && args[0].Truthy() {
			s = args[0].String()
		}
		text <- s
		return nil
	})
	defer read.Release()
	fail := js.FuncOf(func(js.Value, []js.Value) any {
		text <- ""
		return nil
	})
	defer fail.Release()

	cb.Call("readText").Call("then", read).Call("catch", fail)
	return <-text
}

// SetContent sets the clipboard content. A page without the Clipboard API
// copies with the copy command, which browsers allow it right after a user
// action, such as the click on a menu's Copy item.
func (c clipboard) SetContent(content string) {
	if cb := jsClipboard(); cb.Truthy() {
		cb.Call("writeText", content)
		return
	}
	if !copyWithCommand(content) {
		bellui.LogError("Cannot copy: the browser refused the copy command", nil)
	}
}

// copyWithCommand puts text on the clipboard through document.execCommand. The
// copy event it fires carries the text, so nothing needs to be selected, and
// the focus stays where it is.
func copyWithCommand(text string) bool {
	doc := js.Global().Get("document")
	onCopy := js.FuncOf(func(_ js.Value, args []js.Value) any {
		args[0].Get("clipboardData").Call("setData", "text/plain", text)
		args[0].Call("preventDefault")
		return nil
	})
	defer onCopy.Release()
	doc.Call("addEventListener", "copy", onCopy)
	defer doc.Call("removeEventListener", "copy", onCopy)
	return doc.Call("execCommand", "copy").Bool()
}
