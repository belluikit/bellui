package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
)

func TestMenu_ItemTapped(t *testing.T) {
	tapped := false
	item1 := bellui.NewMenuItem("Foo", nil)
	item2 := bellui.NewMenuItem("Bar", func() { tapped = true })
	item3 := bellui.NewMenuItem("Sub", nil)
	subItem := bellui.NewMenuItem("Foo", func() {})
	item3.ChildMenu = bellui.NewMenu("", subItem)
	m := NewMenu(bellui.NewMenu("", item1, item2, item3))
	size := m.MinSize()
	m.Resize(size)
	dismissed := false
	m.onDismiss = func() { dismissed = true }

	mi1 := m.items[0].(*menuItem)
	mi2 := m.items[1].(*menuItem)
	mi3 := m.items[2].(*menuItem)
	assert.Equal(t, item1, mi1.Item)
	assert.Equal(t, item2, mi2.Item)
	assert.Equal(t, item3, mi3.Item)

	// tap on item without action does not panic
	test.Tap(mi1)
	assert.False(t, tapped)
	assert.False(t, dismissed, "tap on item w/o action does not dismiss the menu")
	assert.True(t, m.Visible(), "tap on item w/o action does not hide the menu")

	test.Tap(mi2)
	assert.True(t, tapped)
	assert.True(t, dismissed, "tap on item dismisses the menu")
	assert.True(t, m.Visible(), "tap on item does not hide the menu … OnDismiss is responsible for that")

	dismissed = false // reset
	mi3.HoverIn(nil)
	sm := mi3.child
	smi := sm.items[0].(*menuItem)
	assert.Equal(t, subItem, smi.Item)
	assert.True(t, sm.Visible(), "submenu is visible")

	test.Tap(smi)
	assert.True(t, dismissed, "tap on child item dismisses the root menu")
	assert.True(t, m.Visible(), "tap on item does not hide the menu … OnDismiss is responsible for that")
	assert.False(t, sm.Visible(), "tap on child item hides the submenu")

	newActionTapped := false
	item2.Action = func() { newActionTapped = true }
	test.Tap(mi2)
	assert.True(t, newActionTapped, "tap on item performs its current action")
}
