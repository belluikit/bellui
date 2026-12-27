package widget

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
	"github.com/belluikit/bellui/v2/test"
)

// Arrow keys and Return choose in the open list (#1968).

func pressKeys(c core.Canvas, names ...event.KeyName) {
	for _, n := range names {
		c.Focused().TypedKey(&event.KeyEvent{Name: n})
	}
}

// litRows are the texts of the rows drawn as highlighted, of those on screen.
func litRows(s *SearchSelect) []string {
	var lit []string
	scroll := s.list.scroller
	for _, row := range scroll.Content.(*bellui.Container).Layout.(*listLayout).visible {
		back := cache.Renderer(row.item).(*listItemRenderer).item.background
		y := row.item.Position().Y - scroll.Offset.Y
		if back.Visible() && y >= 0 && y+row.item.Size().Height <= scroll.Size().Height+0.5 {
			lit = append(lit, row.item.child.(*Label).Text)
		}
	}
	return lit
}

func openSearchSelect(t *testing.T, s *SearchSelect) core.Canvas {
	t.Helper()
	w := test.NewTempWindow(t, &bellui.Container{Objects: []core.CanvasObject{s}})
	w.Resize(geo.NewSize(500, 700))
	s.Resize(geo.NewSize(300, 40))
	c := w.Canvas()
	c.Focus(s)
	pressKeys(c, event.KeySpace)
	require.Equal(t, event.Focusable(s.entry), c.Focused())
	return c
}

func TestSearchSelect_ArrowsAndReturnChoose(t *testing.T) {
	test.NewTempApp(t)
	for _, enter := range []event.KeyName{event.KeyReturn, event.KeyEnter} {
		var got []string
		s := NewSearchSelect([]string{"Apple", "Banana", "Cherry"}, func(v string) { got = append(got, v) })
		c := openSearchSelect(t, s)
		assert.Equal(t, []string{"Apple"}, litRows(s), "the highlight shows where the keys start")

		pressKeys(c, event.KeyUp)
		assert.Equal(t, []string{"Apple"}, litRows(s), "Up stops at the first row")
		pressKeys(c, event.KeyDown, event.KeyDown)
		assert.Equal(t, []string{"Cherry"}, litRows(s))
		pressKeys(c, event.KeyDown)
		assert.Equal(t, []string{"Cherry"}, litRows(s), "Down stops at the last row")
		pressKeys(c, event.KeyUp)
		assert.Equal(t, []string{"Banana"}, litRows(s))
		assert.Equal(t, event.Focusable(s.entry), c.Focused(), "the search box keeps the focus")
		assert.Empty(t, got)

		pressKeys(c, enter)
		assert.Equal(t, "Banana", s.Selected)
		assert.Equal(t, []string{"Banana"}, got)
		assert.Nil(t, c.Overlays().Top())
		assert.Equal(t, event.Focusable(s), c.Focused(), "the field has the focus back")

		pressKeys(c, event.KeySpace)
		assert.Equal(t, []string{"Banana"}, litRows(s), "opened again, it starts on the value")
		pressKeys(c, enter)
		assert.Equal(t, "Banana", s.Selected, "so Return alone keeps it")
	}
}

func TestSearchSelect_KeysFollowTheFilter(t *testing.T) {
	test.NewTempApp(t)
	s := NewSearchSelect([]string{"Apple", "Banana", "Cherry", "Cranberry"}, nil)
	s.Selected = "Cranberry"
	c := openSearchSelect(t, s)
	assert.Equal(t, []string{"Cranberry"}, litRows(s))

	c.Focused().TypedRune('r')
	assert.Equal(t, []string{"Cherry"}, litRows(s), "a search starts on its first match")
	pressKeys(c, event.KeyDown)
	assert.Equal(t, []string{"Cranberry"}, litRows(s))
	c.Focused().TypedRune('x')
	assert.Empty(t, litRows(s))
	pressKeys(c, event.KeyDown, event.KeyUp, event.KeyReturn)
	assert.NotNil(t, c.Overlays().Top(), "without a match there is nothing to choose")

	pressKeys(c, event.KeyBackspace)
	assert.Equal(t, "r", s.entry.Text, "the other keys still edit the search")
	assert.Equal(t, []string{"Cherry"}, litRows(s))
	pressKeys(c, event.KeyReturn)
	assert.Equal(t, "Cherry", s.Selected)
	assert.Nil(t, c.Overlays().Top())
}

func TestSearchSelect_KeysSkipTheDivider(t *testing.T) {
	test.NewTempApp(t)
	for _, inList := range []bool{false, true} {
		s := NewSearchSelect([]string{"Apple", "Banana"}, nil)
		s.Preferred = []string{"Cherry"}
		c := openSearchSelect(t, s)
		if inList {
			c.FocusNext()
			require.Equal(t, event.Focusable(s.list), c.Focused())
		}
		assert.Equal(t, []string{"Cherry"}, litRows(s))
		pressKeys(c, event.KeyDown)
		assert.Equal(t, []string{"Apple"}, litRows(s))
		pressKeys(c, event.KeyUp)
		assert.Equal(t, []string{"Cherry"}, litRows(s))
	}
}

// Tab into the list goes on from the highlight, and Space and Return choose.
func TestSearchSelect_KeysInTheList(t *testing.T) {
	test.NewTempApp(t)
	for _, choose := range []event.KeyName{event.KeySpace, event.KeyReturn} {
		s := NewSearchSelect([]string{"Apple", "Banana", "Cherry"}, nil)
		c := openSearchSelect(t, s)
		pressKeys(c, event.KeyDown)
		c.FocusNext()
		require.Equal(t, event.Focusable(s.list), c.Focused())
		assert.Equal(t, []string{"Banana"}, litRows(s))
		pressKeys(c, event.KeyDown, choose)
		assert.Equal(t, "Cherry", s.Selected, choose)
		assert.Nil(t, c.Overlays().Top())
		assert.Equal(t, event.Focusable(s), c.Focused())
	}
}

func TestSearchSelect_KeysScrollTheHighlightIntoView(t *testing.T) {
	test.NewTempApp(t)
	var options []string
	for i := range 60 {
		options = append(options, fmt.Sprint("option ", i))
	}
	s := NewSearchSelect(options, nil)
	s.Selected = "option 40"
	c := openSearchSelect(t, s)
	assert.Equal(t, []string{"option 40"}, litRows(s), "the value is in view at once")
	for i := 41; i < 60; i++ {
		pressKeys(c, event.KeyDown)
		assert.Equal(t, []string{options[i]}, litRows(s))
	}
	c.Focused().TypedRune('5')
	assert.Equal(t, []string{"option 5"}, litRows(s), "a shorter list scrolls back to its first match")
}

// The options can change while the list is open.
func TestSearchSelect_KeysAfterOptionsChange(t *testing.T) {
	test.NewTempApp(t)
	s := NewSearchSelect([]string{"Apple", "Banana", "Cherry"}, nil)
	c := openSearchSelect(t, s)
	pressKeys(c, event.KeyDown, event.KeyDown)
	s.SetOptions([]string{"Pear"})
	pressKeys(c, event.KeyReturn)
	assert.Empty(t, s.Selected)
	pressKeys(c, event.KeyDown)
	assert.Equal(t, []string{"Pear"}, litRows(s))
	pressKeys(c, event.KeyReturn)
	assert.Equal(t, "Pear", s.Selected)
}

// While a word is composed the arrows and Return belong to the input method,
// which picks and confirms a candidate with them.
func TestSearchSelect_KeysWhileComposing(t *testing.T) {
	test.NewTempApp(t)
	for _, keys := range [][]event.KeyName{{event.KeyDown}, {event.KeyReturn}, nil} {
		s := NewSearchSelect([]string{"Apple", "Banana"}, nil)
		c := openSearchSelect(t, s)
		s.entry.Compose(&event.PreeditEvent{Text: "a", CursorPos: 1})
		pressKeys(c, keys...)
		assert.Equal(t, []string{"Apple"}, litRows(s))
		assert.Empty(t, s.Selected)
		assert.NotNil(t, c.Overlays().Top())
		if keys == nil {
			s.entry.ComposeCommit("ba")
			assert.Equal(t, []string{"Banana"}, litRows(s))
			pressKeys(c, event.KeyReturn)
			assert.Equal(t, "Banana", s.Selected)
		}
	}
}
