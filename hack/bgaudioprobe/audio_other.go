//go:build !ios && !android

package main

import "errors"

// errNoAudio is a variable rather than an inline errors.New so that staticcheck
// does not prove startAudio never returns nil and flag main's error check
// (SA4023): that check is live on iOS and Android, and a lint:ignore for it
// matches on some staticcheck versions and not others (#1888).
var errNoAudio = errors.New("bgaudioprobe only plays audio on iOS")

func startAudio() error { return errNoAudio }

func stopAudio() {}

func audioStats() stats { return stats{state: "n/a"} }
