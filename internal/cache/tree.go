package cache

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/tree"
)

func init() {
	tree.Release = func(o core.CanvasObject) {
		if w, ok := o.(core.Widget); ok {
			DestroyRenderer(w)
		}
	}
	tree.Drawable = func(o core.CanvasObject) bool {
		w, ok := o.(core.Widget)
		return !ok || IsRendered(w)
	}
	tree.Children = func(o core.CanvasObject) []core.CanvasObject {
		switch o := o.(type) {
		case *bellui.Container:
			return kids.Of(o)
		case core.Widget:
			if r, ok := CachedRenderer(o); ok && r != nil {
				return tree.Objects(o, r)
			}
		}
		return nil
	}
}

// bindRenderer tells r which widget it draws, so that its SetObjects can mark
// that widget in the object tree, and marks it now, as r brings children.
func bindRenderer(wid core.Widget, r core.WidgetRenderer) {
	if b, ok := r.(interface{ SetOwner(core.CanvasObject) }); ok {
		b.SetOwner(wid)
	}
	tree.Mark(wid)
}
