//go:build accessibility && ios && !wasm && a11ydebug

package mobile

/*
void belluiSetA11yTraceGeometry(int on);
*/
import "C"

import (
	"fmt"
	"log"
	"strings"
)

// The editing proxy logs VoiceOver's caret moves and the rectangles it asks
// for (#194); see belluiA11yTraceGeometry in app/darwin_ios.m.
func init() {
	C.belluiSetA11yTraceGeometry(1)
}

// traceA11yElements logs the element list handed to VoiceOver, in the order
// it is published, which is the order a swipe moves through (#592).
func traceA11yElements(nodes []mobileA11yNode) {
	var b strings.Builder
	for i := range nodes {
		if i > 0 {
			b.WriteString(" | ")
		}
		b.WriteString(a11yTraceName(&nodes[i]))
	}
	log.Printf("a11ydbg elements n=%d: %s", len(nodes), b.String())
}

// traceA11yFocus logs VoiceOver focus entering or leaving an element: a swipe
// that moves focus shows as a lost line for one element and a focused line
// for the next.
func traceA11yFocus(handle uintptr, focused bool) {
	name := a11yTraceLabel(handle)
	state := "lost"
	if focused {
		state = "focused"
	}
	log.Printf("a11ydbg focus %s h=%x %q", state, handle, name)
}

// traceA11yAction logs an action VoiceOver performs on an element: an
// activation, an adjustment, a scroll, a custom action, or the two-finger
// scrub that dismisses (Escape).
func traceA11yAction(handle uintptr, action int) {
	log.Printf("a11ydbg action %d on h=%x %q", action, handle, a11yTraceLabel(handle))
}

func a11yTraceLabel(handle uintptr) string {
	t, ok := mobileA11yLookup(handle)
	if !ok || t.node == nil {
		return "?"
	}
	if t.node.Label != "" {
		return t.node.Label
	}
	return t.node.Role.String()
}

func a11yTraceName(n *mobileA11yNode) string {
	if n.label != "" {
		return n.label
	}
	if n.value != "" {
		return "=" + n.value
	}
	return fmt.Sprintf("role%d", n.role)
}
