package container

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/widget"
)

// DirectionScope is a container that establishes an ambient user-interface
// direction for its content, overriding the process-wide
// [github.com/belluikit/bellui/v2.SetLayoutDirection] for everything inside it.
// It lets a left-to-right subtree — for example an LTR settings dialog — flow
// naturally inside an otherwise right-to-left application (and vice versa).
//
// The scope governs layout mirroring, leading/trailing alignment, focus order
// and the base writing direction used while the subtree is measured and laid
// out. As with the process-global setting, mixed-direction text within a single
// run is still controlled per run by [github.com/belluikit/bellui/v2.TextStyle.Direction].
//
// Passing [github.com/belluikit/bellui/v2.DirectionAuto] makes the scope inherit
// the enclosing direction, so it is a no-op wrapper; use [DirectionLTR] or
// [DirectionRTL] to force a direction. Scopes nest, with the innermost winning.
//
// Passing [github.com/belluikit/bellui/v2.TextDirectionFirstStrong] leaves layout
// as it is around the scope, and makes the text drawn inside it take its
// direction from its letters, as a TextStyle with that Direction does: the
// text of a Button, a Chip, a Card or a tab, which their TextStyle does not
// reach. Text whose own Direction is not automatic keeps it. A layout scope
// inside keeps the text direction, and a popup a widget inside opens takes it
// too (Since: 1.10).
//
// Since: 1.0
type DirectionScope struct {
	widget.BaseWidget

	content   core.CanvasObject // the object whose subtree adopts direction
	direction bellui.Direction  // see SetDirection

	holder *bellui.Container
}

// NewDirectionScope returns a [DirectionScope] that lays out and paints obj
// under the given direction, regardless of the process-wide setting. Pass
// [github.com/belluikit/bellui/v2.DirectionLTR] or [DirectionRTL] to force a
// direction; [DirectionAuto] inherits the enclosing direction.
//
// Since: 1.0
func NewDirectionScope(obj core.CanvasObject, dir bellui.Direction) *DirectionScope {
	d := &DirectionScope{content: obj, direction: dir, holder: NewStack(obj)}
	d.ExtendBaseWidget(d)
	d.apply()

	// obj may have been measured/laid-out under the previous (global) direction
	// before being wrapped, so recompute it within the new scope.
	func() {
		s := uidir.ScopeOf(dir)
		uidir.PushScope(s)
		defer uidir.PopScope(s) // a panicking Refresh must not leave dir ambient
		obj.Refresh()
	}()
	return d
}

// Content returns what the scope holds.
//
// Since: 2.0
func (d *DirectionScope) Content() core.CanvasObject {
	own.Check()
	return d.content
}

// SetContent changes what the scope holds, and lays it out in the scope's
// direction. Setting the content it has already does nothing.
//
// Since: 2.0
func (d *DirectionScope) SetContent(content core.CanvasObject) {
	own.Check()
	if d.content == content {
		return
	}
	d.content = content
	d.Refresh()
}

// Direction returns the direction [DirectionScope.SetDirection] set, which the
// content takes. [DirectionOf] answers the one the scope itself sits in.
//
// Since: 2.0
func (d *DirectionScope) Direction() bellui.Direction {
	own.Check()
	return d.direction
}

// CreateRenderer is an internal method.
func (d *DirectionScope) CreateRenderer() core.WidgetRenderer {
	d.apply()
	return &directionScopeRenderer{scope: d, objs: []core.CanvasObject{d.holder}}
}

// apply gives the object tree the directions of what the scope holds.
func (d *DirectionScope) apply() {
	uidir.NoteScope()
	uidir.SetInherited(d, uidir.ScopeOf(d.direction))
}

// ScopedDirection reports the ambient direction this scope applies to its
// subtree. The driver paint walks read it structurally (via an interface, to
// avoid importing this package) so they can push the scope onto the per-goroutine
// uidir stack while painting the subtree — the paint-time mirror of the layout
// hook in internal/driver/common.Canvas.EnsureMinSize.
func (d *DirectionScope) ScopedDirection() bellui.Direction {
	return uidir.Layout(d.direction)
}

// ScopedTextDirection reports the text direction this scope applies to the
// text inside whose own direction is automatic:
// [github.com/belluikit/bellui/v2.TextDirectionFirstStrong] or DirectionAuto.
// The driver walks read it as they read [DirectionScope.ScopedDirection].
func (d *DirectionScope) ScopedTextDirection() bellui.Direction {
	return uidir.ScopeOf(d.direction).Text
}

// SetDirection updates the ambient direction applied to the content and
// re-lays-out the subtree. It is a no-op when the direction is unchanged.
//
// Since: 1.0
func (d *DirectionScope) SetDirection(dir bellui.Direction) {
	own.Check()
	if d.direction == dir {
		return
	}
	d.direction = dir
	d.Refresh()
}

// Refresh re-applies the scope to its content.
// Refreshing anything inside the scope, or adding to a container in it, lays it
// out in the scope's direction without calling this.
func (d *DirectionScope) Refresh() {
	if kids.Of(d.holder)[0] != d.content {
		kids.SetAt(d.holder, 0, d.content)
		d.holder.Refresh()
	}
	d.apply()

	// Refresh runs outside a layout walk, so push the directions the content
	// takes here, or its re-layout would read the global ones (#696, #1733).
	in := uidir.Scope{Dir: d.contentDirection(), Text: d.ScopedTextDirection()}
	if in.Text == bellui.DirectionAuto {
		in.Text = driver.TextDirectionOf(d)
	}
	uidir.PushScope(in)
	defer uidir.PopScope(in)

	d.content.Refresh()
	d.BaseWidget.Refresh()
}

// DirectionOf returns the layout direction that applies to obj where it sits,
// always [github.com/belluikit/bellui/v2.DirectionLTR] or
// [github.com/belluikit/bellui/v2.DirectionRTL]: the
// innermost [DirectionScope] enclosing obj, else the direction of obj's canvas
// (an optional SetDirection on the window canvas), else the process-wide
// direction ([github.com/belluikit/bellui/v2.CurrentLayoutDirection], or the
// locale's when that is automatic). An object not on any canvas gets the
// process-wide direction. A scope's own direction applies to its content, so
// for a scope this is the direction it sits in.
//
// [github.com/belluikit/bellui/v2/lang.IsRTLDirection] gives the same answer only
// inside a layout or paint walk, which pushes the scopes it crosses. Widgets
// call DirectionOf instead from code that runs outside one: an event handler
// (a swipe, a tap's hit-test, an arrow key), or a Refresh triggered by a timer
// or a data binding that re-lays-out the widget. The answer is right at once
// after obj moved: into a container or a widget, out of one, or into another
// scope. Code that assigns a Container's Objects, or fields a widget's renderer
// takes its objects from, refreshes it first. BaseWidget.Refresh
// and Resize and a Container's Refresh and layout already run in the
// direction the object sits in, so a widget's renderer reads
// lang.IsRTLDirection as it does in a layout pass.
//
// Since: 1.0
func DirectionOf(obj core.CanvasObject) bellui.Direction {
	return driver.ResolvedDirectionOf(obj)
}

// contentDirection is the direction the scope's content takes: its own, or
// the one it sits in when it is automatic.
func (d *DirectionScope) contentDirection() bellui.Direction {
	if dir := d.ScopedDirection(); dir != bellui.DirectionAuto {
		return dir
	}
	return DirectionOf(d)
}

type directionScopeRenderer struct {
	scope *DirectionScope

	objs []core.CanvasObject
}

func (r *directionScopeRenderer) Destroy() {
}

func (r *directionScopeRenderer) Layout(s geo.Size) {
	sc := uidir.ScopeOf(r.scope.direction)
	uidir.PushScope(sc)
	defer uidir.PopScope(sc)

	r.scope.holder.Resize(s)
}

func (r *directionScopeRenderer) MinSize() geo.Size {
	sc := uidir.ScopeOf(r.scope.direction)
	uidir.PushScope(sc)
	defer uidir.PopScope(sc)

	return r.scope.content.MinSize()
}

func (r *directionScopeRenderer) HeightForWidth(width float32) float32 {
	sc := uidir.ScopeOf(r.scope.direction)
	uidir.PushScope(sc)
	defer uidir.PopScope(sc)

	return r.scope.content.HeightForWidth(width)
}

func (r *directionScopeRenderer) WidthForHeight(height float32) float32 {
	sc := uidir.ScopeOf(r.scope.direction)
	uidir.PushScope(sc)
	defer uidir.PopScope(sc)

	if f, ok := r.scope.content.(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

func (r *directionScopeRenderer) Objects() []core.CanvasObject {
	return r.objs
}

func (r *directionScopeRenderer) Refresh() {
}
