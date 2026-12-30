package canvas

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/shapes"
	"github.com/belluikit/bellui/v2/internal/ycbcr"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Raster)(nil)

// Raster describes a raster image area that can render in a Bellui canvas
type Raster struct {
	baseObject

	generator    func(w, h int) image.Image
	translucency float64
	scaleMode    ImageScale
	streaming    bool
	stream       shapes.Stream // from SetPixels or SetYCbCr
}

// YCbCrMatrix is the colour matrix a Y'CbCr video frame was encoded with.
//
// Experimental: see [Raster.SetYCbCr].
type YCbCrMatrix int

const (
	// YCbCrBT601 is the matrix of standard-definition video and of JPEG.
	YCbCrBT601 YCbCrMatrix = ycbcr.BT601
	// YCbCrBT709 is the matrix of high-definition video.
	YCbCrBT709 YCbCrMatrix = ycbcr.BT709
	// YCbCrBT2020 is the matrix of ultra-high-definition and HDR video.
	YCbCrBT2020 YCbCrMatrix = ycbcr.BT2020
)

// Alpha is a convenience function that returns the alpha value for a raster
// based on its translucency. The result is 1.0 - [Raster.Translucency].
func (r *Raster) Alpha() float64 {
	return 1.0 - r.translucency
}

// Hide will set this raster to not be visible
func (r *Raster) Hide() {
	r.baseObject.Hide()

	repaint(r)
}

// Move the raster to a new position, relative to its parent / canvas
func (r *Raster) Move(pos geo.Position) {
	if r.Position() == pos {
		return
	}

	r.baseObject.Move(pos)

	repaint(r)
}

// Resize on a raster image causes the new size to be set and then calls Refresh.
// This causes the underlying data to be recalculated and a new output to be drawn.
func (r *Raster) Resize(s geo.Size) {
	if s == r.Size() {
		return
	}

	r.baseObject.Resize(s)
	redraw(r)
}

// Refresh causes this raster to be redrawn with its configured state.
func (r *Raster) Refresh() {
	Refresh(r)
}

// SetPixels updates the raster's pixel data directly with raw RGBA bytes.
// The provided data must be premultiplied RGBA with 4 bytes per pixel, and
// width*height*4 must equal len(pix). This is the fastest path for
// video frame updates when [Raster.Streaming] is true. The raster is drawn
// again, also for the same slice, whose bytes may be others by now.
//
// A raster driven purely by SetPixels needs no generator: every painter reads
// the supplied pixels in preference to it. Until the first SetPixels call such
// a raster simply has no content and draws nothing.
func (r *Raster) SetPixels(pix []byte, width, height int) {
	own.Check()
	s := &r.stream
	s.Pix, s.W, s.H = pix, width, height
	s.YCbCr = nil
	changed(&r.node, r)
}

// SetYCbCr updates the raster's content with a video frame as it was decoded:
// Y'CbCr planes, encoded with the given colour matrix and range. The WebGPU
// painter uploads the planes and converts them to RGB on the GPU: at 4:2:0
// that uploads 1.5 bytes a pixel instead of SetPixels' 4, and converts nothing
// on the processor. The GL and software painters convert on the processor, by
// the same matrix and range. Any subsample ratio
// image.YCbCr has is drawn. It replaces anything set by SetPixels, and
// the raster is drawn again.
//
// The raster keeps img, not a copy: do not write to it until a later
// SetYCbCr or SetPixels call has replaced it. A video surface alternates
// between two frames for that reason.
//
// Experimental: added for x/mmedia's video playback (#1107), and its shape
// follows what that needs; a dedicated video-frame type may replace it. The
// stable alternative is SetPixels with RGBA converted on the processor.
func (r *Raster) SetYCbCr(img *image.YCbCr, matrix YCbCrMatrix, fullRange bool) {
	own.Check()
	s := &r.stream
	s.YCbCr, s.Matrix, s.FullRange = img, int(matrix), fullRange
	s.Pix, s.W, s.H = nil, 0, 0
	changed(&r.node, r)
}

// PixelImage returns the raster's current content at the requested size: the
// data supplied by [Raster.SetPixels] or [Raster.SetYCbCr] when there is any
// (a Y'CbCr frame converted to RGBA by its own colour matrix and range),
// otherwise the output of the generator. It returns nil when the raster has neither, so painters can
// skip an empty raster instead of calling a nil generator.
//
// The pixel data is copied, so the caller may keep the result after the next
// SetPixels call.
//
// Since: 1.0
func (r *Raster) PixelImage(w, h int) image.Image {
	own.Check()
	pix, pixW, pixH := r.stream.Pix, r.stream.W, r.stream.H
	if pixW > 0 && pixH > 0 && len(pix) >= pixW*pixH*4 {
		img := image.NewRGBA(image.Rect(0, 0, pixW, pixH))
		copy(img.Pix, pix)
		return img
	}
	if yuv := r.stream.YCbCr; yuv != nil && !yuv.Rect.Empty() {
		return ycbcr.ToRGBA(yuv, r.stream.Matrix, r.stream.FullRange)
	}

	if r.generator == nil {
		return nil
	}
	return r.generator(w, h)
}

// NewRaster returns a new Image instance that is rendered dynamically using
// the specified generate function.
// Images returned from this method should draw dynamically to fill the width
// and height parameters passed to pixelColor.
func NewRaster(generate func(w, h int) image.Image) *Raster {
	return &Raster{generator: generate}
}

type pixelRaster struct {
	r *Raster

	img draw.Image
}

// NewRasterWithPixels returns a new Image instance that is rendered dynamically
// by iterating over the specified pixelColor function for each x, y pixel.
// Images returned from this method should draw dynamically to fill the width
// and height parameters passed to pixelColor.
func NewRasterWithPixels(pixelColor func(x, y, w, h int) color.Color) *Raster {
	pix := &pixelRaster{}
	pix.r = &Raster{
		generator: func(w, h int) image.Image {
			if pix.img == nil || pix.img.Bounds().Size().X != w || pix.img.Bounds().Size().Y != h {
				// raster first pixel, figure out color type
				var dst draw.Image
				rect := image.Rect(0, 0, w, h)
				switch pixelColor(0, 0, w, h).(type) {
				case color.Alpha:
					dst = image.NewAlpha(rect)
				case color.Alpha16:
					dst = image.NewAlpha16(rect)
				case color.CMYK:
					dst = image.NewCMYK(rect)
				case color.Gray:
					dst = image.NewGray(rect)
				case color.Gray16:
					dst = image.NewGray16(rect)
				case color.NRGBA:
					dst = image.NewNRGBA(rect)
				case color.NRGBA64:
					dst = image.NewNRGBA64(rect)
				case color.RGBA:
					dst = image.NewRGBA(rect)
				case color.RGBA64:
					dst = image.NewRGBA64(rect)
				default:
					dst = image.NewRGBA(rect)
				}
				pix.img = dst
			}

			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					pix.img.Set(x, y, pixelColor(x, y, w, h))
				}
			}

			return pix.img
		},
	}
	return pix.r
}

type subImg interface {
	SubImage(r image.Rectangle) image.Image
}

// NewRasterFromImage returns a new Raster instance that is rendered from the Go
// image.Image passed in.
// Rasters returned from this method will map pixel for pixel to the screen
// starting img.Bounds().Min pixels from the top left of the canvas object.
// Truncates rather than scales the image.
// If smaller than the target space, the image will be padded with zero-pixels to the target size.
func NewRasterFromImage(img image.Image) *Raster {
	return &Raster{
		generator: func(w int, h int) image.Image {
			bounds := img.Bounds()

			rect := image.Rect(0, 0, w, h)

			switch {
			case w == bounds.Max.X && h == bounds.Max.Y:
				return img
			case w >= bounds.Max.X && h >= bounds.Max.Y:
				// try quickly truncating
				if sub, ok := img.(subImg); ok {
					return sub.SubImage(image.Rectangle{
						Min: bounds.Min,
						Max: image.Point{
							X: bounds.Min.X + w,
							Y: bounds.Min.Y + h,
						},
					})
				}
			default:
				if !rect.Overlaps(bounds) {
					return image.NewUniform(color.RGBA{})
				}
				bounds = bounds.Intersect(rect)
			}

			// respect the user's pixel format (if possible)
			var dst draw.Image
			switch i := img.(type) {
			case *image.Alpha:
				dst = image.NewAlpha(rect)
			case *image.Alpha16:
				dst = image.NewAlpha16(rect)
			case *image.CMYK:
				dst = image.NewCMYK(rect)
			case *image.Gray:
				dst = image.NewGray(rect)
			case *image.Gray16:
				dst = image.NewGray16(rect)
			case *image.NRGBA:
				dst = image.NewNRGBA(rect)
			case *image.NRGBA64:
				dst = image.NewNRGBA64(rect)
			case *image.Paletted:
				dst = image.NewPaletted(rect, i.Palette)
			case *image.RGBA:
				dst = image.NewRGBA(rect)
			case *image.RGBA64:
				dst = image.NewRGBA64(rect)
			default:
				dst = image.NewRGBA(rect)
			}

			draw.Draw(dst, bounds, img, bounds.Min, draw.Over)
			return dst
		},
	}
}

// Generator is the function that makes the picture, at the size in pixels it is
// drawn at. What [Raster.SetPixels] or [Raster.SetYCbCr] gave is drawn in place
// of it.
//
// Since: 2.0
func (r *Raster) Generator() func(w, h int) image.Image {
	own.Check()
	return r.generator
}

// SetGenerator changes [Raster.Generator] and draws the shape again. It does so
// also for the same function, as functions cannot be compared.
//
// Since: 2.0
func (r *Raster) SetGenerator(generate func(w, h int) image.Image) {
	own.Check()
	if r.generator == nil && generate == nil {
		return
	}
	r.generator = generate
	changed(&r.node, r)
}

// Translucency is how much of what is under the raster shows through, from 0 to
// 1.
//
// Since: 2.0
func (r *Raster) Translucency() float64 {
	own.Check()
	return r.translucency
}

// SetTranslucency changes [Raster.Translucency] and draws the shape again.
//
// Since: 2.0
func (r *Raster) SetTranslucency(translucency float64) {
	own.Check()
	if r.translucency == translucency {
		return
	}
	r.translucency = translucency
	changed(&r.node, r)
}

// ScaleMode is how a picture of another size than the raster is scaled.
//
// Since: 2.0
func (r *Raster) ScaleMode() ImageScale {
	own.Check()
	return r.scaleMode
}

// SetScaleMode changes [Raster.ScaleMode] and draws the shape again.
//
// Since: 2.0
func (r *Raster) SetScaleMode(mode ImageScale) {
	own.Check()
	if r.scaleMode == mode {
		return
	}
	r.scaleMode = mode
	r.stream.Remake = r.streaming
	changed(&r.node, r)
}

// Streaming is whether each new picture is put into the texture of the last one.
// That saves making a texture for each frame, as of a video. The software
// painter, which has no textures, draws the same either way.
//
// Since: 2.0
func (r *Raster) Streaming() bool {
	own.Check()
	return r.streaming
}

// SetStreaming changes [Raster.Streaming] and draws the shape again.
//
// Since: 2.0
func (r *Raster) SetStreaming(streaming bool) {
	own.Check()
	if r.streaming == streaming {
		return
	}
	r.streaming = streaming
	changed(&r.node, r)
}
