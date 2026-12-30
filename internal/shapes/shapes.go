// Package shapes lets Bellui's own painters read the lists a canvas shape keeps,
// such as the stops of a gradient. The getters of the shapes return a copy, so an
// app can't change a list where nothing sees it (#2209). A painter reads the list
// in every frame, and a copy each time would be garbage.
package shapes

import (
	"image"

	"github.com/belluikit/bellui/v2/core"
)

// Stream is what a canvas.Raster got by SetPixels or SetYCbCr, for the painters.
type Stream struct {
	Pix  []byte // premultiplied RGBA
	W, H int    // the size of Pix

	TexW, TexH int // the size of the texture the GL painter made

	YCbCr     *image.YCbCr
	Matrix    int  // that YCbCr was encoded with, of internal/ycbcr
	FullRange bool // YCbCr uses every byte value, and not only the TV range

	// Remake says the texture has to be made again, and not only filled: it was
	// made for another way of scaling.
	Remake bool
}

// StreamOf returns what raster, a canvas.Raster, was given to draw.
func StreamOf(raster core.CanvasObject) *Stream { return list(raster).(*Stream) }

var list func(core.CanvasObject) any

// Install is called by package canvas, which this one cannot import. f returns a
// pointer to the list of a shape, or to the Stream of a raster, or nil for a
// shape without one.
func Install(f func(core.CanvasObject) any) { list = f }

// List returns the list shape keeps, without a copy, or nil when it keeps none of
// this type. Do not change it.
func List[T any](shape core.CanvasObject) []T {
	if p, ok := list(shape).(*[]T); ok {
		return *p
	}
	return nil
}

var held bool

// Hold lets the setters of shapes only store, until Release. It is for a renderer
// that is about to draw the whole widget again: a shape that asks for it by itself
// too costs as much once more. Call no other widget in between.
func Hold() { held = true }

// Release ends Hold.
func Release() { held = false }

// Held reports whether a setter only stores.
func Held() bool { return held }
