package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func pressSpace(c core.Canvas) {
	c.Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
}

// Tab reaches an icon button and Space presses it, as often as it is hit
// (#2136).
func TestIconButton_Keyboard(t *testing.T) {
	test.NewTempApp(t)
	taps, heard := 0, 0
	b := NewIconButton(theme.HomeIcon(), func() { taps++ })
	b.AddTappedListener(func() { heard++ })
	c, before, after := disableHarness(t, b)

	c.Focus(before)
	c.FocusNext()
	require.Same(t, b, c.Focused())
	pressSpace(c)
	pressSpace(c)
	assert.Equal(t, 2, taps)
	assert.Equal(t, 2, heard)
	assert.Same(t, b, c.Focused(), "Space dropped the focus")
	assert.NotZero(t, cache.Renderer(b).(*iconButtonRenderer).press.Ripple.Radius(), "Space showed no press")

	b.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	assert.Equal(t, 2, taps, "a key other than Space pressed the button")
	assert.True(t, b.ActivatedByKey(&event.KeyEvent{Name: event.KeySpace}))
	assert.False(t, b.ActivatedByKey(&event.KeyEvent{Name: event.KeyReturn}))

	c.FocusNext()
	assert.Same(t, after, c.Focused())
	c.FocusPrevious()
	assert.Same(t, b, c.Focused())

	b.Disable()
	b.TypedKey(&event.KeyEvent{Name: event.KeySpace})
	assert.Equal(t, 2, taps, "Space pressed a disabled button")
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, after, c.Focused(), "Tab stopped on a disabled button")
}

// The focus shows on every style, also under the pointer, and goes with it.
func TestIconButton_ShowsFocus(t *testing.T) {
	test.NewTempApp(t)
	for _, style := range []IconButtonStyle{
		IconButtonStyleStandard, IconButtonStyleFilled, IconButtonStyleFilledTonal, IconButtonStyleOutlined,
	} {
		b := NewIconButton(theme.HomeIcon(), nil)
		b.SetStyle(style)
		w := test.NewTempWindow(t, b)
		fill := func() any {
			test.Frame(w.Canvas())
			return cache.Renderer(b).(*iconButtonRenderer).bg.FillColor()
		}
		rest := fill()
		b.HoverIn(&event.HoverEvent{})
		hovered := fill()
		w.Canvas().Focus(b)
		focused := fill()
		assert.NotEqual(t, rest, focused, "style %d", style)
		assert.NotEqual(t, hovered, focused, "style %d", style)
		b.HoverOut()
		assert.Equal(t, focused, fill(), "style %d", style)
		w.Canvas().Unfocus()
		assert.Equal(t, rest, fill(), "style %d", style)
	}
}

// An icon button that is a part of another widget stays out of the Tab order, as
// it was before icon buttons took the focus at all (#2136).
func TestIconButton_PartsAreNoTabStops(t *testing.T) {
	test.NewTempApp(t)
	actions := []TopAppBarAction{{Icon: theme.SearchIcon()}, {Icon: theme.SettingsIcon()}}
	top := NewTopAppBar("Title", theme.MenuIcon(), nil)
	top.SetActions(actions)
	late := NewTopAppBar("Title", nil, nil) // gets its buttons after it was drawn
	bottom := NewBottomAppBar([]*BottomAppBarAction{{Icon: theme.SearchIcon()}}, nil)
	tree := NewTreeViewWithNodes([]TreeViewNode{{ID: "a", Text: "A"}})
	require.NoError(t, tree.AddNode("a", TreeViewNode{ID: "b", Text: "B"})) // gives the row its chevron
	picker := NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC), nil)

	for name, tt := range map[string]struct {
		obj   core.CanvasObject
		stops int // between the two entries
	}{
		"top app bar":      {top, 0},
		"late top app bar": {late, 0},
		"bottom app bar":   {bottom, 0},
		"tree":             {tree, 1},
		"calendar":         {picker, 2}, // the days, and the month and year
	} {
		t.Run(name, func(t *testing.T) {
			c, before, after := disableHarness(t, tt.obj)
			test.Frame(c)
			if tt.obj == core.CanvasObject(late) {
				late.SetNavigationIcon(theme.MenuIcon())
				late.SetActions(actions)
				test.Frame(c)
			}
			c.Focus(before)
			for range tt.stops {
				c.FocusNext()
				_, isIcon := c.Focused().(*IconButton)
				assert.False(t, isIcon)
			}
			c.FocusNext()
			assert.Same(t, after, c.Focused())
		})
	}
	row := newRowHoverButton(theme.HomeIcon(), nil, nil)
	assert.True(t, row.NotFocusable())
	assert.False(t, NewIconButton(nil, nil).NotFocusable())
}

// The button that pages to the last or the first item hides. The focus goes to
// the other one, not away.
func TestCarousel_ArrowsKeepTheFocus(t *testing.T) {
	test.NewTempApp(t)
	for _, n := range []int{2, 3} {
		items := make([]core.CanvasObject, n)
		for i := range items {
			items[i] = canvas.NewRectangle(nil)
		}
		car := NewCarousel(items...)
		c, before, _ := disableHarness(t, car)
		test.Frame(c)
		r := cache.Renderer(car).(*carouselRenderer)

		c.Focus(before)
		c.FocusNext()
		for i := 1; i < n; i++ {
			require.Same(t, r.nextBtn, c.Focused())
			pressSpace(c)
			test.Frame(c)
			require.Equal(t, i, car.CurrentItem())
		}
		for i := n - 2; i >= 0; i-- {
			require.Same(t, r.prevBtn, c.Focused())
			assert.True(t, r.prevBtn.Visible())
			pressSpace(c)
			test.Frame(c)
			require.Equal(t, i, car.CurrentItem())
		}
		assert.Same(t, r.nextBtn, c.Focused())

		// A tap moves no focus to the other button.
		car.SetCurrentItem(n - 2)
		test.Frame(c)
		test.TapCanvas(c, centreOf(r.nextBtn))
		assert.Equal(t, n-1, car.CurrentItem())
		assert.Nil(t, c.Focused())
	}
}
