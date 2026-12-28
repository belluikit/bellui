package widget

import (
	"image"
	"image/color"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internaltheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// RichEntry is an editable rich-text surface: text with per-run styling laid out
// and rendered by [RichText], edited through a segment-aware document model
// (pre-rebrand tracker #648, Phase 1).
//
// Unlike [Entry] — which is flat-string / single-segment to the bone — RichEntry
// stores its content as an ordered list of [TextSegment]s and [ImageSegment]
// atoms, and addresses the caret and selection with a position model in which
// each image occupies exactly one position. It covers text editing (typing,
// deletion, caret navigation, selection), per-run styling via
// [RichEntry.ApplyStyle], undo/redo, IME composition, flavor-aware clipboard, and
// both block and inline images ([RichEntry.InsertImage] / [RichEntry.InsertInlineImage],
// pre-rebrand tracker #665). Word/character wrapping is opt-in via [RichEntry.Wrapping] (pre-rebrand tracker #653; the
// default is off, one rendered row per '\n'-separated line).
//
// Since: 1.0
type RichEntry struct {
	DisableableWidget

	// OnChanged is called, on the main goroutine, after any edit that changes the
	// content.
	//
	// Since: 1.0
	OnChanged func()

	// OnContentChanged is called, on the main goroutine, after any edit that
	// changes the content, with the current document segments. The slice is the
	// live backing store — treat it as read-only (the same contract as
	// [RichEntry.Segments]). Use this instead of OnChanged + Segments() when a
	// host wants the rich content on every change without a separate read.
	//
	// Since: 1.0
	OnContentChanged func([]RichTextSegment)

	// Wrapping selects how logical lines that exceed the width are laid out. The
	// default [bellui.TextWrapOff] keeps each '\n'-separated line on one rendered row
	// (horizontal scrolling is the caller's concern); [bellui.TextWrapWord] and
	// [bellui.TextWrapBreak] soft-wrap a long line onto multiple visual rows, with
	// the caret and selection mapping following the wrap (pre-rebrand tracker #653).
	//
	// Since: 1.0
	Wrapping bellui.TextWrap

	// Style selects the MD3 visual chrome, matching [Entry.Style]: [EntryStyleFilled]
	// (the default) draws a filled rounded-rect background; [EntryStyleOutlined] is
	// transparent with an always-visible outline. In both styles the border adopts
	// the primary color while focused.
	//
	// Since: 1.0
	Style EntryStyle

	// TypingStyle is the style applied to newly typed text. Its zero value means
	// "inherit the style at the caret" (typing inside a bold run stays bold); set
	// it to type in a specific style regardless of the surrounding runs.
	//
	// Since: 1.0
	TypingStyle RichTextStyle

	// ReadOnly prevents editing while keeping the normal look (no dimming) and
	// allowing focus, selection, copy and navigation, as [Entry.ReadOnly] does.
	// It refuses every undoable edit, so [RichEntry.ApplyStyle] on a selection,
	// the InsertImage methods, [RichEntry.Undo] and [RichEntry.Redo] do nothing
	// while it is set; [RichEntry.SetSegments] still replaces the content.
	//
	// Since: 1.17
	ReadOnly bool

	doc      *richEntryDoc
	provider RichText

	caret     int // global rune offset of the caret
	anchor    int // selection anchor offset (the fixed end of a selection)
	selecting bool

	selectKeyDown bool
	focused       bool

	// IME composition state (pre-rebrand tracker #658). The preedit is shown inline at the caret but
	// never touches the document, undo or change callbacks until commit.
	composing     bool
	preeditText   string
	preeditCursor int // caret offset within preeditText, in runes

	sel        *selectable
	cursorAnim *entryCursorAnimation
	shortcut   bellui.ShortcutHandler
	undo       richEntryUndoStack

	// Mobile touch-selection state (pre-rebrand tracker #888, parity with Entry's pre-rebrand tracker #758): selHandles
	// is the draggable-handle overlay shown while a focused editor has a live
	// touch-initiated selection; touchPointer notes whether the most recent
	// pointer-down was a touch; touchSelection marks the selection as
	// touch-initiated (keyboard/programmatic selections summon no handles).
	// See richentry_handles.go.
	selHandles                   *entrySelectionHandles
	touchPointer, touchSelection bool
	// pressedWord is the word a long-press selected, which a drag extends a
	// word at a time (#1267).
	pressedWord pressedWord
	// nativeMenu is set while the platform's own edit menu may be up for
	// this editor (#2034).
	nativeMenu bool

	// caretHandle is the mobile caret drag-handle overlay (pre-rebrand tracker #999, parity with
	// Entry's pre-rebrand tracker #943): a single draggable dot summoned after a plain touch tap so
	// the insertion point can be repositioned without selecting. See
	// richentry_caret_handle.go.
	caretHandle *richEntryCaretHandle

	// axText memoizes AccessibleText's U+FFFC rune stream so the mobile
	// text-input mirror's per-paint-frame sync (pre-rebrand tracker #783) does not rebuild the whole
	// document string every frame; invalidated only on committed-content changes
	// (afterEditNotify + SetSegments), not on repaint/preedit/restyle (pre-rebrand tracker #794).
	// Main-goroutine-owned, like the rest of the widget's state.
	axText      string
	axTextValid bool

	// dimmed holds the recoloured copy of each text segment that a disabled
	// editor draws (disabledSegments); nil while enabled.
	dimmed map[*TextSegment]*TextSegment
}

// NewRichEntry creates a new empty rich-text editor.
//
// Since: 1.0
func NewRichEntry() *RichEntry {
	e := &RichEntry{doc: newRichEntryDoc()}
	e.ExtendBaseWidget(e)
	e.registerShortcuts()
	return e
}

// SetSegments replaces the editor content with the given rich-text segments and
// moves the caret to the start. Text segments are forced inline; non-text
// segments are rendered but not yet caret-addressable (Phase 1).
//
// Since: 1.0
func (e *RichEntry) SetSegments(segs []RichTextSegment) {
	e.doc.setSegments(segs)
	e.caret, e.anchor, e.selecting = 0, 0, false
	e.undo.clear()        // external content replacement is not undoable
	e.axTextValid = false // committed content replaced; drop the AccessibleText memo (pre-rebrand tracker #794)
	e.syncProvider()
	e.Refresh()
}

// Segments returns the current document segments. The slice is the live backing
// store — treat it as read-only and use the editing methods to mutate content.
//
// Since: 1.0
func (e *RichEntry) Segments() []RichTextSegment {
	return e.doc.segments()
}

// String returns the plain-text content of the editor.
//
// Since: 1.0
func (e *RichEntry) String() string {
	return e.doc.String()
}

// SelectedText returns the currently selected text, or the empty string when
// nothing is selected. A disabled editor reports no selection (#1216): its
// text can be neither selected nor copied.
//
// Since: 1.0
func (e *RichEntry) SelectedText() string {
	if e.Disabled() {
		return ""
	}
	from, to, ok := e.selection()
	if !ok {
		return ""
	}
	return e.doc.textBetween(from, to)
}

// ApplyStyle applies a style to the current selection, splitting runs at the
// selection boundaries. With no selection it sets [RichEntry.TypingStyle] so the
// next typed text uses the style.
//
// Since: 1.0
func (e *RichEntry) ApplyStyle(style RichTextStyle) {
	if from, to, ok := e.selection(); ok {
		e.mutate(from, to, func() { e.doc.applyStyle(from, to, style) })
		return
	}
	e.TypingStyle = style
}

// InsertImage inserts an in-memory image at the caret as one undo step. The image
// is a block that occupies its own row; the caret lands after it. Any current
// selection is replaced.
//
// Since: 1.0
func (e *RichEntry) InsertImage(img image.Image) {
	e.insertAtom(&ImageSegment{Image: img})
}

// InsertImageResource is like [RichEntry.InsertImage] for a resource-backed image
// (e.g. bundled bytes).
//
// Since: 1.0
func (e *RichEntry) InsertImageResource(res bellui.Resource) {
	e.insertAtom(&ImageSegment{Resource: res})
}

// InsertInlineImage inserts an in-memory image that flows *within* the current
// text row (like a large glyph) rather than on its own block row, as one undo
// step. The image occupies one caret position; any current selection is
// replaced (pre-rebrand tracker #665).
//
// Since: 1.0
func (e *RichEntry) InsertInlineImage(img image.Image) {
	e.insertAtom(&ImageSegment{Image: img, InlineImage: true})
}

// InsertInlineImageResource is like [RichEntry.InsertInlineImage] for a
// resource-backed image.
//
// Since: 1.0
func (e *RichEntry) InsertInlineImageResource(res bellui.Resource) {
	e.insertAtom(&ImageSegment{Resource: res, InlineImage: true})
}

// insertAtom inserts a non-text atom segment at the caret as one undo step.
func (e *RichEntry) insertAtom(seg RichTextSegment) {
	from, to := e.caret, e.caret
	if f, t, ok := e.selection(); ok {
		from, to = f, t
	}
	e.mutate(from, to, func() {
		e.deleteSelectionRaw()
		e.caret = e.doc.insertAtom(e.caret, seg)
		e.anchor, e.selecting = e.caret, false
	})
}

// Undo reverts the last edit, restoring the caret. It is a no-op when there is
// nothing to undo.
//
// Since: 1.0
func (e *RichEntry) Undo() {
	if e.ReadOnly {
		return
	}
	if ed := e.undo.undo(); ed != nil {
		e.caret = ed.apply(e.doc, false)
		e.anchor, e.selecting = e.caret, false
		e.afterEditNotify()
	}
}

// Redo re-applies the last undone edit. It is a no-op when there is nothing to
// redo.
//
// Since: 1.0
func (e *RichEntry) Redo() {
	if e.ReadOnly {
		return
	}
	if ed := e.undo.redo(); ed != nil {
		e.caret = ed.apply(e.doc, true)
		e.anchor, e.selecting = e.caret, false
		e.afterEditNotify()
	}
}

// --- editing primitives ---

func (e *RichEntry) effectiveStyle() RichTextStyle {
	if !richStyleEqual(e.TypingStyle, RichTextStyle{}) {
		return e.TypingStyle
	}
	return e.doc.styleAt(e.caret)
}

// selection returns the ordered half-open selection range and whether a
// non-empty selection exists.
func (e *RichEntry) selection() (from, to int, ok bool) {
	if !e.selecting || e.anchor == e.caret {
		return 0, 0, false
	}
	from, to = e.anchor, e.caret
	if from > to {
		from, to = to, from
	}
	return from, to, true
}

// mutate performs a document edit that replaces the styled content of [from, to)
// with whatever `do` leaves in its place, recording it as one reversible undo
// step. `do` must mutate the document and set the caret but must not itself
// notify (mutate does). The replaced range is derived from the document length
// change, so mutate works for insert, delete, replace and restyle uniformly.
//
// Every edit but undo and redo comes through here, so this is where a read-only
// editor refuses them (#1274).
func (e *RichEntry) mutate(from, to int, do func()) {
	if e.ReadOnly {
		return
	}
	caretBefore := e.caret
	lenBefore := e.doc.len()
	before := e.doc.segmentsBetween(from, to)

	do()

	afterEnd := from + (to - from) + (e.doc.len() - lenBefore)
	after := e.doc.segmentsBetween(from, afterEnd)
	e.undo.add(&richEntryEdit{
		at: from, before: before, after: after,
		caretBefore: caretBefore, caretAfter: e.caret,
	})
	e.afterEditNotify()
}

// deleteSelectionRaw removes the current selection without notifying or
// recording undo — a building block used inside mutate.
func (e *RichEntry) deleteSelectionRaw() bool {
	from, to, ok := e.selection()
	if !ok {
		return false
	}
	e.doc.deleteRange(from, to)
	e.caret, e.anchor, e.selecting = from, from, false
	return true
}

// deleteSelection removes the current selection as one undo step.
func (e *RichEntry) deleteSelection() bool {
	from, to, ok := e.selection()
	if !ok {
		return false
	}
	e.mutate(from, to, func() { e.deleteSelectionRaw() })
	return true
}

func (e *RichEntry) insertRunes(runes []rune) {
	if len(runes) == 0 {
		return
	}
	from, to := e.caret, e.caret
	if f, t, ok := e.selection(); ok {
		from, to = f, t
	}
	e.mutate(from, to, func() {
		// Delete any selection first, then resolve the style at the true insertion
		// point (the collapsed caret) — otherwise typing over a selection would
		// inherit the style of a character inside the region being removed.
		e.deleteSelectionRaw()
		style := e.effectiveStyle()
		e.caret = e.doc.insertText(e.caret, runes, style)
		e.anchor, e.selecting = e.caret, false
	})
}

// afterEditNotify refreshes the provider, repaints and fires OnChanged after a
// content change (interactive edit, undo or redo).
func (e *RichEntry) afterEditNotify() {
	e.axTextValid = false // committed content changed; drop the AccessibleText memo (pre-rebrand tracker #783/#794)
	e.interruptCursor()
	// e.Refresh() re-syncs the provider synchronously (BaseWidget.Refresh ->
	// richEntryRenderer.Refresh -> syncProvider), so a direct syncProvider here
	// would rebuild + re-lay-out the whole provider a second time per keystroke —
	// O(document) wasted work on a large doc (pre-rebrand tracker #896).
	e.Refresh()
	if e.OnChanged != nil {
		e.OnChanged()
	}
	if e.OnContentChanged != nil {
		e.OnContentChanged(e.doc.segments())
	}
}

// interruptCursor keeps the caret solid while the user is actively typing or
// navigating, resuming the blink after a short idle (mirrors Entry).
func (e *RichEntry) interruptCursor() {
	if e.cursorAnim != nil {
		e.cursorAnim.interrupt()
	}
}

// moveCaret moves the caret to offset, extending the selection when extend is
// true and collapsing it otherwise.
func (e *RichEntry) moveCaret(offset int, extend bool) {
	if offset < 0 {
		offset = 0
	}
	if n := e.doc.len(); offset > n {
		offset = n
	}
	if extend {
		if !e.selecting {
			e.anchor = e.caret
			e.selecting = true
		}
	} else {
		e.selecting = false
		e.anchor = offset
	}
	e.caret = offset
	e.interruptCursor()
	e.Refresh()
}

// --- Focusable ---

// FocusGained is called when the RichEntry has been given focus.
func (e *RichEntry) FocusGained() {
	e.focused = true
	e.Refresh()
}

// FocusLost is called when the RichEntry has had focus removed.
func (e *RichEntry) FocusLost() {
	if e.composing {
		e.ComposeCancel()
	}
	e.undo.endRun()
	e.focused = false
	e.selectKeyDown = false
	e.hideNativeEditMenu()
	e.Refresh()
}

// TypedRune receives text input events and inserts the rune at the caret. While
// an IME composition is active, a typed rune commits it (the desktop char
// callback path).
func (e *RichEntry) TypedRune(r rune) {
	if e.Disabled() {
		return
	}
	// Typing dismisses the mobile caret drag-handle (pre-rebrand tracker #999), and the
	// platform's edit menu, as in a native field (#2034).
	e.hideCaretHandle()
	e.hideNativeEditMenu()
	if e.composing {
		e.ComposeCommit(string(r))
		return
	}
	e.insertRunes([]rune{r})
}

// TypedKey receives key input events for editing and navigation.
func (e *RichEntry) TypedKey(key *event.KeyEvent) {
	if e.Disabled() {
		return
	}
	// Keyboard interaction dismisses the mobile caret drag-handle (pre-rebrand tracker #999),
	// and the platform's edit menu (#2034).
	e.hideCaretHandle()
	e.hideNativeEditMenu()
	if e.composing {
		if key.Name == event.KeyEscape {
			e.ComposeCancel()
		}
		return // other keys are owned by the IME while composing
	}
	// The mobile driver sends no KeyDown for Shift, only the modifier on the key
	// it is held with.
	extend := e.selectKeyDown || key.Modifier&event.KeyModifierShift != 0
	switch key.Name {
	case event.KeyBackspace:
		if e.deleteSelection() {
			return
		}
		if e.caret == 0 {
			return
		}
		at := e.caret
		e.mutate(at-1, at, func() {
			e.doc.deleteRange(at-1, at)
			e.caret, e.anchor = at-1, at-1
		})
	case event.KeyDelete:
		if e.deleteSelection() {
			return
		}
		if e.caret >= e.doc.len() {
			return // nothing to delete at the document end
		}
		at := e.caret
		e.mutate(at, at+1, func() { e.doc.deleteRange(at, at+1) })
	case event.KeyReturn, event.KeyEnter:
		e.insertRunes([]rune{'\n'})
	case event.KeyLeft:
		if !extend {
			if from, _, ok := e.selection(); ok {
				e.moveCaret(from, false)
				return
			}
		}
		e.moveCaret(e.caret-1, extend)
	case event.KeyRight:
		if !extend {
			if _, to, ok := e.selection(); ok {
				e.moveCaret(to, false)
				return
			}
		}
		e.moveCaret(e.caret+1, extend)
	case event.KeyUp:
		row, col := e.doc.offsetToRowCol(e.caret)
		if row == 0 {
			e.moveCaret(0, extend)
			return
		}
		e.moveCaret(e.doc.rowColToOffset(row-1, col), extend)
	case event.KeyDown:
		row, col := e.doc.offsetToRowCol(e.caret)
		if row+1 >= e.doc.rowCount() {
			e.moveCaret(e.doc.len(), extend) // last row: go to end of document
			return
		}
		e.moveCaret(e.doc.rowColToOffset(row+1, col), extend)
	case event.KeyHome:
		row, _ := e.doc.offsetToRowCol(e.caret)
		e.moveCaret(e.doc.rowColToOffset(row, 0), extend)
	case event.KeyEnd:
		row, _ := e.doc.offsetToRowCol(e.caret)
		e.moveCaret(e.doc.rowColToOffset(row, e.doc.len()), extend)
	}
}

// --- desktop.Keyable (shift tracking for selection) ---

// KeyDown records shift-key presses so cursor navigation extends the selection.
func (e *RichEntry) KeyDown(key *event.KeyEvent) {
	if e.Disabled() {
		return
	}
	if key.Name == desktop.KeyShiftLeft || key.Name == desktop.KeyShiftRight {
		if !e.selecting {
			e.anchor = e.caret
		}
		e.selectKeyDown = true
	}
}

// KeyUp clears the shift-key state.
func (e *RichEntry) KeyUp(key *event.KeyEvent) {
	if key.Name == desktop.KeyShiftLeft || key.Name == desktop.KeyShiftRight {
		e.selectKeyDown = false
	}
}

// --- Tappable ---

// Tapped focuses the editor and places the caret at the tapped position.
func (e *RichEntry) Tapped(ev *event.PointEvent) {
	if e.Disabled() {
		return
	}
	e.requestFocus()
	e.syncSel()
	row, col, _ := e.sel.getRowCol(ev.Position)
	e.moveCaret(e.doc.rowColToOffset(row, col), false)
	// A plain touch tap placing the caret summons the draggable caret handle
	// (pre-rebrand tracker #999); a drag-select or long-press instead starts a selection, which
	// updateCaretHandle then hides in favor of the selection handles.
	e.showCaretHandle()
}

func (e *RichEntry) requestFocus() {
	impl := e.super()
	if c := bellui.CurrentApp().Driver().CanvasForObject(impl); c != nil {
		if f, ok := impl.(event.Focusable); ok {
			c.Focus(f)
		}
	}
}

// Cursor shows the text I-beam while hovering the editor.
func (e *RichEntry) Cursor() desktop.Cursor {
	return desktop.TextCursor
}

// --- DoubleTappable (word selection) ---

// DoubleTapped selects the word under the pointer, mirroring Entry. On mobile,
// where there is no Shift key, double-tap is a primary way to begin a selection.
func (e *RichEntry) DoubleTapped(ev *event.PointEvent) {
	if e.Disabled() {
		return
	}
	e.requestFocus()
	e.syncSel()
	row, col, _ := e.sel.getRowCol(ev.Position)
	start, end := getTextWhitespaceRegion(e.provider.row(row), col, false)
	if start == -1 || end == -1 {
		return
	}
	e.anchor = e.doc.rowColToOffset(row, start)
	e.caret = e.doc.rowColToOffset(row, end)
	e.selecting = e.anchor != e.caret
	e.interruptCursor()
	if e.selecting && e.touchPointer {
		e.markTouchSelection() // a mobile double-tap selection gets handles (pre-rebrand tracker #888)
	}
	e.Refresh()
}

// --- Draggable (pointer / touch range selection) ---

// ClaimsDrag leaves a plain touch drag to the scroll around the editor
// (event.DragClaimer, #801), as Entry.ClaimsDrag does. A touch selects with a
// long-press, which a drag then extends, or with the selection handles. A
// mouse drag still selects.
func (e *RichEntry) ClaimsDrag(geo.Delta) bool { return false }

// Dragged extends a text selection as the pointer (or touch) moves. The first
// event of a drag anchors the selection at the drag's start position; later
// events move the caret end. This is the only selection path on mobile, which
// has no Shift key (pre-rebrand tracker #750).
func (e *RichEntry) Dragged(d *event.DragEvent) {
	if e.Disabled() {
		return
	}
	e.requestFocus()
	e.syncSel()
	if e.pressedWord.active {
		row, col, _ := e.sel.getRowCol(d.Position)
		aRow, aCol, cRow, cCol := e.pressedWord.extend(row, col, e.provider.row)
		e.anchor = clampInt(e.doc.rowColToOffset(aRow, aCol), 0, e.doc.len())
		e.caret = clampInt(e.doc.rowColToOffset(cRow, cCol), 0, e.doc.len())
		e.selecting = true
	} else {
		if !e.selecting {
			start := d.Position.Subtract(d.Dragged)
			sr, sc, _ := e.sel.getRowCol(start)
			e.anchor = clampInt(e.doc.rowColToOffset(sr, sc), 0, e.doc.len())
			e.selecting = true
		}
		row, col, _ := e.sel.getRowCol(d.Position)
		e.caret = clampInt(e.doc.rowColToOffset(row, col), 0, e.doc.len())
	}
	e.interruptCursor()
	if e.touchPointer && e.selecting {
		e.markTouchSelection() // a touch drag-select gets handles (pre-rebrand tracker #888)
	}
	e.Refresh()
}

// DragEnd finalizes a drag selection, collapsing it when the drag selected
// nothing (a press-drag that returned to its origin).
func (e *RichEntry) DragEnd() {
	e.pressedWord.clear()
	if e.Disabled() {
		return
	}
	if e.anchor == e.caret {
		e.selecting = false
		e.Refresh()
	}

	// A finished touch drag-select offers the context menu for the new
	// selection, like a handle adjustment (native toolbar parity, pre-rebrand tracker #945).
	// This also covers the hold-fire long-press that keeps moving: its
	// release ends as a drag, so the driver's release-time TappedSecondary
	// never fires for it. Touch-gated: desktop mouse selection is unchanged.
	if e.touchPointer && e.touchSelection && e.selecting && bellui.CurrentDevice().IsMobile() {
		if _, _, ok := e.selection(); ok {
			row, col := e.doc.offsetToRowCol(e.caret)
			rect := e.selectionHandleCaretRect(row, col)
			pos := rect.Pos.AddXY(0, rect.Size.Height)
			abs := bellui.AbsolutePositionForPoint(e.super(), pos)
			e.TappedSecondary(&event.PointEvent{AbsolutePosition: abs, Position: pos})
		}
	}
}

// --- clipboard shortcuts ---

// TypedShortcut handles registered keyboard shortcuts (copy/cut/paste/select-all).
// A disabled editor takes none of them, Copy included: the drivers let Copy
// through to a disabled text widget (Entry keeps its text copyable), but a
// disabled RichEntry's text cannot be copied (#1216).
func (e *RichEntry) TypedShortcut(s core.Shortcut) {
	if e.Disabled() {
		return
	}
	e.shortcut.TypedShortcut(s)
}

func (e *RichEntry) registerShortcuts() {
	e.shortcut.AddShortcut(&bellui.ShortcutCopy{}, func(se core.Shortcut) {
		e.copyToClipboard(se.(*bellui.ShortcutCopy).Clipboard)
	})
	e.shortcut.AddShortcut(&bellui.ShortcutCut{}, func(se core.Shortcut) {
		e.cutToClipboard(se.(*bellui.ShortcutCut).Clipboard)
	})
	e.shortcut.AddShortcut(&bellui.ShortcutPaste{}, func(se core.Shortcut) {
		e.pasteFromClipboard(se.(*bellui.ShortcutPaste).Clipboard)
	})
	e.shortcut.AddShortcut(&bellui.ShortcutSelectAll{}, func(core.Shortcut) {
		e.selectAll()
	})
	e.shortcut.AddShortcut(&bellui.ShortcutUndo{}, func(core.Shortcut) {
		e.Undo()
	})
	e.shortcut.AddShortcut(&bellui.ShortcutRedo{}, func(core.Shortcut) {
		e.Redo()
	})
}

func (e *RichEntry) selectAll() {
	if e.doc.len() == 0 {
		return
	}
	e.anchor, e.caret, e.selecting = 0, e.doc.len(), true
	e.Refresh()
}

// copyToClipboard writes the selection to the clipboard, negotiating flavors
// (pre-rebrand tracker #666): a lone in-memory image goes to the image flavor; styled text goes to
// the HTML flavor (with a plain-text fallback); otherwise plain text.
func (e *RichEntry) copyToClipboard(clipboard bellui.Clipboard) {
	from, to, ok := e.selection()
	if !ok {
		return
	}
	segs := e.doc.segmentsBetween(from, to)
	plain := e.doc.textBetween(from, to)

	if len(segs) == 1 {
		if img, isImg := segs[0].(*ImageSegment); isImg && img.Image != nil {
			if ic, has := clipboard.(bellui.ImageClipboard); has {
				ic.SetImage(img.Image)
				return
			}
		}
	}
	if hc, has := clipboard.(bellui.HTMLClipboard); has {
		hc.SetHTML(segsToHTML(segs), plain)
		return
	}
	clipboard.SetContent(plain)
}

func (e *RichEntry) cutToClipboard(clipboard bellui.Clipboard) {
	if _, _, ok := e.selection(); !ok {
		return
	}
	e.copyToClipboard(clipboard)
	e.deleteSelection() // records its own undo step and notifies
}

// pasteFromClipboard inserts the clipboard content at the caret, negotiating
// flavors (pre-rebrand tracker #657): an image is inserted as a block atom; HTML is parsed to styled
// segments; otherwise plain text (line endings normalized to '\n'). Each paste is
// one undo step.
func (e *RichEntry) pasteFromClipboard(clipboard bellui.Clipboard) {
	e.undo.endRun() // a paste is a step of its own
	defer e.undo.endRun()
	if ic, has := clipboard.(bellui.ImageClipboard); has {
		if img, ok := ic.Image(); ok && img != nil {
			e.InsertImage(img)
			return
		}
	}
	if hc, has := clipboard.(bellui.HTMLClipboard); has {
		if h, ok := hc.HTML(); ok && h != "" {
			if segs := flattenHTMLToInline(NewRichTextFromHTML(h).Segments); len(segs) > 0 {
				e.insertSegments(segs)
				return
			}
		}
	}
	text := strings.ReplaceAll(clipboard.Content(), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	e.insertRunes([]rune(text))
}

// insertSegments splices a list of styled segments (from a rich paste) at the
// caret as one undo step, replacing any selection.
func (e *RichEntry) insertSegments(segs []RichTextSegment) {
	if len(segs) == 0 {
		return
	}
	from, to := e.caret, e.caret
	if f, t, ok := e.selection(); ok {
		from, to = f, t
	}
	e.mutate(from, to, func() {
		e.deleteSelectionRaw()
		e.caret = e.doc.insertSegments(e.caret, segs)
		e.anchor, e.selecting = e.caret, false
	})
}

// Keyboard returns the type of keyboard to show on mobile devices.
func (e *RichEntry) Keyboard() mobile.KeyboardType {
	return mobile.DefaultKeyboard
}

// Hide hides the editor, dismissing its mobile selection handles with it.
func (e *RichEntry) Hide() {
	e.dismissTouchOverlays()
	e.BaseWidget.Hide()
}

// dismissTouchOverlays takes down the mobile selection and caret handles.
func (e *RichEntry) dismissTouchOverlays() {
	if e.selHandles != nil {
		e.selHandles.hide()
	}
	e.hideCaretHandle()
	e.hideNativeEditMenu()
}

// Disable makes the editor visible but inert (#1216): its text is drawn
// dimmed, and it takes no keys, no composition, no pointer input and no focus.
// Its text can be neither selected nor copied; the selection it had is kept,
// undrawn, and shows again on Enable. A composition in progress is cancelled
// and a focus on the editor is dropped. It is safe before the editor is drawn.
func (e *RichEntry) Disable() {
	onMain(func() {
		if e.Disabled() {
			return
		}
		e.ComposeCancel()
		e.dismissTouchOverlays()
		e.DisableableWidget.Disable()
	})
}

// --- IME composition (event.Composable / PreeditPositioner, pre-rebrand tracker #658) ---

// Compose sets or replaces the inline preedit text shown at the caret. It does
// not change the document, undo history or change callbacks.
func (e *RichEntry) Compose(ev *event.PreeditEvent) {
	if e.Disabled() || e.ReadOnly {
		return
	}
	if !e.composing {
		e.hideNativeEditMenu()
		e.deleteSelection() // replace any selection when composition starts
		e.composing = true
	}
	e.preeditText = ev.Text
	e.preeditCursor = clampInt(ev.CursorPos, 0, len([]rune(ev.Text)))
	if e.preeditText == "" {
		e.composing = false
	}
	e.interruptCursor()
	e.syncProvider()
	e.Refresh()
}

// ComposeCommit finalizes composition, inserting the committed text as one edit.
func (e *RichEntry) ComposeCommit(text string) {
	if e.Disabled() {
		return
	}
	if e.ReadOnly {
		text = "" // it became read-only while composing: drop the composition
	}
	e.clearPreedit()
	if text == "" {
		e.syncProvider()
		e.Refresh()
		return
	}
	e.insertRunes([]rune(text))
}

// ComposeCancel discards any in-progress composition without committing.
func (e *RichEntry) ComposeCancel() {
	if !e.composing {
		return
	}
	e.clearPreedit()
	e.syncProvider()
	e.Refresh()
}

func (e *RichEntry) clearPreedit() {
	e.composing = false
	e.preeditText = ""
	e.preeditCursor = 0
}

// PreeditCursorRectangle reports the caret rectangle so a driver can position the
// IME candidate window. It implements [event.PreeditPositioner].
func (e *RichEntry) PreeditCursorRectangle() geo.Rectangle {
	pos, size := e.caretRect()
	return geo.NewRectangle(pos.X, pos.Y, size.Width, size.Height)
}

// --- rendering ---

// displaySegments returns the segments the provider should render: the document
// content, plus the underlined preedit run injected at the caret while composing
// (the document itself is never modified by composition).
func (e *RichEntry) displaySegments() []RichTextSegment {
	if !e.composing || e.preeditText == "" {
		return e.doc.segments()
	}
	pre := &TextSegment{
		Style: RichTextStyle{Inline: true, TextStyle: bellui.TextStyle{Underline: true}},
		Text:  e.preeditText,
	}
	segs := e.doc.segments()
	out := make([]RichTextSegment, 0, len(segs)+2)
	cum, inserted := 0, false
	for _, seg := range segs {
		n := segPositions(seg)
		if !inserted && e.caret >= cum && e.caret <= cum+n {
			local := e.caret - cum
			if ts, ok := seg.(*TextSegment); ok {
				r := []rune(ts.Text)
				if left := string(r[:local]); left != "" {
					out = append(out, &TextSegment{Style: ts.Style, Text: left})
				}
				out = append(out, pre)
				if right := string(r[local:]); right != "" {
					out = append(out, &TextSegment{Style: ts.Style, Text: right})
				}
				inserted = true
				cum += n
				continue
			}
			// atom boundary
			if local == 0 {
				out = append(out, pre)
				inserted = true
			}
			out = append(out, seg)
			if local > 0 && !inserted {
				out = append(out, pre)
				inserted = true
			}
			cum += n
			continue
		}
		out = append(out, seg)
		cum += n
	}
	if !inserted {
		out = append(out, pre)
	}
	return out
}

// caretDoc returns the document and caret position the caret geometry is computed
// against: normally the real document, or a display document (with the preedit
// spliced in) while composing so the caret tracks inside the preedit.
func (e *RichEntry) caretDoc() (*richEntryDoc, int) {
	if e.composing && e.preeditText != "" {
		// Build the caret doc from the *same* segment slice the provider laid out
		// (provider.Segments, set by syncProvider to displaySegments), not a fresh
		// displaySegments() call — buildWrapRows keys rows to segments by identity,
		// so a fresh preedit-spliced slice would not match the provider's rowBounds.
		disp := &richEntryDoc{segs: e.provider.Segments}
		if e.Wrapping != bellui.TextWrapOff {
			// Follow the wrap of the composed display so the candidate window is
			// positioned on the correct visual row of a wrapped document (pre-rebrand tracker #891).
			disp.setWrapRows(disp.buildWrapRows(&e.provider))
		}
		return disp, e.caret + e.preeditCursor
	}
	return e.doc, e.caret
}

func (e *RichEntry) syncProvider() {
	e.provider.ExtendBaseWidget(&e.provider)
	e.provider.drawnDisabled = true // the rich entry recolours it (#1393)
	e.provider.Scroll = widget.ScrollNone
	segs := e.displaySegments()
	swapped := false // the provider is handed other segments of the same length
	if e.Disabled() {
		segs, swapped = e.disabledSegments(segs)
	} else if e.dimmed != nil {
		e.dimmed, swapped = nil, true
	}
	if swapped {
		// The provider rebuilds its rows only when the text lengths change, and
		// its rows point at the segments it laid out, which it then draws: rows
		// kept from the other state would draw the text undimmed, or dimmed
		// after Enable.
		e.provider.rowBoundsVersion++
	}
	e.provider.Segments = segs
	// Images are drawn translucent rather than copied: an image keeps its
	// identity, so its rows and its cached visual stay valid across the swap.
	e.provider.dimImages = e.Disabled()
	e.provider.Wrapping = e.Wrapping
	e.provider.Refresh()
	e.rebuildWrapRows()
}

// rebuildWrapRows refreshes the wrapping-aware row model from the provider's
// laid-out rowBounds when wrapping is on, so the caret/selection mapping follows
// soft-wrap splits (pre-rebrand tracker #653); with wrapping off it reverts to the fast newline-count
// model. It is skipped during IME composition, whose display document (preedit
// spliced in) is not d.segs — the caret then rides the composition temp doc
// (caretDoc), which is wrap-off; live wrapping resumes on commit.
func (e *RichEntry) rebuildWrapRows() {
	if e.Wrapping == bellui.TextWrapOff || e.composing {
		e.doc.setWrapRows(nil)
		return
	}
	if e.Disabled() {
		// The provider lays out dimmed copies of the segments (disabledSegments),
		// and buildWrapRows keys rows to segments by identity. The copies hold the
		// same positions, so a document over them yields the same rows.
		e.doc.setWrapRows((&richEntryDoc{segs: e.provider.Segments}).buildWrapRows(&e.provider))
		return
	}
	e.doc.setWrapRows(e.doc.buildWrapRows(&e.provider))
}

// disabledSegments returns copies of the text segments recoloured with
// theme.ColorNameDisabled, the disabled look Entry gives its text (#1216). The
// document's own segments are left as they are, so Enable restores each run's
// colour. Images are passed through as they are, and the provider draws them
// at 38% opacity instead (RichText.dimImages, #1232).
//
// Each segment keeps its copy from one sync to the next. The provider reuses
// its row bounds while the content looks unchanged, and those bounds point at
// the copies it laid out; a fresh copy per sync would match none of them in
// buildWrapRows.
//
// It reports whether it made any new copy, which the provider has not laid out.
func (e *RichEntry) disabledSegments(segs []RichTextSegment) (out []RichTextSegment, fresh bool) {
	out = make([]RichTextSegment, len(segs))
	kept := make(map[*TextSegment]*TextSegment, len(segs))
	for i, seg := range segs {
		ts, ok := seg.(*TextSegment)
		if !ok {
			out[i] = seg
			continue
		}
		dim := e.dimmed[ts]
		if dim == nil {
			dim, fresh = &TextSegment{}, true
		}
		*dim = *ts
		dim.Style.ColorName = theme.ColorNameDisabled
		kept[ts] = dim
		out[i] = dim
	}
	e.dimmed = kept
	return out, fresh
}

func (e *RichEntry) syncSel() {
	if e.sel == nil {
		// host = e makes the selectable forward pointer events to this editor,
		// which owns the caret/selection model — otherwise the selectable child
		// shadows RichEntry's own Tapped/Dragged handlers and clicks never move
		// the caret (keyboard-only navigation).
		// alignByRow: each row is drawn by its own segments' alignment, so the
		// hit-testing and highlight follow it, as the caret does (caretRectAt).
		e.sel = &selectable{theme: e.Theme(), provider: &e.provider, focus: e, host: e, alignByRow: true}
		e.sel.ExtendBaseWidget(e.sel)
		keptBy(e.sel, e.super())
	}
	e.sel.theme = e.Theme()
	e.sel.focussed = e.focused
	// Selection is suppressed while composing, and undrawn while disabled.
	e.sel.selecting = e.selecting && !e.composing && !e.Disabled()
	e.sel.cursorRow, e.sel.cursorColumn = e.doc.offsetToRowCol(e.caret)
	e.sel.selectRow, e.sel.selectColumn = e.doc.offsetToRowCol(e.anchor)
}

// rowHasInlineAtom reports whether the given rendered row contains an inline
// non-text atom (an inline image), whose width the text-only column space does
// not account for — so its caret geometry needs the segment walk (pre-rebrand tracker #665). A block
// image is not inline and takes the whole-row left-edge path instead.
func (e *RichEntry) rowHasInlineAtom(row int) bool {
	b := e.provider.rowBoundary(row)
	if b == nil {
		return false
	}
	for _, seg := range b.segments {
		if _, isText := seg.(*TextSegment); isText {
			continue
		}
		if seg.Inline() {
			return true
		}
	}
	return false
}

// caretXInlineWalk computes the caret x for a row that flows inline image atoms
// among text: it walks the row's segments in order, advancing by each text
// slice's measured width and each atom's rendered width, until it has consumed
// `col` positions (pre-rebrand tracker #665). This is the atom-aware replacement for
// lineSizeToColumn, which measures through images as if they were zero width.
func (e *RichEntry) caretXInlineWalk(row, col int, textSize, leadingX float32) float32 {
	innerPad := e.Theme().Size(theme.SizeNameInnerPadding)
	if x, ok := e.provider.inlineColumnX(row, col, textSize, innerPad); ok {
		return x + e.provider.GutterWidth
	}
	return leadingX
}

// caretRect returns the caret rectangle in the editor's content coordinates.
func (e *RichEntry) caretRect() (pos geo.Position, size geo.Size) {
	// During composition the provider renders the preedit inline, so the caret is
	// mapped against a display document (doc + preedit) at the preedit cursor.
	cd, caret := e.caretDoc()
	row, col := cd.offsetToRowCol(caret)
	return e.caretRectAt(row, col, cd.rowIsImage(row))
}

// caretRectAt returns the caret rectangle at an arbitrary (row, column) in the
// editor's content coordinates — the geometry shared by the caret visual and
// the mobile selection-handle edges (pre-rebrand tracker #888).
func (e *RichEntry) caretRectAt(row, col int, imageRow bool) (pos geo.Position, size geo.Size) {
	th := e.Theme()
	innerPad := th.Size(theme.SizeNameInnerPadding)
	inputBorder := th.Size(theme.SizeNameInputBorder)
	textSize := th.Size(theme.SizeNameText)

	y, h := e.provider.RowGeometry(row)
	leadingX := innerPad - e.provider.inset.Width + e.provider.GutterWidth
	var x float32
	switch {
	case e.rowHasInlineAtom(row):
		// The row mixes text and inline image atoms, whose widths RichText's
		// text-only column space ignores. Under bidi the visual layout resolves
		// the position (pre-rebrand tracker #913); otherwise walk the row's segments LTR (pre-rebrand tracker #665).
		if bx, ok := e.provider.bidiInlineColumnX(row, col, innerPad, true); ok {
			x = bx + e.provider.GutterWidth
		} else {
			x = e.caretXInlineWalk(row, col, textSize, leadingX)
		}
	case imageRow:
		// A block image has no text column; sit the caret at the row's left edge
		// (before the image), matching where col 0 of a text row renders.
		x = leadingX
	case e.provider.rowLength(row) == 0:
		// An empty row (e.g. an empty field, or a blank line) has no glyphs, so its
		// only caret sits at the leading content edge. Measuring the row would return
		// the same leading x in software, but some GPU/mobile text paths report a
		// nonzero advance for an empty run and drop the caret at the trailing edge
		// (pre-rebrand tracker #749) — placing it directly is both correct and quirk-proof.
		x = leadingX
	default:
		before := e.provider.lineSizeToColumn(col, row, textSize, innerPad, true)
		x = before.Width + e.provider.GutterWidth
		if h <= 0 {
			h = before.Height
		}
	}
	if h <= 0 {
		h = e.provider.charMinSize(false, bellui.TextStyle{}, textSize).Height
	}
	// The row is drawn by its alignment and indent (a blockquote's), and the
	// hit-testing that sets the caret reads them through the same offset
	// (#1441); without it the caret sat at the leading, unindented edge.
	if e.sel != nil {
		x += e.sel.alignOffsetX(row)
	}
	return geo.NewPos(x-inputBorder/2, y), geo.NewSize(inputBorder, h)
}

// CreateRenderer is a private method to Bellui which links this widget to its
// renderer.
func (e *RichEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	e.syncProvider()
	e.syncSel()

	th := e.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	box := canvas.NewRectangle(th.Color(theme.ColorNameInputBackground, v))
	box.CornerRadius = th.Size(theme.SizeNameInputRadius)
	border := canvas.NewRectangle(color.Transparent)
	border.StrokeWidth = th.Size(theme.SizeNameInputBorder)
	border.StrokeColor = th.Color(theme.ColorNameInputBorder, v)
	border.CornerRadius = th.Size(theme.SizeNameInputRadius)

	cursor := canvas.NewRectangle(th.Color(theme.ColorNamePrimary, v))
	cursor.Hide()
	e.cursorAnim = newEntryCursorAnimation(cursor)

	r := &richEntryRenderer{entry: e, box: box, border: border, cursor: cursor}
	r.indicator = shapeEntryChrome(box, border, e.Style != EntryStyleOutlined, false,
		th.Size(theme.SizeNameInputRadius), th.Size(theme.SizeNameInputBorder))
	// box behind the content; border stroked last so it always composites crisply
	// on top of the text/selection at the rounded edges (mirrors Entry).
	r.objects = []core.CanvasObject{box, e.sel, &e.provider, cursor, border}
	return r
}

var _ core.WidgetRenderer = (*richEntryRenderer)(nil)

type richEntryRenderer struct {
	entry       *RichEntry
	box, border *canvas.Rectangle
	indicator   float32 // the filled style's indicator thickness, from shapeEntryChrome
	cursor      *canvas.Rectangle
	objects     []core.CanvasObject
}

func (r *richEntryRenderer) Destroy() {
	if r.entry.cursorAnim != nil {
		r.entry.cursorAnim.stop()
	}
}

func (r *richEntryRenderer) Layout(size geo.Size) {
	th := r.entry.Theme()
	borderSize := th.Size(theme.SizeNameInputBorder)

	layoutEntryChrome(r.box, r.border, size, borderSize, r.indicator)

	// The content keeps the full-size coordinate space (the caret geometry is
	// computed against it); the provider's own inner padding (> the border) keeps
	// the text clear of the border stroke.
	r.entry.provider.Resize(size)
	r.entry.sel.Resize(size)

	// A width change rewraps the content, so the wrapping-aware row model must be
	// rebuilt from the freshly laid-out provider (Layout is not routed through
	// syncProvider) so the caret mapping tracks the new wrap points (pre-rebrand tracker #653).
	r.entry.rebuildWrapRows()
}

func (r *richEntryRenderer) HeightForWidth(width float32) float32 {
	borderSize := r.entry.Theme().Size(theme.SizeNameInputBorder)
	return r.entry.provider.HeightForWidth(width) + borderSize*2
}

func (r *richEntryRenderer) MinSize() geo.Size {
	borderSize := r.entry.Theme().Size(theme.SizeNameInputBorder)
	return r.entry.provider.MinSize().AddWidthHeight(borderSize*2, borderSize*2)
}

func (r *richEntryRenderer) Objects() []core.CanvasObject {
	return r.objects
}

// refreshChrome updates the background box and border to reflect the style,
// focus and disabled state, mirroring Entry's refreshBoxAndBorder (minus
// validation, which RichEntry does not model).
func (r *richEntryRenderer) refreshChrome() {
	e := r.entry
	th := e.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	style := internaltheme.RenderStyleForWidget(e)
	isOutlined := e.Style == EntryStyleOutlined
	borderSize := th.Size(theme.SizeNameInputBorder)

	if isOutlined {
		r.box.FillColor = color.Transparent
	} else {
		r.box.FillColor = th.Color(theme.ColorNameInputBackground, v)
	}
	r.border.StrokeWidth = borderSize

	focused := e.focused && !e.Disabled()
	switch {
	case e.Disabled():
		r.border.StrokeColor = th.Color(theme.ColorNameDisabled, v)
	case focused:
		r.border.StrokeColor = th.Color(theme.ColorNamePrimary, v)
		if isOutlined || style == internaltheme.RenderStyleModern {
			r.border.StrokeWidth = borderSize * 2
		}
	case isOutlined:
		r.border.StrokeColor = th.Color(theme.ColorNameOutline, v)
	default:
		r.border.StrokeColor = th.Color(theme.ColorNameInputBorder, v)
	}
	r.indicator = shapeEntryChrome(r.box, r.border, !isOutlined, focused,
		th.Size(theme.SizeNameInputRadius), borderSize)
	layoutEntryChrome(r.box, r.border, e.Size(), borderSize, r.indicator)
	r.box.Refresh()
	r.border.Refresh()
}

func (r *richEntryRenderer) Refresh() {
	e := r.entry
	e.syncProvider()
	e.syncSel()
	e.sel.Refresh()
	r.refreshChrome()

	if e.focused && !e.Disabled() {
		if bellui.CurrentApp().Settings().ShowAnimations() {
			e.cursorAnim.start()
		} else {
			r.cursor.FillColor = e.Theme().Color(theme.ColorNamePrimary, bellui.CurrentApp().Settings().ThemeVariant())
		}
		r.cursor.Show()
	} else {
		e.cursorAnim.stop()
		r.cursor.Hide()
	}

	pos, size := e.caretRect()
	r.cursor.Move(pos)
	r.cursor.Resize(size)

	// The central mobile selection-handle seam (pre-rebrand tracker #888): every selection or
	// focus mutation funnels through this Refresh (a no-op off mobile).
	e.updateSelectionHandles()
	// The caret drag-handle (pre-rebrand tracker #999) rides the same central Refresh seam.
	e.updateCaretHandle()

	canvas.Refresh(e.super())
}
