// Package settle takes a capture once a window has stopped changing. The
// release probes compare captures between two builds, and one taken while a tap
// highlight still fades differs between two runs of the same build (#2068).
//
// The gallery walker imports it too, from outside this module, so it cannot be
// internal.
package settle

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"time"
)

const (
	// Gap is the wait between two frames. It is longer than a slow frame, so two
	// captures are not the same frame twice.
	Gap = 60 * time.Millisecond
	// Same is how many frames in a row must be identical. The tail of a fade
	// can stay on one colour level for several frames.
	Same = 5
	// Limit is how long to wait for that. A window that is still changing then
	// is showing something that never stops. It is also long enough for a
	// spinner or a busy bar to pass over all of its own area.
	Limit = 5 * time.Second
	// NilTries is how many times in a row grab may give no frame.
	NilTries = 5
	// Tile is the side, in pixels, of the squares Frame blanks.
	Tile = 16
)

// Frame calls grab until it returns the same picture Same times in a row, and
// returns that picture with moving 0.
//
// If that has not happened after Limit, something in the window never stops:
// an animated image, a spinner, a blinking cursor. Frame then returns the last
// picture with every tile that changed on the way painted grey, so the rest
// can still be compared, and moving is the share of the picture it painted.
//
// It returns nil if grab gave no frame NilTries times in a row.
func Frame(grab func() image.Image) (img *image.NRGBA, moving float64) {
	return frame(grab, time.Sleep)
}

func frame(grab func() image.Image, sleep func(time.Duration)) (img *image.NRGBA, moving float64) {
	same, none := 0, 0
	tiles := map[image.Point]bool{}
	for waited := time.Duration(0); ; waited += Gap {
		if got := grab(); got == nil {
			same = 0
			if none++; none == NilTries {
				return nil, 0
			}
		} else {
			none = 0
			next := NRGBA(got)
			switch {
			case img == nil:
				same = 1
			case img.Rect != next.Rect:
				same = 1
				clear(tiles) // they were counted on another size
			case Equal(img, next):
				same++
			default:
				same = 1
				changedTiles(img, next, tiles)
			}
			img = next
			if same == Same {
				return img, 0
			}
			if waited >= Limit {
				return blank(img, tiles)
			}
		}
		sleep(Gap)
	}
}

// changedTiles adds the tiles where a and b, of one size, differ.
func changedTiles(a, b *image.NRGBA, tiles map[image.Point]bool) {
	for y := range a.Rect.Dy() {
		rowA, rowB := a.Pix[y*a.Stride:(y+1)*a.Stride], b.Pix[y*b.Stride:(y+1)*b.Stride]
		if bytes.Equal(rowA, rowB) {
			continue
		}
		for x := 0; x < a.Rect.Dx(); x += Tile {
			from, to := 4*x, min(4*(x+Tile), len(rowA))
			if !bytes.Equal(rowA[from:to], rowB[from:to]) {
				tiles[image.Pt(x/Tile, y/Tile)] = true
			}
		}
	}
}

// blank returns a copy of img with tiles painted grey, and their share of it.
func blank(img *image.NRGBA, tiles map[image.Point]bool) (*image.NRGBA, float64) {
	out := image.NewNRGBA(img.Rect)
	copy(out.Pix, img.Pix)
	area := 0
	for t := range tiles {
		r := image.Rect(t.X*Tile, t.Y*Tile, (t.X+1)*Tile, (t.Y+1)*Tile).Intersect(img.Rect)
		draw.Draw(out, r, image.NewUniform(color.NRGBA{R: 128, G: 128, B: 128, A: 255}), image.Point{}, draw.Src)
		area += r.Dx() * r.Dy()
	}
	return out, float64(area) / float64(img.Rect.Dx()*img.Rect.Dy())
}

// NRGBA returns img as straight, not premultiplied, RGBA with its origin at 0.
func NRGBA(img image.Image) *image.NRGBA {
	b := img.Bounds()
	if n, ok := img.(*image.NRGBA); ok && b.Min == (image.Point{}) && n.Stride == 4*b.Dx() {
		return n
	}
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// Equal reports whether a and b have the same size and pixels.
func Equal(a, b *image.NRGBA) bool {
	return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix)
}
