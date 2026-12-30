package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// tabKeeper keeps Tab for itself, as a multi-line entry does, and Escape too
// while busy.
type tabKeeper struct {
	widget.Label
	busy bool
	keys []event.KeyEvent
}

func newTabKeeper() *tabKeeper {
	k := &tabKeeper{}
	k.ExtendBaseWidget(k)
	k.SetText("keeps Tab")
	return k
}

func (k *tabKeeper) AcceptsTab() bool    { return true }
func (k *tabKeeper) HandlesEscape() bool { return k.busy }
func (k *tabKeeper) FocusGained()        {}
func (k *tabKeeper) FocusLost()          {}
func (k *tabKeeper) TypedRune(rune)      {}
func (k *tabKeeper) TypedKey(e *event.KeyEvent) {
	k.keys = append(k.keys, *e)
	if e.Name == event.KeyEscape {
		k.busy = false
	}
}

func TestPressKey_TabMovesTheFocus(t *testing.T) {
	test.NewTempApp(t)
	first, second := widget.NewButton("1", nil), widget.NewButton("2", nil)
	c := test.NewTempWindow(t, container.NewVBox(first, second)).Canvas()

	c.Focus(first)
	test.PressKey(c, event.KeyTab, 0)
	assert.Same(t, second, c.Focused())
	test.PressKey(c, event.KeyTab, event.KeyModifierShift)
	assert.Same(t, first, c.Focused())
}

func TestPressKey_EscapeThenTabLeavesWhatKeepsTab(t *testing.T) {
	test.NewTempApp(t)
	keeper, next := newTabKeeper(), widget.NewButton("next", nil)
	c := test.NewTempWindow(t, container.NewVBox(keeper, next)).Canvas()
	c.Focus(keeper)

	test.PressKey(c, event.KeyTab, event.KeyModifierShift)
	assert.Same(t, keeper, c.Focused())
	assert.Equal(t, []event.KeyEvent{{Name: event.KeyTab, Modifier: event.KeyModifierShift}}, keeper.keys)

	keeper.busy = true
	test.PressKey(c, event.KeyEscape, 0) // used by the widget, so it frees no Tab
	test.PressKey(c, event.KeyTab, 0)
	assert.Same(t, keeper, c.Focused())

	test.PressKey(c, event.KeyEscape, 0)
	test.PressKey(c, event.KeyTab, 0)
	assert.Same(t, next, c.Focused())
}

func TestPressKey_EscapeClosesThePopUp(t *testing.T) {
	test.NewTempApp(t)
	c := test.NewTempWindow(t, widget.NewLabel("behind")).Canvas()
	keeper := newTabKeeper()
	widget.NewModalPopUp(keeper, c).Show()
	c.Focus(keeper)

	keeper.busy = true
	test.PressKey(c, event.KeyEscape, 0)
	require.NotNil(t, c.Overlays().Top(), "the focused widget used the key")
	test.PressKey(c, event.KeyEscape, 0)
	assert.Nil(t, c.Overlays().Top())
	assert.Len(t, keeper.keys, 1, "the Escape that closed the pop-up went no further")
}

func TestPressKey_GoesToTheCanvasWithNothingFocused(t *testing.T) {
	test.NewTempApp(t)
	c := test.NewTempWindow(t, widget.NewLabel("")).Canvas()
	test.PressKey(c, event.KeyF5, 0) // nobody listens

	var got *event.KeyEvent
	c.SetOnTypedKey(func(e *event.KeyEvent) { got = e })
	test.PressKey(c, event.KeyF5, event.KeyModifierAlt)
	assert.Equal(t, &event.KeyEvent{Name: event.KeyF5, Modifier: event.KeyModifierAlt}, got)
}

func TestPressKey_SpaceActivatesAButton(t *testing.T) {
	test.NewTempApp(t)
	taps := 0
	b := widget.NewButton("Save", func() { taps++ })
	c := test.NewTempWindow(t, b).Canvas()
	c.Focus(b)

	var activated []core.CanvasObject
	core.OnActivation = func(o core.CanvasObject, viaKeyboard bool) {
		assert.True(t, viaKeyboard)
		activated = append(activated, o)
	}
	t.Cleanup(func() { core.OnActivation = nil })
	test.PressKey(c, event.KeySpace, 0)
	assert.Equal(t, 1, taps)
	assert.Equal(t, []core.CanvasObject{b}, activated)

	test.PressKey(c, event.KeyA, 0)
	assert.Len(t, activated, 1, "another key activates nothing")
}
