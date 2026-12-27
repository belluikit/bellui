//go:build !accessibility && !wasm

package mobile

import "github.com/belluikit/bellui/v2/geo"

// a11yFocusRing is a no-op without the accessibility bridge: there is no screen
// reader focus to track, so the in-scene focus ring (pre-rebrand tracker #759) is never drawn.
func (w *window) a11yFocusRing() (geo.Rectangle, bool) {
	return geo.Rectangle{}, false
}
