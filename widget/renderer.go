package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Renderer builds a WidgetRenderer using a fluent API, eliminating the need
// for a separate renderer struct. Each method is optional with sensible defaults.
//
// Usage inside CreateRenderer:
//
//	func (w *MyBadge) CreateRenderer() core.WidgetRenderer {
//	    bg := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
//	    label := canvas.NewText(w.Text, color.White)
//
//	    return widget.NewRenderer(bg, label).
//	        Layout(func(size geo.Size) {
//	            bg.Resize(size)
//	            label.Move(geo.NewPos(8, 4))
//	        }).
//	        MinSizeFunc(func() geo.Size {
//	            ts := label.MinSize()
//	            return geo.NewSize(ts.Width+16, ts.Height+8)
//	        }).
//	        Refresh(func() {
//	            label.Text = w.Text
//	            canvas.Refresh(label)
//	        })
//	}
//
// Defaults:
//   - Layout: all objects resize to fill the widget
//   - MinSize: largest child's MinSize
//   - HeightForWidth: the MinSize height, or with neither Layout nor
//     MinSizeFunc the largest child's height at the width
//   - Refresh: no-op
//   - Destroy: no-op
type Renderer struct {
	objects   []core.CanvasObject
	layoutFn  func(geo.Size)
	minSizeFn func() geo.Size
	heightFn  func(float32) float32
	refreshFn func()
	destroyFn func()
	owner     core.CanvasObject // the widget it draws, nil until SetOwner
}

// NewRenderer creates a renderer with the given canvas objects.
func NewRenderer(objects ...core.CanvasObject) *Renderer {
	return &Renderer{objects: objects}
}

// Layout sets the layout function that positions child objects.
func (r *Renderer) Layout(fn func(geo.Size)) *Renderer {
	r.layoutFn = fn
	return r
}

// MinSizeFunc sets a custom minimum size calculator.
func (r *Renderer) MinSizeFunc(fn func() geo.Size) *Renderer {
	r.minSizeFn = fn
	return r
}

// HeightForWidthFunc sets the height the widget needs at a width, for one that
// wraps text or lays out objects that may: see [core.WidthRenderer].
//
// Since: 2.0
func (r *Renderer) HeightForWidthFunc(fn func(width float32) float32) *Renderer {
	r.heightFn = fn
	return r
}

// Refresh sets the function called when the widget state changes
// and canvas objects need updating (colors, text, visibility).
func (r *Renderer) Refresh(fn func()) *Renderer {
	r.refreshFn = fn
	return r
}

// DestroyFunc sets a cleanup function called when the renderer is disposed.
func (r *Renderer) DestroyFunc(fn func()) *Renderer {
	r.destroyFn = fn
	return r
}

// --- WidgetRenderer interface ---

func (r *Renderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *Renderer) SetObjects(objects []core.CanvasObject) {
	r.objects = objects
	if r.owner != nil {
		tree.Mark(r.owner)
	}
}

func (r *Renderer) doLayout(size geo.Size) {
	if r.layoutFn != nil {
		r.layoutFn(size)
		return
	}
	for _, obj := range r.objects {
		obj.Resize(size)
	}
}

func (r *Renderer) doMinSize() geo.Size {
	if r.minSizeFn != nil {
		return r.minSizeFn()
	}
	var min geo.Size
	for _, obj := range r.objects {
		objMin := obj.MinSize()
		if objMin.Width > min.Width {
			min.Width = objMin.Width
		}
		if objMin.Height > min.Height {
			min.Height = objMin.Height
		}
	}
	return min
}

func (r *Renderer) doHeightForWidth(width float32) float32 {
	if r.heightFn != nil {
		return r.heightFn(width)
	}
	if r.minSizeFn != nil || r.layoutFn != nil {
		return r.doMinSize().Height
	}
	h := float32(0)
	for _, obj := range r.objects {
		h = max(h, obj.HeightForWidth(width)) // the default Layout gives each the full width
	}
	return h
}

func (r *Renderer) doWidthForHeight(height float32) float32 {
	if r.layoutFn != nil {
		return 0
	}
	return widestAt(r.objects, height)
}

// widestAt is the most width any of objects would like at height, for a widget
// that gives each its full height.
func widestAt(objects []core.CanvasObject, height float32) float32 {
	w := float32(0)
	for _, obj := range objects {
		if f, ok := obj.(core.WidthForHeighter); ok && obj.Visible() {
			w = max(w, f.WidthForHeight(height))
		}
	}
	return w
}

func (r *Renderer) doRefresh() {
	if r.refreshFn != nil {
		r.refreshFn()
	}
}

func (r *Renderer) doDestroy() {
	if r.destroyFn != nil {
		r.destroyFn()
	}
}

// Ensure Renderer implements WidgetRenderer via the rendererAdapter.
// We can't implement the interface methods directly on Renderer because
// Layout/Refresh/Destroy are used as builder method names.
// The adapter is returned transparently via the Build method.

// Build returns the WidgetRenderer. Call this at the end of the builder chain
// if needed for explicit type conversion.
func (r *Renderer) Build() core.WidgetRenderer {
	return &rendererAdapter{r}
}

type rendererAdapter struct{ r *Renderer }

// SetOwner is called by package cache: see internal/widget.BaseRenderer.
func (a *rendererAdapter) SetOwner(w core.CanvasObject) { a.r.owner = w }

func (a *rendererAdapter) Destroy()                     { a.r.doDestroy() }
func (a *rendererAdapter) Layout(size geo.Size)         { a.r.doLayout(size) }
func (a *rendererAdapter) MinSize() geo.Size            { return a.r.doMinSize() }
func (a *rendererAdapter) Objects() []core.CanvasObject { return a.r.objects }
func (a *rendererAdapter) HeightForWidth(width float32) float32 {
	return a.r.doHeightForWidth(width)
}

func (a *rendererAdapter) WidthForHeight(height float32) float32 {
	return a.r.doWidthForHeight(height)
}
func (a *rendererAdapter) Refresh() { a.r.doRefresh() }
