package render

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"io"

	"github.com/belluikit/bellui/v2/internal/oksvg"
	"github.com/belluikit/bellui/v2/internal/rasterx"
	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/shaping"
)

func (r *Renderer) drawSVG(g shaping.Glyph, svg font.GlyphSVG, img draw.Image, x, y float32) error {
	pixWidth := int(fixed266ToFloat(g.Width) * r.PixScale)
	pixHeight := int(fixed266ToFloat(-g.Height) * r.PixScale)
	pix, err := renderSVGStream(bytes.NewReader(svg.Source), pixWidth, pixHeight)
	if err != nil {
		return err
	}

	rect := image.Rect(int(fixed266ToFloat(g.XBearing)*r.PixScale), int(fixed266ToFloat(-g.YBearing)*r.PixScale),
		pixWidth, pixHeight)
	draw.Draw(img, rect.Add(image.Point{X: int(x), Y: int(y)}), pix, image.Point{}, draw.Over)

	// ignore the svg.Outline shapes, as they are a fallback which we won't use
	return nil
}

func renderSVGStream(stream io.Reader, width, height int) (out *image.NRGBA, err error) {
	icon, err := oksvg.ReadIconStream(stream)
	if err != nil {
		return nil, err
	}
	// A negative viewBox size gave a negative aspect ratio, which image.Rect
	// turned into a size many times the glyph's, or one too large to allocate;
	// internal/svg's CheckViewBox refuses the same (#1816).
	if icon.ViewBox.W < 0 || icon.ViewBox.H < 0 {
		return nil, fmt.Errorf("SVG glyph has an invalid viewBox size %gx%g", icon.ViewBox.W, icon.ViewBox.H)
	}

	iconAspect := float32(icon.ViewBox.W / icon.ViewBox.H)
	viewAspect := float32(width) / float32(height)
	imgW, imgH := width, height
	if viewAspect > iconAspect {
		imgW = int(float32(height) * iconAspect)
	} else if viewAspect < iconAspect {
		imgH = int(float32(width) / iconAspect)
	}

	icon.SetTarget(icon.ViewBox.X, icon.ViewBox.Y, float64(imgW), float64(imgH))

	out = image.NewNRGBA(image.Rect(0, 0, imgW, imgH))
	scanner := rasterx.NewScannerGV(int(icon.ViewBox.W), int(icon.ViewBox.H), out, out.Bounds())
	raster := rasterx.NewDasher(width, height, scanner)

	// A glyph that crashes the rasterizer fails its own draw, not the text
	// it is in, as internal/svg's drawSVGSafely does for icons.
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("crash when rendering SVG glyph: %v", r)
		}
	}()
	icon.Draw(raster, 1)
	return out, nil
}
