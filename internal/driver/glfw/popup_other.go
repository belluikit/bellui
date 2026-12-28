//go:build !wasm || gl

package glfw

import "github.com/belluikit/bellui/v2/geo"

// Pop-ups stay in their canvas, except on a web page (popup_wasm.go). A WebGL
// build keeps them there on a page too: a WebGL context draws on one canvas.

func (c *glCanvas) pageRoom() (geo.Rectangle, bool) { return geo.Rectangle{}, false }
func (c *glCanvas) pageArea() (geo.Rectangle, bool) { return geo.Rectangle{}, false }
func (c *glCanvas) popUpsApart() bool               { return false }
func (c *glCanvas) popUpShownAt(geo.Position) bool  { return false }

func (w *window) paintPopUps()     {}
func (w *window) dropPopUpCanvas() {}
