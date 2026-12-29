//go:build mobile

package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"

	"github.com/stretchr/testify/assert"
)

func TestMenu_ItemWithChildTapped(t *testing.T) {
	sub1 := bellui.NewMenuItem("sub1", nil)
	sub1.ChildMenu = bellui.NewMenu(
		"",
		bellui.NewMenuItem("sub1 A", nil),
		bellui.NewMenuItem("sub1 B", nil),
	)
	sub2sub := bellui.NewMenuItem("sub2sub", nil)
	sub2sub.ChildMenu = bellui.NewMenu(
		"",
		bellui.NewMenuItem("sub2sub A", nil),
		bellui.NewMenuItem("sub2sub B", nil),
	)
	sub2 := bellui.NewMenuItem("sub2", nil)
	sub2.ChildMenu = bellui.NewMenu(
		"",
		bellui.NewMenuItem("sub2 A", nil),
		bellui.NewMenuItem("sub2 B", nil),
		sub2sub,
	)
	m := NewMenu(
		bellui.NewMenu(
			"",
			bellui.NewMenuItem("Foo", nil),
			bellui.NewMenuItemSeparator(),
			bellui.NewMenuItem("Bar", nil),
			sub1,
			sub2,
		),
	)
	size := m.MinSize()
	m.Resize(size)

	sub1Widget := m.items[3].(*menuItem)
	assert.Equal(t, sub1, sub1Widget.Item)
	sub2Widget := m.items[4].(*menuItem)
	assert.Equal(t, sub2, sub2Widget.Item)
	assert.False(t, sub1Widget.child.Visible(), "submenu is invisible initially")
	assert.False(t, sub2Widget.child.Visible(), "submenu is invisible initially")
	test.Tap(sub1Widget)
	assert.True(t, sub1Widget.child.Visible(), "tapping item shows submenu")
	assert.False(t, sub2Widget.child.Visible(), "other child menu stays hidden")
	test.Tap(sub2Widget)
	assert.False(t, sub1Widget.child.Visible(), "tapping other item hides current submenu")
	assert.True(t, sub2Widget.child.Visible(), "other child menu shows up")

	sub2subWidget := sub2Widget.child.items[2].(*menuItem)
	assert.Equal(t, sub2sub, sub2subWidget.Item)
	assert.False(t, sub2subWidget.child.Visible(), "2nd level submenu is invisible initially")
	test.Tap(sub2subWidget)
	assert.True(t, sub2Widget.child.Visible(), "1st level submenu stays visible")
	assert.True(t, sub2subWidget.child.Visible(), "2nd level submenu shows up")

	test.Tap(sub1Widget)
	assert.False(t, sub2Widget.child.Visible(), "1st level submenu is hidden by other submenu")
	test.Tap(sub2Widget)
	assert.False(t, sub2subWidget.child.Visible(), "2nd level submenu is hidden when re-entering its parent")
}

// On a touch device the item a hardware keyboard's arrows reach is drawn, as
// on the desktop, or the arrows would move a selection nobody can see. A tap
// draws none: it shows its own feedback (#1935).
func TestMenu_KeyActivatedItemIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	sub := bellui.NewMenuItem("Sub", nil)
	sub.ChildMenu = bellui.NewMenu("", bellui.NewMenuItem("Sub A", nil))
	m := NewMenu(bellui.NewMenu("",
		bellui.NewMenuItem("One", func() {}),
		bellui.NewMenuItem("Two", func() {}),
		sub,
	))
	m.Resize(m.MinSize())
	drawn := func(i int) bool {
		item := m.items[i].(*menuItem)
		return test.WidgetRenderer(item).(*menuItemRenderer).background.Visible()
	}

	m.ActivateNext()
	assert.True(t, drawn(0), "the first item, reached with Down, is drawn")
	m.ActivateNext()
	assert.False(t, drawn(0), "the item left behind is no longer drawn")
	assert.True(t, drawn(1), "the next item is drawn")

	test.Tap(m.items[2].(*menuItem))
	assert.False(t, drawn(1))
	assert.False(t, drawn(2), "a tapped item with a submenu is active but not drawn")

	// The arrows now move in the open submenu, and draw what they reach.
	m.ActivateNext()
	child := m.items[2].(*menuItem).Child().items[0].(*menuItem)
	assert.True(t, test.WidgetRenderer(child).(*menuItemRenderer).background.Visible())
}
