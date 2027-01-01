package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// named is the name a screen reader gets for o.
func named(t *testing.T, o core.CanvasObject) string {
	t.Helper()
	n, ok := core.SnapshotAccessible(o)
	require.True(t, ok)
	return n.Label
}

// A field in a form is called by its row's text: an entry, and a switch, had no name
// at all, and a select was called by its value (#2286).
func TestForm_NamesItsFields(t *testing.T) {
	test.NewTempApp(t)
	hinted := widget.NewEntry()
	hinted.SetPlaceHolder("you@example.com")
	own := widget.NewEntry()
	own.SetAccessibilityLabel("Home phone")
	priority := widget.NewSelect([]string{"Low", "High"}, nil)
	priority.SetSelected("High")
	size := widget.NewSearchSelect([]string{"S"}, nil)
	size.SetSelected("S")

	rows := []struct {
		text, want string
		w          core.CanvasObject
	}{
		{"Name", "Name", widget.NewEntry()},
		{"Email", "Email", hinted},
		{"Password", "Password", widget.NewPasswordEntry()},
		{"Phone", "Home phone", own},
		{"Alerts", "Alerts", widget.NewSwitch(nil)},
		{"Volume", "Volume", widget.NewSlider(0, 1)},
		{"Priority", "Priority", priority},
		{"Size", "Size", size},
		// What says more than the row's text keeps its own.
		{"Terms", "I agree", widget.NewCheck("I agree", nil)},
		{"File", "Choose a file", widget.NewButton("Choose a file", nil)},
		{"Version", "2.0", widget.NewLabel("2.0")},
	}
	form := widget.NewForm()
	for _, r := range rows {
		form.Append(r.text, r.w)
	}
	w := test.NewTempWindow(t, form)
	test.Frame(w.Canvas())
	for _, r := range rows {
		assert.Equal(t, r.want, named(t, r.w), r.text)
	}
	n, _ := core.SnapshotAccessible(priority)
	assert.Equal(t, "High", n.Value)
	n, _ = core.SnapshotAccessible(size)
	assert.Equal(t, "S", n.Value)
}

// The name follows the row's text, and goes when the widget leaves the form.
func TestForm_NamesFollowTheRows(t *testing.T) {
	test.NewTempApp(t)
	first, second := widget.NewEntry(), widget.NewEntry()
	a, b := widget.NewFormItem("First", first), widget.NewFormItem("Second", second)
	form := widget.NewForm(a, b)
	w := test.NewTempWindow(t, form)
	test.Frame(w.Canvas())
	require.Equal(t, "First", named(t, first))

	a.Text = "Given name"
	form.Refresh()
	test.Frame(w.Canvas())
	assert.Equal(t, "Given name", named(t, first))

	form.SetItems([]*widget.FormItem{b})
	test.Frame(w.Canvas())
	assert.Empty(t, named(t, first), "it left the form")
	assert.Equal(t, "Second", named(t, second))
	first.SetAccessibilityLabel("Alone")
	assert.Equal(t, "Alone", named(t, first))
}
