//go:build !darwin || ios

package main

import "errors"

type osKey struct{}

var osTab, osSpace, osReturn, osEscape, osLeft, osUp osKey

func sendKey(osKey) error { return errors.New("-popups sends real key events on macOS only") }
