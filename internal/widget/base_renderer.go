package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// BaseRenderer is a renderer base that provides part of the widget.Renderer interface.
type BaseRenderer struct {
	objects []core.CanvasObject
	owner   core.CanvasObject // the widget it draws, nil until SetOwner
}

// NewBaseRenderer creates a new BaseRenderer.
func NewBaseRenderer(objects []core.CanvasObject) BaseRenderer {
	return BaseRenderer{objects: objects}
}

// Destroy does nothing in the base implementation.
func (r *BaseRenderer) Destroy() {
}

// Objects returns the objects that should be rendered.
func (r *BaseRenderer) Objects() []core.CanvasObject {
	return r.objects
}

// SetObjects updates the objects of the renderer.
func (r *BaseRenderer) SetObjects(objects []core.CanvasObject) {
	r.objects = objects
	if r.owner != nil {
		tree.Mark(r.owner)
	}
}

// SetOwner names the widget the renderer draws. Package cache calls it with
// each renderer it creates, for SetObjects to mark the widget in the object
// tree.
func (r *BaseRenderer) SetOwner(w core.CanvasObject) { r.owner = w }
