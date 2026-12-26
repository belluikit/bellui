//go:build !js

package main

import (
	"image"
	"io"
	"os"
	"path/filepath"
	"time"
)

const (
	probeTitle = "macOS desktop"
	noResize   = false
	// fastLimit is how long the app may take to handle ED-05's clicks.
	fastLimit = 10 * time.Second
)

// pageProbe is for a browser, which has no command line.
func pageProbe() string { return "" }

func probeFile(dir, name string) (io.WriteCloser, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.Create(filepath.Join(dir, name))
}

// probeExit is os.Exit, not a.Quit: quitting returns from main before the code
// is set.
func probeExit(code int) { os.Exit(code) }

// probeGrab is nil: the window's own Capture.
var probeGrab func() image.Image

// ctrlTabLeaves: Ctrl+Tab moves the focus out of a widget that keeps Tab.
const ctrlTabLeaves = true
