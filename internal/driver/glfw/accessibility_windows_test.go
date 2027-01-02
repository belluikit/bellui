//go:build accessibility && windows && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
)

func stateNode(role core.AccessibleRole, state core.AccessibleState, actions ...string) *accessibility.Node {
	n := &accessibility.Node{}
	n.Role = role
	n.State = state
	for _, name := range actions {
		n.Actions = append(n.Actions, core.AccessibleAction{Name: name})
	}
	return n
}

func TestA11yControlType(t *testing.T) {
	assert.Equal(t, uiaControlButton, a11yControlType(core.RoleButton))
	assert.Equal(t, uiaControlCheckBox, a11yControlType(core.RoleSwitch))
	assert.Equal(t, uiaControlEdit, a11yControlType(core.RolePasswordField))
	assert.Equal(t, uiaControlText, a11yControlType(core.RoleHeading))
	assert.Equal(t, uiaControlTab, a11yControlType(core.RoleTabList))
	assert.Equal(t, uiaControlTabItem, a11yControlType(core.RoleTab))
	assert.Equal(t, uiaControlTable, a11yControlType(core.RoleTable))
	assert.Equal(t, uiaControlDataItem, a11yControlType(core.RoleTableCell))
	assert.Equal(t, uiaControlPane, a11yControlType(core.RoleDialog))
	assert.Equal(t, uiaControlGroup, a11yControlType(core.RoleCard), "unmapped roles fall back to Group")
}

func TestA11yToggleState(t *testing.T) {
	assert.Equal(t, 0, a11yToggleState(stateNode(core.RoleCheckbox, 0)))
	assert.Equal(t, 1, a11yToggleState(stateNode(core.RoleSwitch, core.StateChecked)))
	assert.Equal(t, 2, a11yToggleState(stateNode(core.RoleCheckbox, core.StatePartial)))
	// Radio buttons and tabs use SelectionItem, not Toggle (UIA convention).
	assert.Equal(t, -1, a11yToggleState(stateNode(core.RoleRadioButton, core.StateChecked)))
	assert.Equal(t, -1, a11yToggleState(stateNode(core.RoleButton, 0)))
}

func TestA11ySelectable(t *testing.T) {
	// One-of-N roles get the SelectionItem pattern from the role alone.
	assert.Equal(t, 0, a11ySelectable(stateNode(core.RoleTab, 0)))
	assert.Equal(t, 1, a11ySelectable(stateNode(core.RoleTab, core.StateSelected)))
	assert.Equal(t, 1, a11ySelectable(stateNode(core.RoleRadioButton, core.StateChecked)))
	assert.Equal(t, 0, a11ySelectable(stateNode(core.RoleListItem, 0, core.ActionSelect)))
	// Anything else that declares a "select" action gets the pattern
	// (table cells, the drawer's destinations).
	assert.Equal(t, 1, a11ySelectable(stateNode(core.RoleTableCell, core.StateSelected, core.ActionSelect)))
	assert.Equal(t, 0, a11ySelectable(stateNode(core.RoleMenuItem, 0, core.ActionSelect)))
	assert.Equal(t, -1, a11ySelectable(stateNode(core.RoleTableCell, 0)))
	assert.Equal(t, -1, a11ySelectable(stateNode(core.RoleButton, 0)))
	// Any node gets it while it is selected, as on mobile: the calendar's
	// day and year buttons and a filter chip declare press, not select
	// (#1993).
	assert.Equal(t, 1, a11ySelectable(stateNode(core.RoleButton, core.StateSelected, core.ActionPress)))
	assert.Equal(t, -1, a11ySelectable(stateNode(core.RoleButton, 0, core.ActionPress)))
}

// TestA11ySelectable_Widgets: the calendar's selected day, a selected filter
// chip and the drawer's current destination carry the SelectionItem pattern
// with IsSelected; the other days and chips carry none (#1993).
func TestA11ySelectable_Widgets(t *testing.T) {
	test.NewTempApp(t)
	dp := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local), nil)
	cal := test.NewTempWindow(t, dp)
	cal.Resize(geo.NewSize(400, 500))
	days := 0
	for _, n := range accessibility.Flatten(accessibility.CanvasNodes(cal.Canvas(), nil)) {
		if n.Role == core.RoleButton && n.State.Has(core.StateSelected) {
			days++
			assert.Equal(t, 1, a11ySelectable(n), n.Label)
		}
	}
	assert.Equal(t, 1, days, "the selected day")

	on := widget.NewChip("Rock", nil)
	on.SetStyle(widget.ChipStyleFilter)
	on.SetSelectedSilently(true)
	off := widget.NewChip("Jazz", nil)
	off.SetStyle(widget.ChipStyleFilter)
	chips := test.NewTempWindow(t, container.NewVBox(on, off))
	assert.Equal(t, 1, a11yToggleState(a11yNodeNamed(t, chips.Canvas(), core.RoleCheckbox, "Rock")))
	assert.Equal(t, 0, a11yToggleState(a11yNodeNamed(t, chips.Canvas(), core.RoleCheckbox, "Jazz")))

	nav := test.NewTempWindow(t, widget.NewLabel("content"))
	nav.Resize(geo.NewSize(400, 600))
	d := widget.NewNavigationDrawer([]*widget.NavigationDrawerItem{{Label: "Inbox"}, {Label: "Sent"}}, nil)
	d.ShowOn(nav.Canvas())
	assert.Equal(t, 1, a11ySelectable(a11yNodeNamed(t, nav.Canvas(), core.RoleMenuItem, "Inbox")))
	assert.Equal(t, 0, a11ySelectable(a11yNodeNamed(t, nav.Canvas(), core.RoleMenuItem, "Sent")))
}
