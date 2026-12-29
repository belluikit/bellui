package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Base provides a helper that handles basic widget behaviours.
type Base struct {
	node     tree.Node
	hidden   bool
	position geo.Position
	size     geo.Size
	impl     core.Widget
}

// ExtendBaseWidget is used by an extending widget to make use of BaseWidget functionality.
func (w *Base) ExtendBaseWidget(wid core.Widget) {
	own.Check()
	impl := w.super()
	if impl != nil {
		return
	}

	w.impl = wid
}

// Size gets the current size of this widget.
func (w *Base) Size() geo.Size {
	own.Check()
	w.node.Place()
	return w.size
}

// Resize sets a new size for a widget.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *Base) Resize(size geo.Size) {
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
	tree.Begin()
	defer tree.End()
	r := cache.Renderer(impl)
	if widened {
		w.node.Widening()
	}
	if dirhook.InUse() {
		layoutInDirection(impl, r, size) // in impl's direction (#749)
	} else {
		r.Layout(size)
	}
	tree.Mark(impl) // the layout may have changed its children
	if widened {
		w.node.Widened()
	}
	Repaint(impl)
}

// Position gets the current position of this widget, relative to its parent.
func (w *Base) Position() geo.Position {
	own.Check()
	w.node.Place()
	return w.position
}

// Move the widget to a new position, relative to its parent.
// Note this should not be used if the widget is being managed by a Layout within a Container.
func (w *Base) Move(pos geo.Position) {
	own.Check()
	if w.Position() == pos {
		return
	}

	w.position = pos

	Repaint(w.super())
}

// MinSize for the widget - it should never be resized below this value.
func (w *Base) MinSize() geo.Size {
	own.Check()
	impl := w.super()

	r := cache.Renderer(impl)
	if r == nil {
		return geo.NewSize(0, 0)
	}

	return r.MinSize()
}

// HeightForWidth is the height the widget needs at width, as its renderer
// answers it, or that of its MinSize when the renderer has no answer.
func (w *Base) HeightForWidth(width float32) float32 {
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
	if r, ok := cache.Renderer(impl).(core.WidthRenderer); ok {
		return q.Answer(r.HeightForWidth(width), true)
	}
	return q.Answer(impl.MinSize().Height, false)
}

// WidthForHeight is the width the widget would like at height, as its renderer
// answers it, or 0 when that has no answer: see [core.WidthForHeighter].
func (w *Base) WidthForHeight(height float32) float32 {
	own.Check()
	if impl := w.super(); impl != nil {
		if r, ok := cache.Renderer(impl).(core.WidthForHeighter); ok {
			return r.WidthForHeight(height)
		}
	}
	return 0
}

// Visible returns whether or not this widget should be visible.
// Note that this may not mean it is currently visible if a parent has been hidden.
func (w *Base) Visible() bool {
	own.Check()
	w.node.Place()
	return !w.hidden
}

// Show this widget so it becomes visible
func (w *Base) Show() {
	own.Check()
	if !w.hidden {
		return // Visible already
	}

	w.hidden = false
	w.node.Changed()
	paintgen.Changed() // a hidden widget has no node to refresh (#599)

	impl := w.super()
	if impl == nil {
		return
	}
	impl.Refresh()
}

// Hide this widget so it is no longer visible
func (w *Base) Hide() {
	own.Check()
	if w.hidden {
		return // Hidden already
	}

	w.hidden = true
	w.node.Changed()

	impl := w.super()
	if impl == nil {
		return
	}
	canvas.Refresh(impl)
}

// Refresh causes this widget to be redrawn in it's current state
func (w *Base) Refresh() {
	own.Check()
	if impl := w.super(); impl != nil && !tree.Later(impl, tree.Layout) {
		w.redrawNow(tree.Layout)
	}
}

// redrawNow brings the widget up to date.
func (w *Base) redrawNow(tree.Change) {
	impl := w.super()
	if impl == nil {
		return
	}

	w.node.Current()
	tree.Begin()
	defer tree.End()
	defer w.node.DoneRefreshing(w.node.Refreshing())
	tree.Restyled(impl)
	r := cache.Renderer(impl)
	if dirhook.InUse() {
		refreshInDirection(impl, r) // in impl's direction (#749)
	} else {
		r.Refresh()
	}
	tree.Mark(impl)
}

// TreeNode is the widget's place in the object tree, for Bellui's own use.
func (w *Base) TreeNode() *tree.Node { return &w.node }

func init() {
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

// extendedBy is the widget ExtendBaseWidget was called with, or nil.
func (w *Base) extendedBy() core.Widget { return w.impl }

// super will return the actual object that this represents.
// If extended then this is the extending widget, otherwise it is nil.
func (w *Base) super() core.Widget {
	return w.impl
}

// Repaint instructs the containing canvas to redraw, even if nothing changed.
// Callers have moved or resized obj, and the canvas's partial repaint learns
// where from this alone (#599).
// This method is a duplicate of what is in `canvas/canvas.go` to avoid a dependency loop or public API.
func Repaint(obj core.CanvasObject) {
	app := bellui.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}

	c := tree.Canvas(obj)
	if c != nil {
		if m, ok := c.(interface{ MarkPlacementDirty(core.CanvasObject) }); ok {
			m.MarkPlacementDirty(obj)
		}
		if paint, ok := c.(interface{ SetDirty() }); ok {
			paint.SetDirty()
		}
	}
}

// layoutInDirection lays r out in the direction impl sits in. It takes no
// closure, so a Resize allocates nothing for it (#772).
func layoutInDirection(impl core.Widget, r core.WidgetRenderer, size geo.Size) {
	defer dirhook.Exit(dirhook.Enter(impl))
	r.Layout(size)
}

// refreshInDirection refreshes r in the direction impl sits in, without a
// closure (#772).
func refreshInDirection(impl core.Widget, r core.WidgetRenderer) {
	defer dirhook.Exit(dirhook.Enter(impl))
	r.Refresh()
}

// ShowIf shows or hides o.
func ShowIf(o core.CanvasObject, show bool) {
	if show {
		o.Show()
	} else {
		o.Hide()
	}
}

var stateChanged func(w core.Widget, c tree.Change)

// RegisterStateChanged is called by package widget, which this one cannot import.
func RegisterStateChanged(f func(w core.Widget, c tree.Change)) { stateChanged = f }

// StateChanged is what the setter of a widget outside package widget calls after
// it stored a value: Paint when no size can change by it, else Layout. w is built
// on a BaseWidget, whose stateChanged has the rules.
func StateChanged(w core.Widget, c tree.Change) { stateChanged(w, c) }
