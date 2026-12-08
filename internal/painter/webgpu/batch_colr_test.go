//go:build !gl && !wasm

// (!wasm: reads the font from another package's testdata, which the
// browser test runner cannot reach.)

package webgpu

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/typesetting/font"
)

// A COLRv1 base glyph has no outline, so no extents, yet it draws: the
// atlas must hand it to the colour path, not skip it as empty (#1803).
// Needs no device: an entry with empty extents is decided before the atlas
// texture is touched.
func TestGlyphEntryKeepsCOLRGlyphsWithoutExtents(t *testing.T) {
	f, err := os.Open("../../render/testdata/NotoColorEmoji-COLRv1-subset.ttf")
	require.NoError(t, err)
	defer f.Close()
	face, err := font.ParseTTF(f)
	require.NoError(t, err)

	p := &painter{pixScale: 1}
	p.batch.atlas.entries = map[atlasKey]*atlasEntry{}

	grin, ok := face.NominalGlyph('😀')
	require.True(t, ok)
	ext, _ := face.GlyphExtents(grin)
	require.Zero(t, ext.Width, "the base glyph has no extents, or the test proves nothing")
	e := p.glyphEntry(atlasKey{face: face, gid: grin, size: 16})
	assert.False(t, e.empty, "a COLR glyph is not empty")
	assert.True(t, e.color, "it takes the colour path")

	space, ok := face.NominalGlyph(' ')
	if !ok {
		space = 0
	}
	if e := p.glyphEntry(atlasKey{face: face, gid: space, size: 16}); e != nil {
		assert.False(t, e.color, "a glyph that draws nothing is not a colour glyph")
	}
}
