package cache

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// GetCanvasForObject returns the canvas obj is on, or nil.
func GetCanvasForObject(obj core.CanvasObject) core.Canvas {
	return tree.Canvas(obj)
}
