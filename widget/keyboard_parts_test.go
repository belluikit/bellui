package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/model"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The colors of a ThemeSelector are one stop, at the chosen one. The arrow keys move
// between them and Space chooses (#2352).
func TestThemeSelector_ColorsByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	var got []string
	s := NewThemeSelector(nil)
	s.SetOnChanged(func(sel ThemeSelection) { got = append(got, sel.Primary) })
	c, before, after := disableHarness(t, s)
	swatches := cache.Renderer(s).(*themeSelectorRenderer).swatches
	s.SetSelection(ThemeSelection{Primary: swatches[2].name})
	got = nil
	test.Frame(c)

	c.Focus(before)
	c.FocusNext() // the variants
	c.FocusNext()
	require.Same(t, swatches[2], c.Focused(), "not the chosen color")
	assert.Same(t, swatches[3], navKey(c, event.KeyRight))
	assert.Empty(t, got, "moving the focus chose a color")
	layer := theme.StateLayerFocus(theme.Color(theme.ColorNameOnSurface))
	ring := func(i int) any { return cache.Renderer(swatches[i]).(*themeSwatchRenderer).ring.FillColor() }
	assert.Equal(t, layer, ring(3), "the focus is not drawn")
	assert.NotEqual(t, layer, ring(2))

	assert.Equal(t, core.AccessibleState(0), swatches[3].AccessibleState())
	assert.Same(t, swatches[3], navKey(c, event.KeySpace))
	assert.Equal(t, []string{swatches[3].name}, got)
	assert.Equal(t, core.StateChecked, swatches[3].AccessibleState())
	c.FocusNext()
	assert.Same(t, after, c.Focused(), "the colors are more than one stop")

	c.Focus(swatches[0]) // the test driver leaves the focus only on what is clicked
	test.TapCanvas(c, centreOf(swatches[0]))
	assert.Nil(t, c.Focused(), "a click left the focus")

	s.Disable()
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, after, c.Focused(), "disabled")
}

// Each header that sorts is a stop, and Space sorts. One that does not sort is none.
func TestTableSort_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	proxy := model.NewSortProxy[string](model.NewSliceModel("b", "a"))
	table := NewTable(nil, nil, nil)
	BindTableModel(table, proxy, 3, func() core.CanvasObject { return NewLabel("Template") }, func(string, int, core.CanvasObject) {})
	less := func(a, b string) bool { return a < b }
	sorter := BindTableSort(table, proxy, []SortableColumn[string]{{Title: "Name", Less: less}, {Title: "Note"}, {Title: "Size", Less: less}})
	table.SetShowHeaderColumn(true)
	w := test.NewTempWindow(t, table)
	w.Resize(geo.NewSize(600, 300))
	c := w.Canvas()
	test.Frame(c)

	titles := map[string]*tableSortHeader{}
	c.FocusNext()
	require.Same(t, table, c.Focused())
	for c.FocusNext(); c.Focused() != event.Focusable(table); c.FocusNext() {
		h, ok := c.Focused().(*tableSortHeader)
		require.True(t, ok, "Tab came to %T", c.Focused())
		require.NotContains(t, titles, h.label.Text())
		titles[h.label.Text()] = h
	}
	assert.Len(t, titles, 2)
	assert.Contains(t, titles, "Name")
	assert.Contains(t, titles, "Size")

	h := titles["Size"]
	c.Focus(h)
	test.Frame(c)
	assert.True(t, cache.Renderer(h).(*tableSortHeaderRenderer).focus.Visible(), "the focus is not drawn")
	assert.Same(t, h, navKey(c, event.KeySpace), "Space dropped the focus")
	assert.Equal(t, SortAscending, sorter.DirectionOf(2))
	navKey(c, event.KeySpace)
	assert.Equal(t, SortDescending, sorter.DirectionOf(2))
	n, ok := core.SnapshotAccessible(h)
	require.True(t, ok)
	assert.Equal(t, core.RoleButton, n.Role)
	assert.Equal(t, "Size ↓", n.Label)

	test.TapCanvas(c, centreOf(h))
	assert.Nil(t, c.Focused(), "a click left the focus")
	test.Frame(c)
	assert.False(t, cache.Renderer(h).(*tableSortHeaderRenderer).focus.Visible())
}

// The button that shows a password is a stop after its field, and Space shows the
// password and hides it. It stays shown while the focus is on the field or the button.
func TestPasswordRevealer_ByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	e := NewPasswordEntry()
	c, before, after := disableHarness(t, e)
	test.Frame(c)
	eye := e.actionItem.(*passwordRevealer)

	c.Focus(before)
	c.FocusNext()
	require.Same(t, e, c.Focused())
	c.FocusNext()
	require.Same(t, eye, c.Focused())
	test.Frame(c)
	assert.True(t, cache.Renderer(eye).(*passwordRevealerRenderer).focus.Visible(), "the focus is not drawn")
	assert.True(t, e.Password())
	assert.Same(t, eye, navKey(c, event.KeySpace), "Space dropped the focus")
	assert.False(t, e.Password(), "Space did not show the password")
	navKey(c, event.KeySpace)
	assert.True(t, e.Password(), "Space did not hide the password")

	navKey(c, event.KeySpace)
	c.FocusPrevious()
	require.Same(t, e, c.Focused())
	assert.False(t, e.Password(), "going to the field hid the password")
	c.FocusNext()
	require.Same(t, eye, c.Focused())
	assert.False(t, e.Password(), "going back to the button hid the password")
	c.FocusNext()
	require.Same(t, after, c.Focused())
	assert.True(t, e.Password(), "the password stayed when the focus left")

	navigateBack := func() { c.FocusPrevious(); navKey(c, event.KeySpace) }
	navigateBack()
	require.False(t, e.Password())
	widget.HideRevealed() // what the drivers call when the app goes to the background
	assert.True(t, e.Password())
	navigateBack()
	c.FocusPrevious()
	c.FocusPrevious()
	assert.True(t, e.Password(), "the password stayed when the focus left the field")

	e.Disable()
	c.Focus(before)
	c.FocusNext()
	assert.Same(t, after, c.Focused(), "disabled")
}
