package colorprofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gridImage holds 729 colours, every mix of nine levels per channel.
func gridImage() *image.NRGBA {
	levels := []uint8{0, 32, 64, 96, 128, 160, 192, 224, 255}
	img := image.NewNRGBA(image.Rect(0, 0, 27, 27))
	i := 0
	for _, r := range levels {
		for _, g := range levels {
			for _, b := range levels {
				img.SetNRGBA(i%27, i/27, color.NRGBA{r, g, b, 255})
				i++
			}
		}
	}
	return img
}

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// Each committed fixture carries exactly the profile these tests build, so a
// change to the test profiles that is not regenerated through ColorSync shows
// up here. Adobe RGB's is a single-gamma curv tag (curveGamma).
func TestFixturesCarryTheTestProfiles(t *testing.T) {
	for name, tp := range map[string]testProfile{"p3": p3, "adobergb": adobeRGB, "rec2020table": rec2020Table} {
		data, err := os.ReadFile(filepath.Join("testdata", "grid-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		got, ok, err := FromImageFile(data)
		if !ok || err != nil {
			t.Fatalf("%s: no profile read: ok=%v err=%v", name, ok, err)
		}
		want, err := ParseICC(tp.icc())
		if err != nil {
			t.Fatal(err)
		}
		if got.toXYZ != want.toXYZ || got.trc[0].kind != want.trc[0].kind || got.trc[0].p != want.trc[0].p {
			t.Errorf("%s: the fixture's profile differs from the test profile", name)
		}
	}
	if p, _ := ParseICC(adobeRGB.icc()); p.trc[0].kind != curveGamma || p.trc[0].p[0] != 563.0/256 {
		t.Errorf("Adobe RGB's curve parsed as %+v, want a single gamma of 563/256", p.trc[0])
	}
}

// A JPEG's profile may be split over several APP2 segments, in any order.
func TestFromImageFile_JPEGProfileInSegments(t *testing.T) {
	icc := rec2020Table.icc() // over 2 KB, so 512-byte segments split it
	data := withJPEGProfile(gridImage(), icc, 512)
	p, ok, err := FromImageFile(data)
	if !ok || err != nil {
		t.Fatalf("no profile read: ok=%v err=%v", ok, err)
	}
	want, _ := ParseICC(icc)
	if p.toXYZ != want.toXYZ {
		t.Errorf("primaries %v, want %v", p.toXYZ, want.toXYZ)
	}
}

// What a PNG declares besides iCCP: sRGB, and gAMA with or without cHRM.
func TestFromImageFile_PNGChunks(t *testing.T) {
	gama := func(g uint32) []byte { return pngChunk("gAMA", binary.BigEndian.AppendUint32(nil, g)) }
	chrm := func(xy ...float64) []byte {
		var b []byte
		for _, v := range xy {
			b = binary.BigEndian.AppendUint32(b, uint32(v*100000+0.5))
		}
		return pngChunk("cHRM", b)
	}
	img := gridImage()
	for _, c := range []struct {
		name   string
		chunks [][]byte
		want   bool
	}{
		{"none", nil, false},
		{"sRGB chunk", [][]byte{pngChunk("sRGB", []byte{0})}, false},
		{"sRGB chunk wins over a P3 iCCP after it", [][]byte{pngChunk("sRGB", []byte{0}), iccpChunk(p3.icc())}, false},
		{"gAMA 1/2.2 alone is sRGB", [][]byte{gama(45455)}, false},
		{"gAMA 1.0 is linear", [][]byte{gama(100000)}, true},
		{"gAMA with P3 cHRM", [][]byte{gama(45455), chrm(0.3127, 0.3290, 0.680, 0.320, 0.265, 0.690, 0.150, 0.060)}, true},
		{"an embedded sRGB profile changes nothing", [][]byte{iccpChunk(srgbTest.icc())}, false},
		{"Display P3", [][]byte{iccpChunk(p3.icc())}, true},
		{"cICP Display P3", [][]byte{cicpChunk(12, 13, 0, 1)}, true},
		{"cICP sRGB changes nothing", [][]byte{cicpChunk(1, 13, 0, 1)}, false},
		{"cICP sRGB wins over a P3 iCCP", [][]byte{iccpChunk(p3.icc()), cicpChunk(1, 13, 0, 1)}, false},
		{"cICP PQ falls back to the sRGB chunk", [][]byte{cicpChunk(9, 16, 0, 1), pngChunk("sRGB", []byte{0})}, false},
		{"narrow-range cICP falls back to iCCP", [][]byte{cicpChunk(1, 13, 0, 0), iccpChunk(p3.icc())}, true},
		// Apple's Generic Gray Gamma 2.2 is sRGB's curve sampled, and
		// ColorSync leaves such an image unchanged.
		{"a greyscale profile with sRGB's curve changes nothing", [][]byte{iccpChunk(grayICC(tableTag(1024, func(x float64) float64 { return srgbCurve.eval(x) })))}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, ok, err := FromImageFile(withPNGChunks(img, c.chunks...))
			if err != nil {
				t.Fatal(err)
			}
			if ok != c.want {
				t.Errorf("profile read = %v, want %v", ok, c.want)
			}
		})
	}
}

// A JPEG with no ICC profile is Adobe RGB when its Exif data says so as DCF
// does (#813), and only then. The profile it gets converts the Adobe RGB grid
// as ColorSync does; ImageIO itself ignores the Exif flag, so no engine here
// checks which files carry it, and these cases follow DCF 2.0.
func TestFromImageFile_ExifAdobeRGB(t *testing.T) {
	img := gridImage()
	be, le := binary.BigEndian, binary.LittleEndian
	for _, c := range []struct {
		name string
		segs [][]byte
		want bool
	}{
		{"uncalibrated, R03", [][]byte{exifSegment(be, 0xffff, "R03")}, true},
		{"uncalibrated, R03, little-endian", [][]byte{exifSegment(le, 0xffff, "R03")}, true},
		{"sRGB, R03", [][]byte{exifSegment(be, 1, "R03")}, false},
		{"uncalibrated, R98 (DCF sRGB)", [][]byte{exifSegment(be, 0xffff, "R98")}, false},
		{"uncalibrated, no interoperability index", [][]byte{exifSegment(be, 0xffff, "")}, false},
		{"ColorSpace 2, not in the standard", [][]byte{exifSegment(be, 2, "R03")}, false},
		{"Exif cut off in the Exif IFD", [][]byte{app1(exifSegment(be, 0xffff, "R03")[4:40])}, false},
		{"Exif cut off in the interoperability IFD", [][]byte{app1(exifSegment(be, 0xffff, "R03")[4:70])}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, ok, err := FromImageFile(withJPEGSegments(img, c.segs...))
			if err != nil {
				t.Fatal(err)
			}
			if ok != c.want {
				t.Fatalf("profile read = %v, want %v", ok, c.want)
			}
			if !ok {
				return
			}
			want, _ := ParseICC(adobeRGB.icc())
			for r := range 3 {
				for col := range 3 {
					if math.Abs(p.toXYZ[r][col]-want.toXYZ[r][col]) > 1e-4 {
						t.Fatalf("primaries %v, want Adobe RGB's %v", p.toXYZ, want.toXYZ)
					}
				}
			}
			if p.trc[0].kind != want.trc[0].kind || p.trc[0].p != want.trc[0].p {
				t.Errorf("curve %+v, want Adobe RGB's %+v", p.trc[0], want.trc[0])
			}
		})
	}

	// The Exif profile on the committed Adobe RGB grid gives ColorSync's
	// conversion of it.
	src := decodePNG(t, testdataFile("grid-adobergb.png")(t))
	ref := decodePNG(t, testdataFile("grid-adobergb.colorsync-srgb.png")(t))
	p, _, _ := FromImageFile(withJPEGSegments(img, exifSegment(be, 0xffff, "R03")))
	got := ToSRGB(src, p)
	for y := 0; y < 27; y++ {
		for x := 0; x < 27; x++ {
			g := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			r := color.NRGBAModel.Convert(ref.At(x, y)).(color.NRGBA)
			if absDiff(g.R, r.R) > 1 || absDiff(g.G, r.G) > 1 || absDiff(g.B, r.B) > 1 {
				t.Errorf("pixel (%d,%d): converted to %v, ColorSync gives %v", x, y, g, r)
			}
		}
	}

	// An ICC profile wins over the Exif flag.
	p, ok, _ := FromImageFile(withJPEGSegments(img, exifSegment(be, 0xffff, "R03"), profileSegment(p3.icc())))
	if want, _ := ParseICC(p3.icc()); !ok || p.toXYZ != want.toXYZ {
		t.Errorf("Exif Adobe RGB and a P3 profile: read %v, want P3", p)
	}
}

// A cICP chunk Bellui does not convert, with nothing to fall back to, is
// reported: HDR transfers wait on #803, and a narrow-range image has no
// reference to be checked against.
func TestFromImageFile_CICPNotConverted(t *testing.T) {
	img := gridImage()
	for _, c := range []struct {
		name  string
		chunk []byte
		want  string
	}{
		{"PQ", cicpChunk(9, 16, 0, 1), "PNG cICP primaries 9, transfer 16, full range 1"},
		{"HLG", cicpChunk(9, 18, 0, 1), "transfer 18"},
		{"DCI-P3 primaries", cicpChunk(11, 13, 0, 1), "primaries 11"},
		{"gamma 2.2, which ImageIO does not read", cicpChunk(1, 4, 0, 1), "transfer 4"},
		{"narrow range", cicpChunk(12, 13, 0, 0), "full range 0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, ok, err := FromImageFile(withPNGChunks(img, c.chunk))
			if ok || !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ok=%v err=%v, want ErrUnsupported naming %q", ok, err, c.want)
			}
		})
	}
	if _, ok, err := FromImageFile(withPNGChunks(img, pngChunk("cICP", []byte{12, 13, 0}))); ok || err == nil || errors.Is(err, ErrUnsupported) {
		t.Errorf("a 3-byte cICP: ok=%v err=%v, want malformed", ok, err)
	}
}

// A linear (gAMA 1.0) image is converted: mid-grey 128 is 0.5 linear light,
// which sRGB encodes as 188.
func TestToSRGB_LinearGamma(t *testing.T) {
	data := withPNGChunks(gridImage(), pngChunk("gAMA", binary.BigEndian.AppendUint32(nil, 100000)))
	p, ok, _ := FromImageFile(data)
	if !ok {
		t.Fatal("no profile read")
	}
	grey := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	grey.SetNRGBA(0, 0, color.NRGBA{128, 128, 128, 200})
	got := ToSRGB(grey, p).(*image.NRGBA).NRGBAAt(0, 0)
	if got != (color.NRGBA{188, 188, 188, 200}) {
		t.Errorf("linear grey 128 converted to %v, want {188 188 188 200}", got)
	}
}

// Profiles Bellui does not convert are reported, not guessed at; broken ones
// are errors and never panic. A greyscale profile is converted only with an
// XYZ connection space, which every greyscale profile macOS ships has.
func TestParseICC_Unsupported(t *testing.T) {
	icc := p3.icc()
	cmyk := append([]byte(nil), icc...)
	copy(cmyk[16:], "CMYK")
	if _, err := ParseICC(cmyk); !errors.Is(err, ErrUnsupported) {
		t.Errorf("CMYK profile: %v, want ErrUnsupported", err)
	}
	lab := append([]byte(nil), icc...)
	copy(lab[20:], "Lab ")
	if _, err := ParseICC(lab); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Lab connection space: %v, want ErrUnsupported", err)
	}
	noPrimaries := append([]byte(nil), icc...)
	copy(noPrimaries[132+12:], "A2B0") // rename rXYZ, the second tag
	if _, err := ParseICC(noPrimaries); !errors.Is(err, ErrUnsupported) {
		t.Errorf("profile without rXYZ: %v, want ErrUnsupported", err)
	}
	grayLab := grayICC(gammaTag(2.2))
	copy(grayLab[20:], "Lab ")
	if _, err := ParseICC(grayLab); !errors.Is(err, ErrUnsupported) {
		t.Errorf("greyscale profile with a Lab connection space: %v, want ErrUnsupported", err)
	}
	grayNoCurve := grayICC(gammaTag(2.2))
	copy(grayNoCurve[132+3*12:], "zTRC") // rename kTRC, the fourth tag
	if _, err := ParseICC(grayNoCurve); !errors.Is(err, ErrUnsupported) {
		t.Errorf("greyscale profile without kTRC: %v, want ErrUnsupported", err)
	}
	for _, n := range []int{0, 100, 131, 140, len(icc) - 5} {
		if _, err := ParseICC(icc[:n]); err == nil {
			t.Errorf("profile truncated to %d bytes parsed", n)
		}
	}
}

// A palette image keeps its pixels and gets a converted palette.
func TestToSRGB_Paletted(t *testing.T) {
	p, _ := ParseICC(p3.icc())
	pal := image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 0, 0}})
	pal.SetColorIndex(1, 0, 1)
	out, ok := ToSRGB(pal, p).(*image.Paletted)
	if !ok {
		t.Fatalf("got %T, want *image.Paletted", ToSRGB(pal, p))
	}
	if out.ColorIndexAt(0, 0) != 0 || out.ColorIndexAt(1, 0) != 1 {
		t.Errorf("pixel indexes changed: %v", out.Pix)
	}
	if got := out.Palette[0].(color.NRGBA); got != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("P3 red is %v in sRGB, want it clipped to {255 0 0 255}", got)
	}
	if got := pal.Palette[0].(color.NRGBA); got != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("the source palette was modified: %v", got)
	}
}

// The readers face files the app did not make: no input may panic or
// allocate without bound.
func FuzzFromImageFile(f *testing.F) {
	img := gridImage()
	f.Add(withPNGChunks(img, iccpChunk(p3.icc())))
	f.Add(withPNGChunks(img, pngChunk("gAMA", []byte{0, 0, 0xb1, 0x8f}), pngChunk("cHRM", make([]byte, 32))))
	f.Add(withJPEGProfile(img, rec2020Table.icc(), 300))
	f.Add(p3.icc())
	f.Add(withPNGChunks(grayRamp(), iccpChunk(grayICC(gammaTag(2.2)))))
	f.Add(withPNGChunks(img, cicpChunk(12, 13, 0, 1), iccpChunk(p3.icc())))
	f.Add(withJPEGSegments(img, exifSegment(binary.LittleEndian, 0xffff, "R03")))
	f.Fuzz(func(t *testing.T, data []byte) {
		if p, ok, _ := FromImageFile(data); ok {
			ToSRGB(img, p)
		}
		ParseICC(data)
	})
}
