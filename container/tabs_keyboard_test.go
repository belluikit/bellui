package container

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// keyTabs is what AppTabs and DocTabs have in common here.
type keyTabs interface {
	baseTabs
	Items() []*TabItem
	SelectIndex(int)
	SelectedIndex() int
	SetTabLocation(TabLocation)
	RemoveIndex(int)
	DisableIndex(int)
	Disable()
}

// showTabs shows tabs between two entries.
func showTabs(t *testing.T, tabs keyTabs, size geo.Size) (c core.Canvas, before, after *widget.Entry) {
	t.Helper()
	before, after = widget.NewEntry(), widget.NewEntry()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewBorderLayout(before, after, nil, nil), before, tabs, after))
	w.Resize(size)
	test.Frame(w.Canvas())
	return w.Canvas(), before, after
}

func pages(n int) []*TabItem {
	items := make([]*TabItem, n)
	for i := range items {
		items[i] = NewTabItem(fmt.Sprintf("Page %d", i), widget.NewLabel("Content"))
	}
	return items
}

func typeKey(c core.Canvas, k event.KeyName) event.Focusable {
	c.Focused().TypedKey(&event.KeyEvent{Name: k})
	test.Frame(c)
	return c.Focused()
}

func eachTabs(t *testing.T, n int, f func(*testing.T, keyTabs)) {
	t.Run("AppTabs", func(t *testing.T) { f(t, NewAppTabs(pages(n)...)) })
	t.Run("DocTabs", func(t *testing.T) { f(t, NewDocTabs(pages(n)...)) })
}

// Tab stops once at the tabs, at the selected one. The arrow keys, Home and End move
// the focus and select nothing, and Space selects (#2352).
func TestTabs_OneTabStop(t *testing.T) {
	test.NewTempApp(t)
	for _, loc := range []TabLocation{TabLocationTop, TabLocationLeading} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprint(loc, rtl), func(t *testing.T) {
				eachTabs(t, 3, func(t *testing.T, tabs keyTabs) {
					tabs.SetTabLocation(loc)
					tabs.SelectIndex(1)
					c, before, after := showTabs(t, tabs, geo.NewSize(700, 500))
					if rtl {
						c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
						test.Frame(c)
					}
					on, back := event.KeyRight, event.KeyLeft
					switch { // on a phone held upright the bar is at the top for both
					case tabs.tabLocation() == TabLocationLeading:
						on, back = event.KeyDown, event.KeyUp
					case rtl:
						on, back = back, on
					}
					button := func(i int) *tabButton { return tabs.Items()[i].button }

					c.Focus(before)
					c.FocusNext()
					require.Same(t, button(1), c.Focused(), "Tab came to another tab than the selected one")
					assert.Same(t, button(2), typeKey(c, on))
					assert.Same(t, button(2), typeKey(c, on), "the focus left the end")
					assert.Same(t, button(0), typeKey(c, event.KeyHome))
					assert.Same(t, button(0), typeKey(c, back), "the focus left the start")
					assert.Same(t, button(2), typeKey(c, event.KeyEnd))
					assert.Same(t, button(1), typeKey(c, back))
					assert.Same(t, button(0), typeKey(c, back))
					assert.Equal(t, 1, tabs.SelectedIndex(), "moving the focus selected a tab")

					assert.Same(t, button(0), typeKey(c, event.KeySpace), "Space dropped the focus")
					assert.Equal(t, 0, tabs.SelectedIndex())

					typeKey(c, on)
					for c.Focused() != event.Focusable(after) {
						c.FocusNext()
						assert.NotContains(t, []event.Focusable{button(0), button(1), button(2), before}, c.Focused(), "a second stop at the tabs")
					}
					for range 4 { // the buttons after the tabs are stops of their own
						c.FocusPrevious()
						if _, ok := c.Focused().(*tabButton); ok {
							break
						}
					}
					assert.Same(t, button(0), c.Focused(), "Tab came back to another tab than the selected one")
				})
			})
		}
	}
}

// The focus passes a disabled tab, and the tabs are no stop while they are disabled.
func TestTabs_DisabledByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	eachTabs(t, 3, func(t *testing.T, tabs keyTabs) {
		tabs.DisableIndex(1)
		c, before, after := showTabs(t, tabs, geo.NewSize(700, 500))
		c.Focus(before)
		c.FocusNext()
		assert.Same(t, tabs.Items()[2].button, typeKey(c, event.KeyRight))
		tabs.Disable()
		test.Frame(c)
		assert.Nil(t, c.Focused(), "a disabled tab kept the focus")
		c.Focus(before)
		c.FocusNext()
		assert.Same(t, after, c.Focused())
	})
}

// A tab that goes while it has the focus gives it to the one in its place.
func TestTabs_FocusedTabRemoved(t *testing.T) {
	test.NewTempApp(t)
	eachTabs(t, 3, func(t *testing.T, tabs keyTabs) {
		c, before, _ := showTabs(t, tabs, geo.NewSize(700, 500))
		c.Focus(before)
		c.FocusNext()
		typeKey(c, event.KeyRight)
		for _, want := range []string{"Page 2", "Page 0"} {
			i := 0
			for tabs.Items()[i].button != c.Focused() {
				i++
			}
			tabs.RemoveIndex(i)
			test.Frame(c)
			b, ok := c.Focused().(*tabButton)
			require.True(t, ok, "the focus went to %T", c.Focused())
			assert.Equal(t, want, b.text)
		}
		tabs.RemoveIndex(0)
		test.Frame(c)
		assert.Nil(t, c.Focused())
	})
}

// Delete and Backspace close a tab of DocTabs as its X does, and nothing in AppTabs.
func TestTabs_CloseByKey(t *testing.T) {
	test.NewTempApp(t)
	for _, k := range []event.KeyName{event.KeyDelete, event.KeyBackspace} {
		tabs := NewDocTabs(pages(3)...)
		var closed []string
		tabs.SetOnClosed(func(ti *TabItem) { closed = append(closed, ti.Text) })
		c, before, _ := showTabs(t, tabs, geo.NewSize(700, 500))
		c.Focus(before)
		c.FocusNext()
		b := typeKey(c, event.KeyRight).(*tabButton)
		assert.True(t, cache.Renderer(b).(*tabButtonRenderer).close.Visible(), "a focused tab shows no close button")
		assert.Equal(t, "Page 2", typeKey(c, k).(*tabButton).text)
		assert.Equal(t, []string{"Page 1"}, closed)

		tabs.SetCloseIntercept(func(*TabItem) {})
		assert.Equal(t, "Page 2", typeKey(c, k).(*tabButton).text)
		assert.Len(t, tabs.Items(), 2, "the key went past the intercept")
	}

	app := NewAppTabs(pages(2)...)
	c, before, _ := showTabs(t, app, geo.NewSize(700, 500))
	c.Focus(before)
	c.FocusNext()
	typeKey(c, event.KeyDelete)
	assert.Len(t, app.Items(), 2)
}

// A screen reader can close a tab of DocTabs, and is offered that for no other.
func TestTabs_CloseAction(t *testing.T) {
	test.NewTempApp(t)
	eachTabs(t, 2, func(t *testing.T, tabs keyTabs) {
		showTabs(t, tabs, geo.NewSize(700, 500))
		b := tabs.Items()[1].button
		var names []string
		for _, a := range b.AccessibleActions() {
			names = append(names, a.Name)
		}
		b.PerformAccessibleAction(core.ActionDelete)
		if _, ok := tabs.(*DocTabs); ok {
			assert.Equal(t, []string{core.ActionSelect, core.ActionDelete}, names)
			assert.Len(t, tabs.Items(), 1)
		} else {
			assert.Equal(t, []string{core.ActionSelect}, names)
			assert.Len(t, tabs.Items(), 2)
		}
	})
}

// The keys bring a tab that is scrolled out of the bar into view.
func TestDocTabs_FocusScrolls(t *testing.T) {
	test.NewTempApp(t)
	for _, loc := range []TabLocation{TabLocationTop, TabLocationLeading} {
		for _, rtl := range []bool{false, true} {
			tabs := NewDocTabs(pages(20)...)
			tabs.SetTabLocation(loc)
			c, before, _ := showTabs(t, tabs, geo.NewSize(400, 400))
			if rtl {
				c.(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
				test.Frame(c)
			}
			scroll := cache.Renderer(tabs).(*docTabsRenderer).scroller
			inView := func(b *tabButton) bool {
				d := bellui.CurrentApp().Driver()
				p := d.AbsolutePositionForObject(b).Subtract(d.AbsolutePositionForObject(scroll))
				return p.X >= 0 && p.Y >= 0 && p.X+b.Size().Width <= scroll.Size().Width+1 && p.Y+b.Size().Height <= scroll.Size().Height+1
			}
			c.Focus(before)
			c.FocusNext()
			require.False(t, inView(tabs.Items()[19].button), "the last tab fits, so this tests nothing")
			for _, k := range []event.KeyName{event.KeyEnd, event.KeyHome} {
				b := typeKey(c, k).(*tabButton)
				assert.True(t, inView(b), "%v, right to left %v: %s is not in view after %s", loc, rtl, b.text, k)
			}
		}
	}
}

// The keys stay on the tabs in the bar. One that a smaller window puts in the overflow
// menu, and one whose bar is hidden, loses the focus.
func TestAppTabs_FocusAndOverflow(t *testing.T) {
	test.NewTempApp(t)
	tabs := NewAppTabs(pages(8)...)
	w := test.NewTempWindow(t, tabs)
	w.Resize(geo.NewSize(900, 300))
	c := w.Canvas()
	test.Frame(c)
	c.FocusNext()
	require.Same(t, tabs.Items()[7].button, typeKey(c, event.KeyEnd))

	w.Resize(geo.NewSize(300, 300))
	test.Frame(c)
	b, ok := c.Focused().(*tabButton)
	require.True(t, ok)
	assert.True(t, b.Visible())
	assert.NotSame(t, tabs.Items()[7].button, b)
	assert.Same(t, b, typeKey(c, event.KeyEnd), "not the last tab in the bar")

	tabs.SetHideTabBar(true)
	test.Frame(c)
	assert.Nil(t, c.Focused())
}

// A click on a tab takes the focus from elsewhere and gives it to none.
func TestTabs_ClickDropsTheFocus(t *testing.T) {
	test.NewTempApp(t)
	eachTabs(t, 2, func(t *testing.T, tabs keyTabs) {
		c, before, _ := showTabs(t, tabs, geo.NewSize(700, 500))
		b := tabs.Items()[1].button
		// The test driver itself takes the focus from anything but what is clicked. The
		// desktop driver leaves it, so the tab has to drop it.
		for _, f := range []event.Focusable{before, b} {
			c.Focus(f)
			test.TapCanvas(c, bellui.AbsolutePositionForPoint(b, geo.NewPos(10, 10)))
			assert.Equal(t, 1, tabs.SelectedIndex())
			assert.Nil(t, c.Focused())
		}
	})
}

// A tab with the focus is drawn with the focus layer, and not after it leaves.
func TestTabs_FocusLook(t *testing.T) {
	test.NewTempApp(t)
	eachTabs(t, 2, func(t *testing.T, tabs keyTabs) {
		c, before, _ := showTabs(t, tabs, geo.NewSize(700, 500))
		c.Focus(before)
		c.FocusNext()
		r := cache.Renderer(tabs.Items()[0].button).(*tabButtonRenderer)
		require.True(t, r.background.Visible())
		assert.Equal(t, theme.StateLayerFocus(r.label.Color()), r.background.FillColor())
		c.Focus(before)
		assert.False(t, r.background.Visible())
	})
}
