package editor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/model"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// matchPos records the location and length of a single find match. It is fully
// comparable, so it doubles as its own identity key for the [model.SelectionModel]
// that keeps the active match stable across a re-search.
type matchPos struct {
	row, col, length int
}

// findBar provides search functionality for the editor.
type findBar struct {
	bar        *bellui.Container
	entry      *findEntry
	caseSwitch *widget.Switch
	matchLabel *widget.Label

	prevBtn, nextBtn, closeBtn *widget.Button

	// matches holds the current match set as a data/model source (pre-rebrand tracker #539);
	// selection tracks the active match by identity (matchPos value) rather than
	// by row index, so re-running the search — a re-typed query, a case toggle,
	// or FindNext with a stale set — keeps the highlight on the same match
	// instead of snapping back to the first (pre-rebrand tracker #165).
	matches   *model.SliceModel[matchPos]
	selection *model.SelectionModel[matchPos, matchPos]

	// getText returns the current editor text.
	getText func() string
	// onSelect highlights a match in the editor: (row, col, endRow, endCol).
	onSelect func(startRow, startCol, endRow, endCol int)
	// onHide is called when the find bar requests to close.
	onHide func()
	// onMatches reports all match ranges plus the active match index whenever
	// the match set or active match changes. active is -1 when there are no
	// matches. The editor feeds these into a SearchMatchSpanDecorator.
	onMatches func(matches []TextRange, active int)
}

func newFindBar(getText func() string, onSelect func(int, int, int, int), onHide func(), onMatches func([]TextRange, int)) *findBar {
	f := &findBar{
		getText:   getText,
		onSelect:  onSelect,
		onHide:    onHide,
		onMatches: onMatches,
	}
	f.matches = model.NewSliceModel[matchPos]()
	f.selection = model.NewSelectionModel[matchPos, matchPos](f.matches, func(m matchPos) matchPos { return m })

	f.entry = newFindEntry()
	f.entry.SetOnChanged(func(_ string) { f.updateMatches() })
	f.entry.SetOnSubmitted(func(_ string) { f.FindNext() })
	f.entry.onEscape = func() { f.hide() }

	f.caseSwitch = widget.NewSwitch(func(_ bool) { f.updateMatches() })
	f.matchLabel = widget.NewLabel("")
	f.matchLabel.SetTextStyle(bellui.TextStyle{Monospace: true})

	prevBtn := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() { f.FindPrev() })
	prevBtn.SetStyle(widget.ButtonStyleFilledTonal)
	nextBtn := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() { f.FindNext() })
	nextBtn.SetStyle(widget.ButtonStyleFilledTonal)
	closeBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), func() { f.hide() })
	closeBtn.SetStyle(widget.ButtonStyleOutlined)

	caseLabel := widget.NewLabel("Aa")
	caseLabel.SetTextStyle(bellui.TextStyle{Monospace: true})

	left := container.NewHBox(widget.NewIcon(theme.SearchIcon()))
	right := container.NewHBox(
		container.NewHBox(f.caseSwitch, caseLabel),
		prevBtn, nextBtn,
		f.matchLabel,
		closeBtn,
	)
	f.bar = container.NewBorder(nil, nil, left, right, f.entry)
	f.prevBtn, f.nextBtn, f.closeBtn = prevBtn, nextBtn, closeBtn

	return f
}

// parts lists the find bar's interactive widgets, each a core.Disableable.
func (f *findBar) parts() []core.Disableable {
	return []core.Disableable{f.entry, f.caseSwitch, f.prevBtn, f.nextBtn, f.closeBtn}
}

// setDisabled disables or enables the find bar's widgets with its editor, so
// Tab skips them and they take no input (#1216).
func (f *findBar) setDisabled(disabled bool) {
	for _, p := range f.parts() {
		if disabled {
			p.Disable()
		} else {
			p.Enable()
		}
	}
}

func (f *findBar) hide() {
	if f.onHide != nil {
		f.onHide()
	}
}

// Content returns the find bar's container.
func (f *findBar) Content() *bellui.Container {
	return f.bar
}

// Focus sets focus to the find bar's search entry.
// If selectedText is non-empty and single-line, it pre-fills the search field.
func (f *findBar) Focus(c core.Canvas, selectedText string) {
	if selectedText != "" && !strings.Contains(selectedText, "\n") {
		f.entry.SetText(selectedText)
	}
	if c != nil {
		c.Focus(f.entry)
	}
	f.entry.TypedShortcut(&bellui.ShortcutSelectAll{})
	f.updateMatches()
}

// ClearLabel clears the match count label.
func (f *findBar) ClearLabel() {
	f.matchLabel.SetText("")
}

// currentIndex returns the display index of the active match, or -1 when no
// match is selected in the current set (empty set, or the previously active
// match filtered out by a re-search).
func (f *findBar) currentIndex() int {
	idx := f.selection.SelectedIndices()
	if len(idx) == 0 {
		return -1
	}
	return idx[0]
}

// updateMatches scans the editor text for all occurrences of the search term.
func (f *findBar) updateMatches() {
	query := f.entry.Text()
	if query == "" {
		f.matches.Set(nil)
		f.selection.Clear()
		f.matchLabel.SetText("")
		f.reportMatches()
		return
	}

	matches := findMatches(f.getText(), query, f.caseSwitch.On())

	// Swap in the new set. The selection is keyed by matchPos value, so an
	// active match that survives the re-search stays selected (and reports its
	// new index); one that vanished drops out and we fall back to the first.
	f.matches.Set(matches)
	if len(matches) == 0 {
		f.selection.Clear()
		f.matchLabel.SetText("0 results")
		f.reportMatches()
		return
	}

	if f.currentIndex() < 0 {
		f.selection.SelectIndex(0)
	}
	f.selectCurrentMatch()
}

// findMatches returns every occurrence of query in text, line by line, with
// columns and lengths in runes. Without caseSensitive both are lowered first.
// strings.ToLower maps rune by rune, so a lowered line has the line's runes
// in order but not at its byte offsets ('Ⱥ' grows from 2 bytes to 3, 'İ'
// shrinks to 1): columns are counted in the lowered line's runes, never by
// slicing the line with its offsets, which ran past the line's end or moved
// the match (#1822). Each match counts on from the one before, so a line
// with many matches is scanned once.
func findMatches(text, query string, caseSensitive bool) []matchPos {
	if !caseSensitive {
		query = strings.ToLower(query)
	}
	length := utf8.RuneCountInString(query)
	var matches []matchPos
	for row, line := range strings.Split(text, "\n") {
		if !caseSensitive {
			line = strings.ToLower(line)
		}
		at, col := 0, 0 // byte offset in line, and the rune column it is at
		for {
			i := strings.Index(line[at:], query)
			if i < 0 {
				break
			}
			col += utf8.RuneCountInString(line[at : at+i])
			matches = append(matches, matchPos{row: row, col: col, length: length})
			at += i + len(query)
			col += length
		}
	}
	return matches
}

func (f *findBar) selectCurrentMatch() {
	i := f.currentIndex()
	if i < 0 {
		return
	}
	m := f.matches.Item(i)
	f.onSelect(m.row, m.col, m.row, m.col+m.length)
	f.matchLabel.SetText(fmt.Sprintf("%d of %d", i+1, f.matches.Len()))
	f.reportMatches()
}

// matchRanges converts the current matches to half-open TextRanges (each match
// is single-line, so EndRow == StartRow).
func (f *findBar) matchRanges() []TextRange {
	n := f.matches.Len()
	if n == 0 {
		return nil
	}
	ranges := make([]TextRange, n)
	for i := 0; i < n; i++ {
		m := f.matches.Item(i)
		ranges[i] = TextRange{
			StartRow: m.row,
			StartCol: m.col,
			EndRow:   m.row,
			EndCol:   m.col + m.length,
		}
	}
	return ranges
}

// reportMatches pushes the current match ranges and active index to the editor
// so it can highlight them as spans. active is -1 when there are no matches.
func (f *findBar) reportMatches() {
	if f.onMatches == nil {
		return
	}
	f.onMatches(f.matchRanges(), f.currentIndex())
}

// FindNext moves to the next match.
func (f *findBar) FindNext() {
	if f.matches.Len() == 0 && f.entry.Text() != "" {
		f.updateMatches()
	}
	n := f.matches.Len()
	if n == 0 {
		return
	}
	i := f.currentIndex() // -1 → start before the first, so we land on 0
	f.selection.SelectIndex((i + 1) % n)
	f.selectCurrentMatch()
}

// FindPrev moves to the previous match.
func (f *findBar) FindPrev() {
	if f.matches.Len() == 0 && f.entry.Text() != "" {
		f.updateMatches()
	}
	n := f.matches.Len()
	if n == 0 {
		return
	}
	i := f.currentIndex()
	if i < 0 {
		i = 0
	}
	if i--; i < 0 {
		i = n - 1
	}
	f.selection.SelectIndex(i)
	f.selectCurrentMatch()
}

// HasQuery returns true if the find bar has a non-empty search term.
func (f *findBar) HasQuery() bool {
	return f.entry.Text() != ""
}

// findEntry is a single-line entry with Escape and find shortcut support.
type findEntry struct {
	widget.Entry
	onEscape func()
}

func newFindEntry() *findEntry {
	e := &findEntry{}
	e.ExtendBaseWidget(e)
	return e
}

func (e *findEntry) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeyEscape && e.onEscape != nil {
		e.onEscape()
		return
	}
	e.Entry.TypedKey(ev)
}

// addFindShortcuts registers Cmd+F, Cmd+G and Shift+Cmd+G on this entry (Ctrl
// instead of Cmd off macOS).
func (e *findEntry) addFindShortcuts(onFind, onFindNext, onFindPrev func()) {
	e.Entry.AddShortcut(&desktop.CustomShortcut{
		KeyName:  event.KeyF,
		Modifier: event.KeyModifierShortcutDefault,
	}, func(_ core.Shortcut) { onFind() })
	e.Entry.AddShortcut(&desktop.CustomShortcut{
		KeyName:  event.KeyG,
		Modifier: event.KeyModifierShortcutDefault,
	}, func(_ core.Shortcut) { onFindNext() })
	e.Entry.AddShortcut(&desktop.CustomShortcut{
		KeyName:  event.KeyG,
		Modifier: event.KeyModifierShortcutDefault | event.KeyModifierShift,
	}, func(_ core.Shortcut) { onFindPrev() })
}
