package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// ShadowingRenderer is a renderer that adds a shadow around the rendered content.
// When using the ShadowingRenderer the embedding renderer should call
// LayoutShadow(contentSize, contentPos) to lay out the shadow.
type ShadowingRenderer struct {
	BaseRenderer
	shadow core.CanvasObject
	level  ElevationLevel
}

// NewShadowingRenderer creates a ShadowingRenderer.
func NewShadowingRenderer(objects []core.CanvasObject, level ElevationLevel) *ShadowingRenderer {
	r := &ShadowingRenderer{}
	r.SetLevel(level)
	r.SetObjects(objects)
	return r
}

// SetLevel changes how far up the content is, with no shadow for level 0. Call
// SetObjects and then LayoutShadow after it.
func (r *ShadowingRenderer) SetLevel(level ElevationLevel) {
	if r.level == level {
		return
	}
	r.level, r.shadow = level, nil
	if level > 0 {
		r.shadow = NewShadow(ShadowAround, level)
	}
}

// LayoutShadow adjusts the size and position of the shadow if necessary.
func (r *ShadowingRenderer) LayoutShadow(size geo.Size, pos geo.Position) {
	if r.shadow == nil {
		return
	}
	r.shadow.Resize(size)
	r.shadow.Move(pos)
}

// SetObjects updates the renderer's objects including the shadow if necessary.
func (r *ShadowingRenderer) SetObjects(objects []core.CanvasObject) {
	if r.shadow != nil && len(objects) > 0 && r.shadow != objects[0] {
		objects = append([]core.CanvasObject{r.shadow}, objects...)
	}
	r.BaseRenderer.SetObjects(objects)
}

// RefreshShadow asks the shadow graphical element to update to current theme
func (r *ShadowingRenderer) RefreshShadow() {
	if r.shadow == nil {
		return
	}
	r.shadow.Refresh()
}
