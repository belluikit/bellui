package bellui

// fontFallbackRegister is set by internal/painter.init() so that
// RegisterFontFallback can reach the painter's font system without the root
// package importing it.
var fontFallbackRegister func(Resource)

// SetFontFallbackRegister wires the painter's fallback registration in. It is
// called automatically by the painter package on import and is not intended for
// application use.
func SetFontFallbackRegister(fn func(Resource)) {
	fontFallbackRegister = fn
}

// RegisterFontFallback adds res to the global font fallback chain. When the
// active font (and the theme's own fallbacks) lack a glyph for a rune, the
// registered fallback faces are consulted in registration order before any
// system-font scan.
//
// To draw bold or italic text in a fallback script, register those faces of
// the family too. The first registered family that has the glyph is used, and
// of its faces the one whose style and weight, as the font file declares them,
// best match the text's, by the CSS font-matching rule: a SemiBold request
// gets Bold when only Regular and Bold are registered. A variable font is
// drawn at the weight the text asks for.
//
// This is the portable way to add coverage for scripts the bundled fonts do not
// include — most commonly CJK. Unlike system-font scanning it works on every
// platform, including WebAssembly, where there are no scannable system fonts, so
// a compiled-in fallback is the only way to render such scripts in the browser.
// The same goes for emoji in a WebAssembly build with the no_emoji tag:
// registering a colour emoji font makes emoji draw in colour from it.
//
// Register fallbacks once at startup, before building the UI. Registering after
// text has been measured is supported but invalidates the font caches.
//
// Since: 1.0
func RegisterFontFallback(res Resource) {
	if res == nil || fontFallbackRegister == nil {
		return
	}
	fontFallbackRegister(res)
}
