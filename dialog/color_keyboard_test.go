package dialog

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// Each row of colors is one stop. The arrow keys move between the colors, and Space
// picks one (#2352).
func TestColorButtons_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	var picked []color.Color
	pick := func(c color.Color) { picked = append(picked, c) }
	basic, grey := newColorBasicPicker(pick), newColorGreyscalePicker(pick)
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), basic, grey))
	w.Resize(geo.NewSize(500, 300))
	c := w.Canvas()
	test.Frame(c)
	button := func(row core.CanvasObject, i int) *colorButton { // after the row's icon
		return kids.Of(row.(*bellui.Container))[i+1].(*colorButton)
	}
	key := func(k event.KeyName) event.Focusable {
		c.Focused().TypedKey(&event.KeyEvent{Name: k})
		test.Frame(c)
		return c.Focused()
	}

	c.FocusNext()
	require.Same(t, button(basic, 0), c.Focused())
	assert.Same(t, button(basic, 1), key(event.KeyRight))
	r := cache.Renderer(button(basic, 1)).(*colorButtonRenderer)
	assert.True(t, r.ring.Visible(), "the focus is not drawn")
	assert.Equal(t, theme.Color(theme.ColorNamePrimary), r.ring.StrokeColor())
	assert.Less(t, r.rectangle.Size().Width, r.ring.Size().Width-2*focusRingWidth, "no gap between the ring and the color")
	assert.Empty(t, picked)
	assert.Same(t, button(basic, 1), key(event.KeySpace))
	assert.Equal(t, stringsToColors("#ff9800"), picked)
	assert.Equal(t, "#ff9800", button(basic, 1).AccessibleLabel())

	c.FocusNext()
	require.Same(t, button(grey, 0), c.Focused(), "the first row is more than one stop")
	test.Frame(c)
	assert.False(t, r.ring.Visible())
	assert.Equal(t, r.ring.Size(), r.rectangle.Size())
	assert.Same(t, button(grey, 6), key(event.KeyEnd))
	c.FocusNext()
	assert.Same(t, button(basic, 1), c.Focused(), "Tab forgot which color had the focus")

	test.TapCanvas(c, bellui.AbsolutePositionForPoint(button(basic, 1), geo.NewPos(5, 5)))
	assert.Len(t, picked, 2)
	assert.Nil(t, c.Focused(), "a click left the focus")
}
