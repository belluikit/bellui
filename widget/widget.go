// Package widget defines the UI widgets within the Bellui toolkit.
package widget // import "github.com/belluikit/bellui/v2/widget"

import (
	"fmt"
	"log"
	"runtime"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// onMain runs fn on the main goroutine. If already on main, it runs directly.
// Otherwise it dispatches via bellui.DoAndWait to ensure the function completes
// before returning, so a method that wraps its body in it is safe to call from
// any goroutine. Most widget methods do not: from another goroutine they belong
// inside bellui.Do or bellui.DoAndWait (#2118).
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
	noCopy noCopy // so `go vet` can complain if a widget is passed by value (copied)
	node   tree.Node

	size     geo.Size
	position geo.Position
	hidden   bool

	impl       core.Widget
	refreshing bool // re-entrance guard

	// What HeightForWidth goes by: see answersByRenderer.
	baseMin   geo.Size // the last answer of BaseWidget.MinSize
	baseAsked bool     // it was asked since answersByRenderer cleared this
	minSource minSource
	lastMin   *lastMin // for checkPaint, else nil

	accessibilityLabel string
	rowLabel           string // the text of its row in a Form: see setRowLabel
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
	own.Check()
	w.accessibilityLabel = label
}

// AccessibilityLabel returns the label set via [BaseWidget.SetAccessibilityLabel].
// With none set, it is the text of the widget's row in a [Form], for a field and
// for a widget that has no name itself, and else empty. It implements
// [core.AccessibleLabelOverrider].
func (w *BaseWidget) AccessibilityLabel() string {
	own.Check()
	if w.accessibilityLabel != "" || w.rowLabel == "" {
		return w.accessibilityLabel
	}
	a, ok := w.impl.(core.Accessible)
	if !ok {
		return ""
	}
	switch a.AccessibleRole() {
	case core.RoleTextBox, core.RoleMultiLineTextBox, core.RolePasswordField, core.RoleSearchField, core.RoleComboBox:
		return w.rowLabel // their own is a hint at what to put in
	}
	if a.AccessibleLabel() == "" {
		return w.rowLabel
	}
	return "" // a check's or a button's text says more than the row's
}

// rowLabeled is a widget that takes a name from its row in a [Form].
type rowLabeled interface{ setRowLabel(string) }

func (w *BaseWidget) setRowLabel(label string) { w.rowLabel = label }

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
	own.Check()
	w.toolTipText = text
}

// ToolTip returns the tooltip text set via [BaseWidget.SetToolTipText], or an
// empty string when none is set. It implements [core.ToolTipable], so every
// widget can carry a hover tooltip.
//
// Since: 1.0
func (w *BaseWidget) ToolTip() string {
	own.Check()
	return w.toolTipText
}

// ExtendBaseWidget is used by an extending widget to make use of BaseWidget functionality.
func (w *BaseWidget) ExtendBaseWidget(wid core.Widget) {
	own.Check()
	if w.impl != nil {
		return
	}

	w.impl = wid
}

// Size gets the current size of this widget.
func (w *BaseWidget) Size() geo.Size {
	own.Check()
	w.node.Place()
	return w.size
}

// Resize sets a new size for a widget.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *BaseWidget) Resize(size geo.Size) {
	own.Check()
	if size == w.Size() {
		return
	}

	widened := w.size.Width != size.Width
	w.size = size

	impl := w.super()
	if impl == nil {
		return
	}

	if DebugLayout {
		log.Printf("[layout] Resize %T → %v (min %v)", impl, size, w.MinSize())
	}

	tree.Begin()
	defer tree.End()
	r := cache.Renderer(impl)
	if widened {
		w.node.Widening()
	}
	if dirhook.InUse() {
		// Resized outside a layout walk (by hand, or by a parent's Refresh),
		// the layout runs in the direction the widget sits in (#749).
		layoutInDirection(impl, r, size)
	} else {
		r.Layout(size)
	}
	tree.Mark(impl) // the layout may have changed its children
	if widened {
		w.node.Widened()
	}
	internalWidget.Repaint(impl)
}

// Position gets the current position of this widget, relative to its parent.
func (w *BaseWidget) Position() geo.Position {
	own.Check()
	w.node.Place()
	return w.position
}

// Move the widget to a new position, relative to its parent.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *BaseWidget) Move(pos geo.Position) {
	own.Check()
	if w.Position() == pos {
		return
	}

	w.position = pos
	internalWidget.Repaint(w.super())
}

// MinSize for the widget - it should never be resized below this value.
// Enable widget.DebugLayout to trace MinSize calculations.
func (w *BaseWidget) MinSize() geo.Size {
	own.Check()
	impl := w.super()

	r := cache.Renderer(impl)
	if r == nil {
		return geo.Size{}
	}

	min := r.MinSize()
	w.baseMin, w.baseAsked = min, true
	if checkPaint {
		w.noteMin(min)
	}

	if DebugLayout {
		log.Printf("[layout] MinSize %T = %v", impl, min)
	}

	return min
}

// HeightForWidth is the height the widget needs at width. A widget whose
// height depends on its width answers it in its renderer: see
// [core.WidthRenderer]. For any other it is the height of its MinSize.
//
// Since: 2.0
func (w *BaseWidget) HeightForWidth(width float32) float32 {
	own.Check()
	impl := w.super()
	if impl == nil {
		return 0
	}
	tree.CatchUp(impl)
	q, height, kept := tree.Ask(impl, width)
	if kept {
		return height
	}
	if r, ok := cache.Renderer(impl).(core.WidthRenderer); ok && w.answersByRenderer(impl) {
		return q.Answer(r.HeightForWidth(width), true)
	}
	return q.Answer(impl.MinSize().Height, false)
}

// WidthForHeight is the width the widget would like at height, as its renderer
// answers it, or 0 when that has no answer: see [core.WidthForHeighter].
//
// Since: 2.0
func (w *BaseWidget) WidthForHeight(height float32) float32 {
	own.Check()
	if impl := w.super(); impl != nil {
		if r, ok := cache.Renderer(impl).(core.WidthForHeighter); ok {
			return r.WidthForHeight(height)
		}
	}
	return 0
}

// minSource is where a widget's MinSize comes from.
type minSource uint8

const (
	minUnknown  minSource = iota
	minRenderer           // BaseWidget.MinSize, so its renderer
	minOwn                // a method of the widget's own
)

// answersByRenderer reports whether the widget's MinSize is its renderer's.
//
// A widget that has a MinSize of its own, often a fixed size, and says nothing
// about widths has to get that height at every width. Its renderer does not know
// of the method, and would answer with the height of what it draws. Go does not
// tell a method from an embedded one, so ask, and see whether BaseWidget was
// reached and its answer used. That takes a MinSize, so the result is kept until
// the next Refresh. A MinSize of the widget's own is kept for good.
func (w *BaseWidget) answersByRenderer(impl core.Widget) bool {
	if w.minSource == minUnknown {
		w.baseAsked = false
		if min := impl.MinSize(); w.baseAsked && min == w.baseMin {
			w.minSource = minRenderer
		} else {
			w.minSource = minOwn
		}
	}
	return w.minSource == minRenderer
}

// Visible returns whether or not this widget should be visible.
// Note that this may not mean it is currently visible if a parent has been hidden.
func (w *BaseWidget) Visible() bool {
	own.Check()
	w.node.Place()
	return !w.hidden
}

// Show this widget so it becomes visible
func (w *BaseWidget) Show() {
	own.Check()
	if !w.hidden {
		return
	}

	w.hidden = false
	// A widget hidden before any walk has no node, so its refresh below marks
	// nothing: the next min-size pass must walk everything to lay it out, as
	// for a container or a canvas object shown (#973, player#278).
	w.node.Remeasure()
	paintgen.Changed() // a hidden widget has no node to refresh (#599)

	if w.impl != nil { // a constructor may call this before ExtendBaseWidget
		w.impl.Refresh()
	}
}

// Hide this widget so it is no longer visible
func (w *BaseWidget) Hide() {
	own.Check()
	if w.hidden {
		return
	}

	w.hidden = true
	// The walk drops a hidden widget's node without telling its parent, so
	// the parent must be laid out again for its other children to take the
	// space, as for a container or a canvas object hidden (#973, player#278).
	w.node.Remeasure()

	if w.impl != nil { // a constructor may call this before ExtendBaseWidget
		canvas.Refresh(w.impl)
	}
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
	own.Check()
	w.changed(tree.Layout)
}

// Repaint is [BaseWidget.Refresh] for a change that leaves the widget's size
// alone, such as another colour. Nothing around the widget is measured for it.
// If its smallest size, or its height at a width, may have changed, call
// Refresh.
//
// Since: 2.0
func (w *BaseWidget) Repaint() {
	own.Check()
	w.changed(tree.Paint)
}

// Remeasure is for a widget whose size changed and whose looks did not, such as
// after a new smallest size was set. What holds it is laid out again before the
// next frame. The widget is not redrawn, unless it gets another size there. If it
// looks different too, call Refresh.
//
// Since: 2.0
func (w *BaseWidget) Remeasure() {
	own.Check()
	if w.minSource == minRenderer {
		w.minSource = minUnknown
	}
	w.node.Remeasure()
}

// changed marks the widget to be brought up to date before the next frame, or
// does it now, in an update.
func (w *BaseWidget) changed(c tree.Change) {
	if w.refreshing {
		return
	}
	if impl := w.super(); impl != nil && !tree.Later(impl, c) {
		w.redrawNow(c)
	}
}

// stateChanged is what a setter calls after it stored a value: Paint when no size
// can change by it, else Layout.
//
// A widget that is on no canvas and was never drawn only keeps the value: its
// renderer reads it when it is made. So setting up a new widget costs nothing,
// and works before there is an app and before ExtendBaseWidget.
func (w *BaseWidget) stateChanged(c tree.Change) {
	if w.impl == nil {
		return
	}
	if _, drawn := cache.CachedRenderer(w.impl); !drawn && cache.GetCanvasForObject(w.impl) == nil {
		if c > tree.Paint {
			w.node.Changed() // what it answered about its size is out of date
		}
		return
	}
	w.changed(c)
}

// redrawNow brings the widget up to date.
func (w *BaseWidget) redrawNow(c tree.Change) {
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
	w.node.Current()
	tree.Begin()
	defer tree.End()
	if c == tree.Paint {
		defer w.node.EndPaint(w.node.BeginPaint())
	}

	if DebugRefresh {
		log.Printf("[refresh] %T", impl)
	}

	defer w.node.DoneRefreshing(w.node.Refreshing())
	tree.Restyled(impl)
	if w.minSource == minRenderer {
		w.minSource = minUnknown
	}

	// Outside a layout walk (a timer, an animation, a binding, an event) the
	// sync and the renderer's re-layout run in the direction the widget sits
	// in, not the global one (#749).
	if dirhook.InUse() {
		refreshInDirection(impl)
	} else {
		refreshWidget(impl)
	}
	if c == tree.Paint && checkPaint {
		w.checkPainted(impl)
	}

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
	tree.Mark(impl)
}

// TreeNode is the widget's place in the object tree, for Bellui's own use.
func (w *BaseWidget) TreeNode() *tree.Node { return &w.node }

// Theme returns the Theme for this widget (or its extending widget) where it is now.
// This will be the app theme in most cases, or a widget specific theme if it is inside a ThemeOverride container.
//
// Since: 1.0
func (w *BaseWidget) Theme() bellui.Theme {
	own.Check()
	if th := cache.WidgetTheme(w.super()); th != nil {
		return th
	}
	return theme.Current()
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
	internalWidget.RegisterStateChanged(func(w core.Widget, c tree.Change) {
		w.(interface{ stateChanged(tree.Change) }).stateChanged(c)
	})
	tree.RegisterRedraw(func(o core.CanvasObject, c tree.Change) bool {
		w, ok := o.(interface{ redrawNow(tree.Change) })
		if ok {
			w.redrawNow(c)
		}
		return ok
	})
	cache.RegisterExtendedBy(func(wid core.Widget) (core.Widget, bool) {
		if b, ok := wid.(interface{ extendedBy() core.Widget }); ok {
			return b.extendedBy(), true
		}
		return nil, false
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
	own.Check()
	if !w.Disabled() {
		return
	}
	w.disabled = false
	if impl := w.super(); impl != nil {
		impl.Refresh()
	}
}

// Disable this widget so that it cannot be interacted with, updating any style appropriately.
// A focus on the widget, or on an object inside it, is dropped.
func (w *DisableableWidget) Disable() {
	own.Check()
	if w.Disabled() {
		return
	}
	w.disabled = true
	if impl := w.super(); impl != nil {
		unfocusInside(impl, impl)
		impl.Refresh()
	}
}

// Disabled returns true if this widget is currently disabled or false if it can currently be interacted with.
func (w *DisableableWidget) Disabled() bool {
	own.Check()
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
