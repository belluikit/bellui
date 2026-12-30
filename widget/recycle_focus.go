package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/apphook"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
)

// unfocusInside drops the canvas focus if it is on item or on an object
// inside it. on is the object whose canvas is asked, the collection that held
// item: an item it already let go of is on none.
//
// A collection widget calls it as it puts a row or cell that left the view
// back in its pool, which hands the same widget out for another item: a focus
// kept on it would follow it there, and the keys typed next would edit that
// item (#1175). The canvas also unfocuses an object its frame's walk no longer
// finds (#1089), but a second layout pass before that frame can already have
// reused it.
//
// Disable calls it too: the focus manager gives a disabled widget no focus,
// and one disabled while focused must give its focus up (#1221). A widget can
// be disabled before any app exists, with no canvas to hold a focus.
func unfocusInside(on, item core.CanvasObject) {
	if on == nil || item == nil || !apphook.Started() {
		return
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(on)
	if c == nil {
		return
	}
	focused, ok := c.Focused().(core.CanvasObject)
	if !ok || focused == nil {
		return
	}
	inside := false
	intdriver.WalkCompleteObjectTree(item, func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
		inside = o == focused
		return inside
	}, nil)
	if inside {
		c.Unfocus()
	}
}
