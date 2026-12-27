package core

import "github.com/belluikit/bellui/internal/v2mode"

// WidthAsker is an object that can say how tall it is at a given width.
type WidthAsker interface{ HeightForWidth(w float32) float32 }

// LayoutWidthAsker is a Layout that can say it for its objects.
type LayoutWidthAsker interface {
	HeightForWidth(objs []CanvasObject, w float32) float32
}

// Asks counts height questions, and Worked those no kept answer was there
// for, for the bench.
var Asks, Worked int

// Heights keeps answers. Package tree sets it.
var Heights interface {
	Look(o CanvasObject, w float32) (float32, bool)
	Keep(o CanvasObject, w, h float32)
}

// HeightAt is how tall o is at width w: its answer, or its MinSize's height.
func HeightAt(o CanvasObject, w float32) float32 {
	if !v2mode.Layout {
		return o.MinSize().Height
	}
	Asks++
	if !v2mode.Heights {
		return heightAt(o, w)
	}
	if h, ok := Heights.Look(o, w); ok {
		return h
	}
	h := heightAt(o, w)
	Heights.Keep(o, w, h)
	return h
}

func heightAt(o CanvasObject, w float32) float32 {
	Worked++
	if a, ok := o.(WidthAsker); ok {
		return a.HeightForWidth(w)
	}
	return o.MinSize().Height
}
