//go:build accessibility && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"
)

// withBackdrops turns the backdrop on, as on iOS, for the test.
func withBackdrops(t *testing.T, on bool) {
	was := mobileA11yBackdrops
	mobileA11yBackdrops = on
	t.Cleanup(func() { mobileA11yBackdrops = was })
}

func backdrops(nodes []mobileA11yNode) []mobileA11yNode {
	var out []mobileA11yNode
	for _, n := range nodes {
		if n.flags&mobileA11yFlagBackdrop != 0 {
			out = append(out, n)
		}
	}
	return out
}

// On iOS a menu gets a backdrop element, as a native menu does: VoiceOver
// reads it after the menu's items, a touch beside the menu finds it, and a
// double-tap on it closes the menu (#592).
func TestMobileA11yBackdrop_BehindAMenu(t *testing.T) {
	withBackdrops(t, true)
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))

	nodes, _ := w.mobileA11yGather()
	require.Empty(t, backdrops(nodes), "nothing open, nothing behind it")

	menu := widget.NewPopUpMenu(bellui.NewMenu("",
		bellui.NewMenuItem("Copy", func() {}), bellui.NewMenuItem("Paste", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))

	nodes, _ = w.mobileA11yGather()
	back := backdrops(nodes)
	require.Len(t, back, 1)
	last := nodes[len(nodes)-1]
	assert.Equal(t, back[0].handle, last.handle, "read after the menu's items")
	assert.Equal(t, "Dismiss", last.label)
	assert.Equal(t, mobileRoleButton, last.role)
	assert.NotZero(t, last.flags&mobileA11yFlagPressable, "a double-tap activates it")
	assert.Equal(t, 0, last.x)
	assert.Equal(t, 0, last.y)
	full, _ := w.mobileA11yGather()
	assert.Equal(t, last.handle, full[len(full)-1].handle, "one handle while the menu is up")

	mobileA11yDispatchOnMain(last.handle, mobileA11yActionActivate)
	assert.False(t, menu.Visible(), "activating it closes the menu")

	nodes, removed := w.mobileA11yGather()
	assert.Empty(t, backdrops(nodes))
	assert.Contains(t, removed, last.handle, "its element goes with the menu")
}

// The scrub on the backdrop closes the menu too.
func TestMobileA11yBackdrop_ScrubClosesTheMenu(t *testing.T) {
	withBackdrops(t, true)
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))

	nodes, _ := w.mobileA11yGather()
	back := backdrops(nodes)
	require.Len(t, back, 1)
	assert.NotZero(t, back[0].flags&mobileA11yFlagEscapes)
	mobileA11yDispatchOnMain(back[0].handle, mobileA11yActionEscape)
	assert.False(t, menu.Visible())
}

// A pop-up that a tap outside closes gets one; a modal one, such as a dialog,
// which a tap outside leaves open, does not.
func TestMobileA11yBackdrop_OnlyWhereATapOutsideCloses(t *testing.T) {
	withBackdrops(t, true)
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))

	pop := widget.NewPopUp(widget.NewButton("Inside", nil), w.Canvas())
	dismissed := 0
	pop.OnDismissed = func() { // as a tap outside it calls; Hide alone animates out
		dismissed++
		pop.Hide()
	}
	pop.Show()
	nodes, _ := w.mobileA11yGather()
	back := backdrops(nodes)
	require.Len(t, back, 1, "a plain pop-up closes on a tap outside")
	mobileA11yDispatchOnMain(back[0].handle, mobileA11yActionActivate)
	assert.Equal(t, 1, dismissed, "activating it dismisses the pop-up")

	dialog := widget.NewModalPopUp(widget.NewButton("OK", nil), w.Canvas())
	dialog.Show()
	nodes, _ = w.mobileA11yGather()
	assert.Empty(t, backdrops(nodes), "a tap outside a modal pop-up does nothing")
}

// Android has none: TalkBack's Back closes a menu.
func TestMobileA11yBackdrop_NoneWhenOff(t *testing.T) {
	withBackdrops(t, false)
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))

	nodes, _ := w.mobileA11yGather()
	assert.Empty(t, backdrops(nodes))
}
