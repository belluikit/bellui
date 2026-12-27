//go:build accessibility && !wasm

package mobile

import (
	"runtime"
	"slices"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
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

// mobileA11yWindowEscapeCloser is mobileA11yEscapeCloser for the window w,
// with the platform's own edit menu first (#2034): it lies over everything
// bellui draws, a dialog included, and VoiceOver's cursor may be on a bellui
// element while it is up, so the scrub there has to close it. Within the
// menu's own items UIKit handles the scrub itself.
func mobileA11yWindowEscapeCloser(w *window) func() {
	if w.driver.editMenuShown() {
		return w.driver.HideEditMenu
	}
	return mobileA11yEscapeCloser(w.canvas)
}

// mobileA11yBackdrops says whether a pop-up that a tap outside closes gets a
// backdrop element. iOS's own menus and popovers have one, read as "Dismiss
// popup": with VoiceOver on, a touch beside the menu lands on it, and a
// double-tap closes the menu. Without it, bellui hid everything but the
// menu's items, a touch beside the menu found nothing, and only the scrub or
// picking an item closed it (#592). TalkBack has Back for this.
var mobileA11yBackdrops = runtime.GOOS == "ios"

// a11yBackdropID is the NodeID of the backdrop behind overlay, so its element
// keeps one handle while the overlay is up. The backdrop behind the
// platform's edit menu has a nil overlay.
type a11yBackdropID struct{ overlay core.CanvasObject }

// mobileA11yWindowBackdropNode returns the backdrop element of w: behind the
// platform's edit menu while it is up (#2034), else behind the top overlay
// (mobileA11yBackdropNode). The edit menu's comes first because it is the
// one a touch beside it closes, and one backdrop is all a touch can find.
// Unlike a bellui menu, the edit menu leaves the elements under it in place,
// so the backdrop is what a touch on an empty part of the screen finds.
func mobileA11yWindowBackdropNode(w *window) *accessibility.Node {
	if !w.driver.editMenuShown() {
		return mobileA11yBackdropNode(w.canvas)
	}
	return &accessibility.Node{
		AccessibleNode: core.AccessibleNode{
			Role:   core.RoleButton,
			Label:  lang.L("Dismiss"),
			NodeID: a11yBackdropID{},
		},
		Size: w.canvas.Size(),
	}
}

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

// mobileA11yBackdropAction performs action on the backdrop element of w: a
// double-tap or the scrub closes the pop-up, or the edit menu, as a tap
// outside it does.
func mobileA11yBackdropAction(w *window, action int) {
	if action != mobileA11yActionActivate && action != mobileA11yActionEscape {
		return
	}
	if closeIt := mobileA11yWindowEscapeCloser(w); closeIt != nil {
		closeIt()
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

// a11yOpener is an overlay that hides what lies under it from the screen
// reader, and what opened it.
type a11yOpener struct {
	overlay, opener core.CanvasObject
}

// trackOpeners records what opened each overlay the screen reader is shut
// into, and returns, for the overlays that closed since the last gather, what
// opened them, the lowest first: where the reader's cursor goes back to when a
// menu closes, as with a native menu (#592). What opened an overlay is the
// element the cursor was on when it appeared, or the canvas focus when the
// cursor was on none of ours.
func (st *a11yWindowState) trackOpeners(w *window, c core.Canvas) (returnTo []core.CanvasObject) {
	var shown []core.CanvasObject
	var barrier core.CanvasObject
	if overlays := c.Overlays(); overlays != nil {
		shown = overlays.List()
		for i := len(shown) - 1; i >= 0; i-- {
			if pt, ok := shown[i].(intdriver.InputPassThrough); ok && pt.PassesInputThrough() {
				continue
			}
			barrier = shown[i]
			break
		}
	}
	kept := st.openers[:0]
	for _, o := range st.openers {
		if o.overlay.Visible() && slices.Contains(shown, o.overlay) {
			kept = append(kept, o)
		} else if o.opener != nil {
			returnTo = append(returnTo, o.opener)
		}
	}
	st.openers = kept
	if barrier != nil && barrier.Visible() &&
		!slices.ContainsFunc(st.openers, func(o a11yOpener) bool { return o.overlay == barrier }) {
		opener := st.focused
		if t, ok := a11yTargets[a11yFocusedHandle.Load()]; ok && t.win == w && t.node.Object != nil {
			opener = t.node.Object
		}
		st.openers = append(st.openers, a11yOpener{barrier, opener})
	}
	return returnTo
}
