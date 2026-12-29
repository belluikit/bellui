package tree

import (
	"fmt"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/own"
)

// reading is the widget whose renderer is asked for its children, nil most of
// the time and in builds that don't check.
var reading core.CanvasObject

// listing counts the renderers being asked for their children. What they ask an
// object's size, place or sight for then is answered as it is: see [Node.Place].
var listing int

// Objects returns the children r, the renderer of obj, lists. A renderer's
// Objects only reads: the tree asks it at any time, and changing something there
// can leave an object on no canvas for good. Builds that check panic on it.
func Objects(obj core.CanvasObject, r core.WidgetRenderer) []core.CanvasObject {
	listing++
	defer func() { listing-- }()
	if !own.Enabled {
		return r.Objects()
	}
	was := reading
	reading = obj
	defer func() { reading = was }()
	return r.Objects()
}

// onlyReads panics when n's object changes while a renderer lists its children.
// Something new, that is in no list yet, may be made there.
func (n *Node) onlyReads() {
	if n.parent == nil && n.top == nil && len(n.kids) == 0 {
		return
	}
	panic(fmt.Sprintf("bellui: the renderer of a %T changes or refreshes a %T in Objects, "+
		"which may only read: do it in Refresh or Layout", reading, n.obj))
}
