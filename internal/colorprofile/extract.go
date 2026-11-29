package colorprofile

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

// maxICC bounds the profile read from a file, so a corrupt or hostile length
// cannot make the reader allocate without limit. Real RGB profiles are a few
// kilobytes; the largest LUT profiles are a few megabytes.
const maxICC = 4 << 20

// FromImageFile returns the profile an encoded PNG or JPEG declares: in an
// ICC profile, in a PNG's cICP, gAMA and cHRM chunks, or in a JPEG's Exif
// data. ok is false when it declares none, declares sRGB, or declares one
// Bellui does not convert (ErrUnsupported in err): the image is then drawn as
// sRGB.
func FromImageFile(data []byte) (p *Profile, ok bool, err error) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		p, err = fromPNG(data)
	case bytes.HasPrefix(data, []byte{0xff, 0xd8}):
		p, err = fromJPEG(data)
	}
	if p == nil || err != nil || p.IsSRGB() {
		return nil, false, err
	}
	return p, true, nil
}

// fromPNG reads cICP, iCCP, sRGB, gAMA and cHRM, which the PNG specification
// puts before the image data. A cICP chunk Bellui converts wins over all the
// others, in whatever order they come, as in ColorSync. Then the first of
// sRGB and iCCP wins over gAMA and cHRM.
func fromPNG(data []byte) (*Profile, error) {
	var cicp, gama, chrm []byte
	var first func() (*Profile, error) // the first sRGB or iCCP chunk
scan:
	for off := 8; off+8 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[off:]))
		typ := string(data[off+4 : off+8])
		if n < 0 || n > len(data)-off-12 {
			return nil, errMalformed
		}
		body := data[off+8 : off+8+n]
		switch typ {
		case "cICP":
			if cicp == nil {
				cicp = body
			}
		case "sRGB":
			if first == nil {
				first = func() (*Profile, error) { return nil, nil }
			}
		case "iCCP":
			if first == nil {
				first = func() (*Profile, error) { return pngICC(body) }
			}
		case "gAMA":
			gama = body
		case "cHRM":
			chrm = body
		case "IDAT", "IEND":
			break scan
		}
		off += 12 + n
	}
	var cicpErr error
	if cicp != nil {
		p, err := fromCICP(cicp)
		if err == nil {
			return p, nil
		}
		cicpErr = err // fall back to the other chunks, as a reader without cICP would
	}
	var p *Profile
	var err error
	if first != nil {
		p, err = first()
	} else {
		p, err = pngGamma(gama, chrm)
	}
	if p == nil && err == nil && first == nil {
		return nil, cicpErr // nothing else declared: report the cICP not converted
	}
	return p, err
}

// fromCICP builds a profile from a PNG cICP chunk: colour primaries, transfer
// characteristics, matrix coefficients and a full-range flag, coded as in ITU-T
// H.273. It converts the standard-range codes macOS ImageIO also reads:
// BT.709/sRGB, BT.2020 and Display P3 primaries, and the BT.709/BT.2020
// (shown as BT.1886's 2.4 power, as ImageIO does), linear and sRGB transfers.
// PQ and HLG are HDR and wait on tone mapping (#803).
//
// The matrix coefficients are ignored, as ImageIO ignores them: a PNG holds RGB
// whatever they say. A narrow-range image (black at 16, white at 235) is not
// converted: ImageIO draws it as if it were full range, and no engine here
// shows what it should look like.
func fromCICP(b []byte) (*Profile, error) {
	if len(b) != 4 {
		return nil, errMalformed
	}
	unsupported := fmt.Errorf("%w: PNG cICP primaries %d, transfer %d, full range %d", ErrUnsupported, b[0], b[1], b[3])
	if b[3] != 1 {
		return nil, unsupported
	}
	var r, g, bl [2]float64
	switch b[0] {
	case 1: // BT.709, sRGB
		r, g, bl = [2]float64{0.64, 0.33}, [2]float64{0.30, 0.60}, [2]float64{0.15, 0.06}
	case 9: // BT.2020, BT.2100
		r, g, bl = [2]float64{0.708, 0.292}, [2]float64{0.170, 0.797}, [2]float64{0.131, 0.046}
	case 12: // SMPTE EG 432-1, Display P3
		r, g, bl = [2]float64{0.680, 0.320}, [2]float64{0.265, 0.690}, [2]float64{0.150, 0.060}
	default:
		return nil, unsupported
	}
	var c curve
	switch b[1] {
	case 1, 14, 15: // BT.709, BT.2020 10- and 12-bit: one curve
		c = curve{kind: curveGamma, p: [7]float64{2.4}}
	case 8:
		c = curve{kind: curveIdentity}
	case 13: // IEC 61966-2-1, sRGB
		c = srgbCurve
	default:
		return nil, unsupported
	}
	return fromPrimaries([2]float64{0.3127, 0.3290}, r, g, bl, c)
}

// pngICC decodes an iCCP chunk: a name, a NUL, a compression method (0,
// zlib) and the compressed profile.
func pngICC(body []byte) (*Profile, error) {
	nul := bytes.IndexByte(body, 0)
	if nul < 0 || nul+2 > len(body) || body[nul+1] != 0 {
		return nil, errMalformed
	}
	zr, err := zlib.NewReader(bytes.NewReader(body[nul+2:]))
	if err != nil {
		return nil, errMalformed
	}
	icc, err := io.ReadAll(io.LimitReader(zr, maxICC+1))
	if err != nil || len(icc) > maxICC {
		return nil, errMalformed
	}
	return ParseICC(icc)
}

// pngGamma builds a profile from gAMA and cHRM. Missing chromaticities are
// sRGB's. A gAMA of 1/2.2 with no cHRM is how most encoders say "sRGB", so it
// is taken as sRGB rather than as a pure 2.2 curve, as browsers do.
func pngGamma(gama, chrm []byte) (*Profile, error) {
	if len(gama) != 4 {
		return nil, nil
	}
	g := float64(binary.BigEndian.Uint32(gama)) / 100000
	if g <= 0 {
		return nil, errMalformed
	}
	white, red, green, blue := [2]float64{0.3127, 0.3290}, [2]float64{0.64, 0.33}, [2]float64{0.30, 0.60}, [2]float64{0.15, 0.06}
	if len(chrm) == 32 {
		v := func(i int) [2]float64 {
			return [2]float64{
				float64(binary.BigEndian.Uint32(chrm[8*i:])) / 100000,
				float64(binary.BigEndian.Uint32(chrm[8*i+4:])) / 100000,
			}
		}
		white, red, green, blue = v(0), v(1), v(2), v(3)
	} else if math.Abs(g-1/2.2) < 0.005 {
		return nil, nil
	}
	return FromChromaticities(white, red, green, blue, 1/g)
}

// fromJPEG gathers the ICC profile from APP2 "ICC_PROFILE" segments, which
// split a profile larger than a segment into numbered chunks. A JPEG with no
// profile may still say it is Adobe RGB in its Exif data (exifAdobeRGB).
func fromJPEG(data []byte) (*Profile, error) {
	const sig = "ICC_PROFILE\x00"
	type chunk struct {
		seq  int
		data []byte
	}
	var chunks []chunk
	var exif []byte
	total := 0
	for off := 2; off+4 <= len(data); {
		if data[off] != 0xff {
			return nil, errMalformed
		}
		marker := data[off+1]
		if marker == 0xd8 || (marker >= 0xd0 && marker <= 0xd7) || marker == 0x01 || marker == 0xff {
			off += 2 // standalone markers, and fill bytes
			if marker == 0xff {
				off--
			}
			continue
		}
		if marker == 0xda || marker == 0xd9 { // start of scan: no more metadata
			break
		}
		n := int(binary.BigEndian.Uint16(data[off+2:]))
		if n < 2 || off+2+n > len(data) {
			return nil, errMalformed
		}
		seg := data[off+4 : off+2+n]
		if marker == 0xe2 && len(seg) > len(sig)+2 && string(seg[:len(sig)]) == sig {
			chunks = append(chunks, chunk{seq: int(seg[len(sig)]), data: seg[len(sig)+2:]})
			if total += len(seg); total > maxICC {
				return nil, errMalformed
			}
		}
		if marker == 0xe1 && exif == nil && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			exif = seg[6:]
		}
		off += 2 + n
	}
	if len(chunks) == 0 {
		if exifAdobeRGB(exif) {
			return adobeRGBProfile()
		}
		return nil, nil
	}
	sort.SliceStable(chunks, func(i, j int) bool { return chunks[i].seq < chunks[j].seq })
	var icc []byte
	for _, c := range chunks {
		icc = append(icc, c.data...)
	}
	return ParseICC(icc)
}

// exifAdobeRGB reports whether Exif data, a TIFF structure, marks the image
// as Adobe RGB the way the camera file system standard (DCF 2.0) does:
// ColorSpace "uncalibrated" (0xFFFF) and interoperability index "R03". Cameras
// set to Adobe RGB write this and often no ICC profile. ColorSpace 1 is sRGB,
// and "R98" is DCF's sRGB.
//
// macOS ImageIO does not read this: Preview and Safari draw such a photo as
// sRGB.
func exifAdobeRGB(tiff []byte) bool {
	if len(tiff) < 8 {
		return false
	}
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return false
	}
	if bo.Uint16(tiff[2:]) != 42 {
		return false
	}
	// entry finds tag in the IFD at off and returns its 4-byte value field.
	entry := func(off uint32, tag uint16) ([]byte, bool) {
		if off > uint32(len(tiff)-2) {
			return nil, false
		}
		n := int(bo.Uint16(tiff[off:]))
		if n > (len(tiff)-int(off)-2)/12 {
			return nil, false
		}
		for i := range n {
			e := tiff[int(off)+2+12*i:]
			if bo.Uint16(e) == tag {
				return e[8:12], true
			}
		}
		return nil, false
	}
	exifIFD, ok := entry(bo.Uint32(tiff[4:]), 0x8769)
	if !ok {
		return false
	}
	cs, ok := entry(bo.Uint32(exifIFD), 0xa001) // ColorSpace, a SHORT
	if !ok || bo.Uint16(cs) != 0xffff {
		return false
	}
	interop, ok := entry(bo.Uint32(exifIFD), 0xa005)
	if !ok {
		return false
	}
	idx, ok := entry(bo.Uint32(interop), 0x0001) // InteroperabilityIndex, 4 ASCII bytes
	return ok && string(idx[:3]) == "R03"
}

// adobeRGBProfile is Adobe RGB (1998): its primaries, a D65 white and a pure power
// curve of 563/256, as in Adobe's specification and its ICC profile.
func adobeRGBProfile() (*Profile, error) {
	return FromChromaticities([2]float64{0.3127, 0.3290}, [2]float64{0.64, 0.33}, [2]float64{0.21, 0.71}, [2]float64{0.15, 0.06}, 563.0/256)
}
