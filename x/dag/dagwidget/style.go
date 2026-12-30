package dagwidget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// NodeStyle is per-node presentation computed by a NodeStyler. Every field
// is optional; the zero value renders the plain default card.
type NodeStyle struct {
	// Icon is drawn in the title row, left of the title.
	Icon bellui.Resource
	// Subtitle is a smaller, dimmed line under the title.
	Subtitle string
	// Accent tints a vertical bar on the card's left edge.
	Accent color.Color
}

// NodeStyler derives a NodeStyle from a node — typically keyed on
// Node.TypeTag or Metadata. Styles are presentation only and deliberately
// not persisted: deriving callers restyle on load. Consulted by the node
// renderer at construction and on every Refresh; keep it cheap.
type NodeStyler func(*dag.Node) NodeStyle

// RefreshNodeStyles draws every node again, for when what the NodeStyler goes by
// has changed, such as a node's metadata.
func (c *DAGCanvas) RefreshNodeStyles() {
	for _, nw := range c.nodes {
		redraw(nw.rendered, nw)
	}
}
