//go:build !before1679

package main

import (
	"net/http"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

func bound(t *http.Transport) *http.Transport { return source.BoundWindowForProbes(t) }

func open(url string) (*source.FFmpegSource, error) {
	return source.NewFFmpegSourceURL(url, source.WithBuffer(source.Buffer{Prefetch: *pre, Ahead: *ahead, MaxBytes: *most}))
}

func started(s *source.FFmpegSource) { s.PlaybackStarted() }
