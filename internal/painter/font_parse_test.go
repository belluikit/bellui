package painter

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	"github.com/belluikit/typesetting/font"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/theme"
)

// TestFontChainsShareParsedFonts pins #446: the chain of every text style
// includes the bundled emoji font, which was parsed again for each of them.
func TestFontChainsShareParsedFonts(t *testing.T) {
	skipWithoutBundledEmoji(t)
	ReleaseFonts() // of a test app before this
	ClearFontCache()
	t.Cleanup(ClearFontCache)

	styles := []bellui.TextStyle{{}, {Bold: true}, {Italic: true}, {Bold: true, Italic: true}, {Monospace: true}}
	var chains []*FontCacheItem
	for _, style := range styles {
		chains = append(chains, CachedFontFace(style, nil, nil))
	}

	parses := FontParses()
	emoji := loadMeasureFont(theme.DefaultEmojiFont())
	require.NotNil(t, emoji)
	assert.Equal(t, parses, FontParses(), "the emoji font was parsed again")
	for i, chain := range chains {
		assert.Contains(t, chain.Fonts.(*dynamicFontMap).faces, emoji, "style %+v has its own parse of the emoji font", styles[i])
	}
}

// TestHoldFonts pins what spares every test that draws a parse of the bundled
// fonts (#2270): a new test app clears the font cache.
func TestHoldFonts(t *testing.T) {
	skipWithoutBundledEmoji(t)
	t.Cleanup(ClearFontCache)
	t.Cleanup(ReleaseFonts)
	HoldFonts(theme.DefaultTextFont(), nil, theme.DefaultEmojiFont())
	CachedFontFace(bellui.TextStyle{}, nil, nil) // the symbol fonts are kept for good
	draw := func() int64 {
		ClearFontCache()
		runtime.GC()
		parses := FontParses()
		CachedFontFace(bellui.TextStyle{}, nil, nil)
		return int64(FontParses() - parses)
	}
	assert.Zero(t, draw(), "a font still held was parsed again")
	ReleaseFonts()
	assert.EqualValues(t, 2, draw(), "nothing holds them any more")
}

// TestSweepReleasesUnusedParsedFonts checks parsed fonts live as long as
// something uses them, so an idle app still releases them.
func TestSweepReleasesUnusedParsedFonts(t *testing.T) {
	skipWithoutBundledEmoji(t)
	ReleaseFonts() // of a test app before this
	// The first chain also loads fonts the package keeps for good. Load them
	// before the clear, or they count below when this test runs first.
	CachedFontFace(bellui.TextStyle{}, nil, nil)
	ClearFontCache()
	t.Cleanup(ClearFontCache)

	CachedFontFace(bellui.TextStyle{}, nil, nil)
	SweepFontCache(time.Hour)
	runtime.GC()
	parses := FontParses()
	loadMeasureFont(theme.DefaultEmojiFont())
	assert.Equal(t, parses, FontParses(), "a sweep released a font a cached chain uses")

	SweepFontCache(-time.Hour) // expires every chain
	runtime.GC()
	loadMeasureFont(theme.DefaultEmojiFont())
	assert.Equal(t, parses+1, FontParses(), "a font nothing uses was kept")

	held := loadMeasureFont(theme.DefaultEmojiFont())
	SweepFontCache(-time.Hour)
	runtime.GC()
	assert.Same(t, held, loadMeasureFont(theme.DefaultEmojiFont()), "a font still held was parsed again (#1066)")
	assert.Equal(t, parses+1, FontParses(), "a font still held was parsed again (#1066)")
	SweepFontCache(-time.Hour)
	assert.Equal(t, []string{theme.DefaultEmojiFont().Name() + ", held"}, parsedFontsLeft(),
		"after the last sweep the parsed fonts should be only the one the test holds (#1961)")
	runtime.KeepAlive(held)
}

// skipWithoutBundledEmoji skips a test that needs the bundled emoji font. It
// is built in only with the bundled_emoji, ci or wasm tag (#1806), so a plain
// go test has no emoji font and theme.DefaultEmojiFont returns nil (#1960).
func skipWithoutBundledEmoji(t *testing.T) {
	t.Helper()
	if theme.DefaultEmojiFont() == nil {
		t.Skip("needs the bundled emoji font: run with -tags ci, bundled_emoji or wasm (#1960)")
	}
}

// parsedFontsLeft describes each font parsedFonts holds, sorted: the bundled
// font it was parsed from, or its size if it is none of them, and whether
// anything still holds its face.
func parsedFontsLeft() []string {
	bundled := append([]bellui.Resource{
		theme.DefaultTextFont(), theme.DefaultTextBoldFont(), theme.DefaultTextItalicFont(),
		theme.DefaultTextBoldItalicFont(), theme.DefaultTextMonospaceFont(),
		theme.DefaultSymbolFont(), theme.DefaultEmojiFont(),
	}, theme.DefaultSymbolsFallbackFonts()...)
	names := map[parsedFontKey]string{}
	for _, res := range bundled {
		if res == nil {
			continue
		}
		if content := res.Content(); len(content) > 0 {
			names[parsedFontKey{data: &content[0], size: len(content)}] = res.Name()
		}
	}

	var left []string
	parsedFonts.Range(func(key parsedFontKey, f weak.Pointer[font.Face]) bool {
		name, ok := names[key]
		if !ok {
			name = fmt.Sprintf("a %d-byte font", key.size)
		}
		state := "released"
		if f.Value() != nil {
			state = "held"
		}
		left = append(left, name+", "+state)
		return true
	})
	slices.Sort(left)
	return left
}
