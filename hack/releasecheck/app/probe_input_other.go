//go:build (!darwin || ios) && !js

package main

import "errors"

// newProbeInput has no way to post input here: the probe drives the macOS
// desktop and, through "releasecheck web", a browser.
func newProbeInput() (probeInput, error) {
	return nil, errors.New("the probe posts input through AppKit, so it runs on macOS and, with releasecheck web, in a browser")
}
