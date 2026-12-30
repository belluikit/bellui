//go:build !no_emoji && (bundled_emoji || ci || wasm)

package theme

import (
	_ "embed"

	"github.com/belluikit/bellui/v2"
)

// The bundled emoji font (EmojiOne) is embedded only where it is asked for
// or still needed (#1806): with the bundled_emoji tag, in ci builds so that
// golden images do not depend on the host's emoji font, and on WebAssembly,
// which has no system fonts to scan. Everywhere else emoji come from the
// platform's own emoji font.
// unbundled-emoji.go holds the complement of this constraint.

//go:embed font/EmojiOneColor.otf
var emojiFontData []byte

var emoji = &bellui.StaticResource{
	StaticName:    "EmojiOneColor.otf",
	StaticContent: emojiFontData,
}
