//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// paddingTheme is a theme with a padding of its own.
type paddingTheme struct {
	bellui.Theme
	padding float32
}

func (p *paddingTheme) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNamePadding {
		return p.padding
	}
	return p.Theme.Size(n)
}

// The content fills the canvas less the padding, below the menu bar, after a
// theme change that alters the padding and after SetPadded, with no resize
// (#2030).
func TestCanvas_PaddingChangeFitsContent(t *testing.T) {
	if onLoop(t, TestCanvas_PaddingChangeFitsContent) {
		return
	}
	for name, menu := range map[string]bool{"no menu": false, "canvas menu": true} {
		runOnLoop(t, name, func(t *testing.T) {
			w := createWindow("Test")
			content := canvas.NewRectangle(color.White)
			w.SetContent(content)
			size := geo.NewSize(500, 300)
			w.Resize(size)
			ensureCanvasSize(t, w, size)

			inLoop(func() {
				settings := bellui.CurrentApp().Settings()
				previous := settings.Theme()
				defer settings.SetTheme(previous)

				c := w.window.canvas
				if menu {
					c.setMenuOverlay(buildMenuOverlay(bellui.NewMainMenu(
						bellui.NewMenu("Test", bellui.NewMenuItem("Test", func() {}))), w.window))
					assert.Positive(t, c.menuHeight())
				}
				check := func(pad float32) {
					t.Helper()
					top := c.menuHeight()
					assert.Equal(t, geo.NewSize(500-2*pad, 300-2*pad-top), content.Size())
					assert.Equal(t, geo.NewPos(pad, pad+top), content.Position())
					if menu {
						assert.Equal(t, geo.NewSize(500, top), c.menu.Size())
					}
				}

				for _, pad := range []float32{6, 2, 10} {
					settings.SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: pad})
					c.applyThemeOutOfTreeObjects()
					check(pad)
				}
				c.SetPadded(false)
				check(0)
				c.SetPadded(true)
				check(10)
			})
		})
	}
}
