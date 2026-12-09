//go:build no_emoji || !(bundled_emoji || ci || wasm || android)

package theme

import "github.com/belluikit/bellui"

// No bundled emoji font: emoji are drawn with the platform's own colour emoji
// font, found through the system font scan (#1806). See bundled-emoji.go for
// where the bundled font is still embedded.
var emoji bellui.Resource
