//go:build accessibility && !wasm

package mobile

import (
	"runtime"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/internal/accessibility"
	intdriver "github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/lang"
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

// mobileA11yBackdrops says whether a pop-up that a tap outside closes gets a
// backdrop element. iOS's own menus and popovers have one, read as "Dismiss
// popup": with VoiceOver on, a touch beside the menu lands on it, and a
// double-tap closes the menu. Without it, bellui hid everything but the
// menu's items, a touch beside the menu found nothing, and only the scrub or
// picking an item closed it (#592). TalkBack has Back for this.
var mobileA11yBackdrops = runtime.GOOS == "ios"

// a11yBackdropID is the NodeID of the backdrop behind overlay, so its element
// keeps one handle while the overlay is up.
type a11yBackdropID struct{ overlay core.CanvasObject }

// mobileA11yBackdropNode returns the backdrop element for the top overlay of
// c, or nil when that overlay doesn't close on a tap outside it. It covers
// the canvas; the iOS bridge reads it last and ranks it under every other
// element at a touch, so it is what a touch beside the pop-up finds.
// Activating it closes what the scrub closes (mobileA11yEscapeCloser). It is
// pressable because the overlay takes a tap, as both kinds here do.
func mobileA11yBackdropNode(c core.Canvas) *accessibility.Node {
	overlays := c.Overlays()
	if overlays == nil {
		return nil
	}
	top := overlays.Top()
	if top == nil || !top.Visible() || !a11yClosesOnTapOutside(top) || mobileA11yEscapeCloser(c) == nil {
		return nil
	}
	return &accessibility.Node{
		AccessibleNode: core.AccessibleNode{
			Object: top,
			Role:   core.RoleButton,
			Label:  lang.L("Dismiss"),
			NodeID: a11yBackdropID{top},
		},
		Size: c.Size(),
	}
}

// a11yClosesOnTapOutside reports whether a tap outside the overlay o closes
// it: a menu's overlay, or a pop-up that offers to be dismissed (a modal one,
// such as a dialog, doesn't).
func a11yClosesOnTapOutside(o core.CanvasObject) bool {
	if _, ok := o.(a11yOverlayDismisser); ok {
		return true
	}
	if a, ok := o.(core.AccessibleActioner); ok {
		for _, act := range a.AccessibleActions() {
			if act.Name == core.ActionDismiss {
				return true
			}
		}
	}
	return false
}
