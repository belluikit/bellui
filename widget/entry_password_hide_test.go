package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
)

func eye(e *Entry) *passwordRevealer { return e.ActionItem.(*passwordRevealer) }

// shownPassword is a window with a password field whose button was pressed, and
// another password field.
func shownPassword(t *testing.T) (w bellui.Window, shown, other *Entry) {
	t.Helper()
	test.NewTempApp(t)
	shown, other = NewPasswordEntry(), NewPasswordEntry()
	shown.SetText("secret")
	w = test.NewTempWindow(t, &bellui.Container{Objects: []core.CanvasObject{shown, other}})
	test.Tap(eye(shown))
	assert.False(t, shown.Password, "the button shows the password")
	assert.Equal(t, event.Focusable(shown), w.Canvas().Focused())
	return w, shown, other
}

func TestPasswordEntry_HidesWhenLeft(t *testing.T) {
	for name, leave := range map[string]func(w bellui.Window, shown, other *Entry){
		"another field":   func(w bellui.Window, _, other *Entry) { w.Canvas().Focus(other) },
		"a tap elsewhere": func(w bellui.Window, _, _ *Entry) { w.Canvas().Unfocus() },
		"another window":  func(_ bellui.Window, shown, _ *Entry) { shown.FocusLost() }, // what Canvas.FocusLost sends
		"the background":  func(bellui.Window, *Entry, *Entry) { internalwidget.HideRevealed() },
		"other content":   func(w bellui.Window, _, _ *Entry) { w.SetContent(NewLabel("next")) },
		"hidden":          func(_ bellui.Window, shown, _ *Entry) { shown.Hide() },
	} {
		t.Run(name, func(t *testing.T) {
			w, shown, other := shownPassword(t)
			leave(w, shown, other)
			assert.True(t, shown.Password)
			assert.Equal(t, "••••••", shown.AccessibleText())
			assert.Equal(t, "Show password", eye(shown).AccessibleLabel())
			assert.Equal(t, "secret", shown.Text)
		})
	}
}

// Going back to the field shows nothing until the button is pressed again.
func TestPasswordEntry_StaysHiddenOnReturn(t *testing.T) {
	w, shown, other := shownPassword(t)
	w.Canvas().Focus(other)
	w.Canvas().Focus(shown)
	assert.True(t, shown.Password)
	test.Tap(eye(shown))
	assert.False(t, shown.Password)
}

func TestPasswordEntry_ButtonStillHides(t *testing.T) {
	_, shown, _ := shownPassword(t)
	test.Tap(eye(shown))
	assert.True(t, shown.Password)
	test.Tap(eye(shown))
	assert.False(t, shown.Password)
}

// The other field's button shows its password before the focus moves there, so
// the first field hides its own last.
func TestPasswordEntry_OneShownAtATime(t *testing.T) {
	_, shown, other := shownPassword(t)
	test.Tap(eye(other))
	assert.True(t, shown.Password)
	assert.False(t, other.Password)
	internalwidget.HideRevealed()
	assert.True(t, other.Password, "the background hides the second one too")
}

// The menu to paste from covers the field, which keeps the focus underneath.
func TestPasswordEntry_StaysShownUnderItsMenu(t *testing.T) {
	w, shown, _ := shownPassword(t)
	bellui.CurrentApp().Clipboard().SetContent("new")
	test.TapSecondaryAt(shown, geo.NewPos(10, 10))
	menu, ok := w.Canvas().Overlays().Top().(*internalwidget.OverlayContainer)
	assert.True(t, ok, "the menu is open")
	assert.False(t, shown.Password, "under its menu")

	for _, o := range test.LaidOutObjects(menu) {
		if item, ok := o.(*menuItem); ok && item.Item.Label == "Paste" {
			test.Tap(item)
		}
	}
	assert.Nil(t, w.Canvas().Overlays().Top())
	assert.Contains(t, shown.Text, "new")
	assert.False(t, shown.Password, "after pasting")
}

// An app that shows the text itself decides when to hide it.
func TestPasswordEntry_ShownByTheAppStays(t *testing.T) {
	test.NewTempApp(t)
	e := NewPasswordEntry()
	w := test.NewTempWindow(t, e)
	e.Password = false
	e.Refresh()
	w.Canvas().Focus(e)
	w.Canvas().Unfocus()
	assert.False(t, e.Password)
}

// A closed dialog or popup takes its field with it. Opened again, it must not
// show the password.
func TestPasswordEntry_HidesWithItsPopUp(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel(""))
	e := NewPasswordEntry()
	p := NewPopUp(e, w.Canvas())
	p.Show()
	test.Tap(eye(e))
	assert.False(t, e.Password)
	p.Hide()
	assert.True(t, e.Password)
}
