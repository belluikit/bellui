package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// fieldButtons builds each field whose icon-only button a screen reader must
// be able to name (#1956), and returns its button.
func fieldButtons(t *testing.T) map[string]core.CanvasObject {
	t.Helper()
	date := NewDateEntry()
	dateTime := NewDateTimeEntry()
	sel := NewSelectEntry([]string{"a", "b"})
	search := NewSearchField(nil)
	pw := NewPasswordEntry()
	for _, w := range []core.Widget{date, dateTime, sel, search, pw} {
		test.TempWidgetRenderer(t, w)
	}
	return map[string]core.CanvasObject{
		"DateEntry":     date.actionItem,
		"DateTimeEntry": dateTime.actionItem,
		"SelectEntry":   sel.actionItem,
		"SearchField":   search.actionItem,
		"PasswordEntry": pw.actionItem,
	}
}

// Every icon-only button inside a field has a name.
func TestFieldButtons_HaveAName(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	want := map[string]string{
		"DateEntry":     "Choose date",
		"DateTimeEntry": "Choose date and time",
		"SelectEntry":   "Show options",
		"SearchField":   "Clear search",
		"PasswordEntry": "Show password",
	}
	for field, btn := range fieldButtons(t) {
		require.NotNil(t, btn, field)
		node, ok := core.SnapshotAccessible(btn)
		require.True(t, ok, "%s: its button is not accessible", field)
		assert.Equal(t, core.RoleButton, node.Role, field)
		assert.Equal(t, want[field], node.Label, "%s: the name of its button", field)
	}
}

// The names are translated: in German none of them is the English text.
func TestFieldButtons_NamesAreTranslated(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "de-DE")
	want := map[string]string{
		"DateEntry":     "Datum wählen",
		"DateTimeEntry": "Datum und Uhrzeit wählen",
		"SelectEntry":   "Optionen anzeigen",
		"SearchField":   "Suche löschen",
	}
	buttons := fieldButtons(t)
	for field, name := range want {
		node, ok := core.SnapshotAccessible(buttons[field])
		require.True(t, ok, field)
		assert.Equal(t, name, node.Label, "%s: the German name of its button", field)
	}
}
