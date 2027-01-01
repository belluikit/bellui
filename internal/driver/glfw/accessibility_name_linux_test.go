//go:build accessibility && linux && !android && !wasm && !js

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/accessibility"
)

// What is chosen in a combo box has no other way to a Linux screen reader (#2286).
func TestAtspiName(t *testing.T) {
	name := func(role core.AccessibleRole, label, value string) string {
		n := &accessibility.Node{}
		n.Role, n.Label, n.Value = role, label, value
		return atspiName(n)
	}
	assert.Equal(t, "Priority, High", name(core.RoleComboBox, "Priority", "High"))
	assert.Equal(t, "High", name(core.RoleComboBox, "", "High"))
	assert.Equal(t, "Priority", name(core.RoleComboBox, "Priority", ""))
	assert.Equal(t, "Name", name(core.RoleTextBox, "Name", "Ada"))
}
