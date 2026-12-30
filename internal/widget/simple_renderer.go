package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

var _ core.WidgetRenderer = (*SimpleRenderer)(nil)

// SimpleRenderer is a basic renderer that satisfies widget.Renderer interface by wrapping
// a single core.CanvasObject.
//
// Since: 1.0
type SimpleRenderer struct {
	objects []core.CanvasObject
}

// NewSimpleRenderer creates a new SimpleRenderer to render a widget using a
// single CanvasObject.
//
// Since: 1.0
func NewSimpleRenderer(object core.CanvasObject) *SimpleRenderer {
	return &SimpleRenderer{[]core.CanvasObject{object}}
}

// Destroy does nothing in this implementation.
//
// Since: 1.0
func (r *SimpleRenderer) Destroy() {
}

// Layout updates the contained object to be the requested size.
//
// Since: 1.0
func (r *SimpleRenderer) Layout(s geo.Size) {
	r.objects[0].Resize(s)
}

// MinSize returns the smallest size that this render can use, returned from the underlying object.
//
// Since: 1.0
func (r *SimpleRenderer) MinSize() geo.Size {
	return r.objects[0].MinSize()
}

// HeightForWidth returns the height the underlying object needs at width.
//
// Since: 2.0
func (r *SimpleRenderer) HeightForWidth(width float32) float32 {
	return r.objects[0].HeightForWidth(width)
}

// WidthForHeight returns the width the underlying object would like at height.
//
// Since: 2.0
func (r *SimpleRenderer) WidthForHeight(height float32) float32 {
	if f, ok := r.objects[0].(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

// Objects returns the objects that should be rendered.
//
// Since: 1.0
func (r *SimpleRenderer) Objects() []core.CanvasObject {
	return r.objects
}

// Refresh requests the underlying object to redraw.
//
// Since: 1.0
func (r *SimpleRenderer) Refresh() {
	r.objects[0].Refresh()
}
