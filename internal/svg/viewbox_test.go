package svg

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/internal/oksvg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #1816: a viewBox with a negative or non-finite size is refused with an
// error. A negative width gave a negative aspect, image.Rect made the size
// positive again, and the image was allocated outside drawSVGSafely: at
// 64×64, "0 0 -1000 1" allocated 64000×64 and "0 0 -1e15 1" panicked.
func TestDraw_invalidViewBox(t *testing.T) {
	for _, vb := range []string{"0 0 -1000 1", "0 0 -1e15 1", "0 0 1 -1000", "0 0 -1 -1"} {
		t.Run(vb, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + vb + `"><rect width="1" height="1"/></svg>`
			dec, err := NewDecoder(strings.NewReader(src))
			if err != nil {
				return // refused at parse: as good
			}
			img, err := dec.Draw(64, 64)
			require.Error(t, err)
			assert.Nil(t, img)
		})
	}
}

// #1816: a zero viewBox never panicked and still draws nothing.
func TestDraw_zeroViewBox(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 0 1"><rect width="1" height="1"/></svg>`
	dec, err := NewDecoder(strings.NewReader(src))
	require.NoError(t, err)
	img, err := dec.Draw(64, 64)
	if err == nil {
		b := img.Bounds()
		assert.LessOrEqual(t, b.Dx(), 64)
		assert.LessOrEqual(t, b.Dy(), 64)
	}
}

// #1816: a panic recovered while drawing is reported. The function's result
// was unnamed, so the recover set a local and the function returned nil.
func TestDrawSVGSafely_reportsPanic(t *testing.T) {
	icon, err := oksvg.ReadIconStream(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><rect width="1" height="1"/></svg>`))
	require.NoError(t, err)
	assert.Error(t, drawSVGSafely(icon, nil), "drawing to a nil raster panics, and that is an error")
}
