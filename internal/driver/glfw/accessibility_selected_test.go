//go:build accessibility

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// a11yNodeNamed finds the node a screen reader would read as label among the
// accessible nodes of c: its content and its overlays, as the bridges walk it.
func a11yNodeNamed(t *testing.T, c core.Canvas, role core.AccessibleRole, label string) *accessibility.Node {
	t.Helper()
	for _, n := range accessibility.Flatten(accessibility.CanvasNodes(c, nil)) {
		if n.Role == role && n.Label == label {
			return n
		}
	}
	t.Fatalf("no %v node named %q", role, label)
	return nil
}

// TestA11ySelected_AnyRole: the desktop bridges report a selected node as
// selected whatever its role, as the mobile bridge does, so a screen reader
// says the calendar's selected day and year, a selected filter chip and the
// drawer's current destination are selected. A node of such a role that is
// not selected reports nothing, so an ordinary button does not become
// selectable (#1993).
func TestA11ySelected_AnyRole(t *testing.T) {
	t.Run("calendar day", func(t *testing.T) {
		test.NewTempApp(t)
		dp := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local), nil)
		w := test.NewTempWindow(t, dp)
		w.Resize(geo.NewSize(400, 500))

		var selected, others int
		for _, n := range accessibility.Flatten(accessibility.CanvasNodes(w.Canvas(), nil)) {
			if n.Role != core.RoleButton {
				continue
			}
			switch a11ySelected(n) {
			case 1:
				selected++
				assert.True(t, n.State.Has(core.StateSelected), n.Label)
			case 0:
				t.Errorf("button %q reports not selected: an unselected button is not selectable", n.Label)
			default:
				others++
			}
		}
		assert.Equal(t, 1, selected, "the selected day")
		assert.Greater(t, others, 28, "the other days and the picker's buttons were read")
	})

	t.Run("calendar year", func(t *testing.T) {
		test.NewTempApp(t)
		dp := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local), nil)
		w := test.NewTempWindow(t, dp)
		w.Resize(geo.NewSize(400, 500))

		month := a11yNodeNamed(t, w.Canvas(), core.RoleButton, "June 2026")
		month.Object.(core.AccessibleActioner).PerformAccessibleAction(core.ActionPress)

		year := a11yNodeNamed(t, w.Canvas(), core.RoleButton, "2026")
		assert.Equal(t, 1, a11ySelected(year), "the shown year")
		assert.Equal(t, -1, a11ySelected(a11yNodeNamed(t, w.Canvas(), core.RoleButton, "2025")))
	})

	t.Run("filter chip", func(t *testing.T) {
		test.NewTempApp(t)
		on := widget.NewChip("Rock", nil)
		on.SetStyle(widget.ChipStyleFilter)
		on.SetSelectedSilently(true)
		off := widget.NewChip("Jazz", nil)
		off.SetStyle(widget.ChipStyleFilter)
		w := test.NewTempWindow(t, container.NewVBox(on, off))

		assert.Equal(t, 1, a11ySelected(a11yNodeNamed(t, w.Canvas(), core.RoleButton, "Rock")))
		assert.Equal(t, -1, a11ySelected(a11yNodeNamed(t, w.Canvas(), core.RoleButton, "Jazz")))
	})

	t.Run("drawer destination", func(t *testing.T) {
		test.NewTempApp(t)
		w := test.NewTempWindow(t, widget.NewLabel("content"))
		w.Resize(geo.NewSize(400, 600))
		d := widget.NewNavigationDrawer([]*widget.NavigationDrawerItem{
			{Label: "Inbox"}, {Label: "Sent"},
		}, nil)
		d.ShowOn(w.Canvas())

		assert.Equal(t, 1, a11ySelected(a11yNodeNamed(t, w.Canvas(), core.RoleMenuItem, "Inbox")))
		assert.Equal(t, -1, a11ySelected(a11yNodeNamed(t, w.Canvas(), core.RoleMenuItem, "Sent")))
	})

	t.Run("roles that carry it already", func(t *testing.T) {
		n := &accessibility.Node{}
		for role, want := range map[core.AccessibleRole][2]int{
			core.RoleListItem:    {0, 1},
			core.RoleTableCell:   {0, 1},
			core.RoleRadioButton: {-1, -1}, // the checked value carries it
			core.RoleTab:         {-1, -1},
			core.RoleButton:      {-1, 1},
		} {
			n.Role, n.State = role, 0
			assert.Equal(t, want[0], a11ySelected(n), "%v not selected", role)
			n.State = core.StateSelected
			assert.Equal(t, want[1], a11ySelected(n), "%v selected", role)
		}
	})
}
