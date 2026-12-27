package painter

import (
	_ "embed"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/shaping"
)

// testColourFont is a subset of Google's COLRv1 Noto Color Emoji (OFL): 😀 🫠
// ❤ ⭐ 👾 ⏸ 🎦 and U+FE0F.
//
//go:embed testdata/NotoColorEmoji-COLRv1-subset.ttf
var testColourFont []byte

func colourTestResource(*testing.T) bellui.Resource {
	return &bellui.StaticResource{StaticName: "NotoColorEmoji-COLRv1-subset.ttf", StaticContent: testColourFont}
}

// noEmojiChain is the chain of a build without the bundled emoji face
// (-tags no_emoji), with the system font lookups stubbed out: system emoji
// comes from systemEmoji, or nothing when it is nil.
func noEmojiChain(t *testing.T, systemEmoji *font.Face) (d *dynamicFontMap, lookups *int) {
	t.Helper()
	resetFallbacks()
	t.Cleanup(resetFallbacks)
	orig := lookupEmojiFace
	t.Cleanup(func() { lookupEmojiFace = orig })
	lookups = new(int)
	lookupEmojiFace = func(r rune) *font.Face {
		*lookups++
		if systemEmoji != nil {
			if _, ok := systemEmoji.NominalGlyph(r); ok {
				return systemEmoji
			}
		}
		return nil
	}
	d = lookupFaces(theme.DefaultTextFont(), theme.DefaultTextFont(), nil, "", bellui.TextStyle{})
	require.Nil(t, d.emoji)
	d.localePending = false // no host fonts
	return d, lookups
}

// Without the bundled emoji face, an emoji-presentation rune is drawn from a
// colour face, not from a bundled monochrome symbol face that comes first in
// the chain and covers it too (#1803).
func TestNoBundledEmoji_EmojiPresentationPrefersColour(t *testing.T) {
	d, _ := noEmojiChain(t, nil)
	_, symbol := d.ResolveFace('⭐').NominalGlyph('⭐')
	require.True(t, symbol, "a bundled symbol face covers ⭐, or the test proves nothing")
	require.False(t, hasColourGlyph(d.ResolveFace('⭐'), '⭐'), "no colour face yet: the symbol face draws ⭐")

	d, _ = noEmojiChain(t, nil)
	registerFallback(colourTestResource(t))
	star := d.ResolveFace('⭐')
	assert.True(t, hasColourGlyph(star, '⭐'), "a registered colour font draws ⭐")
	assert.Same(t, star, d.ResolveFace('😀'), "and 😀, from the same face, now in the chain")
	assert.Same(t, d.faces[0], d.ResolveFace('a'), "plain text keeps the theme face")
}

// The system's emoji font is used when no registered font has the colour
// glyph, and a rune no colour face has is looked up once.
func TestNoBundledEmoji_SystemEmojiFont(t *testing.T) {
	sys := loadMeasureFont(colourTestResource(t))
	require.NotNil(t, sys)
	d, lookups := noEmojiChain(t, sys)
	assert.Same(t, sys, d.ResolveFace('⭐'))
	assert.Equal(t, 1, *lookups)
	assert.Same(t, sys, d.ResolveFace('😀'), "found in the chain")
	assert.Equal(t, 1, *lookups, "without another system lookup")

	d, lookups = noEmojiChain(t, nil)
	d.ResolveFace('⚡')
	d.ResolveFace('⚡')
	assert.Equal(t, 1, *lookups, "a rune without a colour face is not looked up again")
}

// ❤ defaults to text: it stays in the symbol face unless U+FE0F asks for
// emoji, which works without the bundled emoji face too (#1260, #1803).
func TestNoBundledEmoji_VariationSelector(t *testing.T) {
	d, _ := noEmojiChain(t, nil)
	registerFallback(colourTestResource(t))

	faceOf := func(s string) *font.Face {
		text := []rune(s)
		runs := (&shaping.Segmenter{}).Split(shaping.Input{
			Text: text, RunEnd: len(text), Face: d.ResolveFace(' '), Size: float32ToFixed266(16),
		}, withPresentation(d, text))
		for _, run := range runs {
			if text[run.RunStart] == '❤' {
				return run.Face
			}
		}
		t.Fatalf("no run starts with ❤ in %q", s)
		return nil
	}
	assert.False(t, hasColourGlyph(faceOf("❤"), '❤'), "❤ alone is text")
	assert.True(t, hasColourGlyph(faceOf("❤️"), '❤'), "❤ + U+FE0F is emoji")
}

// Drawn, not only resolved: without the bundled emoji face, ⭐ and ❤️ draw
// in colour from a registered COLRv1 font, through the COLR renderer, while
// ❤ and ⭐︎ stay plain glyphs (#1803).
func TestNoBundledEmoji_DrawsColour(t *testing.T) {
	d, _ := noEmojiChain(t, nil)
	registerFallback(colourTestResource(t))

	chroma := func(s string) int {
		img := image.NewNRGBA(image.Rect(0, 0, 120, 80))
		DrawString(img, s, color.Black, d, 40, 1, bellui.TextStyle{})
		most, inked := 0, false
		for i := 0; i < len(img.Pix); i += 4 {
			p := img.Pix[i : i+4]
			if p[3] == 0 {
				continue
			}
			inked = true
			most = max(most, int(max(p[0], p[1], p[2]))-int(min(p[0], p[1], p[2])))
		}
		require.True(t, inked, "%q drew nothing", s)
		return most
	}
	for _, s := range []string{"❤", "⭐\uFE0E"} {
		assert.Zero(t, chroma(s), "%q draws as a plain glyph", s)
	}
	for _, s := range []string{"⭐", "❤\uFE0F", "😀", "🫠"} {
		assert.Greater(t, chroma(s), 60, "%q draws as colour emoji", s)
	}
}
