package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

func actionNames(acts []core.AccessibleAction) []string {
	names := make([]string, 0, len(acts))
	for _, a := range acts {
		names = append(names, a.Name)
	}
	return names
}

func selected(e *Entry) string {
	start, end := e.AccessibleSelection()
	return string([]rune(e.Text)[start:end])
}

func TestEntry_SelectionActionsOnlyWhileSelecting(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("the quick brown fox")

	assert.NotContains(t, actionNames(e.AccessibleActions()), entryActionExtendChar, "no selection, nothing to adjust")

	e.SetAccessibleSelection(4, 9)
	assert.Subset(t, actionNames(e.AccessibleActions()), []string{
		entryActionExtendChar, entryActionShrinkChar, entryActionExtendWord, entryActionShrinkWord,
	})

	e.Password = true
	assert.Empty(t, actionNames(e.AccessibleActions()), "a password field offers none")
}

func TestEntry_SelectionActionsOnReadOnly(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("the quick brown fox")
	e.ReadOnly = true
	e.SetAccessibleSelection(4, 9)

	assert.Contains(t, actionNames(e.AccessibleActions()), entryActionExtendWord, "a read-only field still selects, to copy")
}

// A word selected by a hold: the anchor is at its start, the cursor at its
// end, so the actions work at the end.
func TestEntry_AdjustSelectionForward(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("the quick brown fox")
	e.SetAccessibleSelection(4, 9)
	require.Equal(t, "quick", selected(e))

	e.PerformAccessibleAction(entryActionExtendChar)
	assert.Equal(t, "quick ", selected(e))
	e.PerformAccessibleAction(entryActionExtendWord)
	assert.Equal(t, "quick brown", selected(e))
	e.PerformAccessibleAction(entryActionExtendWord)
	assert.Equal(t, "quick brown fox", selected(e))
	e.PerformAccessibleAction(entryActionExtendWord)
	assert.Equal(t, "quick brown fox", selected(e), "the end of the text stops it")

	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, "quick brown ", selected(e))
	e.PerformAccessibleAction(entryActionShrinkChar)
	assert.Equal(t, "quick brown", selected(e))
	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, "quick ", selected(e))
	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, "", selected(e), "shrinking stops at the anchor")
	assert.Equal(t, 4, e.CursorTextOffset(), "the caret is left at the anchor")
	assert.NotContains(t, actionNames(e.AccessibleActions()), entryActionShrinkChar)
}

// A selection made backwards has its cursor at the start: extend grows it
// to the left, and shrink never crosses the anchor.
func TestEntry_AdjustSelectionBackward(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("the quick brown fox")
	e.Select(0, 15, 0, 10) // anchor after "brown", cursor before it
	require.Equal(t, "brown", selected(e))

	e.PerformAccessibleAction(entryActionExtendWord)
	assert.Equal(t, "quick brown", selected(e))
	e.PerformAccessibleAction(entryActionExtendChar)
	assert.Equal(t, " quick brown", selected(e))
	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, " brown", selected(e), "the mirror of shrinking from the end, which leaves \"quick \"")
	e.PerformAccessibleAction(entryActionShrinkChar)
	assert.Equal(t, "brown", selected(e))
	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, "", selected(e), "shrinking stops at the anchor")
	assert.Equal(t, 15, e.CursorTextOffset())
}

// Across lines of a multi-line entry.
func TestEntry_AdjustSelectionAcrossLines(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	e.SetText("one two\nthree four")
	e.SetAccessibleSelection(4, 7)
	require.Equal(t, "two", selected(e))

	e.PerformAccessibleAction(entryActionExtendWord)
	assert.Equal(t, "two\nthree", selected(e))
	assert.Equal(t, 1, e.CursorRow)
}

// The selection actions do not disturb undo and redo.
func TestEntry_SelectionActionsKeepUndo(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("ab")
	e.ReplaceAccessibleSelection("c")
	e.SetAccessibleSelection(0, 1)

	names := actionNames(e.AccessibleActions())
	assert.Contains(t, names, core.ActionUndo)
	assert.Contains(t, names, entryActionExtendChar)
	e.PerformAccessibleAction(core.ActionUndo)
	assert.Equal(t, "ab", e.Text)
}

// Shrinking by a word that reaches past the anchor stops at the anchor and
// never turns the selection around.
func TestEntry_ShrinkStopsAtAnchorInsideAWord(t *testing.T) {
	test.NewTempApp(t)
	e := NewEntry()
	e.SetText("the quick brown fox")
	e.Select(0, 6, 0, 9) // anchor inside "quick"
	require.Equal(t, "ick", selected(e))

	e.PerformAccessibleAction(entryActionShrinkWord)
	assert.Equal(t, "", selected(e))
	assert.Equal(t, 6, e.CursorTextOffset())
}
