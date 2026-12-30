package tiles

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/color/palette"
	"image/jpeg"
	"image/png"
	"io"
	"runtime"
	"testing"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// The cache holds at most maxTiles tiles, dropping the least recently used.
// It counted tiles but never dropped one, so memory grew with every tile a
// map ever showed (#1824).
func TestCache_EvictsLeastRecentlyUsed(t *testing.T) {
	c := NewCache("http://127.0.0.1:1/{z}/{x}/{y}.png", nil)
	c.maxTiles = 3
	tile := func(x int) coord.TileCoord { return coord.TileCoord{Z: 1, X: x} }
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))

	c.Seed(tile(0), img)
	c.Seed(tile(1), img)
	c.Seed(tile(2), img)
	if got, _ := c.lookup(tile(0)); got == nil { // 0 is now the most recently used
		t.Fatal("tile 0 not cached")
	}
	c.Seed(tile(3), img)

	if n := c.Len(); n != 3 {
		t.Fatalf("Len = %d, want 3", n)
	}
	if _, ok := c.lookup(tile(1)); ok {
		t.Error("tile 1, the least recently used, was not dropped")
	}
	for _, x := range []int{0, 2, 3} {
		if _, ok := c.lookup(tile(x)); !ok {
			t.Errorf("tile %d was dropped", x)
		}
	}

	for x := 4; x < 100; x++ {
		c.Seed(tile(x), img)
	}
	if n := c.Len(); n != 3 {
		t.Fatalf("after 100 tiles, Len = %d, want 3", n)
	}
}

// pngDeclaring is a valid 1×1 PNG whose header claims w×h pixels.
func pngDeclaring(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	// The IHDR chunk follows the 8-byte signature: length, type, data, CRC.
	binary.BigEndian.PutUint32(b[16:], w)
	binary.BigEndian.PutUint32(b[20:], h)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return b
}

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

// paddedPNG is a valid 1×1 PNG carrying an ancillary chunk of n bytes, which
// a decoder skips: a small image in a large body.
func paddedPNG(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	chunk := make([]byte, 12+n)
	binary.BigEndian.PutUint32(chunk, uint32(n))
	copy(chunk[4:], "teXt") // ancillary, private: decoders skip it
	binary.BigEndian.PutUint32(chunk[8+n:], crc32.ChecksumIEEE(chunk[4:8+n]))
	const afterIHDR = 8 + 25 // the signature, then IHDR's length, type, 13 bytes and CRC
	return append(append(append([]byte{}, b[:afterIHDR]...), chunk...), b[afterIHDR:]...)
}

// A tile declaring a huge image is refused before the decoder allocates it,
// and a body over maxTileBytes is refused before it is decoded (#1824).
func TestDecodeTile_Limits(t *testing.T) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := decodeTile(bytes.NewReader(pngDeclaring(t, 20000, 20000)))
	runtime.ReadMemStats(&after)
	if err == nil {
		t.Error("a tile declaring 20000×20000 pixels was decoded")
	}
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 16<<20 {
		t.Errorf("refusing a 20000×20000 tile allocated %d MB", grew>>20)
	}

	if _, err := decodeTile(bytes.NewReader(paddedPNG(t, 1<<20))); err != nil {
		t.Fatalf("a 1 MB tile: %v", err)
	}
	if _, err := decodeTile(bytes.NewReader(paddedPNG(t, maxTileBytes))); err == nil {
		t.Error("a tile body over maxTileBytes was accepted")
	}

	// A server streaming far more than a tile is read only up to the limit.
	body := &countingReader{r: io.LimitReader(zeros{}, 100<<20)}
	if _, err := decodeTile(body); err == nil {
		t.Error("a 100 MB body was accepted")
	}
	if body.n > maxTileBytes+1 {
		t.Errorf("refusing a 100 MB body read %d MB of it", body.n>>20)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 512, 512))); err != nil {
		t.Fatal(err)
	}
	if img, err := decodeTile(&buf); err != nil || img.Bounds().Dx() != 512 {
		t.Errorf("a 512×512 tile: %v", err)
	}
}

// decodeTile copies a tile with one draw.Draw, with the same pixels the
// per-pixel Set loop it replaces gave.
func TestDecodeTile_SamePixelsAsSetLoop(t *testing.T) {
	r := image.Rect(0, 0, 16, 16)
	translucent := image.NewNRGBA(r)
	paletted := image.NewPaletted(r, append(palette.Plan9[:200:200], color.NRGBA{200, 10, 10, 128}, color.Transparent))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			translucent.SetNRGBA(x, y, color.NRGBA{uint8(x * 16), uint8(y * 16), 99, uint8(x*y + 1)})
			paletted.SetColorIndex(x, y, uint8((x*16+y)%len(paletted.Palette)))
		}
	}
	encodings := map[string]func(*bytes.Buffer) error{
		"translucent png": func(b *bytes.Buffer) error { return png.Encode(b, translucent) },
		"paletted png":    func(b *bytes.Buffer) error { return png.Encode(b, paletted) },
		"jpeg":            func(b *bytes.Buffer) error { return jpeg.Encode(b, translucent, nil) },
	}
	for name, encode := range encodings {
		var buf bytes.Buffer
		if err := encode(&buf); err != nil {
			t.Fatal(err)
		}
		src, _, err := image.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		want := image.NewNRGBA(src.Bounds())
		for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
			for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
				want.Set(x, y, src.At(x, y))
			}
		}
		got, err := decodeTile(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("%s: pixels differ from the Set loop's", name)
		}
	}
}
