package painter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/fontscan"
	"github.com/belluikit/typesetting/language"
)

// scriptRecorder records the script a lookup names before it resolves, and
// answers with face, from a font of the family it is given.
type scriptRecorder struct {
	script     language.Script
	set        bool
	atResolve  language.Script
	resolvedAt bool
	face       *font.Face
	family     string
}

func (m *scriptRecorder) SetQuery(fontscan.Query) {}

func (m *scriptRecorder) SetScript(s language.Script) { m.script, m.set = s, true }

func (m *scriptRecorder) ResolveFace(rune) *font.Face {
	m.atResolve, m.resolvedAt = m.script, m.set
	return m.face
}

func (m *scriptRecorder) FontMetadata(*font.Font) (string, font.Aspect) {
	return m.family, font.Aspect{}
}

// The system lookup names a rune's script before it resolves a face for it.
// Without the script, fontscan returns an arbitrary face once the family and
// its substitutes don't cover the rune: on a Pixel 9a that was the clock
// font, and every script bellui bundles no font for drew as boxes (#1740).
func TestResolveRuneFace_NamesTheScript(t *testing.T) {
	for _, c := range []struct {
		r      rune
		script language.Script
	}{
		{'ह', language.Devanagari},
		{'م', language.Arabic},
		{'ক', language.Bengali},
		{'ก', language.Thai},
		{'世', language.Han},
		{'⸺', language.Common},
		// No script to search by: unassigned and private use name none,
		// as before the fix.
		{0x0378, 0},
		{0xE000, 0},
	} {
		m := &scriptRecorder{}
		resolveRuneFace(m, c.r, fontscan.SansSerif, font.Aspect{})
		assert.True(t, m.resolvedAt, "%U: no script named before the face was resolved", c.r)
		assert.Equal(t, c.script, m.atResolve, "%U", c.r)
	}
}

// macOS's LastResort font claims every code point with placeholder glyphs.
// The lookup takes it for no font, so bellui draws its own missing-glyph box
// (#1446); any other face it returns.
func TestResolveRuneFace_RefusesLastResort(t *testing.T) {
	face := loadMeasureFont(theme.DefaultTextFont())
	require.NotNil(t, face)

	m := &scriptRecorder{face: face, family: ".lastresort"}
	assert.Nil(t, resolveRuneFace(m, 0x2BD1, fontscan.SansSerif, font.Aspect{}))

	m = &scriptRecorder{face: face, family: "notosans"}
	assert.Same(t, face, resolveRuneFace(m, 'ह', fontscan.SansSerif, font.Aspect{}))
}
