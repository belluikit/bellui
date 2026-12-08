package colorprofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"runtime"
	"testing"
)

// #1816: a small file that declares huge dimensions is refused before it is
// decoded. image.Decode allocates the whole image from the header, so a few
// hundred bytes declaring 20000x20000 allocated 1.6 GB.
func TestDecode_refusesHugeDimensions(t *testing.T) {
	data := pngDeclaring(t, 20000, 20000)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	img, err := Decode(data)
	runtime.ReadMemStats(&after)

	if !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("Decode of a %d-byte file declaring 20000x20000 returned %v, want ErrImageTooLarge", len(data), err)
	}
	if img != nil {
		t.Fatal("Decode returned an image along with the error")
	}
	if n := after.TotalAlloc - before.TotalAlloc; n > 16<<20 {
		t.Fatalf("Decode allocated %d bytes refusing it", n)
	}
}

// An image within the cap decodes as before.
func TestDecode_withinCap(t *testing.T) {
	img, err := Decode(pngDeclaring(t, 3, 2))
	if err == nil {
		// The declared size matches no pixel data, so an error is expected;
		// it must not be the cap's.
		t.Fatalf("decoded %v from a truncated file", img.Bounds())
	}
	if errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("a 3x2 image was refused as too large")
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	img, err = Decode(buf.Bytes())
	if err != nil || img.Bounds().Dx() != 3 || img.Bounds().Dy() != 2 {
		t.Fatalf("Decode of a valid 3x2 PNG: %v, %v", img, err)
	}
}

// pngDeclaring returns a valid 1x1 RGBA PNG whose header says w x h. Its pixel
// data stays that of the 1x1 image, so the file is a few dozen bytes.
func pngDeclaring(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	// 8-byte signature, then IHDR: length (4), type (4), width, height, ...
	binary.BigEndian.PutUint32(b[16:], w)
	binary.BigEndian.PutUint32(b[20:], h)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return b
}
