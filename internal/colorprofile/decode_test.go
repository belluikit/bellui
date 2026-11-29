package colorprofile

import (
	"image"
	"image/color"
	"testing"
)

// Decode converts what a file declares and passes anything else through:
// it is what the clipboard and window icons decode with (#813).
func TestDecode(t *testing.T) {
	grid := gridImage()
	same := func(a, b image.Image) bool {
		for y := 0; y < 27; y++ {
			for x := 0; x < 27; x++ {
				if color.NRGBAModel.Convert(a.At(x, y)) != color.NRGBAModel.Convert(b.At(x, y)) {
					return false
				}
			}
		}
		return true
	}

	tagged := withPNGChunks(grid, iccpChunk(p3.icc()))
	got, err := Decode(tagged)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := ParseICC(p3.icc())
	if !same(got, ToSRGB(grid, p)) {
		t.Error("a Display P3 PNG was not converted from P3")
	}
	if same(got, grid) {
		t.Error("a Display P3 PNG was returned as decoded")
	}

	lab := p3.icc()
	copy(lab[20:], "Lab ")
	for name, data := range map[string][]byte{
		"no profile":           withPNGChunks(grid),
		"unsupported profile":  withPNGChunks(grid, iccpChunk(lab)),
		"JPEG with no profile": withJPEGSegments(grid),
	} {
		got, err := Decode(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if name != "JPEG with no profile" && !same(got, grid) {
			t.Errorf("%s: pixels changed", name)
		}
	}

	if _, err := Decode([]byte("not an image")); err == nil {
		t.Error("decoding garbage succeeded")
	}
}
