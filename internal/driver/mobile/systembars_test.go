//go:build !wasm

package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
)

type barTheme struct {
	bellui.Theme
	bg color.Color
}

func (b *barTheme) Color(n bellui.ThemeColorName, v bellui.ThemeVariant) color.Color {
	if n == theme.ColorNameBackground {
		return b.bg
	}
	return b.Theme.Color(n, v)
}

// The system's bar icons follow the theme's background, and the system is asked
// only when that changes (#2366).
func TestSyncSystemBars(t *testing.T) {
	prev, th := setSystemBarIcons, bellui.CurrentApp().Settings().Theme()
	t.Cleanup(func() {
		setSystemBarIcons = prev
		bellui.CurrentApp().Settings().SetTheme(th)
	})
	var asked []bool
	setSystemBarIcons = func(dark bool) { asked = append(asked, dark) }

	d := &driver{}
	for _, bg := range []color.Color{
		color.White,
		color.NRGBA{R: 0xfe, G: 0xf7, B: 0xff, A: 0xff},
		color.Black,
		color.NRGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff},
		color.NRGBA{R: 0xff, G: 0xd6, A: 0xff}, // a yellow
		color.NRGBA{B: 0xff, A: 0xff},
	} {
		bellui.CurrentApp().Settings().SetTheme(&barTheme{th, bg})
		d.syncSystemBars()
		d.syncSystemBars()
	}
	assert.Equal(t, []bool{true, false, true, false}, asked)
}
