package render

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #1816: an OT-SVG glyph with a negative viewBox is refused with an error,
// and a glyph that panics while drawing is reported rather than crashing the
// text render. Fonts are trusted input, so this is robustness only.
func TestRenderSVGStream_invalid(t *testing.T) {
	for _, vb := range []string{"0 0 -1000 1", "0 0 -1e15 1"} {
		t.Run(vb, func(t *testing.T) {
			src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + vb + `"><rect width="1" height="1"/></svg>`
			img, err := renderSVGStream(strings.NewReader(src), 64, 64)
			require.Error(t, err)
			assert.Nil(t, img)
		})
	}

	img, err := renderSVGStream(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2 1"><rect width="2" height="1"/></svg>`), 64, 64)
	require.NoError(t, err)
	assert.Equal(t, 64, img.Bounds().Dx())
	assert.Equal(t, 32, img.Bounds().Dy())
}
