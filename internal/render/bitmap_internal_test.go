package render

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"

	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/shaping"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/math/fixed"
)

// drawGlyphBitmap draws bitmap one pixel per bitmap pixel into a fresh
// transparent image of the bitmap's size.
func drawGlyphBitmap(t *testing.T, bitmap font.GlyphBitmap) *image.NRGBA {
	t.Helper()
	r := &Renderer{PixScale: 1, Color: color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}}
	g := shaping.Glyph{
		Width:  fixed.I(bitmap.Width),
		Height: -fixed.I(bitmap.Height), // typesetting's heights grow downwards as negatives
	}
	img := image.NewNRGBA(image.Rect(0, 0, bitmap.Width, bitmap.Height))
	require.NoError(t, r.drawBitmap(g, bitmap, img, 0, 0))
	return img
}

// An emjc bitmap glyph, Apple Color Emoji's format on iOS, is drawn in its
// own colours (#1873). Before, the format fell through drawBitmap's switch
// and the glyph drew nothing.
func TestDrawBitmapEMJC(t *testing.T) {
	// A 1×1 image of the straight colour (100, 50, 20) at alpha 200. Row
	// predictor 0 (none), so each residual is a component of the colour's
	// lossless YCoCg-R form, Y = 55, Co = 80, Cg = -10; a residual byte is
	// the magnitude shifted left once, with the sign in the low bit.
	raw := []byte{
		200,          // alpha
		0,            // row predictor
		110, 160, 21, // Y, Co, Cg
	}
	// An LZFSE stream of one stored (uncompressed) block.
	stream := append([]byte("bvx-"), binary.LittleEndian.AppendUint32(nil, uint32(len(raw)))...)
	stream = append(append(stream, raw...), "bvx$"...)
	header := make([]byte, 16)
	copy(header, "emj1")
	binary.LittleEndian.PutUint16(header[8:], 1)  // width
	binary.LittleEndian.PutUint16(header[10:], 1) // height

	img := drawGlyphBitmap(t, font.GlyphBitmap{
		Data:   append(header, stream...),
		Format: font.EMJC,
		Width:  1,
		Height: 1,
	})
	assert.Equal(t, color.NRGBA{R: 100, G: 50, B: 20, A: 200}, img.NRGBAAt(0, 0))
}
