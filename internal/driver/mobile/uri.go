//go:build !android && !wasm

package mobile

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/storage"
)

func nativeURI(path string) bellui.URI {
	uri, err := storage.ParseURI(path)
	if err != nil {
		bellui.LogError("Error on parsing uri", err)
	}
	return uri
}
