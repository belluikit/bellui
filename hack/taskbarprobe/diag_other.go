//go:build !windows

package main

import "github.com/belluikit/bellui/v2"

// diagWindow is a no-op off Windows.
func diagWindow(w bellui.Window) {}
