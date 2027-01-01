package painter

import (
	"image"
	"image/draw"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every pair of alphas, with colors of any kind, at places inside and across the
// edges of both pictures.
func TestDrawOver_AsDrawDraw(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	const side = 256
	target := image.NewNRGBA(image.Rect(-3, 2, side-3, side+2))
	nrgba := image.NewNRGBA(image.Rect(5, -4, side+5, side-4))
	rgba := image.NewRGBA(image.Rect(5, -4, side+5, side-4))
	for y := range side {
		for x := range side {
			i := (y*side + x) * 4
			for c := range 3 {
				target.Pix[i+c] = uint8(rnd.Intn(256))
				nrgba.Pix[i+c] = uint8(rnd.Intn(256))
				rgba.Pix[i+c] = uint8(rnd.Intn(256)) // some more than their alpha, as no one stops that
			}
			target.Pix[i+3], nrgba.Pix[i+3], rgba.Pix[i+3] = uint8(x), uint8(y), uint8(y)
		}
	}
	for name, src := range map[string]image.Image{
		"NRGBA": nrgba, "RGBA": rgba,
		"part of one": nrgba.SubImage(image.Rect(40, 40, 90, 70)),
		"uniform":     image.NewUniform(nrgba.At(100, 100)),
	} {
		for _, at := range []struct {
			r  image.Rectangle
			sp image.Point
		}{
			{target.Rect, nrgba.Rect.Min},
			{image.Rect(-50, -50, 60, 60), image.Pt(0, 0)},
			{image.Rect(200, 200, 400, 400), image.Pt(7, 50)},
			{image.Rect(10, 10, 60, 60), image.Pt(-20, -30)},
			{image.Rect(10, 10, 10, 60), image.Pt(20, 30)},
		} {
			want, got := image.NewNRGBA(target.Rect), image.NewNRGBA(target.Rect)
			copy(want.Pix, target.Pix)
			copy(got.Pix, target.Pix)
			draw.Draw(want, at.r, src, at.sp, draw.Over)
			DrawOver(got, at.r, src, at.sp)
			require.Equal(t, want.Pix, got.Pix, "%s at %v from %v", name, at.r, at.sp)
		}
	}
}

// A source with no alpha, over every color at every alpha.
func TestDrawOver_Nothing(t *testing.T) {
	all := image.Rect(0, 0, 256, 256)
	target := image.NewNRGBA(all)
	for i := range 256 * 256 {
		target.Pix[i*4], target.Pix[i*4+1], target.Pix[i*4+3] = uint8(i), uint8(255-i), uint8(i>>8)
	}
	for _, src := range []image.Image{image.NewNRGBA(all), image.NewRGBA(all)} {
		want, got := image.NewNRGBA(all), image.NewNRGBA(all)
		copy(want.Pix, target.Pix)
		copy(got.Pix, target.Pix)
		draw.Draw(want, all, src, image.Point{}, draw.Over)
		DrawOver(got, all, src, image.Point{})
		require.Equal(t, want.Pix, got.Pix)
	}
}
