//go:build !gl && !wasm

package webgpu

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/typesetting/font"
)

// A glyph larger than the whole atlas takes the fallback path and leaves the
// atlas alone. A tall one used to mark the atlas full, which wiped every
// glyph at the next frame, every frame it was drawn. A wide one moved to a
// new shelf and was written past the texture's edge. Needs no device: the
// decision comes before the texture is touched (#1831).
func TestGlyphEntry_GlyphsLargerThanTheAtlasFallBack(t *testing.T) {
	face, err := font.ParseTTF(bytes.NewReader(theme.DefaultTextFont().Content()))
	require.NoError(t, err)
	for _, tc := range []struct {
		name string
		r    rune
		size float32
	}{
		{"tall", 'H', 4000},
		{"wide", '—', 8000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &painter{pixScale: 1}
			p.batch.atlas.entries = map[atlasKey]*atlasEntry{}
			gid, ok := face.NominalGlyph(tc.r)
			require.True(t, ok)
			ext, _ := face.GlyphExtents(gid)
			unit := tc.size / float32(face.Upem())
			w, h := ext.Width*unit, -ext.Height*unit
			if tc.name == "tall" {
				require.Greater(t, h, float32(atlasSize), "the glyph must be taller than the atlas")
			} else {
				require.Greater(t, w, float32(atlasSize), "the glyph must be wider than the atlas")
				require.Less(t, h, float32(atlasSize), "and fit its height, or this is the tall case")
			}

			e := p.glyphEntry(atlasKey{face: face, gid: gid, size: tc.size})
			require.NotNil(t, e, "a glyph that can never fit is not a full atlas")
			assert.True(t, e.tooBig, "it takes the fallback path")
			assert.False(t, p.batch.atlas.full, "the atlas is not marked full")
			assert.Same(t, e, p.glyphEntry(atlasKey{face: face, gid: gid, size: tc.size}), "the decision is cached")
		})
	}
}
