//go:build accessibility && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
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

func returnFocus(nodes []mobileA11yNode) []string {
	var out []string
	for _, n := range nodes {
		if n.flags&mobileA11yFlagReturnFocus != 0 {
			out = append(out, n.label)
		}
	}
	return out
}

func nodeLabelled(t *testing.T, nodes []mobileA11yNode, label string) mobileA11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.label == label {
			return n
		}
	}
	t.Fatalf("no element %q in %v", label, nodes)
	return mobileA11yNode{}
}

// When a menu closes, VoiceOver goes back to the element its cursor was on
// when the menu opened, as from a native menu, not to the first element on
// screen (#592). Only for the frame the menu closed in.
func TestMobileA11yReturnFocus_ToTheElementThatOpenedTheMenu(t *testing.T) {
	t.Cleanup(func() { a11yFocusedHandle.Store(0) })
	w := newA11yTestWindow(t)
	w.SetContent(container.NewVBox(widget.NewButton("First", nil), widget.NewButton("Opener", nil)))
	w.Resize(geo.NewSize(300, 200))

	nodes, _ := w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Opener").handle)
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))
	nodes, _ = w.mobileA11yGather()
	assert.Empty(t, returnFocus(nodes), "the menu is open")
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Copy").handle)

	menu.Hide()
	nodes, _ = w.mobileA11yGather()
	assert.Equal(t, []string{"Opener"}, returnFocus(nodes), "the frame the menu closed in")
	nodes, _ = w.mobileA11yGather()
	assert.Empty(t, returnFocus(nodes), "and only that frame")
}

// A hold on a field being edited opens its menu while VoiceOver is on the
// text input view, none of the bridge's elements: the field holds the canvas
// focus, and it is what the cursor goes back to.
func TestMobileA11yReturnFocus_ToTheFocusedField(t *testing.T) {
	t.Cleanup(func() { a11yFocusedHandle.Store(0) })
	w := newA11yTestWindow(t)
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Field")
	w.SetContent(container.NewVBox(widget.NewButton("First", nil), entry))
	w.Resize(geo.NewSize(300, 200))
	w.Canvas().Focus(entry)

	w.mobileA11yGather()
	a11yFocusedHandle.Store(0)
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))
	w.Canvas().Unfocus()
	w.mobileA11yGather()

	menu.Hide()
	nodes, _ := w.mobileA11yGather()
	require.Len(t, returnFocus(nodes), 1)
	for _, n := range nodes {
		if n.flags&mobileA11yFlagReturnFocus != 0 {
			assert.Equal(t, mobileRoleTextField, n.role, "the field")
		}
	}
}

// A menu over a dialog sends the cursor back into the dialog, to its own
// opener; closing the dialog then goes back to the dialog's.
func TestMobileA11yReturnFocus_MenuOverADialog(t *testing.T) {
	t.Cleanup(func() { a11yFocusedHandle.Store(0) })
	w := newA11yTestWindow(t)
	w.SetContent(container.NewVBox(widget.NewButton("First", nil), widget.NewButton("Open dialog", nil)))
	w.Resize(geo.NewSize(300, 200))

	nodes, _ := w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Open dialog").handle)
	dialog := widget.NewModalPopUp(container.NewVBox(widget.NewButton("OK", nil), widget.NewButton("Options", nil)), w.Canvas())
	dialog.Show()
	nodes, _ = w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Options").handle)

	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))
	nodes, _ = w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Copy").handle)
	menu.Hide()
	nodes, _ = w.mobileA11yGather()
	assert.Equal(t, []string{"Options"}, returnFocus(nodes))

	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "OK").handle)
	dialog.Hide()
	nodes, _ = w.mobileA11yGather()
	assert.Empty(t, returnFocus(nodes), "still on screen while it animates out")
	w.Canvas().Overlays().Remove(dialog) // as the end of the animation does
	nodes, _ = w.mobileA11yGather()
	assert.Equal(t, []string{"Open dialog"}, returnFocus(nodes))
}

// A menu and the dialog under it closing in one frame send the cursor to
// what opened the dialog: what opened the menu left with the dialog.
func TestMobileA11yReturnFocus_TwoClosingAtOnce(t *testing.T) {
	t.Cleanup(func() { a11yFocusedHandle.Store(0) })
	w := newA11yTestWindow(t)
	w.SetContent(container.NewVBox(widget.NewButton("First", nil), widget.NewButton("Open dialog", nil)))
	w.Resize(geo.NewSize(300, 200))

	nodes, _ := w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "Open dialog").handle)
	dialog := widget.NewModalPopUp(widget.NewButton("OK", nil), w.Canvas())
	dialog.Show()
	nodes, _ = w.mobileA11yGather()
	a11yFocusedHandle.Store(nodeLabelled(t, nodes, "OK").handle)
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))
	w.mobileA11yGather()

	menu.Hide()
	w.Canvas().Overlays().Remove(dialog)
	nodes, _ = w.mobileA11yGather()
	assert.Equal(t, []string{"Open dialog"}, returnFocus(nodes))
}

// An overlay is recorded once, however many frames it stays up.
func TestMobileA11yReturnFocus_RecordsEachOverlayOnce(t *testing.T) {
	w := newA11yTestWindow(t)
	w.SetContent(widget.NewButton("Opener", nil))
	w.Resize(geo.NewSize(300, 200))
	menu := widget.NewPopUpMenu(bellui.NewMenu("", bellui.NewMenuItem("Copy", func() {})), w.Canvas())
	menu.ShowAtPosition(geo.NewPos(10, 10))
	for range 3 {
		w.mobileA11yGather()
	}
	a11yMu.Lock()
	defer a11yMu.Unlock()
	assert.Len(t, a11yWindows[w].openers, 1)
}
