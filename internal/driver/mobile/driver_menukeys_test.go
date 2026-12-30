//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
	"github.com/belluikit/bellui/v2/widget"
)

// A pop-up menu is not focused on mobile, so no soft keyboard comes up for it.
// A hardware keyboard still moves through it, chooses from it and closes it,
// as on the desktop, where the menu has the focus (#1935).
func Test_driver_HardwareKeysReachAnOpenMenu(t *testing.T) {
	newMenu := func(c *canvas, picked *string) *widget.PopUpMenu {
		pick := func(s string) func() { return func() { *picked = s } }
		m := widget.NewPopUpMenu(bellui.NewMenu("",
			bellui.NewMenuItem("One", pick("One")),
			bellui.NewMenuItem("Two", pick("Two")),
			bellui.NewMenuItem("Three", pick("Three"))), c)
		m.ShowAtPosition(geo.NewPos(10, 10))
		require.Nil(t, c.Focused(), "the menu takes no focus on mobile")
		return m
	}
	setup := func(t *testing.T, content core.CanvasObject) (*canvas, *[]event.KeyName) {
		c := newCanvas(bellui.CurrentDevice()).(*canvas)
		c.SetContent(content)
		c.Resize(geo.NewSize(300, 300))
		var app []event.KeyName
		c.SetOnTypedKey(func(e *event.KeyEvent) { app = append(app, e.Name) })
		return c, &app
	}

	t.Run("arrows and Return choose", func(t *testing.T) {
		c, app := setup(t, widget.NewLabel("content"))
		var picked string
		m := newMenu(c, &picked)
		d.typeDownCanvas(c, 0, key.CodeDownArrow, 0)
		d.typeDownCanvas(c, 0, key.CodeDownArrow, 0)
		d.typeDownCanvas(c, 0, key.CodeUpArrow, 0)
		d.typeDownCanvas(c, '\r', key.CodeReturnEnter, 0)
		assert.Equal(t, "One", picked)
		assert.False(t, m.Visible())
		assert.Empty(t, *app, "the keys went to the menu, not past it")
	})
	t.Run("Escape closes it", func(t *testing.T) {
		c, app := setup(t, widget.NewLabel("content"))
		var picked string
		m := newMenu(c, &picked)
		d.typeDownCanvas(c, 0, key.CodeEscape, 0)
		assert.False(t, m.Visible())
		assert.Empty(t, picked)
		assert.Empty(t, *app)
	})
	t.Run("Back closes it", func(t *testing.T) {
		c, app := setup(t, widget.NewLabel("content"))
		var picked string
		m := newMenu(c, &picked)
		d.typeDownCanvas(c, 0, key.CodeBackButton, 0)
		assert.False(t, m.Visible())
		assert.Empty(t, *app, "Back closed the menu and went no further")
	})
	t.Run("a field under the menu keeps its focus and gets nothing", func(t *testing.T) {
		entry := widget.NewEntry()
		c, _ := setup(t, entry)
		c.Focus(entry)
		var picked string
		m := newMenu(c, &picked)
		d.typeDownCanvas(c, 'x', key.CodeX, 0)
		d.typeDownCanvas(c, 0, key.CodeDownArrow, 0)
		d.typeDownCanvas(c, '\r', key.CodeReturnEnter, 0)
		assert.Equal(t, "One", picked)
		assert.False(t, m.Visible())
		assert.Empty(t, entry.Text())
		assert.Equal(t, entry, c.Focused(), "the field has the focus back")
	})
	t.Run("a closed menu leaves the keys to the app", func(t *testing.T) {
		c, app := setup(t, widget.NewLabel("content"))
		var picked string
		newMenu(c, &picked).Hide()
		d.typeDownCanvas(c, 0, key.CodeDownArrow, 0)
		assert.Equal(t, []event.KeyName{event.KeyDown}, *app)
	})
}
