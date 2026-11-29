package colorprofile

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// colorSyncCase is an image file whose conversion to sRGB is checked against
// macOS ColorSync. The reference, testdata/<ref>.colorsync-srgb.png, holds
// what ColorSync made of the input (sips --matchTo the sRGB profile), stored
// as plain pixels.
type colorSyncCase struct {
	name, ref string
	input     func(t *testing.T) []byte
	// minChanged is how many pixels ColorSync must change, so the fixture
	// exercises the conversion rather than passing it through.
	minChanged int
}

func testdataFile(name string) func(t *testing.T) []byte {
	return func(t *testing.T) []byte {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
}

func built(b []byte) func(*testing.T) []byte { return func(*testing.T) []byte { return b } }

// grayRamp holds the 256 grey levels.
func grayRamp() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, 16, 16))
	for i := range img.Pix {
		img.Pix[i] = uint8(i)
	}
	return img
}

func cicpChunk(primaries, transfer, matrix, fullRange byte) []byte {
	return pngChunk("cICP", []byte{primaries, transfer, matrix, fullRange})
}

func colorSyncCases() []colorSyncCase {
	grid := gridImage()
	cs := []colorSyncCase{
		// Three RGB profiles: Display P3, Adobe RGB, and Rec. 2020 primaries
		// with a sampled 1024-point curve (#802). The inputs are committed.
		{name: "p3", ref: "grid-p3", input: testdataFile("grid-p3.png"), minChanged: 600},
		{name: "adobergb", ref: "grid-adobergb", input: testdataFile("grid-adobergb.png"), minChanged: 600},
		{name: "rec2020table", ref: "grid-rec2020table", input: testdataFile("grid-rec2020table.png"), minChanged: 600},

		// Greyscale profiles, one per curve type (#813).
		{name: "gray-gamma22", ref: "gray-gamma22", input: built(withPNGChunks(grayRamp(), iccpChunk(grayICC(gammaTag(2.2))))), minChanged: 100},
		{name: "gray-para18", ref: "gray-para18", input: built(withPNGChunks(grayRamp(), iccpChunk(grayICC(paraTag(0, 1.8))))), minChanged: 200},
		{name: "gray-table10", ref: "gray-table10", input: built(withPNGChunks(grayRamp(), iccpChunk(grayICC(tableTag(256, func(x float64) float64 { return x }))))), minChanged: 200},
	}

	// PNG cICP, each standard-range combination ImageIO reads (#813). sRGB
	// itself, primaries 1 with transfer 13, is not converted at all.
	for _, c := range [][2]byte{{1, 1}, {1, 8}, {9, 8}, {9, 13}, {9, 14}, {9, 15}, {12, 8}, {12, 13}} {
		name := "cicp-" + itoa(c[0]) + "-" + itoa(c[1])
		cs = append(cs, colorSyncCase{name: name, ref: name, input: built(withPNGChunks(grid, cicpChunk(c[0], c[1], 0, 1))), minChanged: 500})
	}
	return append(cs,
		// A cICP chunk wins over iCCP whichever comes first, and one Bellui
		// does not convert (DCI-P3 primaries, 11) leaves iCCP to be used.
		colorSyncCase{name: "cicp-before-iccp", ref: "cicp-12-13", input: built(withPNGChunks(grid, cicpChunk(12, 13, 0, 1), iccpChunk(adobeRGB.icc()))), minChanged: 500},
		colorSyncCase{name: "cicp-after-iccp", ref: "cicp-12-13", input: built(withPNGChunks(grid, iccpChunk(adobeRGB.icc()), cicpChunk(12, 13, 0, 1))), minChanged: 500},
		colorSyncCase{name: "unconverted-cicp-then-iccp", ref: "grid-p3", input: built(withPNGChunks(grid, cicpChunk(11, 13, 0, 1), iccpChunk(p3.icc()))), minChanged: 600},
		// ImageIO ignores the matrix coefficients, which must be 0 in a PNG.
		colorSyncCase{name: "cicp-matrix-ignored", ref: "cicp-12-13", input: built(withPNGChunks(grid, cicpChunk(12, 13, 1, 1))), minChanged: 500},
	)
}

func itoa(b byte) string {
	if b < 10 {
		return string(rune('0' + b))
	}
	return string(rune('0'+b/10)) + string(rune('0'+b%10))
}

// The conversion matches an independent colour engine: every channel of
// every case agrees with ColorSync within one 8-bit step (#802, #813).
func TestToSRGB_MatchesColorSync(t *testing.T) {
	for _, c := range colorSyncCases() {
		t.Run(c.name, func(t *testing.T) {
			in := c.input(t)
			want, err := os.ReadFile(filepath.Join("testdata", c.ref+".colorsync-srgb.png"))
			if err != nil {
				t.Fatal(err)
			}
			p, ok, err := FromImageFile(in)
			if !ok || err != nil {
				t.Fatalf("no profile read: ok=%v err=%v", ok, err)
			}
			src := decodePNG(t, in)
			got := ToSRGB(src, p)
			if _, gray := src.(*image.Gray); gray {
				if _, ok := got.(*image.Gray); !ok {
					t.Errorf("a greyscale image converted to %T, want *image.Gray", got)
				}
			}
			ref := decodePNG(t, want)
			if ref.Bounds() != src.Bounds() {
				t.Fatalf("reference is %v, input %v", ref.Bounds(), src.Bounds())
			}

			changed := 0
			b := src.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					g := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
					r := color.NRGBAModel.Convert(ref.At(x, y)).(color.NRGBA)
					s := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
					if r != s {
						changed++
					}
					if absDiff(g.R, r.R) > 1 || absDiff(g.G, r.G) > 1 || absDiff(g.B, r.B) > 1 || g.A != r.A {
						t.Errorf("pixel %v: converted to %v, ColorSync gives %v", s, g, r)
					}
				}
			}
			if changed < c.minChanged {
				t.Errorf("ColorSync changed only %d of %d colours: the fixture does not exercise the conversion", changed, b.Dx()*b.Dy())
			}
		})
	}
}

// TestRegenerateColorSyncReferences remakes testdata's references with macOS
// ColorSync. It runs only when asked:
//
//	BELLUI_COLORSYNC_REGEN=1 go test -run TestRegenerateColorSyncReferences ./internal/colorprofile
//
// A case whose ref is another case's is not written twice; it checks that
// ColorSync agrees the two inputs mean the same.
func TestRegenerateColorSyncReferences(t *testing.T) {
	if os.Getenv("BELLUI_COLORSYNC_REGEN") == "" {
		t.Skip("set BELLUI_COLORSYNC_REGEN=1 to regenerate the ColorSync references")
	}
	if runtime.GOOS != "darwin" {
		t.Fatal("the references come from macOS ColorSync")
	}
	const srgb = "/System/Library/ColorSync/Profiles/sRGB Profile.icc"
	dir := t.TempDir()
	made := map[string][]byte{}
	for _, c := range colorSyncCases() {
		in, out := filepath.Join(dir, c.name+".png"), filepath.Join(dir, c.name+".srgb.png")
		if err := os.WriteFile(in, c.input(t), 0o644); err != nil {
			t.Fatal(err)
		}
		if b, err := exec.Command("sips", "-s", "format", "png", "--matchTo", srgb, in, "--out", out).CombinedOutput(); err != nil {
			t.Fatalf("%s: sips: %v\n%s", c.name, err, b)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		img := decodePNG(t, data)
		plain := image.NewNRGBA(img.Bounds())
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				plain.Set(x, y, img.At(x, y))
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, plain); err != nil {
			t.Fatal(err)
		}
		if prev, ok := made[c.ref]; ok {
			if !bytes.Equal(prev, buf.Bytes()) {
				t.Errorf("%s: ColorSync converts it differently from the other case with ref %s", c.name, c.ref)
			}
			continue
		}
		made[c.ref] = buf.Bytes()
		if err := os.WriteFile(filepath.Join("testdata", c.ref+".colorsync-srgb.png"), buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: wrote %s.colorsync-srgb.png", c.name, c.ref)
	}
}
