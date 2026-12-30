package driver

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/lang"
)

func init() {
	dirhook.SetEnter(EnterDirectionOf, uidir.PopTop)
}

// DirectionOf reports the layout direction that applies to obj where it sits:
// the innermost direction scope enclosing it on its canvas (or the direction
// an overlay inherited from the widget that opened it), else the canvas' own
// direction (Canvas.SetDirection). ok is false when neither applies, or obj
// is on no canvas, and the caller falls back to the process-global direction.
// A scope's own direction applies to its content, not to itself, so for a
// scope this is the direction it sits in.
//
// A layout or paint walk pushes the scopes it crosses, and while a direction
// can differ anywhere it pushes the canvas' resolved direction at its root
// (see uidir), so inside a walk the ambient direction is returned without a
// lookup. Elsewhere — an event handler, a Refresh from a timer, an animation
// or a data binding — the object tree has it.
func DirectionOf(obj core.CanvasObject) (bellui.Direction, bool) {
	d, ok, _ := directionsOf(obj)
	return d, ok
}

// directionsOf is [DirectionOf] and [TextDirectionOf] from one lookup.
func directionsOf(obj core.CanvasObject) (d bellui.Direction, ok bool, text bellui.Direction) {
	ambient, in := uidir.Ambient()
	if in && ambient.Dir != bellui.DirectionAuto {
		return ambient.Dir, true, ambient.Text
	}
	// Nothing, or only a text direction, is ambient: the rest is looked up.
	text = ambient.Text
	if obj != nil && uidir.ScopesInUse() {
		s := uidir.At(obj)
		if !in {
			text = s.Text
		}
		if s.Dir != bellui.DirectionAuto {
			return s.Dir, true, text
		}
	}
	d, ok = layoutDirectionOf(obj)
	return d, ok, text
}

// layoutDirectionOf is DirectionOf for an object in no scope with a layout
// direction: its canvas' own direction, if it has one.
func layoutDirectionOf(obj core.CanvasObject) (bellui.Direction, bool) {
	if c := cache.GetCanvasForObject(obj); c != nil {
		return canvasDirection(c)
	}
	return bellui.DirectionAuto, false // on no window: the global direction
}

// ResolvedDirectionOf is [DirectionOf] resolved to a concrete direction,
// falling back to the process-global one: always DirectionLTR or DirectionRTL.
func ResolvedDirectionOf(obj core.CanvasObject) bellui.Direction {
	if d, ok := DirectionOf(obj); ok {
		return d
	}
	return GlobalDirection()
}

// GlobalDirection is the direction lang.IsRTLDirection reports, as a concrete
// direction: outside a walk, the process-global one.
func GlobalDirection() bellui.Direction {
	if lang.IsRTLDirection() {
		return bellui.DirectionRTL
	}
	return bellui.DirectionLTR
}

// InDirectionOf runs f with obj's direction as the ambient one, so a layout f
// performs outside a layout walk — a Refresh that re-lays a widget out after
// a tap, a timer or a binding, a Container's Add, a widget resized by hand —
// mirrors as the walk would (#696, #749). See [EnterDirectionOf].
func InDirectionOf(obj core.CanvasObject, f func()) {
	if EnterDirectionOf(obj) {
		defer uidir.PopTop()
	}
	f()
}

// EnterDirectionOf makes obj's direction the ambient one, and reports whether
// it pushed one; the caller pops it with uidir.PopTop. Inside a walk, or
// another InDirectionOf, a direction is already ambient and nothing is
// pushed, unless obj is a scope or an overlay that inherited a direction:
// those push their own, as the walk does around their subtree. While no
// direction other than the global one can apply anywhere (dirhook.InUse) it
// pushes nothing, keeping uidir's no-scope fast path for the text measured
// meanwhile. Otherwise it pushes the resolved direction even when that is
// the global one, so the objects refreshed meanwhile find it ambient instead
// of looking themselves up.
//
// It is the hook the root package's Container and the widget bases reach
// through internal/dirhook.
func EnterDirectionOf(obj core.CanvasObject) bool {
	if !dirhook.InUse() {
		return false
	}
	// A scope, or an overlay that inherited its opener's direction, lays its
	// content out in its own direction, not the one it sits in, whatever
	// direction is ambient where it is refreshed. What it leaves automatic is
	// the direction where it sits.
	s, ok := scopeOf(obj)
	if !ok {
		if _, ok := uidir.Ambient(); ok {
			return false
		}
	}
	d, dok, text := directionsOf(obj)
	if !dok {
		d = GlobalDirection()
	}
	uidir.PushScope(s.Within(uidir.Scope{Dir: d, Text: text}))
	return true
}

// TextDirectionOf reports the text direction that applies to obj where it
// sits: [bellui.TextDirectionFirstStrong] inside a direction scope that makes
// the text inside take its direction from its letters, or an overlay opened
// from inside one; else DirectionAuto (#1733). A scope's own applies to its
// content, so for a scope this is the one it sits in.
func TextDirectionOf(obj core.CanvasObject) bellui.Direction {
	_, _, text := directionsOf(obj)
	return text
}

// RootDirection is the direction a walk of a canvas whose own direction is
// d pushes at its root: d itself, or, while a direction other than the global
// one can apply somewhere (dirhook.InUse), the resolved global direction, so
// that a Refresh or Resize inside the walk finds a direction ambient and
// never looks itself up (#760). DirectionAuto pushes nothing, keeping uidir's
// no-scope fast path for an app without scopes.
func RootDirection(d bellui.Direction) bellui.Direction {
	if d != bellui.DirectionAuto || !dirhook.InUse() {
		return d
	}
	return GlobalDirection()
}

// InheritDirection makes overlay, which a widget is about to show, take the
// direction opener sits in: a popup opened from inside a DirectionScope lays
// out and paints in the scope's direction although overlays are outside the
// content tree (#749). Nothing is recorded when opener is in the global
// direction. The overlay stack forgets the overlay when it is removed.
func InheritDirection(overlay, opener core.CanvasObject) {
	if !dirhook.InUse() || opener == nil {
		uidir.ForgetInherited(overlay)
		return
	}
	var s uidir.Scope
	if d, ok := DirectionOf(opener); ok {
		s.Dir = d
	}
	s.Text = TextDirectionOf(opener)
	uidir.SetInherited(overlay, s) // a zero s forgets overlay
}

// ApplyDirection makes obj apply dir to its subtree as a container
// DirectionScope given dir does, wherever obj sits: an overlay with no opener
// (a dialog's body, a navigation drawer) takes a direction the app chose for
// it (#1744). DirectionAuto removes it. An overlay's entry is forgotten when
// it leaves its canvas' overlay stack, as an inherited one is; any other
// object keeps it while it lives. Text inside obj that was already laid out
// keeps the alignment it resolved until it is refreshed, so a caller that
// changes the direction of an object already laid out refreshes it, as
// DirectionScope.Refresh does.
func ApplyDirection(obj core.CanvasObject, dir bellui.Direction) {
	uidir.SetInherited(obj, uidir.ScopeOf(dir)) // a zero scope forgets obj
}

// canvasDirection is c's own direction (Canvas.SetDirection); ok is false
// when c has none.
func canvasDirection(c core.Canvas) (bellui.Direction, bool) {
	if dc, ok := c.(interface{ Direction() bellui.Direction }); ok {
		if d := dc.Direction(); d != bellui.DirectionAuto {
			return d, true
		}
	}
	return bellui.DirectionAuto, false
}

// ScopeDirection is the direction obj applies to its subtree: a direction
// scope's own, or the one an overlay inherited from its opener. ok is false
// for any other object, and for an automatic scope.
func ScopeDirection(obj core.CanvasObject) (bellui.Direction, bool) {
	s, _ := scopeOf(obj)
	return s.Dir, s.Dir != bellui.DirectionAuto
}

// scopeOf is what obj applies to its subtree, both directions: a direction
// scope's own, or the ones an overlay inherited from its opener. ok is false
// for any other object, and for a scope that applies nothing.
func scopeOf(obj core.CanvasObject) (uidir.Scope, bool) {
	if ds, ok := obj.(directionScoped); ok {
		s := uidir.Scope{Dir: ds.ScopedDirection()}
		if ts, ok := obj.(textScoped); ok {
			s.Text = ts.ScopedTextDirection()
		}
		return s, !s.IsZero()
	}
	return uidir.Inherited(obj)
}

// IsRTLAt reports whether obj sits in a right-to-left layout: [DirectionOf],
// else the process-global direction (lang.IsRTLDirection). It is the reading
// for code outside a layout or paint walk — an event handler, a Refresh that
// re-lays-out — where lang.IsRTLDirection alone sees only the global direction.
func IsRTLAt(obj core.CanvasObject) bool {
	return ResolvedDirectionOf(obj) == bellui.DirectionRTL
}
