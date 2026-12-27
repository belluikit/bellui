package core

import "github.com/belluikit/bellui/internal/v2mode"

// WidthAsker is an object that can say how tall it is at a given width.
type WidthAsker interface{ HeightForWidth(w float32) float32 }

// LayoutWidthAsker is a Layout that can say it for its objects.
type LayoutWidthAsker interface {
	HeightForWidth(objs []CanvasObject, w float32) float32
}

// Asks counts height questions, for the bench.
var Asks int

// HeightAt is how tall o is at width w: its answer, or its MinSize's height.
func HeightAt(o CanvasObject, w float32) float32 {
	if v2mode.Layout {
		if a, ok := o.(WidthAsker); ok {
			Asks++
			return a.HeightForWidth(w)
		}
	}
	return o.MinSize().Height
}
