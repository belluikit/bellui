//go:build (!windows || !ci) && !wasm

package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	intapp "github.com/belluikit/bellui/v2/internal/app"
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

// setPaddingTheme changes the theme's padding and runs what the driver's
// settings listener runs for a window.
func setPaddingTheme(w *window, padding float32) {
	bellui.CurrentApp().Settings().SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: padding})
	intapp.ApplyThemeTo(w.Content(), w.Canvas())
	w.canvas.applyThemeOutOfTreeObjects()
}

// assertContentFits checks that the content fills the interactive area, less
// inset on every side.
func assertContentFits(t *testing.T, w *window, inset float32) {
	t.Helper()
	pos, size := w.canvas.InteractiveArea()
	assert.Equal(t, size.Subtract(geo.NewSquareSize(2*inset)), w.Content().Size())
	assert.Equal(t, pos.AddXY(inset, inset), w.Content().Position())
}

// A theme change that alters the padding fits the content to the canvas, with
// no rotation or inset change (#2030). A child window's head grows with the
// padding too, and the content starts below it.
func Test_canvas_ThemePaddingFitsContent(t *testing.T) {
	settings := bellui.CurrentApp().Settings()
	previous := settings.Theme()
	defer settings.SetTheme(previous)

	for name, child := range map[string]bool{"primary window": false, "child window": true} {
		t.Run(name, func(t *testing.T) {
			settings.SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: 6})
			d := &driver{}
			w := d.CreateWindow("main").(*window)
			if child {
				w = d.CreateWindow("child").(*window)
			}
			w.SetContent(belluicanvas.NewRectangle(color.White))
			w.Show()
			w.canvas.Resize(geo.NewSize(500, 300))
			assertContentFits(t, w, 6)
			before, _ := w.canvas.InteractiveArea()

			for _, pad := range []float32{2, 10} {
				setPaddingTheme(w, pad)
				assertContentFits(t, w, pad)
				if child {
					after, _ := w.canvas.InteractiveArea()
					require.NotEqual(t, before, after, "the head kept its height, so this proves nothing about it")
					assert.Equal(t, w.canvas.windowHead.MinSize().Height, w.canvas.windowHead.Size().Height)
				}
			}
		})
	}
}

// SetPadded on an open window fits its content, and a child window's head
// stays a title bar that the content starts below.
func TestWindow_SetPaddedFitsContent(t *testing.T) {
	d := &driver{}
	d.CreateWindow("main")
	w := d.CreateWindow("child").(*window)
	w.SetContent(belluicanvas.NewRectangle(color.White))
	w.Show()
	w.canvas.Resize(geo.NewSize(500, 300))
	pad := theme.Padding()
	require.Positive(t, pad)
	padded, _ := w.canvas.InteractiveArea()

	w.SetPadded(false)
	assertContentFits(t, w, 0)
	bare, _ := w.canvas.InteractiveArea()
	assert.Equal(t, padded.Y-2*pad, bare.Y, "the head loses its padding and still displaces the content")

	w.SetPadded(true)
	assertContentFits(t, w, pad)
	again, _ := w.canvas.InteractiveArea()
	assert.Equal(t, padded, again)
}
