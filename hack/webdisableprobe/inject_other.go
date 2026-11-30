//go:build !darwin && !windows

package main

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/webview"
)

// inject has no way to inject input here: a finger, adb, xdotool or a driver
// script does, in the 12 s of each phase.
func inject(bellui.Window, geo.Rectangle, *webview.WebView) map[string]bool { return nil }

// belluiHasKeys isn't known here.
func belluiHasKeys(bellui.Window) bool { return true }

// hits is known on iOS only.
func hits() string { return "" }
