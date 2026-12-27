package common

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
)

// CanvasForObject returns the canvas for the specified object.
func CanvasForObject(obj core.CanvasObject) core.Canvas {
	return cache.GetCanvasForObject(obj)
}
