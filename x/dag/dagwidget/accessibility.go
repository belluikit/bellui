package dagwidget

import (
	"cmp"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/lang"
)

// What screen readers, and tests that look for widgets by name, are told. The
// canvas is a list, and its nodes and groups are items of it that can be selected.

var (
	_ core.Accessible          = (*DAGCanvas)(nil)
	_ core.Accessible          = (*NodeWidget)(nil)
	_ core.AccessibleStateful  = (*NodeWidget)(nil)
	_ core.AccessibleActioner  = (*NodeWidget)(nil)
	_ core.Accessible          = (*groupTitleBar)(nil)
	_ core.AccessibleStateful  = (*groupTitleBar)(nil)
	_ core.AccessibleActioner  = (*groupTitleBar)(nil)
	_ core.Accessible          = (*groupCollapseButton)(nil)
	_ core.AccessibleDescriber = (*groupCollapseButton)(nil)
	_ core.AccessibleStateful  = (*groupCollapseButton)(nil)
	_ core.AccessibleActioner  = (*groupCollapseButton)(nil)
	_ core.Accessible          = (*Palette)(nil)
	_ core.Accessible          = (*paletteItem)(nil)
	_ core.AccessibleDescriber = (*paletteItem)(nil)
	_ core.AccessibleStateful  = (*paletteItem)(nil)
	_ core.AccessibleActioner  = (*paletteItem)(nil)
)

// AccessibleRole returns [core.RoleList].
func (c *DAGCanvas) AccessibleRole() core.AccessibleRole { return core.RoleList }

// AccessibleLabel returns an empty string; name the canvas with
// SetAccessibilityLabel.
func (c *DAGCanvas) AccessibleLabel() string { return "" }

// itemState is the state of something on c.
func itemState(c *DAGCanvas, selected bool) core.AccessibleState {
	var s core.AccessibleState
	if selected {
		s |= core.StateSelected
	}
	if c.inert() {
		s |= core.StateDisabled
	}
	return s
}

// AccessibleRole returns [core.RoleListItem].
func (n *NodeWidget) AccessibleRole() core.AccessibleRole { return core.RoleListItem }

// AccessibleLabel returns the node's label, or its ID when it has none.
func (n *NodeWidget) AccessibleLabel() string {
	if n.label == "" {
		return n.nodeID
	}
	return n.label
}

// AccessibleState reports whether the node is selected, and whether its canvas is
// disabled.
func (n *NodeWidget) AccessibleState() core.AccessibleState {
	return itemState(n.dagCanvas, n.selected)
}

// AccessibleActions returns the "select" action.
func (n *NodeWidget) AccessibleActions() []core.AccessibleAction {
	return selectAction("Select this node")
}

// PerformAccessibleAction selects the node, as a single tap does.
func (n *NodeWidget) PerformAccessibleAction(name string) {
	c := n.dagCanvas
	if name != core.ActionSelect || c == nil || c.inert() {
		return
	}
	c.requestFocus()
	c.SelectNode(n.nodeID)
}

func selectAction(description string) []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionSelect, Description: description}}
}

// AccessibleRole returns [core.RoleListItem].
func (t *groupTitleBar) AccessibleRole() core.AccessibleRole { return core.RoleListItem }

// AccessibleLabel returns the title the group shows.
func (t *groupTitleBar) AccessibleLabel() string {
	if g := t.gw.group(); g != nil && g.Label != "" {
		return g.Label
	}
	return "Group"
}

// AccessibleState reports whether the group is selected, and whether its canvas is
// disabled.
func (t *groupTitleBar) AccessibleState() core.AccessibleState {
	return itemState(t.gw.dagCanvas, t.gw.selected)
}

// AccessibleActions returns the "select" action.
func (t *groupTitleBar) AccessibleActions() []core.AccessibleAction {
	return selectAction("Select this group")
}

// PerformAccessibleAction selects the group, as a single tap does.
func (t *groupTitleBar) PerformAccessibleAction(name string) {
	c := t.gw.dagCanvas
	if name != core.ActionSelect || c == nil || c.inert() {
		return
	}
	c.requestFocus()
	c.SelectGroup(t.gw.groupID)
}

// AccessibleRole returns [core.RoleButton].
func (b *groupCollapseButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel says what a tap does.
func (b *groupCollapseButton) AccessibleLabel() string {
	if b.gw.collapsed() {
		return lang.L("Expand")
	}
	return lang.L("Collapse")
}

// AccessibleDescription returns the name of the group.
func (b *groupCollapseButton) AccessibleDescription() string { return b.gw.titleBar.AccessibleLabel() }

// AccessibleState reports whether the group is open, and whether its canvas is
// disabled.
func (b *groupCollapseButton) AccessibleState() core.AccessibleState {
	s := itemState(b.gw.dagCanvas, false)
	if !b.gw.collapsed() {
		s |= core.StateExpanded
	}
	return s
}

// AccessibleActions returns the "press" action.
func (b *groupCollapseButton) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Collapse or expand the group"}}
}

// PerformAccessibleAction collapses or expands the group.
func (b *groupCollapseButton) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		b.Tapped(nil)
	}
}

// AccessibleRole returns [core.RoleGroup].
func (p *Palette) AccessibleRole() core.AccessibleRole { return core.RoleGroup }

// AccessibleLabel returns an empty string; name the palette with
// SetAccessibilityLabel.
func (p *Palette) AccessibleLabel() string { return "" }

// AccessibleRole returns [core.RoleButton]: a press adds the component.
func (item *paletteItem) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the component's name.
func (item *paletteItem) AccessibleLabel() string { return item.component.Name }

// AccessibleDescription returns the component's description, or the types of its
// ports, which the item shows.
func (item *paletteItem) AccessibleDescription() string {
	return cmp.Or(item.component.Description, streamSummary(item.component))
}

// AccessibleState reports the disabled state while a press would add nothing. That a
// canvas is disabled leaves its palette alone.
func (item *paletteItem) AccessibleState() core.AccessibleState {
	if dc := item.palette.dagCanvas; dc == nil || !dc.capabilities.AddNodes {
		return core.StateDisabled
	}
	return 0
}

// AccessibleActions returns the "press" action.
func (item *paletteItem) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Add this component"}}
}

// PerformAccessibleAction adds the component as a tap does.
func (item *paletteItem) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		item.Tapped(nil)
	}
}
