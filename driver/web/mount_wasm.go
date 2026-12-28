package web

import (
	"fmt"
	"syscall/js"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// Mounted is a widget that Mount put in a page.
//
// Since: 2.0
type Mounted struct {
	in driver.Mounted
}

// Mount shows content in element, after what the element holds already. Any
// number of widgets can be mounted, before the app runs and after, and each has
// its own focus and pop-ups.
//
//	func main() {
//		a := app.New()
//		page := js.Global().Get("document")
//		web.Mount(page.Call("getElementById", "chart"), chart)
//		web.Mount(page.Call("getElementById", "form"), form)
//		a.Run()
//	}
//
// The page decides how wide the content is, and the content how tall: the page
// moves what follows. The page shows behind the content, which is light or dark
// as the page is there. That is the CSS color-scheme in force for the element,
// so a page with a dark background has to declare it, or the app has to call
// SetTheme.
//
// The page keeps its keys, its focus order and its wheel. Tab goes through the
// content on its way through the page, and a turn of the wheel that nothing in
// the content scrolls with scrolls the page. The content gets the keyboard when
// the user clicks it or tabs to it, or from RequestFocus on its Window.
//
// A page may take the element out and put it back. While it is out, the content
// keeps its state, and the memory it is drawn with is freed. Call Unmount if the
// element won't come back, which frees the rest. If neither the page nor the app
// holds the element any more, the browser usually finds out in time, and the
// content is unmounted then. Closing the last mounted widget doesn't quit the
// app.
//
// With no such element, Mount logs an error, and the result does nothing.
//
// Call it on the main goroutine, as anything that touches widgets.
//
// Since: 2.0
func Mount(element js.Value, content core.CanvasObject) *Mounted {
	d := bellui.CurrentApp().Driver()
	m, ok := d.(driver.Mounter)
	if !ok {
		bellui.LogError(fmt.Sprintf("Cannot mount a widget: the %T driver has no web page", d), nil)
		return &Mounted{}
	}
	return &Mounted{in: m.Mount(element, content)}
}

// SetContent shows other content in the same place.
//
// Since: 2.0
func (m *Mounted) SetContent(content core.CanvasObject) {
	if m.in != nil {
		m.in.SetContent(content)
	}
}

// SetTheme gives the content and its pop-ups a theme of their own. With nil they
// use the app's again, light or dark as the page is.
//
// Since: 2.0
func (m *Mounted) SetTheme(t bellui.Theme) {
	if m.in != nil {
		m.in.SetTheme(t)
	}
}

// Unmount takes the content off the page and leaves the element. The content
// can be mounted again. Calling it twice does nothing more.
//
// Since: 2.0
func (m *Mounted) Unmount() {
	if m.in != nil {
		m.in.Unmount()
	}
}

// Window is the window the content is in, which a dialog needs as its parent.
// It has the size of the content, and closing it unmounts. It is nil once
// unmounted.
//
// Since: 2.0
func (m *Mounted) Window() bellui.Window {
	if m.in == nil {
		return nil
	}
	return m.in.Window()
}
