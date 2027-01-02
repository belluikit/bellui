package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// Tab comes to selectable text, which then is marked, and the shortcuts select and copy
// it. A click gives it the focus for a selection and marks nothing (#2352).
func TestSelectableText_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	label := NewLabel("Selectable text")
	label.SetSelectable(true)
	rich := NewRichTextWithText("Selectable text")
	rich.SetSelectable(true)
	layer := func(o core.CanvasObject) *focusSelectable {
		if l, ok := o.(*Label); ok {
			return l.selection
		}
		return o.(*RichText).selection
	}
	for name, o := range map[string]core.CanvasObject{"label": label, "rich text": rich} {
		t.Run(name, func(t *testing.T) {
			c, before, after := disableHarness(t, o)
			test.Frame(c)
			sel := layer(o)
			mark := func() *canvas.Rectangle {
				test.Frame(c)
				for _, o := range cache.Renderer(sel).Objects() {
					if r := o.(*canvas.Rectangle); r.Size() == sel.Size() {
						return r
					}
				}
				return nil
			}

			c.Focus(before)
			c.FocusNext()
			require.Same(t, sel, c.Focused())
			require.NotNil(t, mark(), "the focus is not drawn")
			assert.Equal(t, theme.StateLayerFocus(theme.Color(theme.ColorNameOnSurface)), mark().FillColor())
			assert.True(t, driver.NoSoftKeyboard(c.Focused()), "a phone would show its keyboard")

			clip := bellui.CurrentApp().Clipboard()
			clip.SetContent("")
			sel.TypedShortcut(&bellui.ShortcutSelectAll{})
			require.NotNil(t, mark(), "selecting all took the mark away")
			assert.Greater(t, len(cache.Renderer(sel).Objects()), 1, "the selection is not drawn")
			sel.TypedShortcut(&bellui.ShortcutCopy{})
			assert.Equal(t, "Selectable text", clip.Content())

			c.FocusNext()
			assert.Same(t, after, c.Focused())
			assert.Nil(t, mark())
			sel.selecting = false

			sel.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: geo.NewPos(5, 5)}, Button: desktop.MouseButtonPrimary})
			assert.Same(t, sel, c.Focused())
			assert.Nil(t, mark(), "a click marked the text")
			c.FocusNext()
			c.FocusPrevious()
			assert.NotNil(t, mark(), "Tab after a click did not mark the text")
		})
	}

	label.SetSelectable(false)
	c, before, after := disableHarness(t, label)
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, after, c.Focused(), "text that can't be selected is a stop")
}

// Tab passes selectable text inside a disabled widget. A click still selects there.
func TestSelectableText_InDisabledWidget(t *testing.T) {
	test.NewTempApp(t)
	label := NewLabel("Selectable text")
	label.SetSelectable(true)
	form := NewForm(NewFormItem("Item", label))
	c, before, after := disableHarness(t, form)
	test.Frame(c)
	form.Disable()
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, after, c.Focused())
	label.selection.grabFocus()
	assert.Same(t, label.selection, c.Focused())
}

// An Interactive is a Tab stop while a tap is heard, by the handler or a listener, and
// Space taps it in the middle.
func TestInteractive_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	i := NewInteractive(NewLabel("Open"))
	c, before, after := disableHarness(t, i)
	next := func() event.Focusable {
		test.Frame(c)
		c.Focus(before)
		c.FocusNext()
		return c.Focused()
	}
	assert.Same(t, after, next(), "a stop although nothing hears a tap")
	assert.Equal(t, core.RoleNone, i.AccessibleRole())
	i.SetOnDragged(func(*event.DragEvent) {})
	assert.Same(t, after, next(), "a stop although nothing hears a tap")

	var taps []event.PointEvent
	remove := i.AddTappedListener(func(ev *event.PointEvent) { taps = append(taps, *ev) })
	require.Same(t, i, next(), "no stop with a listener")
	remove()
	assert.Same(t, after, next(), "a stop after the listener went")
	i.SetOnTapped(func(ev *event.PointEvent) { taps = append(taps, *ev) })
	require.Same(t, i, next(), "no stop with a handler")
	assert.Equal(t, core.RoleButton, i.AccessibleRole())
	assert.Equal(t, "Open", i.AccessibleLabel())

	objects := func() []core.CanvasObject {
		test.Frame(c)
		return cache.Renderer(i).Objects()
	}
	require.Len(t, objects(), 2, "the focus is not drawn")
	lines := objects()[1].(*bellui.Container).Objects()
	assert.Equal(t, i.Size(), lines[0].Size())
	assert.Equal(t, theme.Color(theme.ColorNamePrimary), lines[0].(*canvas.Rectangle).StrokeColor())
	assert.Equal(t, i.Size().SubtractWidthHeight(4, 4), lines[1].Size())

	assert.Same(t, i, navKey(c, event.KeySpace), "Space dropped the focus")
	navKey(c, event.KeyReturn)
	middle := geo.NewPos(i.Size().Width/2, i.Size().Height/2)
	assert.Equal(t, []event.PointEvent{{Position: middle, AbsolutePosition: bellui.AbsolutePositionForPoint(i, middle)}}, taps)

	test.TapCanvas(c, centreOf(i)) // the test driver leaves the focus only on what is clicked
	assert.Len(t, taps, 2)
	assert.Nil(t, c.Focused(), "a click left the focus")
	assert.Len(t, objects(), 1)
}
