package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
)

// measureMemo keeps one bellui.MeasureText result and everything it depends
// on. A widget that asks for the same measurement on every min-size pass then
// skips the global font metrics lookup, which hashes the string, size and
// style each time (#492, #487).
type measureMemo struct {
	key  measureKey
	size geo.Size
	ok   bool
}

// measureKey is the text and size, the style as the font metrics cache keys
// it (pointer fields resolved to values), and the cache generation, which
// changes whenever fonts or the theme do.
type measureKey struct {
	text                            string
	size                            float32
	bold, italic, monospace, symbol bool
	underline, strikethrough        bool
	tabWidth                        int
	weight                          bellui.TextWeight
	lineHeightScale, letterSpacing  float32
	direction                       bellui.TextDirection
	language                        string
	generation                      uint64
	scope                           string // the theme override it was measured in
}

// measure returns measureText(w, text, textSize, style), measuring again
// only when one of its inputs changed.
func (m *measureMemo) measure(w core.CanvasObject, text string, textSize float32, style bellui.TextStyle) geo.Size {
	key := measureKey{
		text: text, size: textSize,
		bold: style.Bold, italic: style.Italic, monospace: style.Monospace, symbol: style.Symbol,
		underline: style.Underline, strikethrough: style.Strikethrough,
		tabWidth:        style.TabWidth,
		weight:          style.ResolvedWeight(),
		lineHeightScale: style.ResolvedLineHeightScale(),
		letterSpacing:   style.ResolvedLetterSpacing(),
		direction:       style.Direction,
		language:        style.Language,
		generation:      cache.ThemeCacheGeneration(),
		scope:           cache.WidgetScopeID(w),
	}
	if m.ok && m.key == key {
		return m.size
	}
	m.size = measureText(w, text, textSize, style)
	m.key, m.ok = key, true
	return m.size
}
