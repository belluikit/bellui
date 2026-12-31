package mobile

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
)

// TestWriteIOSAppIcon checks the AppIcon set handed to Xcode is complete:
// every file its Contents.json names exists at the size the slot needs. The
// set is compiled inside xcodebuild so the icons are signed with the app
// (#677); a missing or wrongly sized file would fail that build or ship a
// blank icon.
func TestWriteIOSAppIcon(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs sips (macOS)")
	}
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("needs sips")
	}
	setDir := filepath.Join(t.TempDir(), "AppIcon.appiconset")
	icon := filepath.Join(t.TempDir(), "icon.png")
	require.NoError(t, os.WriteFile(icon, templates.DefaultIcon, 0o600))

	require.NoError(t, writeIOSAppIcon(icon, setDir))

	var contents struct {
		Images []struct {
			Filename, Size, Scale string
		}
	}
	data, err := os.ReadFile(filepath.Join(setDir, "Contents.json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &contents))

	named := 0
	for _, img := range contents.Images {
		if img.Filename == "" {
			continue
		}
		named++
		f, err := os.Open(filepath.Join(setDir, img.Filename))
		require.NoError(t, err, "Contents.json names %s", img.Filename)
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		require.NoError(t, err)

		var pt float64
		var scale int
		_, err = fmt.Sscanf(img.Size, "%gx", &pt)
		require.NoError(t, err, img.Size)
		_, err = fmt.Sscanf(img.Scale, "%dx", &scale)
		require.NoError(t, err, img.Scale)
		want := int(pt * float64(scale))
		assert.Equal(t, want, cfg.Width, img.Filename)
		assert.Equal(t, want, cfg.Height, img.Filename)
		assertNoAlpha(t, filepath.Join(setDir, img.Filename))
	}
	assert.Equal(t, len(iosAppIconSizes), named, "every resized PNG is named by Contents.json")
}

// assertNoAlpha checks a PNG file has no alpha channel, reading the bytes
// rather than through the code under test: colour type 2 (RGB) in IHDR and
// no tRNS chunk. App Store Connect refuses a large app icon with alpha (#1725).
func assertNoAlpha(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Greater(t, len(data), 26)
	assert.Equal(t, "IHDR", string(data[12:16]), path)
	assert.Equal(t, byte(2), data[25], "%s: colour type (2 = RGB, no alpha)", path)
	assert.False(t, bytes.Contains(data, []byte("tRNS")), "%s has a tRNS chunk", path)
}

// TestWriteIOSAppIconDefaultCornerBlack checks the default icon's
// transparent corner reaches the store icon as black, the colour iOS shows
// for transparent icon areas (#1725).
func TestWriteIOSAppIconDefaultCornerBlack(t *testing.T) {
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("needs sips (macOS)")
	}
	src, err := png.Decode(bytes.NewReader(templates.DefaultIcon))
	require.NoError(t, err)
	_, _, _, a := src.At(0, 0).RGBA()
	require.Zero(t, a, "the default icon's corner is transparent, so it tests the flattening")

	setDir := filepath.Join(t.TempDir(), "AppIcon.appiconset")
	icon := filepath.Join(t.TempDir(), "icon.png")
	require.NoError(t, os.WriteFile(icon, templates.DefaultIcon, 0o600))
	require.NoError(t, writeIOSAppIcon(icon, setDir))

	f, err := os.Open(filepath.Join(setDir, "Icon_1024.png"))
	require.NoError(t, err)
	defer f.Close()
	img, err := png.Decode(f)
	require.NoError(t, err)
	r, g, b, a := img.At(0, 0).RGBA()
	assert.Equal(t, [4]uint32{0, 0, 0, 0xffff}, [4]uint32{r, g, b, a})
}

// pngWithChunk encodes img and inserts a raw chunk after IHDR.
func pngWithChunk(t *testing.T, img image.Image, typ string, data []byte) []byte {
	t.Helper()
	buf := new(bytes.Buffer)
	require.NoError(t, png.Encode(buf, img))
	enc := buf.Bytes()
	if typ == "" {
		return enc
	}
	chunk := make([]byte, 8, 12+len(data))
	binary.BigEndian.PutUint32(chunk, uint32(len(data)))
	copy(chunk[4:], typ)
	chunk = append(chunk, data...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	ihdrEnd := 8 + 8 + 13 + 4
	out := append([]byte(nil), enc[:ihdrEnd]...)
	out = append(out, chunk...)
	return append(out, enc[ihdrEnd:]...)
}

func writeTemp(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Icon.png")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}

// TestFlattenIOSIcon checks that only bellui's default icon is drawn onto
// black, and that an app's own icon with alpha is kept and reported (#1725).
// It needs no sips, so it runs on every CI leg.
func TestFlattenIOSIcon(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	t.Run("opaque RGB is used as is", func(t *testing.T) {
		icon := writeTemp(t, pngWithChunk(t, opaqueRGB(), "", nil))
		logged.Reset()
		got, err := flattenIOSIcon(icon)
		require.NoError(t, err)
		assert.Equal(t, icon, got)
		assert.Empty(t, logged.String())
	})

	for name, data := range alphaIcons(t) {
		t.Run("an app's own "+name+" icon is kept and reported", func(t *testing.T) {
			icon := writeTemp(t, data)
			logged.Reset()
			got, err := flattenIOSIcon(icon)
			require.NoError(t, err)
			assert.Equal(t, icon, got, "an app's own icon is never changed")
			assert.Contains(t, logged.String(), icon)
			assert.Contains(t, logged.String(), "store build (bellui release) refuses it")
		})
	}

	t.Run("the default icon is flattened without a report", func(t *testing.T) {
		icon := writeTemp(t, templates.DefaultIcon)
		logged.Reset()
		got, err := flattenIOSIcon(icon)
		require.NoError(t, err)
		require.NotEqual(t, icon, got)
		t.Cleanup(func() { os.RemoveAll(filepath.Dir(got)) })
		assertNoAlpha(t, got)
		assert.Empty(t, logged.String(), "the default icon is already announced by bellui package")
	})

	t.Run("not a PNG is an error naming the icon", func(t *testing.T) {
		icon := writeTemp(t, []byte("GIF89a"))
		_, err := flattenIOSIcon(icon)
		require.Error(t, err)
		assert.Contains(t, err.Error(), icon)
	})
}

// TestCheckIOSStoreIcon checks a store build refuses each way a PNG carries
// alpha, naming the icon, and passes an opaque icon and bellui's default
// (#1725).
func TestCheckIOSStoreIcon(t *testing.T) {
	assert.NoError(t, CheckIOSStoreIcon(writeTemp(t, pngWithChunk(t, opaqueRGB(), "", nil))), "opaque RGB")
	assert.NoError(t, CheckIOSStoreIcon(writeTemp(t, templates.DefaultIcon)), "the default icon is drawn onto black")
	for name, data := range alphaIcons(t) {
		icon := writeTemp(t, data)
		err := CheckIOSStoreIcon(icon)
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), icon, name)
		assert.Contains(t, err.Error(), "error 90717", name)
	}
	icon := writeTemp(t, []byte("GIF89a"))
	err := CheckIOSStoreIcon(icon)
	require.Error(t, err)
	assert.Contains(t, err.Error(), icon)
	assert.Error(t, CheckIOSStoreIcon(filepath.Join(t.TempDir(), "missing.png")))
}

// TestFlattenOntoBlack checks the composited pixels and that the colour
// profile survives, so the default icon is drawn as it looks elsewhere.
func TestFlattenOntoBlack(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	img.SetNRGBA(0, 0, color.NRGBA{})                       // transparent
	img.SetNRGBA(1, 0, color.NRGBA{R: 0xff, A: 0xff})       // opaque red
	img.SetNRGBA(2, 0, color.NRGBA{0xff, 0xff, 0xff, 0x80}) // half white
	profile := []byte("Display P3\x00\x00fake-compressed-profile")
	src := pngWithChunk(t, img, "iCCP", profile)
	chunks, err := pngChunks(src)
	require.NoError(t, err)

	data, err := flattenOntoBlack(src, chunks)
	require.NoError(t, err)
	assertNoAlpha(t, writeTemp(t, data))
	assert.True(t, bytes.Contains(data, append([]byte("iCCP"), profile...)), "the iCCP chunk is copied")
	flat, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	assert.Equal(t, color.RGBA{A: 0xff}, color.RGBAModel.Convert(flat.At(0, 0)))
	assert.Equal(t, color.RGBA{R: 0xff, A: 0xff}, color.RGBAModel.Convert(flat.At(1, 0)))
	assert.Equal(t, color.RGBA{0x80, 0x80, 0x80, 0xff}, color.RGBAModel.Convert(flat.At(2, 0)))
}

func opaqueRGB() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	return img
}

// alphaIcons are PNGs with an alpha channel, one per way of carrying it:
// RGBA (colour type 6), grey+alpha (4), and a palette with tRNS.
func alphaIcons(t *testing.T) map[string][]byte {
	t.Helper()
	rgba := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	rgba.SetNRGBA(1, 1, color.NRGBA{R: 0xff, A: 0x80})
	pal := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.NRGBA{}, color.NRGBA{G: 0xff, A: 0xff}})
	pal.Pix[3] = 1
	out := map[string][]byte{
		"RGBA":       pngWithChunk(t, rgba, "", nil),
		"palette":    pngWithChunk(t, pal, "", nil),
		"grey+alpha": greyAlphaPNG(t),
	}
	require.True(t, bytes.Contains(out["palette"], []byte("tRNS")), "the encoder wrote the palette's transparency")
	return out
}

// greyAlphaPNG writes a 1×1 PNG of colour type 4 (grey+alpha), which Go's
// encoder never produces, and checks Go's decoder reads it back.
func greyAlphaPNG(t *testing.T) []byte {
	t.Helper()
	chunk := func(typ string, data []byte) []byte {
		c := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
		c = append(append(c, typ...), data...)
		return binary.BigEndian.AppendUint32(c, crc32.ChecksumIEEE(c[4:]))
	}
	ihdr := binary.BigEndian.AppendUint32(nil, 1)
	ihdr = binary.BigEndian.AppendUint32(ihdr, 1)
	ihdr = append(ihdr, 8, 4, 0, 0, 0) // bit depth 8, colour type 4
	var idat bytes.Buffer
	z := zlib.NewWriter(&idat)
	_, err := z.Write([]byte{0, 0x80, 0x40}) // filter none, grey, alpha
	require.NoError(t, err)
	require.NoError(t, z.Close())
	out := append([]byte(nil), pngSignature...)
	out = append(out, chunk("IHDR", ihdr)...)
	out = append(out, chunk("IDAT", idat.Bytes())...)
	out = append(out, chunk("IEND", nil)...)
	img, err := png.Decode(bytes.NewReader(out))
	require.NoError(t, err)
	_, _, _, a := img.At(0, 0).RGBA()
	require.NotEqual(t, uint32(0xffff), a, "the grey+alpha pixel is translucent")
	return out
}
