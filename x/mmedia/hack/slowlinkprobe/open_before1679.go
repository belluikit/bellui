//go:build before1679

package main

import (
	"net/http"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

func bound(t *http.Transport) *http.Transport { return t }

// Built with the tag before1679 against a checkout from before #1679, whose
// reader takes no Buffer, to compare the two.
func open(url string) (*source.FFmpegSource, error) { return source.NewFFmpegSourceURL(url) }

func started(*source.FFmpegSource) {}
