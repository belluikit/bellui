package render

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// ClipRegion wraps content in a clipping container for pinned column/row regions.
// Content that exceeds the clip bounds is not rendered.
type ClipRegion struct {
	container *bellui.Container
	bg        *canvas.Rectangle
}

// NewClipRegion creates a clipped container.
func NewClipRegion() *ClipRegion {
	bg := canvas.NewRectangle(nil)
	c := container.NewWithoutLayout(bg)
	return &ClipRegion{
		container: c,
		bg:        bg,
	}
}

// Container returns the container that holds the region's content.
func (cr *ClipRegion) Container() *bellui.Container { return cr.container }

// SetContent replaces the clip region's content objects.
func (cr *ClipRegion) SetContent(objects ...core.CanvasObject) {
	all := make([]core.CanvasObject, 0, len(objects)+1)
	all = append(all, cr.bg)
	all = append(all, objects...)
	cr.container.SetObjects(all...)
	cr.container.Refresh()
}

// Resize sets the size of the clip region.
func (cr *ClipRegion) Resize(size geo.Size) {
	cr.container.Resize(size)
	cr.bg.Resize(size)
}

// Move positions the clip region.
func (cr *ClipRegion) Move(pos geo.Position) {
	cr.container.Move(pos)
}
