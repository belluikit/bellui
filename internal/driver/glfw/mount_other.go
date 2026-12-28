//go:build !wasm

package glfw

// A window shows a widget in an element of a web page only there
// (mount_wasm.go).

func (w *window) inPage() bool              { return false }
func (w *window) shownByPage() bool         { return true }
func (w *window) fitPage()                  {}
func (w *window) leavePage()                {}
func (w *window) presented()                {}
func (w *window) useOwnTheme() (end func()) { return func() {} }
