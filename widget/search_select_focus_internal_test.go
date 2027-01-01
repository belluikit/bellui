package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
)

// SearchSelect takes the focus, opens from the keyboard and tells assistive
// tech what it is, as Select does (#1921).

func searchSelectFill(s *SearchSelect) any {
	return cache.Renderer(s).(*searchSelectRenderer).bg.FillColor()
}

func selectFill(s *Select) any {
	return cache.Renderer(s).(*selectRenderer).background.FillColor()
}

// newFocusWindow lays out a button, a SearchSelect and a Select in Tab order.
func newFocusWindow(t *testing.T) (core.Canvas, *Button, *SearchSelect, *Select) {
	t.Helper()
	before := NewButton("before", nil)
	s := NewSearchSelect([]string{"apple", "pear"}, nil)
	ref := NewSelect([]string{"apple", "pear"}, nil)
	objs := []core.CanvasObject{before, s, ref}
	box := bellui.NewContainer(nil, objs...)
	w := test.NewTempWindow(t, box)
	w.Resize(geo.NewSize(500, 700))
	for i, o := range objs {
		o.Resize(geo.NewSize(300, 40))
		o.Move(geo.NewPos(0, float32(i)*50))
	}
	return w.Canvas(), before, s, ref
}

func TestSearchSelect_TabReachesIt(t *testing.T) {
	test.NewTempApp(t)
	c, before, s, ref := newFocusWindow(t)

	c.Focus(before)
	c.FocusNext()
	assert.Equal(t, event.Focusable(s), c.Focused())
	c.FocusNext()
	assert.Equal(t, event.Focusable(ref), c.Focused())
	c.FocusPrevious()
	assert.Equal(t, event.Focusable(s), c.Focused())

	s.readOnly = true
	c.Focus(before)
	c.FocusNext()
	assert.Equal(t, event.Focusable(s), c.Focused(), "a read-only field takes the focus")

	s.Disable()
	c.Focus(before)
	c.FocusNext()
	assert.Equal(t, event.Focusable(ref), c.Focused(), "Tab skips a disabled field")
	c.Focus(s)
	assert.NotEqual(t, event.Focusable(s), c.Focused(), "a disabled field takes no focus from code")
	tapObject(c, s)
	assert.NotEqual(t, event.Focusable(s), c.Focused(), "nor from a tap")
}

// Every state draws the fill Select draws for it.
func TestSearchSelect_FillMatchesSelect(t *testing.T) {
	test.NewTempApp(t)
	c, before, s, ref := newFocusWindow(t)
	s.Refresh()
	ref.Refresh()
	plain := searchSelectFill(s)
	assert.Equal(t, selectFill(ref), plain)

	c.Focus(s)
	focused := searchSelectFill(s)
	assert.NotEqual(t, plain, focused, "the focus shows")
	c.Focus(ref)
	assert.Equal(t, selectFill(ref), focused)
	assert.Equal(t, plain, searchSelectFill(s), "and goes with the focus")
	c.Focus(before)

	s.HoverIn(nil)
	ref.HoverIn(nil)
	assert.NotEqual(t, plain, searchSelectFill(s))
	assert.Equal(t, selectFill(ref), searchSelectFill(s))
	s.HoverOut()
	ref.HoverOut()
	assert.Equal(t, plain, searchSelectFill(s))

	s.Disable()
	ref.Disable()
	assert.NotEqual(t, plain, searchSelectFill(s))
	assert.Equal(t, selectFill(ref), searchSelectFill(s))
	s.Enable()

	bellui.CurrentApp().Settings().SetTheme(test.NewTheme())
	s.Refresh()
	assert.NotEqual(t, plain, searchSelectFill(s))
	ref.Enable()
	ref.Refresh()
	assert.Equal(t, selectFill(ref), searchSelectFill(s), "a theme change reaches the field")
}

func TestSearchSelect_Keys(t *testing.T) {
	test.NewTempApp(t)
	for _, key := range []event.KeyName{event.KeySpace, event.KeyUp, event.KeyDown} {
		t.Run(string(key), func(t *testing.T) {
			c, _, s, _ := newFocusWindow(t)
			press := func() {
				c.Focused().TypedKey(&event.KeyEvent{Name: key})
			}

			c.Focus(s)
			s.readOnly = true
			press()
			assert.Nil(t, c.Overlays().Top(), "a read-only field opens no list")
			assert.Equal(t, event.Focusable(s), c.Focused())
			s.readOnly = false

			press()
			require.NotNil(t, c.Overlays().Top(), "the key opens the list")
			require.Equal(t, event.Focusable(s.entry), c.Focused(), "the search box is ready to type in")
			assert.Len(t, s.filteredItems(), 2)

			s.list.Select(1)
			assert.Equal(t, "pear", s.selected)
			assert.Nil(t, c.Overlays().Top())
			assert.Equal(t, event.Focusable(s), c.Focused(), "the focus returns after a choice")

			press()
			require.NotNil(t, c.Overlays().Top())
			require.True(t, s.popUp.DismissOnEscape())
			assert.Nil(t, c.Overlays().Top())
			assert.Equal(t, event.Focusable(s), c.Focused(), "and after Escape")
			assert.Equal(t, "pear", s.selected)
		})
	}

	c, _, s, _ := newFocusWindow(t)
	c.Focus(s)
	for _, key := range []event.KeyName{event.KeyReturn, event.KeyLeft, event.KeyRight, event.KeyEscape} {
		s.TypedKey(&event.KeyEvent{Name: key})
		assert.Nil(t, c.Overlays().Top(), key)
		assert.Empty(t, s.selected, key)
	}
}

// A tap focuses the field, so the focus has somewhere to return to. On mobile
// it does not, as for Select: the focus would bring up the keyboard (#415).
func TestSearchSelect_TapFocuses(t *testing.T) {
	test.NewTempApp(t)
	c, _, s, _ := newFocusWindow(t)
	var want event.Focusable = s
	if bellui.CurrentDevice().IsMobile() {
		want = nil
	}
	tapObject(c, s)
	require.NotNil(t, c.Overlays().Top())
	s.list.Select(0)
	assert.Equal(t, want, c.Focused())

	c.Unfocus()
	s.readOnly = true
	tapObject(c, s)
	assert.Nil(t, c.Overlays().Top())
	assert.Equal(t, want, c.Focused(), "a tap focuses a read-only field")
}

func TestSearchSelect_Accessible(t *testing.T) {
	test.NewTempApp(t)
	s := NewSearchSelect([]string{"apple"}, nil)
	assert.Equal(t, core.RoleComboBox, s.AccessibleRole())
	assert.Equal(t, "(Select one)", s.AccessibleLabel())
	s.placeHolder = "Fruit"
	assert.Equal(t, "Fruit", s.AccessibleLabel())
	s.SetSelected("apple")
	assert.Equal(t, "Fruit", s.AccessibleLabel())
	assert.Equal(t, "apple", s.AccessibleValue())

	assert.Zero(t, s.AccessibleState())
	s.readOnly = true
	assert.Equal(t, core.StateReadOnly, s.AccessibleState())
	s.readOnly = false
	s.Disable()
	assert.Equal(t, core.StateDisabled, s.AccessibleState())
}
