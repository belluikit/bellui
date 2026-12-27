package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/lang"
)

// Actions that adjust a selection from a screen reader (#592). VoiceOver
// cannot reach the selection handles, so while a selection is active the
// entry offers these in the actions rotor instead (TalkBack-style). Each
// moves the selection's active end, the one the cursor is on, and leaves
// the anchor where the selection started: extend moves it away from the
// anchor, shrink back towards it, never past it.
const (
	entryActionExtendChar = "extend-selection-character"
	entryActionShrinkChar = "shrink-selection-character"
	entryActionExtendWord = "extend-selection-word"
	entryActionShrinkWord = "shrink-selection-word"
)

// selectionAdjustActions returns the selection actions while the entry has
// a selection, nil otherwise. A password field offers none: its text
// cannot be copied, so there is nothing to select it for.
func (e *Entry) selectionAdjustActions() []core.AccessibleAction {
	if e.Password || e.Disabled() {
		return nil
	}
	if _, ok := e.SelectionRange(); !ok {
		return nil
	}
	return []core.AccessibleAction{
		{Name: entryActionExtendChar, Description: lang.L("Extend selection by character")},
		{Name: entryActionShrinkChar, Description: lang.L("Shrink selection by character")},
		{Name: entryActionExtendWord, Description: lang.L("Extend selection by word")},
		{Name: entryActionShrinkWord, Description: lang.L("Shrink selection by word")},
	}
}

// adjustSelection performs one of the selection actions, reporting whether
// name was one of them.
func (e *Entry) adjustSelection(name string) bool {
	var extend, byWord bool
	switch name {
	case entryActionExtendChar:
		extend = true
	case entryActionShrinkChar:
	case entryActionExtendWord:
		extend, byWord = true, true
	case entryActionShrinkWord:
		byWord = true
	default:
		return false
	}
	if _, ok := e.SelectionRange(); !ok {
		return true // the selection went away since the action was offered
	}

	provider := e.textProvider()
	text := []rune(provider.String())
	anchor := textPosFromRowCol(e.sel.selectRow, e.sel.selectColumn, provider)
	active := e.CursorTextOffset()

	dir := 1
	if active < anchor {
		dir = -1
	}
	if !extend {
		dir = -dir
	}
	next := active + dir
	if byWord {
		next = entryWordStep(text, active, dir)
	}
	next = clampInt(next, 0, len(text))
	if !extend && (next-anchor)*(active-anchor) <= 0 {
		next = anchor // shrinking stops at the anchor
	}

	if next == anchor {
		e.SetAccessibleSelection(anchor, anchor)
		return true
	}
	ar, ac := e.rowColFromTextPos(anchor)
	nr, nc := e.rowColFromTextPos(next)
	e.Select(ar, ac, nr, nc)
	return true
}

// entryWordStep returns the offset one word from off in direction dir: past
// any separators, then past the word after them, as Ctrl+Right and
// Ctrl+Left move.
func entryWordStep(text []rune, off, dir int) int {
	if dir > 0 {
		for off < len(text) && isWordSeparator(text[off]) {
			off++
		}
		for off < len(text) && !isWordSeparator(text[off]) {
			off++
		}
		return off
	}
	for off > 0 && isWordSeparator(text[off-1]) {
		off--
	}
	for off > 0 && !isWordSeparator(text[off-1]) {
		off--
	}
	return off
}
