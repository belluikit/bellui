//go:build accessibility

package glfw

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
)

// Platform-neutral helpers shared by the screen-reader backends (darwin
// NSAccessibility pre-rebrand tracker #485, windows UIA pre-rebrand tracker #487). They interpret the semantic
// node's action list and geometry; nothing here touches a platform API.

// a11yPressAction picks the accessible action a press (AXPress, UIA Invoke)
// maps to, or "" when the node declares none that fits a press.
func a11yPressAction(n *accessibility.Node) string {
	for _, act := range n.Actions {
		switch act.Name {
		case core.ActionPress, core.ActionToggle, core.ActionSelect, core.ActionDismiss:
			return act.Name
		}
	}
	return ""
}

// a11yHasAction reports whether the node declares the named accessible action.
func a11yHasAction(n *accessibility.Node, name string) bool {
	for _, act := range n.Actions {
		if act.Name == name {
			return true
		}
	}
	return false
}

// a11yDisclosed reports the disclosure state for expandable nodes:
// -1 not disclosable, 0 collapsed, 1 expanded. Branch rows declare exactly
// one of the expand/collapse actions depending on their current state.
func a11yDisclosed(n *accessibility.Node) int {
	if n.State.Has(core.StateExpanded) || a11yHasAction(n, core.ActionCollapse) {
		return 1
	}
	if a11yHasAction(n, core.ActionExpand) {
		return 0
	}
	return -1
}

// intersectRect returns the intersection of two rectangles; ok is false when
// they do not overlap (the intersection is empty).
func intersectRect(a, b geo.Rectangle) (geo.Rectangle, bool) {
	x1 := max(a.Pos.X, b.Pos.X)
	y1 := max(a.Pos.Y, b.Pos.Y)
	x2 := min(a.Pos.X+a.Size.Width, b.Pos.X+b.Size.Width)
	y2 := min(a.Pos.Y+a.Size.Height, b.Pos.Y+b.Size.Height)
	if x2 <= x1 || y2 <= y1 {
		return geo.Rectangle{}, false
	}
	return geo.Rectangle{Pos: geo.NewPos(x1, y1), Size: geo.NewSize(x2-x1, y2-y1)}, true
}

func rectsOverlap(a, b geo.Rectangle) bool {
	return a.Pos.X < b.Pos.X+b.Size.Width && b.Pos.X < a.Pos.X+a.Size.Width &&
		a.Pos.Y < b.Pos.Y+b.Size.Height && b.Pos.Y < a.Pos.Y+a.Size.Height
}

func n2AbsCenter(n *accessibility.Node) geo.Position {
	return geo.NewPos(n.Pos.X+n.Size.Width/2, n.Pos.Y+n.Size.Height/2)
}

// a11ySelected reports the AXSelected (macOS) and AT-SPI selectable/selected
// (Linux) state: -1 not applicable, 0 not selected, 1 selected. Radio
// buttons and tabs are excluded: their selection travels as the checked
// value already.
//
// Items of a list, tree or table are selectable by role, so they report 0
// when not selected. Any other role reports 1 when it is selected and
// nothing otherwise, as the mobile bridge does: the calendar's day and year
// buttons, a filter chip and a drawer destination say "selected", and an
// ordinary button does not become selectable (#1993).
func a11ySelected(n *accessibility.Node) int {
	switch n.Role {
	case core.RoleTableCell, core.RoleListItem, core.RoleTreeItem, core.RoleTableRow:
		if n.State.Has(core.StateSelected) {
			return 1
		}
		return 0
	case core.RoleRadioButton, core.RoleTab:
		return -1
	}
	if n.State.Has(core.StateSelected) {
		return 1
	}
	return -1
}

// a11yTextEditDiff strips the longest common prefix and suffix (aligned to
// rune boundaries) from the two versions of a text and returns what the
// edit removed and added. Plain keystrokes cost O(edit); the pathological
// case is a full-document replace.
func a11yTextEditDiff(prev, cur string) (deleted, inserted string) {
	p := 0
	for p < len(prev) && p < len(cur) && prev[p] == cur[p] {
		p++
	}
	// Back off to a rune start so the reported strings are valid UTF-8.
	for p > 0 && ((p < len(prev) && prev[p]&0xC0 == 0x80) || (p < len(cur) && cur[p]&0xC0 == 0x80)) {
		p--
	}
	s := 0
	for s < len(prev)-p && s < len(cur)-p && prev[len(prev)-1-s] == cur[len(cur)-1-s] {
		s++
	}
	for s > 0 && ((prev[len(prev)-s]&0xC0) == 0x80 || (cur[len(cur)-s]&0xC0) == 0x80) {
		s--
	}
	return prev[p : len(prev)-s], cur[p : len(cur)-s]
}

// chipState is a throwaway: 0 or 1 for the probe's chips, as toggle buttons, else -1.
func chipState(n *accessibility.Node) int {
	if n.Role != core.RoleButton || (n.Label != "Rock" && n.Label != "Jazz" && n.Label != "Pop") {
		return -1
	}
	if n.State.Has(core.StateSelected) {
		return 1
	}
	return 0
}
