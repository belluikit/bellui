//go:build !tamago && !noos

package test_test

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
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

// A theme change that alters the padding fits a window's content to the canvas
// less the new padding, with no resize (#2030).
func TestSetTheme_PaddingFitsContentToCanvas(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: 6})

	padded, bare := a.NewWindow("padded"), a.NewWindow("bare")
	bare.SetPadded(false)
	for _, w := range []bellui.Window{padded, bare} {
		defer w.Close()
		w.SetContent(canvas.NewRectangle(color.White))
		w.Resize(geo.NewSize(500, 300))
	}
	require.Equal(t, geo.NewSize(488, 288), padded.Content().Size())

	for _, pad := range []float32{2, 10} {
		a.Settings().SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: pad})

		assert.Equal(t, geo.NewSize(500-2*pad, 300-2*pad), padded.Content().Size(), "padding %v", pad)
		assert.Equal(t, geo.NewSquareOffsetPos(pad), padded.Content().Position(), "padding %v", pad)
		assert.Equal(t, geo.NewSize(500, 300), padded.Canvas().Size(), "the window keeps its size")
		assert.Equal(t, geo.NewSize(500, 300), bare.Content().Size(), "an unpadded window has no inset to change")
	}
}

// Content a test sized and moved by hand stays there through a theme change.
func TestSetTheme_KeepsContentPlacedByHand(t *testing.T) {
	a := test.NewTempApp(t)
	w := a.NewWindow("placed")
	defer w.Close()
	w.SetContent(canvas.NewRectangle(color.White))
	w.Resize(geo.NewSize(500, 300))
	w.Content().Resize(geo.NewSize(30, 20))
	w.Content().Move(geo.NewPos(10, 15))

	a.Settings().SetTheme(&paddingTheme{Theme: theme.DefaultTheme(), padding: 2})

	assert.Equal(t, geo.NewSize(30, 20), w.Content().Size())
	assert.Equal(t, geo.NewPos(10, 15), w.Content().Position())
}
