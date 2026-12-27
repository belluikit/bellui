//go:build !tamago && !noos

package test

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
)

// NewTempWindow creates and registers a new window for test purposes.
// This window will get removed automatically once the running test ends.
//
// Since: 1.0
func NewTempWindow(t testing.TB, content core.CanvasObject) bellui.Window {
	window := NewWindow(content)
	t.Cleanup(window.Close)
	return window
}
