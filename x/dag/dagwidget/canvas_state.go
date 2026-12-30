package dagwidget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// The canvas's state. A setter shows its change by itself, before the next frame,
// and does nothing for the value the canvas has.

// redraw is what a setter calls after it stored a value. A widget that was never
// drawn only keeps the value, which its renderer reads when it is made: so setting
// up a new one costs nothing and works before there is an app.
func redraw(drawn bool, w core.Widget) {
	if drawn {
		w.Refresh()
	}
}

// Graph returns the graph on show. [DAGCanvas.LoadGraph] shows another one. Change
// it through the canvas's Add and Remove methods or its commands: those keep the
// widgets in step, which a change made to the graph itself does not.
func (c *DAGCanvas) Graph() *dag.Graph { return c.graph }

// Offset returns the point of the graph at the canvas's top left corner.
func (c *DAGCanvas) Offset() geo.Position { return c.offset }

// SetOffset pans the canvas, so that this point of the graph is at its top left
// corner.
func (c *DAGCanvas) SetOffset(offset geo.Position) {
	if c.offset == offset {
		return
	}
	c.offset = offset
	redraw(c.rendered, c)
}

// The smallest and the largest zoom.
const minZoom, maxZoom float32 = 0.1, 3.0

// clampZoom keeps a zoom in range. A NaN becomes the smallest.
func clampZoom(zoom float32) float32 {
	if !(zoom > minZoom) {
		return minZoom
	}
	return min(zoom, maxZoom)
}

// Zoom returns how large the graph is drawn: 1 is its own size.
func (c *DAGCanvas) Zoom() float32 { return c.zoom }

// SetZoom sets how large the graph is drawn, from 0.1 to 3, as for the user: a
// value outside is brought into that range. What is at the canvas's top left corner
// stays there.
func (c *DAGCanvas) SetZoom(zoom float32) {
	zoom = clampZoom(zoom)
	if c.zoom == zoom {
		return
	}
	c.zoom = zoom
	redraw(c.rendered, c)
}

// ShowStreamTypes reports whether an edge without a label of its own shows the type
// of its source stream.
func (c *DAGCanvas) ShowStreamTypes() bool { return c.showStreamTypes }

// SetShowStreamTypes sets whether an edge without a label of its own shows the type
// of its source stream, at the middle of its curve.
func (c *DAGCanvas) SetShowStreamTypes(show bool) {
	if c.showStreamTypes == show {
		return
	}
	c.showStreamTypes = show
	redraw(c.rendered, c)
}

// Capabilities returns what the user can do on the canvas.
func (c *DAGCanvas) Capabilities() Capabilities { return c.capabilities }

// SetCapabilities sets what the user can do on the canvas: see the type. Handles for
// what isn't allowed are hidden. A new canvas has [AllCapabilities].
func (c *DAGCanvas) SetCapabilities(caps Capabilities) {
	if c.capabilities == caps {
		return
	}
	c.capabilities = caps
	redraw(c.rendered, c)
}

// NodeStyler returns the function that gives each node its look, or nil.
func (c *DAGCanvas) NodeStyler() NodeStyler { return c.nodeStyler }

// SetNodeStyler sets the function that gives each node its icon, subtitle and
// accent. Nil draws plain cards. When what it goes by changes later, call
// [DAGCanvas.RefreshNodeStyles].
func (c *DAGCanvas) SetNodeStyler(styler NodeStyler) {
	c.nodeStyler = styler
	c.RefreshNodeStyles()
}

// Commands returns the stack that undoes and redoes what is done on the canvas.
func (c *DAGCanvas) Commands() *CommandStack { return c.commands }

// SetCommands replaces the stack that undoes and redoes what is done on the canvas.
// OnGraphChanged fires for what runs on the new one, and no longer for the old one.
// With nil, changes are made and can't be undone.
func (c *DAGCanvas) SetCommands(commands *CommandStack) {
	if c.commands == commands {
		return
	}
	if c.leaveCommands != nil {
		c.leaveCommands()
		c.leaveCommands = nil
	}
	c.commands = commands
	if commands != nil {
		c.leaveCommands = commands.canvases.add(c.fireGraphChanged)
	}
}
