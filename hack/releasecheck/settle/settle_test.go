package settle

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func plain(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

var white = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

func noSleep(time.Duration) {}

// A fade is waited out, also where its tail holds one level for a few frames:
// the picture returned is the one after it ended.
func TestFrame_WaitsForAFadeToEnd(t *testing.T) {
	levels := []uint8{90, 40, 12, 3, 2, 2, 2, 1, 1, 1, 1, 0}
	n := 0
	img, moving := frame(func() image.Image {
		l := levels[min(n, len(levels)-1)]
		n++
		return plain(40, 40, color.NRGBA{R: 255 - l, G: 255, B: 255, A: 255})
	}, noSleep)
	if moving != 0 || !Equal(img, plain(40, 40, white)) {
		t.Errorf("moving %v, pixel %v: want the picture after the fade", moving, img.NRGBAAt(0, 0))
	}
}

// Something that never stops is painted grey, and only the tiles it moves in.
func TestFrame_BlanksWhatNeverStops(t *testing.T) {
	n := 0
	img, moving := frame(func() image.Image {
		n++
		p := plain(64, 48, white)
		p.SetNRGBA(20+n%4, 20, color.NRGBA{A: 255}) // inside tile (1, 1)
		return p
	}, noSleep)
	want := plain(64, 48, white)
	for y := Tile; y < 2*Tile; y++ {
		for x := Tile; x < 2*Tile; x++ {
			want.SetNRGBA(x, y, color.NRGBA{R: 128, G: 128, B: 128, A: 255})
		}
	}
	if !Equal(img, want) {
		t.Error("want the one moving tile grey and the rest as captured")
	}
	if moving != 1.0/12 {
		t.Errorf("moving = %v, want one tile of 12", moving)
	}
}

func TestFrame_NoFrame(t *testing.T) {
	n := 0
	img, _ := frame(func() image.Image { n++; return nil }, noSleep)
	if img != nil || n != NilTries {
		t.Errorf("img %v after %d tries, want nil after %d", img, n, NilTries)
	}
}
