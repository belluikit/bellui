package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
)

// childrenReplaced tells the canvas c is on that a collection widget replaced
// c's children by storing a new list (kids.Set), with no refresh of c.
//
// A canvas's min-size pass between full walks visits only the paths to what
// was refreshed, resized or shown (#487), and only a visit to c drops the
// nodes of the rows that left it and places the rows that came. A fresh row
// makes its own way in: building its renderer hides objects, which makes the
// next pass a full walk. A row reused from the pool brings nothing, so
// without this the canvas kept a scrolled-away row in its trees until the
// next full walk, up to 10 seconds later, and the focus with it, and it did
// not place the row that came (#1175).
//
// The canvas is the one the walk registered c with, which is what a widget's
// own refresh asks (BaseWidget.Refresh). It is safe to call during a walk's
// layout: the mark is taken by the next pass.
func childrenReplaced(c *bellui.Container) {
	if m, ok := cache.GetCanvasForObject(c).(interface{ MarkMinSizeDirty(core.CanvasObject) }); ok {
		m.MarkMinSizeDirty(c)
	}
}

// objectsAre reports whether objs holds exactly the objects of parts, in
// order.
func objectsAre(objs []core.CanvasObject, parts ...[]core.CanvasObject) bool {
	i := 0
	for _, part := range parts {
		for _, o := range part {
			if i >= len(objs) || objs[i] != o {
				return false
			}
			i++
		}
	}
	return i == len(objs)
}
