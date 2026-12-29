package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// editMenuApp is the test app with a driver that has a platform edit menu, as
// the iOS and Android drivers do (#2034). It records what it was asked.
type editMenuApp struct {
	bellui.App
	driver editMenuDriver
}

func (a *editMenuApp) Driver() bellui.Driver { return &a.driver }

type editMenuDriver struct {
	bellui.Driver
	unavailable bool

	shows  int
	hides  int
	target geo.Rectangle
	items  []driver.EditMenuItem
}

func (d *editMenuDriver) ShowEditMenu(_ core.Canvas, target geo.Rectangle, items []driver.EditMenuItem) bool {
	if d.unavailable {
		return false
	}
	d.shows++
	d.target, d.items = target, items
	return true
}

func (d *editMenuDriver) HideEditMenu() { d.hides++ }

func (d *editMenuDriver) labels() []string {
	var l []string
	for _, it := range d.items {
		l = append(l, it.Label)
	}
	return l
}

func (d *editMenuDriver) pick(t *testing.T, label string) {
	t.Helper()
	for _, it := range d.items {
		if it.Label == label {
			it.Action()
			return
		}
	}
	t.Fatalf("no %q in the menu %v", label, d.labels())
}

func withEditMenuDriver(t *testing.T) *editMenuDriver {
	t.Helper()
	app := test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	a := &editMenuApp{App: app, driver: editMenuDriver{Driver: app.Driver()}}
	bellui.SetCurrentApp(a)
	t.Cleanup(func() { bellui.SetCurrentApp(app) })
	return &a.driver
}

// entryWithMenuOpen is a focused entry with "Hello" of "Hello World" selected
// and its edit menu opened by a touch.
func entryWithMenuOpen(t *testing.T) (*Entry, core.Canvas) {
	t.Helper()
	entry := NewEntry()
	entry.SetText("Hello World")
	w := test.NewWindow(entry)
	t.Cleanup(w.Close)
	w.Resize(geo.NewSize(300, 100))
	w.Canvas().Focus(entry)
	entry.SetAccessibleSelection(0, 5)
	entry.touchPointer = true
	entry.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10)})
	return entry, w.Canvas()
}

// TestEntry_EditMenuIsThePlatformsOwn: on a phone or tablet the field's edit
// menu is the platform's. bellui shows no menu of its own, so the field keeps
// the focus, and with it the keyboard (#2034).
func TestEntry_EditMenuIsThePlatformsOwn(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, c := entryWithMenuOpen(t)

	assert.Equal(t, 1, d.shows)
	assert.Equal(t, []string{"Cut", "Copy", "Paste", "Select all"}, d.labels())
	assert.Nil(t, entry.popUp, "no bellui menu")
	assert.Empty(t, c.Overlays().List(), "nothing over the field")
	assert.Same(t, entry, c.Focused(), "the field keeps the focus")
}

// TestEntry_EditMenuKeepsClearOfTheSelection: the platform places its menu
// beside the rectangle it is given, so that rectangle is the selection, inside
// the field.
func TestEntry_EditMenuKeepsClearOfTheSelection(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, _ := entryWithMenuOpen(t)

	pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(entry)
	start := entry.caretRect(0, 0, true)
	end := entry.caretRect(0, 5, true)
	assert.InDelta(t, pos.X+start.Pos.X, d.target.Pos.X, 0.5, "starts where Hello does")
	assert.InDelta(t, pos.X+end.Pos.X+end.Size.Width, d.target.Pos.X+d.target.Size.Width, 0.5, "ends where Hello does")
	assert.InDelta(t, pos.Y+start.Pos.Y, d.target.Pos.Y, 0.5, "the row's top")
	assert.InDelta(t, start.Size.Height, d.target.Size.Height, 0.5, "one row high")
}

// TestEntry_TypingClosesThePlatformEditMenu: typing goes on with the menu
// up, replaces the selection, and closes the menu, as in a native field.
func TestEntry_TypingClosesThePlatformEditMenu(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, _ := entryWithMenuOpen(t)

	entry.TypedRune('J')
	assert.Equal(t, "J World", entry.Text)
	assert.Equal(t, 1, d.hides)

	entry.TypedRune('o')
	assert.Equal(t, 1, d.hides, "closed once: the entry showed none since")
}

// TestEntry_KeysAndFocusLossCloseThePlatformEditMenu: a key such as an arrow
// closes it, and so does the field losing the focus.
func TestEntry_KeysAndFocusLossCloseThePlatformEditMenu(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, c := entryWithMenuOpen(t)
	entry.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Equal(t, 1, d.hides, "a key")

	entry.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10)})
	c.Unfocus()
	assert.Equal(t, 2, d.hides, "the focus lost")
}

// TestEntry_PlatformEditMenuSelectAllShowsItAgain: Select all shows the menu
// again over the whole text, so Cut and Copy are a tap away (#1128).
func TestEntry_PlatformEditMenuSelectAllShowsItAgain(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, _ := entryWithMenuOpen(t)
	before := d.target

	d.pick(t, "Select all")
	assert.Equal(t, "Hello World", entry.SelectedText())
	assert.Equal(t, 2, d.shows, "shown again")
	assert.Greater(t, d.target.Size.Width, before.Size.Width, "over the whole text")
	assert.Nil(t, entry.popUp)
}

// TestEntry_PlatformEditMenuCut: an item acts on the field.
func TestEntry_PlatformEditMenuCut(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, _ := entryWithMenuOpen(t)

	d.pick(t, "Cut")
	assert.Equal(t, " World", entry.Text)
	assert.Equal(t, "Hello", bellui.CurrentApp().Clipboard().Content())
}

// TestEntry_PlatformEditMenuLeavesSeparatorsOut: Undo and Redo come first,
// and the platform menu has no separators.
func TestEntry_PlatformEditMenuLeavesSeparatorsOut(t *testing.T) {
	d := withEditMenuDriver(t)
	entry, _ := entryWithMenuOpen(t)
	entry.TypedRune('J')

	entry.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10)})
	assert.Equal(t, []string{"Undo", "Cut", "Copy", "Paste", "Select all"}, d.labels())
}

// TestEntry_EditMenuWithoutThePlatformsIsBellui: where the platform has no
// edit menu (iOS before 16), the field shows bellui's, as before.
func TestEntry_EditMenuWithoutThePlatformsIsBellui(t *testing.T) {
	d := withEditMenuDriver(t)
	d.unavailable = true
	entry, c := entryWithMenuOpen(t)

	require.NotNil(t, entry.popUp)
	assert.Len(t, c.Overlays().List(), 1, "bellui's menu over the field")
	entry.TypedRune('J')
	assert.Zero(t, d.hides, "no platform menu to close")
}

// TestRichEntry_EditMenuIsThePlatformsOwn: the rich editor's menu is the
// platform's too, and typing closes it.
func TestRichEntry_EditMenuIsThePlatformsOwn(t *testing.T) {
	d := withEditMenuDriver(t)
	e := NewRichEntry()
	e.SetSegments([]RichTextSegment{&TextSegment{Style: RichTextStyleInline, Text: "Hello World"}})
	w := test.NewWindow(e)
	defer w.Close()
	w.Resize(geo.NewSize(300, 100))
	w.Canvas().Focus(e)
	e.touchPointer = true
	e.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10)})

	assert.Equal(t, 1, d.shows)
	assert.Equal(t, []string{"Cut", "Copy", "Paste", "Select all"}, d.labels())
	assert.Empty(t, w.Canvas().Overlays().List())
	assert.Same(t, e, w.Canvas().Focused())

	e.TypedRune('J')
	assert.Equal(t, 1, d.hides)
}

// TestSelectableLabel_EditMenuIsThePlatformsOwn: selectable text offers Copy
// and Select all in the platform's menu.
func TestSelectableLabel_EditMenuIsThePlatformsOwn(t *testing.T) {
	d := withEditMenuDriver(t)
	l := NewLabel("Hello World")
	l.selectable = true
	w := test.NewWindow(l)
	defer w.Close()
	w.Resize(geo.NewSize(300, 100))

	l.selection.TappedSecondary(&event.PointEvent{Position: geo.NewPos(10, 10), AbsolutePosition: geo.NewPos(10, 10)})
	assert.Equal(t, 1, d.shows)
	assert.Equal(t, []string{"Copy", "Select all"}, d.labels())
	assert.Empty(t, w.Canvas().Overlays().List())
}
