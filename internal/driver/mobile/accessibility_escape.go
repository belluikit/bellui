//go:build accessibility && !wasm

package mobile

import (
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	intdriver "github.com/belluikit/bellui/internal/driver"
)

// a11yOverlayDismisser is an overlay that closes the way a tap outside it
// does: internal/widget.OverlayContainer, which hosts PopUpMenu (an Entry's
// text menu, a Select's list).
type a11yOverlayDismisser interface {
	Dismiss()
}

// mobileA11yEscapeCloser returns what VoiceOver's two-finger scrub closes
// when the element it lands on is not dismissable itself, or nil when
// nothing would close and VoiceOver should hear NO (#592).
//
// Natively the scrub climbs from the focused element through its containers
// to the first that takes it. Bellui's elements are a flat list, so the
// climb ends at once and a menu item could not close its menu. This stands
// in for it: first the Escape key's own meaning (driver.HandleEscape: the
// innermost pop-up or dialog), then, for a menu, which does not take Escape
// on mobile, the innermost overlay's own dismissal, the one a tap outside it
// performs. The Escape key itself is unchanged.
func mobileA11yEscapeCloser(c core.Canvas) func() {
	if c == nil {
		return nil
	}
	if intdriver.EscapeWouldDismiss(c) {
		return func() { intdriver.HandleEscape(c) }
	}
	if h, ok := c.Focused().(event.EscapeHandler); ok && h.HandlesEscape() {
		return nil // the focused field is composing: its own state comes first
	}
	overlays := c.Overlays()
	if overlays == nil {
		return nil
	}
	top := overlays.Top()
	if top == nil || !top.Visible() {
		return nil
	}
	if d, ok := top.(a11yOverlayDismisser); ok {
		return d.Dismiss
	}
	return nil
}
