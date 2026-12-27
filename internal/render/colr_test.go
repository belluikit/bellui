package render_test

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/internal/render"
	"github.com/belluikit/typesetting/font"
)

func loadTestFace(t *testing.T, name string) *font.Face {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	require.NoError(t, err)
	defer f.Close()
	face, err := font.ParseTTF(f)
	require.NoError(t, err)
	return face
}

// drawOne draws s with face on white, at size pixels per em.
func drawOne(s string, face *font.Face, size float32, fg color.Color) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, int(size*1.5), int(size*1.5)))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	(&render.Renderer{FontSize: size, Color: fg}).DrawStringAt(s, img, int(size/8), int(size*1.1), face)
	return img
}

// meanDiff is the mean absolute difference of two images' channels, 0-255.
func meanDiff(a, b *image.NRGBA) float64 {
	var sum float64
	for i := range a.Pix {
		sum += math.Abs(float64(a.Pix[i]) - float64(b.Pix[i]))
	}
	return sum / float64(len(a.Pix))
}

// Google draws Noto Color Emoji's CBDT bitmaps and its COLRv1 build from one
// artwork, so each COLRv1 glyph drawn here must look like the bitmap of the
// same emoji: the reference this renderer is checked against (#1803). At
// 109 ppem, the size of the bitmap strike, nothing is scaled. The emoji cover
// every paint the font uses: solid fills, linear and radial gradients,
// transforms, scales around a centre, nested layers, and the SRC_IN and
// SOFT_LIGHT composites (U+FE4E5, a flag).
func TestCOLRv1MatchesTheBitmapsOfTheSameArtwork(t *testing.T) {
	colr := loadTestFace(t, "NotoColorEmoji-COLRv1-subset.ttf")
	cbdt := loadTestFace(t, "NotoColorEmoji-CBDT-subset.ttf")
	const size = 109
	for _, s := range []string{"😀", "🫠", "❤", "⭐", "👾", "⏸", "\U000FE4E5", "🎦"} {
		got, want := drawOne(s, colr, size, color.Black), drawOne(s, cbdt, size, color.Black)
		d := meanDiff(got, want)
		if !assert.Less(t, d, 2.5, "%q differs from its bitmap", s) {
			writeFailed(t, s, got, want)
		}
	}
	// The comparison tells emoji apart: a different emoji is far off.
	assert.Greater(t, meanDiff(drawOne("😀", colr, size, color.Black), drawOne("🫠", cbdt, size, color.Black)), 10.0)
}

func writeFailed(t *testing.T, name string, got, want *image.NRGBA) {
	dir := filepath.Join("testdata", "failed")
	_ = os.MkdirAll(dir, 0o755)
	for suffix, img := range map[string]*image.NRGBA{"colr": got, "bitmap": want} {
		f, err := os.Create(filepath.Join(dir, "colr-"+string([]rune(name)[0:1])+"-"+suffix+".png"))
		if err == nil {
			_ = png.Encode(f, img)
			f.Close()
		}
	}
	t.Logf("wrote %s/colr-*.png", dir)
}

// A COLRv0 glyph draws its layers in order, each glyph filled with its
// palette colour, palette index 0xFFFF in the text colour. In the test font,
// A is an O in red with an I in the text colour on top.
func TestCOLRv0DrawsLayersInOrder(t *testing.T) {
	face := loadTestFace(t, "COLRv0-test.ttf")
	fg := color.NRGBA{R: 0, G: 0x60, B: 0xC0, A: 0xFF}
	red := color.NRGBA{R: 0xFF, A: 0xFF}
	const size = 80
	a := drawOne("A", face, size, fg)
	i := drawOne("I", face, size, fg) // the top layer alone, same origin

	top, below := 0, 0
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			switch {
			case i.NRGBAAt(x, y) == fg: // inside the I
				require.Equal(t, fg, a.NRGBAAt(x, y), "the I layer is on top at (%d, %d)", x, y)
				top++
			case i.NRGBAAt(x, y) == color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF} && a.NRGBAAt(x, y) != i.NRGBAAt(x, y):
				if a.NRGBAAt(x, y) == red {
					below++
				}
			}
		}
	}
	assert.Greater(t, top, 100, "pixels inside the I")
	assert.Greater(t, below, 100, "red pixels of the O layer outside the I")
}
