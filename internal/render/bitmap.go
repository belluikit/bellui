package render

import (
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // load image formats for users of the API
	_ "image/png"

	"github.com/belluikit/typesetting/font"
	_ "github.com/belluikit/typesetting/font/emjc" // Apple Color Emoji's bitmaps on iOS (#1873)
	"github.com/belluikit/typesetting/shaping"
	scale "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff" // load image formats for users of the API

	"github.com/belluikit/bellui/v2/internal/colorprofile"
)

func (r *Renderer) drawBitmap(g shaping.Glyph, bitmap font.GlyphBitmap, img draw.Image, x, y float32) error {
	// scaled glyph rect content
	top := y - fixed266ToFloat(g.YBearing)*r.PixScale
	bottom := top - fixed266ToFloat(g.Height)*r.PixScale
	right := x + fixed266ToFloat(g.Width)*r.PixScale
	switch bitmap.Format {
	case font.BlackAndWhite:
		rec := image.Rect(0, 0, bitmap.Width, bitmap.Height)
		sub := image.NewPaletted(rec, color.Palette{color.Transparent, r.Color})

		for i := range sub.Pix {
			sub.Pix[i] = bitAt(bitmap.Data, i)
		}

		rect := image.Rect(int(x), int(top), int(right), int(bottom))
		scale.NearestNeighbor.Scale(img, rect, sub, sub.Bounds(), draw.Over, nil)
	case font.BlackAndWhiteByteAligned:
		// Each row starts on a byte boundary; typesetting has checked the
		// data holds rowBytes × Height bytes.
		rec := image.Rect(0, 0, bitmap.Width, bitmap.Height)
		sub := image.NewPaletted(rec, color.Palette{color.Transparent, r.Color})
		rowBytes := (bitmap.Width + 7) / 8
		for row := 0; row < bitmap.Height; row++ {
			src := bitmap.Data[row*rowBytes:]
			dst := sub.Pix[row*sub.Stride:]
			for col := 0; col < bitmap.Width; col++ {
				dst[col] = bitAt(src, col)
			}
		}

		rect := image.Rect(int(x), int(top), int(right), int(bottom))
		scale.NearestNeighbor.Scale(img, rect, sub, sub.Bounds(), draw.Over, nil)
	case font.JPG, font.PNG, font.TIFF, font.EMJC:
		pix, err := colorprofile.Decode(bitmap.Data)
		if err != nil {
			return err
		}

		rect := image.Rect(int(x), int(top), int(right), int(bottom))
		scale.BiLinear.Scale(img, rect, pix, pix.Bounds(), draw.Over, nil)
	}

	if bitmap.Outline != nil {
		r.drawOutline(g, *bitmap.Outline, r.filler, r.fillerScale, x, y)
	}
	return nil
}

// bitAt returns the bit at the given index in the byte slice.
func bitAt(b []byte, i int) byte {
	return (b[i/8] >> (7 - i%8)) & 1
}
