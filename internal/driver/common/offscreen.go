package common

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// isOffscreen reports whether obj is on this canvas and out of sight, being
// hidden or under a hidden object, so that its refresh needs no frame (#1061).
// One a walk has placed is still on screen: hiding it needs a frame.
func (c *Canvas) isOffscreen(obj core.CanvasObject) bool {
	if _, placed := c.nodeMap.Load(obj); placed {
		return false
	}
	on, shown := tree.Shown(obj)
	return on == c.impl && !shown
}

// InSight reports whether obj is on this canvas, and it and every object above
// it are visible. tree.InSight, which answers bellui.IsOnScreen, asks about the
// window too. It is right at once after a change, without waiting for the next
// walk (#1069). An object scrolled out of view is in sight.
func (c *Canvas) InSight(obj core.CanvasObject) bool {
	on, shown := tree.Shown(obj)
	return on == c.impl && shown
}
