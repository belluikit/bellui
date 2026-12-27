package cache

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// GetCanvasForObject returns the canvas obj is on, or nil.
func GetCanvasForObject(obj core.CanvasObject) core.Canvas {
	return tree.Canvas(obj)
}

// ReleaseUnkept destroys the renderer of every widget that is on no canvas
// (#1075). A canvas calls it when it has replaced content: the renderers of the
// replaced content are then let go of at once, where a Clean waits for a paint
// a minute later. That includes those of the widgets a widget holds outside
// its renderer's objects, such as the rows a list keeps for reuse or the
// buttons tabs measure.
//
// A widget the app keeps off screen, such as a pop-up it shows again, then
// gets a new renderer when it is next shown, as it does after ValidDuration
// unshown.
//
// It returns the widgets, for the canvas to free their GPU memory (#1082).
func ReleaseUnkept() []core.CanvasObject {
	var gone []core.CanvasObject
	renderers.Range(func(wid core.Widget, _ *rendererInfo) bool {
		if tree.Canvas(wid) == nil {
			gone = append(gone, wid)
		}
		return true
	})
	// Only after the range, as a renderer's Destroy may change the map.
	for _, obj := range gone {
		DestroyRenderer(obj.(core.Widget))
	}
	return gone
}
