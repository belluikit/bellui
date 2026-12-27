// Package widget defines the UI widgets within the Bellui toolkit.
package widget // import "github.com/belluikit/bellui/widget"

import (
	"fmt"
	"github.com/belluikit/bellui/internal/tree"
	"log"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/internal/dirhook"
	"github.com/belluikit/bellui/internal/layoutgen"
	"github.com/belluikit/bellui/internal/paintgen"
	"github.com/belluikit/bellui/internal/v2mode"
	internalWidget "github.com/belluikit/bellui/internal/widget"
	"github.com/belluikit/bellui/theme"
)

// onMain runs fn on the main goroutine. If already on main, it runs directly.
// Otherwise it dispatches via bellui.DoAndWait to ensure the function completes
// before returning. This makes widget mutating methods safe to call from any goroutine.
func onMain(fn func()) {
	bellui.RunOnMain(fn)
}

// StateSyncer is an optional interface that widgets implement to sync their
// public fields to internal rendering state. If a widget implements this,
// BaseWidget.Refresh() calls SyncState() automatically before the renderer's
// Refresh(), ensuring state is always consistent.
//
// This eliminates the class of bugs where a widget's Refresh() forgets to
// sync internal state (segments, sub-widgets, caches) before triggering
// a renderer redraw.
//
// Example:
//
//	func (e *Entry) SyncState() {
//	    e.syncSegments()
//	    e.text.Refresh()
//	}
type StateSyncer interface {
	SyncState()
}

// DebugRefresh enables logging of every widget Refresh() call.
// Set to true during development to trace the refresh cascade.
//
//	widget.DebugRefresh = true
var DebugRefresh bool

// DebugLayout enables logging of MinSize calculations and Resize calls.
// Set to true during development to understand why widgets get specific sizes.
//
//	widget.DebugLayout = true
var DebugLayout bool

// BaseWidget provides a helper that handles basic widget behaviours.
type BaseWidget struct {
	v2node    tree.Node
	v2pending bool // Refresh was asked for and not run yet
	v2mu      sync.RWMutex
	noCopy    noCopy // so `go vet` can complain if a widget is passed by value (copied)

	size     geo.Size
	position geo.Position
	Hidden   bool

	impl core.Widget
	// themeCache is read on the layout path (Theme → MinSize) while Refresh
	// clears it, potentially from a different goroutine (multiple engine
	// instances, or a binding-driven refresh overlapping a layout pass), so it
	// is accessed atomically to stay data-race-free (pre-rebrand tracker #604). A plain interface
	// field would tear; atomic.Value can't be used because distinct themes are
	// distinct concrete types.
	themeCache atomic.Pointer[bellui.Theme]
	refreshing bool // re-entrance guard

	accessibilityLabel string
	toolTipText        string
}

// SetAccessibilityLabel sets an application-supplied accessible label that
// takes precedence over the widget's intrinsic AccessibleLabel. Use it to
// name widgets without visible text, such as icon-only buttons:
//
//	btn := widget.NewIconButton(theme.DeleteIcon(), onDelete)
//	btn.SetAccessibilityLabel(lang.L("Delete"))
//
// It only affects widgets that implement [core.Accessible].
func (w *BaseWidget) SetAccessibilityLabel(label string) {
	w.accessibilityLabel = label
}

// AccessibilityLabel returns the label set via [BaseWidget.SetAccessibilityLabel],
// or an empty string when none is set. It implements [core.AccessibleLabelOverrider].
func (w *BaseWidget) AccessibilityLabel() string {
	return w.accessibilityLabel
}

// SetToolTipText sets the hover tooltip text for this widget. The desktop driver
// shows the text in a small bubble after a short hover delay, and hides it when
// the pointer leaves; an empty string (the default) means no tooltip. This is
// the ergonomic, driver-level replacement for wrapping a widget in
// widget.NewTooltip:
//
//	btn := widget.NewIconButton(theme.ContentAddIcon(), onNew)
//	btn.SetToolTipText(lang.L("New file"))
//
// Since: 1.0
func (w *BaseWidget) SetToolTipText(text string) {
	w.toolTipText = text
}

// ToolTip returns the tooltip text set via [BaseWidget.SetToolTipText], or an
// empty string when none is set. It implements [core.ToolTipable], so every
// widget can carry a hover tooltip.
//
// Since: 1.0
func (w *BaseWidget) ToolTip() string {
	return w.toolTipText
}

// ExtendBaseWidget is used by an extending widget to make use of BaseWidget functionality.
func (w *BaseWidget) ExtendBaseWidget(wid core.Widget) {
	if w.impl != nil {
		return
	}

	w.impl = wid
}

// Size gets the current size of this widget.
func (w *BaseWidget) Size() geo.Size {
	w.v2r()
	v := w.size
	w.v2ru()
	return v
}

// Resize sets a new size for a widget.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *BaseWidget) Resize(size geo.Size) {
	if size == w.Size() {
		return
	}

	wider := w.size.Width != size.Width
	w.v2w()
	w.size = size
	w.v2wu()

	impl := w.super()
	if impl == nil {
		return
	}

	if DebugLayout {
		log.Printf("[layout] Resize %T → %v (min %v)", impl, size, w.MinSize())
	}

	r := cache.Renderer(impl)
	if dirhook.InUse() {
		// Resized outside a layout walk (by hand, or by a parent's Refresh),
		// the layout runs in the direction the widget sits in (#749).
		layoutInDirection(impl, r, size)
	} else {
		r.Layout(size)
	}
	if v2mode.Tree {
		tree.Mark(impl)
	}
	if v2mode.Heights && wider {
		if _, ok := impl.(core.WidthAsker); !ok {
			w.v2node.NewWidth()
		}
	}
	internalWidget.Repaint(impl)
}

// Position gets the current position of this widget, relative to its parent.
func (w *BaseWidget) Position() geo.Position {
	w.v2r()
	v := w.position
	w.v2ru()
	return v
}

// Move the widget to a new position, relative to its parent.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *BaseWidget) Move(pos geo.Position) {
	if w.Position() == pos {
		return
	}

	w.v2w()
	w.position = pos
	w.v2wu()
	internalWidget.Repaint(w.super())
}

// MinSize for the widget - it should never be resized below this value.
// Enable widget.DebugLayout to trace MinSize calculations.
func (w *BaseWidget) MinSize() geo.Size {
	if v2mode.Redraw && w.v2pending {
		w.v2flush() // a question sees the change
	}
	impl := w.super()

	r := cache.Renderer(impl)
	if r == nil {
		return geo.Size{}
	}

	min := r.MinSize()

	if DebugLayout {
		log.Printf("[layout] MinSize %T = %v", impl, min)
	}

	return min
}

// Visible returns whether or not this widget should be visible.
// Note that this may not mean it is currently visible if a parent has been hidden.
func (w *BaseWidget) Visible() bool {
	w.v2r()
	v := !w.Hidden
	w.v2ru()
	return v
}

// Show this widget so it becomes visible
func (w *BaseWidget) Show() {
	if w.Visible() {
		return
	}

	w.v2w()
	w.Hidden = false
	w.v2wu()
	// A widget hidden before any walk has no node, so its refresh below marks
	// nothing: the next min-size pass must walk everything to lay it out, as
	// for a container or a canvas object shown (#973, player#278).
	layoutgen.Changed()
	paintgen.Changed() // a hidden widget has no node to refresh (#599)

	impl := w.super()
	if impl == nil {
		return
	}
	impl.Refresh()
	frameEverywhereIfUnplaced(impl)
}

// frameEverywhereIfUnplaced asks every window for a frame when no canvas knows
// obj, just shown. One hidden since before its window's first frame was never
// placed, so its refresh reached no window, and without a frame the min-size
// pass that lays it out never ran (#973, player#278). Showing is rare enough that a
// frame of every window costs nothing that matters.
func frameEverywhereIfUnplaced(obj core.CanvasObject) {
	app := bellui.CurrentApp()
	if app == nil || app.Driver() == nil || app.Driver().CanvasForObject(obj) != nil {
		return
	}
	for _, win := range app.Driver().AllWindows() {
		if c, ok := win.Canvas().(interface{ SetDirty() }); ok {
			c.SetDirty()
		}
	}
}

// Hide this widget so it is no longer visible
func (w *BaseWidget) Hide() {
	if !w.Visible() {
		return
	}

	w.v2w()
	w.Hidden = true
	w.v2wu()
	// The walk drops a hidden widget's node without telling its parent, so
	// the parent must be laid out again for its other children to take the
	// space, as for a container or a canvas object hidden (#973, player#278).
	layoutgen.Changed()

	impl := w.super()
	if impl == nil {
		return
	}
	canvas.Refresh(impl)
}

// Refresh causes this widget to be redrawn in its current state.
//
// The refresh sequence is:
//  1. Re-entrance check — prevents infinite Refresh↔Resize loops
//  2. SyncState — if the widget implements [StateSyncer], its SyncState()
//     method is called to sync public fields to internal rendering state
//  3. Renderer.Refresh — the renderer updates canvas objects from state
//
// A widget that implements [core.Transformable] is redrawn under the
// transform it reports now, so a widget that changes its transform calls
// Refresh.
//
// Widgets should implement [StateSyncer] instead of overriding Refresh()
// to ensure state is always synced before rendering.
func (w *BaseWidget) Refresh() {
	w.v2node.Refreshed()
	if v2mode.Redraw && !w.refreshing {
		impl := w.impl
		if impl == nil {
			return // not set up yet: nothing is drawn, as in v1
		}
		if w.v2pending {
			return
		}
		if c, ok := cache.GetCanvasForObject(impl).(interface{ Pend(func()) bool }); ok {
			w.v2pending = true
			w.themeCache.Store(nil)
			if c.Pend(w.v2flush) {
				return
			}
			w.v2pending = false
		}
	}
	w.refreshNow()
}

// v2flush runs the refresh asked for, if none has run since.
func (w *BaseWidget) v2flush() {
	if w.v2pending {
		w.v2pending = false
		w.refreshNow()
	}
}

func (w *BaseWidget) refreshNow() {
	// 1. Re-entrance guard.
	if w.refreshing {
		return
	}
	w.refreshing = true
	defer func() { w.refreshing = false }()

	impl := w.super()
	if impl == nil {
		return
	}

	if DebugRefresh {
		log.Printf("[refresh] %T", impl)
	}

	w.themeCache.Store(nil)

	// Outside a layout walk (a timer, an animation, a binding, an event) the
	// sync and the renderer's re-layout run in the direction the widget sits
	// in, not the global one (#749).
	if dirhook.InUse() {
		refreshInDirection(impl)
	} else {
		refreshWidget(impl)
	}
	dirhook.Refreshed(impl) // its renderer may hold new children (#773)

	// 4. The renderer may refresh only its parts, so tell the canvas that the
	// widget's own min size may have changed too (#464).
	if m, ok := cache.GetCanvasForObject(impl).(interface{ MarkMinSizeDirty(core.CanvasObject) }); ok {
		m.MarkMinSizeDirty(impl)
	}

	// 5. Nor does the renderer report the widget's own transform, which only
	// a walk from the widget reads again: without this a widget outside
	// Bellui, which cannot count in paintgen as a canvas object's
	// SetTransform does, never had a new transform drawn (#1072).
	if _, ok := impl.(core.Transformable); ok {
		internalWidget.Repaint(impl)
	}
}

// refreshWidget runs steps 2 and 3 of [BaseWidget.Refresh].
func refreshWidget(impl core.Widget) {
	// 2. Sync state before renderer refresh.
	if syncer, ok := impl.(StateSyncer); ok {
		syncer.SyncState()
	}

	// 3. Renderer refresh.
	cache.Renderer(impl).Refresh()
	if v2mode.Tree {
		tree.Mark(impl)
	}
}

// Theme returns a cached Theme instance for this widget (or its extending widget).
// This will be the app theme in most cases, or a widget specific theme if it is inside a ThemeOverride container.
//
// Since: 1.0
func (w *BaseWidget) Theme() bellui.Theme {
	if v2mode.Tree {
		if th := cache.WidgetTheme(w.super()); th != nil {
			return th
		}
		return theme.Current()
	}
	if cached := w.themeCache.Load(); cached != nil {
		return *cached
	}

	th := cache.WidgetTheme(w.super())
	// don't cache the default as it may change
	if th == nil {
		return theme.Current()
	}

	// Only this branch takes an address, so only it allocates: storing &th
	// made th escape on every call, the default theme's included (#492).
	cached := th
	w.themeCache.Store(&cached)
	return cached
}

var warnedWidgets sync.Map

// ResetExtendWarningsForTests clears the process-global de-dup set that limits the
// "used before ExtendBaseWidget was called" warning (see super) to once per call
// site for the whole process. That de-dup is the right default in production (a
// misconfigured widget would otherwise log every frame), but it makes a regression
// test that asserts a widget does NOT warn unreliable in a shared package run: an
// earlier test that tripped the same call site suppresses the log the later test is
// watching for. Call this at the start of such a test so it observes the warning
// fresh; the registered cleanup clears the set again so a following test starts
// clean too. Mirrors lang.SetLocaleForTests (takes the minimal Cleanup interface to
// avoid importing testing into production code).
func ResetExtendWarningsForTests(t interface{ Cleanup(func()) }) {
	warnedWidgets.Clear()
	t.Cleanup(func() { warnedWidgets.Clear() })
}

func init() {
	cache.RegisterExtendedBy(func(wid core.Widget) core.Widget {
		if b, ok := wid.(interface{ extendedBy() core.Widget }); ok {
			return b.extendedBy()
		}
		return nil
	})
}

// extendedBy is the widget ExtendBaseWidget was called with, or nil, without
// the warning super logs.
func (w *BaseWidget) extendedBy() core.Widget { return w.impl }

// super will return the actual object that this represents.
// If extended then this is the extending widget, otherwise it is nil.
// Logs a warning on first use if ExtendBaseWidget was not called.
func (w *BaseWidget) super() core.Widget {
	if w.impl != nil {
		return w.impl
	}

	// Log a clear warning with the call site so the offending widget can be found.
	// reflect.TypeOf(w) is always *BaseWidget here, so the stack trace is more
	// useful than the type name for identifying the actual widget.
	_, file, line, ok := runtime.Caller(2) // caller of the method that called super()
	loc := ""
	if ok {
		loc = fmt.Sprintf(" (called from %s:%d)", file, line)
	}
	if _, warned := warnedWidgets.LoadOrStore(loc, true); !warned {
		log.Printf("bellui: widget BaseWidget used before ExtendBaseWidget was called. "+
			"Add w.ExtendBaseWidget(w) to your constructor. "+
			"This widget will not render correctly.%s", loc)
	}
	return nil
}

// DisableableWidget describes an extension to BaseWidget which can be disabled.
// Disabled widgets should have a visually distinct style when disabled, normally using theme.DisabledButtonColor.
type DisableableWidget struct {
	BaseWidget

	disabled bool
}

// Enable this widget, updating any style or features appropriately.
func (w *DisableableWidget) Enable() {
	onMain(func() {
		if !w.Disabled() {
			return
		}
		w.disabled = false
		if impl := w.super(); impl != nil {
			impl.Refresh()
		}
	})
}

// Disable this widget so that it cannot be interacted with, updating any style appropriately.
// A focus on the widget, or on an object inside it, is dropped.
func (w *DisableableWidget) Disable() {
	onMain(func() {
		if w.Disabled() {
			return
		}
		w.disabled = true
		if impl := w.super(); impl != nil {
			unfocusInside(impl)
			impl.Refresh()
		}
	})
}

// Disabled returns true if this widget is currently disabled or false if it can currently be interacted with.
func (w *DisableableWidget) Disabled() bool {
	return w.disabled
}

// NewSimpleRenderer creates a new SimpleRenderer to render a widget using a
// single core.CanvasObject.
//
// Since: 1.0
func NewSimpleRenderer(object core.CanvasObject) core.WidgetRenderer {
	return internalWidget.NewSimpleRenderer(object)
}

// Orientation controls the horizontal/vertical layout of a widget
type Orientation int

// Orientation constants to control widget layout
const (
	Horizontal Orientation = 0
	Vertical   Orientation = 1

	// Adaptive will switch between horizontal and vertical layouts according to device orientation.
	// This orientation is not always supported and interpretation can vary per-widget.
	//
	// Since: 1.0
	Adaptive Orientation = 2
)

type noCopy struct{}

func (*noCopy) Lock() {}

func (*noCopy) Unlock() {}

// layoutInDirection lays impl's renderer out in the direction impl sits in.
// It takes no closure, so a Resize allocates nothing for it (#772).
func layoutInDirection(impl core.Widget, r core.WidgetRenderer, size geo.Size) {
	defer dirhook.Exit(dirhook.Enter(impl))
	r.Layout(size)
}

// refreshInDirection is refreshWidget in the direction impl sits in, without
// a closure (#772).
func refreshInDirection(impl core.Widget) {
	defer dirhook.Exit(dirhook.Enter(impl))
	refreshWidget(impl)
}

func (w *BaseWidget) v2r() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.WidgetLocks {
		w.v2mu.RLock()
	}
}

func (w *BaseWidget) v2ru() {
	if v2mode.WidgetLocks {
		w.v2mu.RUnlock()
	}
}

func (w *BaseWidget) v2w() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.WidgetLocks {
		w.v2mu.Lock()
	}
}

func (w *BaseWidget) v2wu() {
	if v2mode.WidgetLocks {
		w.v2mu.Unlock()
	}
}

// TreeNode is the object's place in the v2 prototype's tree.
func (w *BaseWidget) TreeNode() *tree.Node { return &w.v2node }
