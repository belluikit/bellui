package painter

import (
	"image"
	"image/draw"
)

// DrawOver draws src over dst as draw.Draw does, to the same pixels. That has no
// fast way into an NRGBA image: it makes several calls through an interface for
// each pixel.
//
// Only for a picture that nothing else holds: the race detector does not look at
// how it is read. An app's own image goes through draw.Draw.
//
//go:norace
func DrawOver(dst *image.NRGBA, r image.Rectangle, src image.Image, sp image.Point) {
	var (
		pix           []uint8
		stride        int
		bounds        image.Rectangle
		premultiplied bool
	)
	switch s := src.(type) {
	case *image.RGBA:
		pix, stride, bounds, premultiplied = s.Pix, s.Stride, s.Rect, true
	case *image.NRGBA:
		pix, stride, bounds = s.Pix, s.Stride, s.Rect
	default:
		draw.Draw(dst, r, src, sp, draw.Over)
		return
	}

	shift := sp.Sub(r.Min) // from a place in dst to the one in src
	r = r.Intersect(dst.Rect).Intersect(bounds.Sub(shift))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		from := (y+shift.Y-bounds.Min.Y)*stride + (r.Min.X+shift.X-bounds.Min.X)*4
		to := (y-dst.Rect.Min.Y)*dst.Stride + (r.Min.X-dst.Rect.Min.X)*4
		for range r.Dx() {
			s, d := pix[from:from+4:from+4], dst.Pix[to:to+4:to+4]
			from, to = from+4, to+4
			sa, da := uint32(s[3]), uint32(d[3])
			if sa == 0xff || sa == 0 && da == 0xff && (!premultiplied || s[0]|s[1]|s[2] == 0) {
				if sa != 0 {
					copy(d, s)
				}
				continue
			}

			// The arithmetic of draw.Draw, with 16 bits a channel.
			const full = 0xffff
			rest := full - sa*0x101
			a := da*0x101*rest/full + sa*0x101
			for i := range 3 {
				sc := uint32(s[i]) * 0x101
				if !premultiplied {
					sc = sc * sa / 0xff
				}
				c := uint32(uint16(uint32(d[i])*0x101*da/0xff*rest/full + sc))
				if a != 0 && a != full {
					c = c * full / a
				}
				d[i] = uint8(c >> 8)
			}
			d[3] = uint8(a >> 8)
		}
	}
}
