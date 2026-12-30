package dagwidget

import (
	"slices"

	"github.com/belluikit/bellui/v2/core"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// The state of the canvas's parts. What a part stands for (its ID, its ports, the
// ends of an edge) is given to its constructor and stays. The rest is changed by
// setters, which show the change by themselves.

// NodeID returns the ID of the node this widget shows.
func (n *NodeWidget) NodeID() string { return n.nodeID }

// Label returns the title on the card.
func (n *NodeWidget) Label() string { return n.label }

// SetLabel sets the title on the card. It leaves the graph alone: to rename a
// node of a canvas, run a [RenameNodeCommand].
func (n *NodeWidget) SetLabel(label string) {
	if n.label == label {
		return
	}
	n.label = label
	redraw(n.rendered, n)
}

// Inputs returns the ports on the left edge.
func (n *NodeWidget) Inputs() []*PortWidget { return slices.Clone(n.inputs) }

// Outputs returns the ports on the right edge.
func (n *NodeWidget) Outputs() []*PortWidget { return slices.Clone(n.outputs) }

// Content returns the object drawn on the card, or nil.
func (n *NodeWidget) Content() core.CanvasObject { return n.content }

// SetContent sets an object that is drawn on the card, or none with nil. The app
// gives it its place and size.
func (n *NodeWidget) SetContent(content core.CanvasObject) {
	if n.content == content {
		return
	}
	n.content = content
	redraw(n.rendered, n)
}

// Selected reports whether the node is drawn as selected.
func (n *NodeWidget) Selected() bool { return n.selected }

// SetSelected sets whether the node is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (n *NodeWidget) SetSelected(selected bool) {
	if n.selected == selected {
		return
	}
	n.selected = selected
	redraw(n.rendered, n)
}

// DropHighlight reports whether the node is marked as the place where a drag would
// drop.
func (n *NodeWidget) DropHighlight() bool { return n.dropHighlight }

// SetDropHighlight sets whether the node is marked as the place where a drag would
// drop. The canvas does it while a link edge is dragged over it.
func (n *NodeWidget) SetDropHighlight(highlight bool) {
	if n.dropHighlight == highlight {
		return
	}
	n.dropHighlight = highlight
	redraw(n.rendered, n)
}

// PortID returns which port of which node this is.
func (p *PortWidget) PortID() dag.PortID { return p.portID }

// Direction returns whether this is an input or an output.
func (p *PortWidget) Direction() dag.PortDirection { return p.direction }

// TypeTag returns the type of what goes through the port.
func (p *PortWidget) TypeTag() string { return p.typeTag }

// Connected reports whether the port is drawn as connected.
func (p *PortWidget) Connected() bool { return p.connected }

// SetConnected sets whether the port is drawn as connected. The canvas does it for
// its own ports, from the edges of the graph.
func (p *PortWidget) SetConnected(connected bool) {
	if p.connected == connected {
		return
	}
	p.connected = connected
	redraw(p.rendered, p)
}

// Hovered reports whether the port is drawn as under the pointer.
func (p *PortWidget) Hovered() bool { return p.hovered }

// SetHovered sets whether the port is drawn as under the pointer.
func (p *PortWidget) SetHovered(hovered bool) {
	if p.hovered == hovered {
		return
	}
	p.hovered = hovered
	redraw(p.rendered, p)
}

// ValidDrop reports whether the port is ringed as one a dragged connection can
// end at.
func (p *PortWidget) ValidDrop() bool { return p.validDrop }

// SetValidDrop sets whether the port is ringed as one a dragged connection can end
// at. The canvas does it during such a drag.
func (p *PortWidget) SetValidDrop(valid bool) {
	if p.validDrop == valid {
		return
	}
	p.validDrop = valid
	redraw(p.rendered, p)
}

// EdgeID returns the ID of the edge this widget shows.
func (e *EdgeWidget) EdgeID() string { return e.edgeID }

// Source returns the port the edge starts at.
func (e *EdgeWidget) Source() dag.PortID { return e.source }

// Target returns the port the edge ends at.
func (e *EdgeWidget) Target() dag.PortID { return e.target }

// Selected reports whether the edge is drawn as selected.
func (e *EdgeWidget) Selected() bool { return e.selected }

// SetSelected sets whether the edge is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (e *EdgeWidget) SetSelected(selected bool) {
	if e.selected == selected {
		return
	}
	e.selected = selected
	redraw(e.rendered, e)
}

// Hovered reports whether the edge is drawn as under the pointer.
func (e *EdgeWidget) Hovered() bool { return e.hovered }

// SetHovered sets whether the edge is drawn as under the pointer. A selected edge
// looks the same either way.
func (e *EdgeWidget) SetHovered(hovered bool) {
	if e.hovered == hovered {
		return
	}
	e.hovered = hovered
	redraw(e.rendered, e)
}

// Label returns the text at the middle of the curve.
func (e *EdgeWidget) Label() string { return e.label }

// SetLabel sets the text at the middle of the curve. With none, the type of the
// source stream is there instead when [DAGCanvas.SetShowStreamTypes] is on.
func (e *EdgeWidget) SetLabel(label string) {
	if e.label == label {
		return
	}
	e.label = label
	redraw(e.rendered, e)
}

// EdgeID returns the ID of the group edge this widget shows.
func (e *GroupEdgeWidget) EdgeID() string { return e.edgeID }

// Source returns the ID of the group the edge starts at.
func (e *GroupEdgeWidget) Source() string { return e.source }

// Target returns the ID of the group the edge ends at.
func (e *GroupEdgeWidget) Target() string { return e.target }

// Selected reports whether the edge is drawn as selected.
func (e *GroupEdgeWidget) Selected() bool { return e.selected }

// SetSelected sets whether the edge is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (e *GroupEdgeWidget) SetSelected(selected bool) {
	if e.selected == selected {
		return
	}
	e.selected = selected
	redraw(e.rendered, e)
}

// EdgeID returns the ID of the link edge this widget shows.
func (e *LinkEdgeWidget) EdgeID() string { return e.edgeID }

// Source returns the ID of the node the edge starts at.
func (e *LinkEdgeWidget) Source() string { return e.source }

// Target returns the ID of the node the edge ends at.
func (e *LinkEdgeWidget) Target() string { return e.target }

// Selected reports whether the edge is drawn as selected.
func (e *LinkEdgeWidget) Selected() bool { return e.selected }

// SetSelected sets whether the edge is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (e *LinkEdgeWidget) SetSelected(selected bool) {
	if e.selected == selected {
		return
	}
	e.selected = selected
	redraw(e.rendered, e)
}

// Dashed reports whether the line is dashed.
func (e *LinkEdgeWidget) Dashed() bool { return e.dashed }

// SetDashed sets whether the line is dashed. It is solid at first, to look
// different from a dependency between groups.
func (e *LinkEdgeWidget) SetDashed(dashed bool) {
	if e.dashed == dashed {
		return
	}
	e.dashed = dashed
	redraw(e.rendered, e)
}

// GroupID returns the ID of the group this widget shows.
func (g *GroupWidget) GroupID() string { return g.groupID }

// Selected reports whether the group is drawn as selected.
func (g *GroupWidget) Selected() bool { return g.selected }

// SetSelected sets whether the group is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (g *GroupWidget) SetSelected(selected bool) {
	if g.selected == selected {
		return
	}
	g.selected = selected
	redraw(g.rendered, g)
}

// DropHighlight reports whether the group is marked as the place where a drag would
// drop.
func (g *GroupWidget) DropHighlight() bool { return g.dropHighlight }

// SetDropHighlight sets whether the group is marked as the place where a drag would
// drop. The canvas does it while a node or a group edge is dragged over it.
func (g *GroupWidget) SetDropHighlight(highlight bool) {
	if g.dropHighlight == highlight {
		return
	}
	g.dropHighlight = highlight
	redraw(g.rendered, g)
}

// AnnotationID returns the ID of the annotation this widget shows.
func (a *AnnotationWidget) AnnotationID() string { return a.annotationID }

// Selected reports whether the annotation is drawn as selected.
func (a *AnnotationWidget) Selected() bool { return a.selected }

// SetSelected sets whether the annotation is drawn as selected. On a canvas, its Select
// methods keep this up to date for its own parts, and report the change.
func (a *AnnotationWidget) SetSelected(selected bool) {
	if a.selected == selected {
		return
	}
	a.selected = selected
	redraw(a.rendered, a)
}
