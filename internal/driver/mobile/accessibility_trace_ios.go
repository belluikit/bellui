//go:build accessibility && ios && !wasm && !a11ydebug

package mobile

// The VoiceOver trace is compiled in only with -tags a11ydebug; see
// accessibility_trace_debug_ios.go.

func traceA11yElements([]mobileA11yNode) {}

func traceA11yFocus(uintptr, bool) {}

func traceA11yAction(uintptr, int) {}
