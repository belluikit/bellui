// Package contrast picks the colour to draw on a coloured shape in.
package contrast

import (
	"image/color"
	"math"
)

// On returns black or white, whichever contrasts more with fill.
func On(fill color.Color) color.Color {
	if fill == nil {
		return color.White
	}
	r, g, b, _ := fill.RGBA()
	lin := func(c uint32) float64 {
		v := float64(c) / 0xffff
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	// Relative luminance; black text has the higher contrast ratio above
	// about 0.179, where (L+0.05)/0.05 overtakes 1.05/(L+0.05).
	if 0.2126*lin(r)+0.7152*lin(g)+0.0722*lin(b) > 0.179 {
		return color.Black
	}
	return color.White
}
