//go:build wasm

package driver

import (
	"syscall/js"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
)

// Mounter is a driver that shows widgets in elements of a web page. Package
// driver/web is its public face.
type Mounter interface {
	Mount(element js.Value, content core.CanvasObject) Mounted
}

// Mounted is a widget a Mounter shows in an element.
type Mounted interface {
	SetContent(core.CanvasObject)
	SetTheme(bellui.Theme)
	Unmount()
	Window() bellui.Window
}
