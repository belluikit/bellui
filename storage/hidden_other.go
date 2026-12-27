//go:build android || ios || wasm || js

package storage

import "github.com/belluikit/bellui/v2"

func isHidden(_ bellui.URI) bool {
	return false
}
