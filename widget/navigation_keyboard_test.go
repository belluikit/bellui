package widget

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func navKey(c core.Canvas, k event.KeyName) event.Focusable {
	c.Focused().TypedKey(&event.KeyEvent{Name: k})
	test.Frame(c)
	return c.Focused()
}

// Tab stops once at a navigation bar or rail, at the selected destination. The arrow
// keys move the focus and select nothing, and Space selects (#2352).
func TestNavigation_OneTabStop(t *testing.T) {
	test.NewTempApp(t)
	for _, rtl := range []bool{false, true} {
		for _, kind := range []string{"bar", "rail"} {
			t.Run(fmt.Sprint(kind, rtl), func(t *testing.T) {
				var nav core.Widget
				var picked []int
				report := func(i int) { picked = append(picked, i) }
				on, back := event.KeyDown, event.KeyUp
				var setTwo func()
				var indicator func(i int) *canvas.Rectangle
				var items func() []event.Focusable
				if kind == "bar" {
					list := []*NavigationBarItem{{Label: "A"}, {Label: "B"}, {Label: "C"}}
					b := NewNavigationBar(list, report)
					b.SetSelectedSilently(1)
					setTwo = func() { b.SetItems(list[:2]) }
					items = func() (out []event.Focusable) {
						for _, w := range cache.Renderer(b).(*navBarRenderer).items {
							out = append(out, w)
						}
						return out
					}
					indicator = func(i int) *canvas.Rectangle {
						return cache.Renderer(cache.Renderer(b).(*navBarRenderer).items[i]).(*navBarItemRenderer).indicator
					}
					nav, on, back = b, event.KeyRight, event.KeyLeft
					if rtl {
						on, back = back, on
					}
				} else {
					list := []*NavigationRailItem{{Label: "A"}, {Label: "B"}, {Label: "C"}}
					r := NewNavigationRail(list, report)
					r.SetSelectedSilently(1)
					setTwo = func() { r.SetItems(list[:2]) }
					items = func() (out []event.Focusable) {
						for _, w := range cache.Renderer(r).(*navRailRenderer).items {
							out = append(out, w)
						}
						return out
					}
					indicator = func(i int) *canvas.Rectangle {
						return cache.Renderer(cache.Renderer(r).(*navRailRenderer).items[i]).(*navRailItemRenderer).indicator
					}
					nav = r
				}
				c, before, after := disableHarness(t, nav)
				if rtl {
					c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
				}
				test.Frame(c)
				it := items()

				c.Focus(before)
				c.FocusNext()
				require.Same(t, it[1], c.Focused(), "Tab came to another one than the selected one")
				assert.Same(t, it[2], navKey(c, on))
				assert.Same(t, it[2], navKey(c, on), "the focus left the end")
				assert.Same(t, it[0], navKey(c, event.KeyHome))
				th, v := theme.Current(), bellui.CurrentApp().Settings().ThemeVariant()
				assert.Equal(t, blendColor(color.Transparent, theme.StateLayerFocus(th.Color(theme.ColorNameOnSurfaceVariant, v))), indicator(0).FillColor(), "the focus is not drawn")
				assert.Same(t, it[1], navKey(c, on))
				assert.Equal(t, blendColor(th.Color(theme.ColorNameSecondaryContainer, v), theme.StateLayerFocus(th.Color(theme.ColorNameOnSecondaryContainer, v))), indicator(1).FillColor())
				assert.Same(t, it[0], navKey(c, back))
				assert.Empty(t, picked, "moving the focus picked a destination")
				assert.Same(t, it[0], navKey(c, event.KeySpace), "Space dropped the focus")
				assert.Equal(t, []int{0}, picked)

				c.FocusNext()
				assert.Same(t, after, c.Focused())
				c.FocusPrevious()
				assert.Same(t, it[0], c.Focused())

				navKey(c, event.KeyEnd)
				setTwo()
				test.Frame(c)
				assert.Same(t, it[1], c.Focused(), "the focus went with the last destination")

				nav.(core.Disableable).Disable()
				test.Frame(c)
				assert.Nil(t, c.Focused())
				c.Focus(before)
				c.FocusNext()
				assert.Same(t, after, c.Focused(), "disabled")

				nav.(core.Disableable).Enable()
				test.Frame(c)
				c.Focus(before)
				test.TapCanvas(c, centreOf(it[1].(core.CanvasObject)))
				assert.Equal(t, []int{0, 1}, picked)
				assert.Nil(t, c.Focused(), "a click left the focus")
				// The test driver leaves the focus only on what is clicked.
				c.Focus(it[1])
				test.TapCanvas(c, centreOf(it[1].(core.CanvasObject)))
				assert.Nil(t, c.Focused(), "a click left the focus on the destination")
			})
		}
	}
}

// The open drawer is one stop after its header. The keys pass its dividers and scroll
// to the destination with the focus, and Space picks and closes.
func TestNavigationDrawer_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	var list []*NavigationDrawerItem
	for i := range 20 {
		list = append(list, &NavigationDrawerItem{Label: fmt.Sprint("Item ", i)}, &NavigationDrawerItem{IsDivider: true})
	}
	var picked []int
	d := NewNavigationDrawer(list, func(i int) { picked = append(picked, i) })
	header := NewButton("Account", func() {})
	d.SetHeader(header)
	d.SetSelectedSilently(2)
	w := test.NewTempWindow(t, NewEntry())
	w.Resize(geo.NewSize(600, 400))
	c := w.Canvas()
	d.ShowOn(c)
	test.Frame(c)

	c.FocusNext()
	assert.Same(t, header, c.Focused())
	c.FocusNext()
	require.Same(t, d.rows[1], c.Focused(), "Tab came to another row than the selected one")
	c.FocusNext()
	assert.Same(t, header, c.Focused(), "the drawer is more than one stop")
	c.FocusPrevious()
	assert.Same(t, d.rows[2], navKey(c, event.KeyDown))
	assert.Equal(t, 2, d.Selected())
	assert.Same(t, d.rows[19], navKey(c, event.KeyEnd))
	drv := bellui.CurrentApp().Driver()
	bottom := drv.AbsolutePositionForObject(d.rows[19]).Y + d.rows[19].Size().Height
	assert.LessOrEqual(t, bottom, c.Size().Height, "the destination with the focus is not in view")
	assert.NotEqual(t, color.Color(color.Transparent), d.rows[19].bg.FillColor(), "the focus is not drawn")

	// New items, and a Refresh, keep the focus.
	d.Refresh()
	test.Frame(c)
	assert.Same(t, d.rows[19], c.Focused())
	d.SetItems(list[:6])
	test.Frame(c)
	assert.Same(t, d.rows[2], c.Focused())
	assert.Equal(t, "Item 2", d.rows[2].label.Text())

	d.SetItems(append([]*NavigationDrawerItem{{IsDivider: true}}, list[:6]...))
	test.Frame(c)

	navKey(c, event.KeySpace)
	assert.Equal(t, []int{5}, picked)
	assert.False(t, d.IsOpen())

	d.ShowOn(c)
	test.Frame(c)
	c.FocusPrevious()
	assert.Same(t, d.rows[2], c.Focused(), "opened again")
}
