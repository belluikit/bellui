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
	"github.com/belluikit/bellui/v2/theme"
)

// rowButtonsOf returns the buttons on an app bar.
func rowButtonsOf(bar core.Widget) []*IconButton {
	switch r := cache.Renderer(bar).(type) {
	case *topAppBarRenderer:
		return r.row.shown()
	case *bottomAppBarRenderer:
		return r.row.shown()
	}
	return nil
}

// Tab stops once at an app bar, and the arrow keys, Home and End move between its
// buttons (#2136).
func TestAppBars_OneTabStop(t *testing.T) {
	test.NewTempApp(t)
	pressed := ""
	press := func(name string) func() { return func() { pressed += name } }
	top := NewTopAppBar("Title", theme.MenuIcon(), press("n"))
	top.SetActions([]TopAppBarAction{{Icon: theme.SearchIcon(), OnTapped: press("a")}, {Icon: theme.SettingsIcon(), OnTapped: press("b")}})
	bottom := NewBottomAppBar([]*BottomAppBarAction{
		{Icon: theme.MenuIcon(), OnTapped: press("n")},
		{Icon: theme.SearchIcon(), OnTapped: press("a")},
		{Icon: theme.SettingsIcon(), OnTapped: press("b")},
	}, nil)

	for name, bar := range map[string]core.Widget{"top": top, "bottom": bottom} {
		for _, rtl := range []bool{false, true} {
			t.Run(name+map[bool]string{true: " right to left"}[rtl], func(t *testing.T) {
				c, before, after := disableHarness(t, bar)
				if rtl {
					c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
				}
				test.Frame(c)
				buttons := rowButtonsOf(bar)
				require.Len(t, buttons, 3)
				on, back := event.KeyRight, event.KeyLeft
				if rtl {
					on, back = back, on
				}
				key := func(k event.KeyName) core.CanvasObject {
					c.Focused().TypedKey(&event.KeyEvent{Name: k})
					return c.Focused().(core.CanvasObject)
				}

				c.Focus(before)
				c.FocusNext()
				require.Same(t, buttons[0], c.Focused())
				assert.Same(t, buttons[0], key(back), "the focus left the start of the bar")
				assert.Same(t, buttons[1], key(on))
				assert.Same(t, buttons[2], key(on))
				assert.Same(t, buttons[2], key(on), "the focus left the end of the bar")
				assert.Same(t, buttons[0], key(event.KeyHome))
				assert.Same(t, buttons[2], key(event.KeyEnd))
				assert.Same(t, buttons[1], key(back))

				pressed = ""
				assert.Same(t, buttons[1], key(event.KeySpace), "Space dropped the focus")
				assert.Equal(t, "a", pressed)

				c.FocusNext()
				assert.Same(t, after, c.Focused())
				c.FocusPrevious()
				assert.Same(t, buttons[1], c.Focused(), "Tab forgot which button was used")
				c.FocusPrevious()
				assert.Same(t, before, c.Focused())
			})
		}
	}
}

// A bar that is disabled, or has no buttons, is no stop, and one that gets its
// buttons later is.
func TestAppBars_TabWithoutButtons(t *testing.T) {
	test.NewTempApp(t)
	bar := NewTopAppBar("Title", nil, nil)
	c, before, after := disableHarness(t, bar)
	next := func() event.Focusable {
		test.Frame(c)
		c.Focus(before)
		c.FocusNext()
		return c.Focused()
	}
	assert.Same(t, after, next(), "no buttons")
	bar.SetNavigationIcon(theme.MenuIcon())
	bar.SetActions([]TopAppBarAction{{Icon: theme.SearchIcon()}})
	assert.Same(t, rowButtonsOf(bar)[0], next(), "buttons that came later")
	bar.Disable()
	assert.Same(t, after, next(), "disabled")
	bar.Enable()
	assert.Same(t, rowButtonsOf(bar)[0], next(), "enabled again")

	// The one used last is gone: Tab comes to the first.
	c.Focus(rowButtonsOf(bar)[1])
	bar.SetActions(nil)
	assert.Same(t, rowButtonsOf(bar)[0], next(), "without the button used last")
}

// An action that changes how many there are keeps the focus where it is.
func TestTopAppBar_ActionsChangeUnderTheFocus(t *testing.T) {
	test.NewTempApp(t)
	bar := NewTopAppBar("Title", nil, nil)
	bar.SetActions([]TopAppBarAction{{Icon: theme.SearchIcon(), OnTapped: func() {
		bar.SetActions([]TopAppBarAction{{Icon: theme.CancelIcon()}, {Icon: theme.ConfirmIcon()}})
	}}})
	c, before, _ := disableHarness(t, bar)
	test.Frame(c)
	c.Focus(before)
	c.FocusNext()
	pressSpace(c)
	test.Frame(c)
	buttons := rowButtonsOf(bar)
	require.Len(t, buttons, 2)
	assert.Same(t, buttons[0], c.Focused())
	assert.Equal(t, theme.CancelIcon(), buttons[0].Icon())
}

// The keys reach the overflow button, not the actions folded into its menu, and it
// has the focus again when the menu closes.
func TestTopAppBar_OverflowByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	bar := NewTopAppBar("Title", theme.MenuIcon(), nil)
	var actions []TopAppBarAction
	for _, l := range []string{"One", "Two", "Three", "Four", "Five"} {
		actions = append(actions, TopAppBarAction{Icon: theme.SearchIcon(), Label: l})
	}
	bar.SetActions(actions)
	w := test.NewTempWindow(t, bar)
	w.Resize(geo.NewSize(320, 100))
	test.Frame(w.Canvas())
	r := cache.Renderer(bar).(*topAppBarRenderer)
	require.NotEmpty(t, r.folded)

	w.Canvas().FocusNext()
	for range 10 {
		w.Canvas().Focused().TypedKey(&event.KeyEvent{Name: event.KeyRight})
		assert.Contains(t, r.Objects(), w.Canvas().Focused().(core.CanvasObject), "the focus is on a button that is not shown")
	}
	require.Same(t, r.overflowBtn, w.Canvas().Focused())
	pressSpace(w.Canvas())
	require.NotNil(t, w.Canvas().Overlays().Top())
	w.Canvas().Overlays().Top().Hide()
	assert.Same(t, r.overflowBtn, w.Canvas().Focused())
}

// A click on a button takes the focus from elsewhere and gives it to none, as on
// other buttons.
func TestAppBars_ClickDropsTheFocus(t *testing.T) {
	test.NewTempApp(t)
	tapped := 0
	bar := NewBottomAppBar([]*BottomAppBarAction{{Icon: theme.MenuIcon(), OnTapped: func() { tapped++ }}}, nil)
	c, before, _ := disableHarness(t, bar)
	test.Frame(c)
	c.Focus(before)
	test.TapCanvas(c, centreOf(rowButtonsOf(bar)[0]))
	assert.Equal(t, 1, tapped)
	assert.Nil(t, c.Focused())
}
