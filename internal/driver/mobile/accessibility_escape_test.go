//go:build accessibility && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

func escapeFlags(nodes []mobileA11yNode) (with, without []string) {
	for _, n := range nodes {
		name := n.label
		if name == "" {
			name = n.value
		}
		if n.flags&mobileA11yFlagEscapes != 0 {
			with = append(with, name)
		} else {
			without = append(without, name)
		}
	}
	return with, without
}

// The text menu is a PopUpMenu, whose overlay does not take Escape on mobile.
// VoiceOver's scrub on one of its items must still close it (#592): every
// element carries the flag while it is open, and the action closes it.
func TestMobileA11yEscape_ClosesAMenu(t *testing.T) {
	w := newA11yTestWindow(t)
	entry := widget.NewEntry()
	entry.SetText("hello")
	w.SetContent(entry)
	w.Resize(geo.NewSize(300, 200))

	nodes, _ := w.mobileA11yGather()
	with, _ := escapeFlags(nodes)
	require.Empty(t, with, "with nothing open, the scrub has nothing to close")

	menu := widget.NewPopUpMenu(bellui.NewMenu("",
		bellui.NewMenuItem("Copy", func() {}), bellui.NewMenuItem("Paste", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))

	nodes, _ = w.mobileA11yGather()
	with, without := escapeFlags(nodes)
	require.Contains(t, with, "Copy")
	assert.Empty(t, without, "every element takes the scrub while the menu is open")

	mobileA11yDispatchOnMain(nodes[0].handle, mobileA11yActionEscape)
	assert.False(t, menu.Visible(), "the scrub closes the menu")

	nodes, _ = w.mobileA11yGather()
	with, _ = escapeFlags(nodes)
	assert.Empty(t, with, "closed, there is nothing left to close")
}

// A dialog closes through the Escape key's own meaning, which runs its
// host's close hook.
func TestMobileA11yEscape_ClosesADialog(t *testing.T) {
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))

	closed := 0
	pop := widget.NewModalPopUp(widget.NewButton("OK", nil), w.Canvas())
	pop.SetOnDismissed(func() {
		closed++
		pop.Hide()
	})
	pop.Show()

	nodes, _ := w.mobileA11yGather()
	with, _ := escapeFlags(nodes)
	require.Contains(t, with, "OK")
	mobileA11yDispatchOnMain(nodes[0].handle, mobileA11yActionEscape)
	assert.Equal(t, 1, closed)
}

// A menu over a dialog: the scrub closes the menu and leaves the dialog.
func TestMobileA11yEscape_MenuOverDialogClosesTheMenu(t *testing.T) {
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewLabel("content"))
	w.Resize(geo.NewSize(300, 200))

	closed := 0
	pop := widget.NewModalPopUp(widget.NewButton("OK", nil), w.Canvas())
	pop.SetOnDismissed(func() { closed++ })
	pop.Show()
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))

	closeIt := mobileA11yEscapeCloser(w.Canvas())
	require.NotNil(t, closeIt)
	closeIt()
	assert.False(t, menu.Visible())
	assert.Zero(t, closed, "the dialog beneath stays")
}
