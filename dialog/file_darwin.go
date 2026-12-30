//go:build !ios && !android && !wasm && !js

package dialog

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
)

func getFavoriteLocation(homeURI bellui.URI, name string) (bellui.URI, error) {
	return storage.Child(homeURI, name)
}
