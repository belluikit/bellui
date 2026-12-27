//go:build darwin && ios && !touchdebug

package app

import "github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"

// The touch-id trace is built only with -tags touchdebug (touchtrace_debug_ios.go),
// for checking the slot table on a device (#426). These are its no-op stand-ins.

func traceBegin([]uintptr, []touch.Event)           {}
func traceTouch(uintptr, touch.Type, []touch.Event) {}
func dropTouch(uintptr, touch.Type, float32) bool   { return false }
