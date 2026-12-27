//go:build !(wasm && v2web)

package glfw

import "github.com/belluikit/bellui/geo"

const v2web = false

type popSurface struct{}

func (c *glCanvas) v2PaintPopUps(*glPaintWalk) bool { return false }

func (c *glCanvas) v2PageArea() (geo.Position, geo.Size, bool) {
	return geo.Position{}, geo.Size{}, false
}

func (w *window) v2UseTheme() func() { return func() {} }
func (w *window) v2FitHeight() bool  { return false }
