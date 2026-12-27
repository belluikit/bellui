package metadata

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
)

func TestScaleIcon(t *testing.T) {
	data, err := bellui.LoadResourceFromPath("../../theme/testdata/bellui.png")
	assert.Nil(t, err)

	assert.Equal(t, "bellui.png", data.Name())
	img, err := png.Decode(bytes.NewReader(data.Content()))
	assert.Nil(t, err)
	assert.Equal(t, 512, img.Bounds().Dx())

	smallData := ScaleIcon(data, 256)

	assert.Equal(t, "bellui-256.png", smallData.Name())
	img, err = png.Decode(bytes.NewReader(smallData.Content()))
	assert.Nil(t, err)
	assert.Equal(t, 256, img.Bounds().Dx())
}

// A Display P3 icon is converted to sRGB before it is scaled, since the
// scaled PNG carries no profile: it matches ColorSync's conversion of the
// same icon, scaled the same way (#813).
func TestScaleIcon_ConvertsDeclaredProfile(t *testing.T) {
	dir := filepath.Join("..", "colorprofile", "testdata")
	p3, err := os.ReadFile(filepath.Join(dir, "grid-p3.png"))
	require.NoError(t, err)
	ref, err := os.ReadFile(filepath.Join(dir, "grid-p3.colorsync-srgb.png"))
	require.NoError(t, err)

	got, err := png.Decode(bytes.NewReader(ScaleIcon(bellui.NewStaticResource("icon.png", p3), 9).Content()))
	require.NoError(t, err)
	want, err := png.Decode(bytes.NewReader(ScaleIcon(bellui.NewStaticResource("ref.png", ref), 9).Content()))
	require.NoError(t, err)
	raw, err := png.Decode(bytes.NewReader(ScaleIcon(bellui.NewStaticResource("raw.png", stripChunk(t, p3, "iCCP")), 9).Content()))
	require.NoError(t, err)

	require.Equal(t, 9, got.Bounds().Dx())
	unconverted := 0
	for y := range 9 {
		for x := range 9 {
			g := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			w := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			if g == color.NRGBAModel.Convert(raw.At(x, y)).(color.NRGBA) {
				unconverted++
			}
			assert.LessOrEqual(t, absDiff(g.R, w.R)+absDiff(g.G, w.G)+absDiff(g.B, w.B), 6,
				"pixel (%d,%d): scaled to %v, ColorSync's then scaled is %v", x, y, g, w)
		}
	}
	assert.Less(t, unconverted, 40, "the scaled icon is the raw pixels scaled: no conversion happened")
}

// stripChunk returns the PNG data without its chunks of type typ.
func stripChunk(t *testing.T, data []byte, typ string) []byte {
	t.Helper()
	out := append([]byte(nil), data[:8]...)
	for off := 8; off+8 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[off:]))
		if string(data[off+4:off+8]) != typ {
			out = append(out, data[off:off+12+n]...)
		}
		off += 12 + n
	}
	return out
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
