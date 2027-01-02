//go:build !wasm

package mobile

import (
	"image/color"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/theme"
)

// setSystemBarIcons is replaceable in tests.
var setSystemBarIcons = app.SetSystemBarIcons

// syncSystemBars has the system draw its status and navigation bar icons dark on a
// light theme and light on a dark one. Bellui draws the theme's background under
// them, and the system would follow its own dark mode, which an app's theme need
// not (#2366). It runs with each frame, so a theme that changes takes them along.
func (d *driver) syncSystemBars() {
	dark := isLightColor(theme.Color(theme.ColorNameBackground))
	if d.barIconsSet && d.barIconsDark == dark {
		return
	}
	d.barIconsSet, d.barIconsDark = true, dark
	setSystemBarIcons(dark)
}

// isLightColor reports whether black reads better on c than white does: its
// relative luminance is above the one where both have the same contrast, as WCAG
// defines them.
func isLightColor(c color.Color) bool {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	// Squaring is close enough to sRGB's curve for this.
	lin := func(v uint8) float64 { f := float64(v) / 255; return f * f }
	return 0.2126*lin(n.R)+0.7152*lin(n.G)+0.0722*lin(n.B) > 0.179
}
