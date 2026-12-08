package painter

import (
	"sync"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/typesetting/font"
)

// One chain serves every goroutine measuring its style, so resolving runes
// from several goroutines at once must not race (#1808). The runes are
// emoji no face has, which the chain records as having no colour face, and
// emoji only the stubbed system emoji font has, which add that face to the
// chain: the two writes resolution makes. The host's own fonts may join the
// chain too, through the system scan, so the test asserts no face joins it
// twice rather than which face draws what. Run under -race.
func TestDynamicFontMapResolvesConcurrently(t *testing.T) {
	sys := loadMeasureFont(colourTestResource(t))
	require.NotNil(t, sys)
	d, _ := noEmojiChain(t, nil)
	lookupEmojiFace = func(r rune) *font.Face {
		if _, ok := sys.NominalGlyph(r); ok {
			return sys
		}
		return nil
	}

	var emoji []rune
	for r := rune(0x1F300); r <= 0x1F64F; r++ {
		if unicode.Is(emojiPresentation, r) {
			emoji = append(emoji, r)
		}
	}
	emoji = append(emoji, '😀', '🫠', '👾')
	require.Greater(t, len(emoji), 100)

	const workers = 8
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := w; i < len(emoji)*2; i += workers {
				d.ResolveFace(emoji[i%len(emoji)])
				d.ResolveFace('a')
			}
		}()
	}
	wg.Wait()

	seen := map[*font.Face]bool{}
	for _, f := range d.faces {
		assert.False(t, seen[f], "a face joins the chain once")
		seen[f] = true
	}
	assert.True(t, hasColourGlyph(d.ResolveFace('😀'), '😀'), "😀 still resolves to a colour face")
}
