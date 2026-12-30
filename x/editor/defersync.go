package editor

// Deferred text sync (pre-rebrand tracker #129, pre-rebrand tracker #410). With
// Entry.SetDeferTextSync an edit updates only the entry's internal buffer. Its
// OnChanged, Validator and binding notifications wait for a sync point, so typing
// in a document of several megabytes stays fast.
//
// What is held back is the report, not the text: Entry.Text answers with the live
// text. What the editor derives from the report, such as the anchored ranges, is
// behind until then. So the readers fall into two classes:
//
//   - Discrete-action readers (find, indent, block indent, electric reindent,
//     completion, the protected/redaction edit gates, Editor.Text) read via
//     [Editor.docText], which synchronises first.
//
//   - Render-path readers (positionAtPoint, RangeRects) read Entry.Text and must
//     not cause a report. lineCount and the gutter/overlay row counts read
//     Entry.LineCount, which needs no copy of the text (pre-rebrand tracker #149,
//     pre-rebrand tracker #459).
//
// Sync triggers, consumed in [Editor.consumeDeferredSync] after every key, rune and
// shortcut and whenever the caret moves:
//
//   - a caret row change — bounds the anchor-tracking diff (pre-rebrand tracker #130) to edits
//     within a single row, so the coalesced splice stays contiguous;
//   - a live line-count change — an edit added or removed a newline (Enter,
//     line-join backspace/delete, multi-line paste or selection replace), so
//     anchors and decorations re-derive against the new line structure. The
//     comparison is O(1) via Entry.LineCount, so mid-row deletions no longer
//     sync at all (pre-rebrand tracker #149) — held-down Backspace/Delete stays flat;
//   - [Editor.noteDeferredEdit], flagged from the BeforeChange gate when an
//     active feature needs the full current text on every edit
//     (completion/signature providers, protected ranges, masked redactions,
//     a keyboard-invoked hover card);
//   - undo/redo, flagged by the shortcut dispatcher — history replay bypasses
//     the BeforeChange gate and can restore mid-row content with no row or
//     line-count change.
//
// Focus loss is a sync point inside the fork itself; [Editor.ApplyEdits]
// syncs explicitly after applying (the fork defers the batch like any other
// edit). Active folds disable the fork's deferred path entirely (Text stays
// current), so fold rendering needs no special handling.

// SetDeferTextSync sets whether the editor reports a change of its text at sync
// points and not at each key, which keeps typing fast in a document of several
// megabytes. Those are a new or deleted line, the caret going to another row, undo
// and redo, the loss of focus, and [Editor.Text]. The handler of
// [Editor.SetOnChanged] then gets the whole current text. Completion, signature
// help, protected ranges and masked redactions need each edit, so with one of them
// each edit is reported as without this. The same goes for folds. It is off in a
// new editor. Turning it off reports what is pending first.
func (e *Editor) SetDeferTextSync(on bool) {
	if e.deferTextSync == on {
		return
	}
	e.deferTextSync = on
	if !on {
		e.entry.SyncText()
	}
	e.entry.SetDeferTextSync(on)
}

// docText returns the current document text. Under [Editor.SetDeferTextSync] it
// synchronises pending edits first: the deferred OnChanged/Validator/binding
// notifications run, so the anchored ranges fit the text it returns. With the mode
// off it is exactly Entry.Text.
func (e *Editor) docText() string {
	return e.entry.SyncText()
}

// noteDeferredEdit runs inside the Entry's BeforeChange gate, after the
// protected/redaction vetoes have passed, and flags a sync when an active
// feature needs the full current text on every edit. Line-structure changes
// need no flagging here: the pump compares the live Entry.LineCount after the
// edit applies (pre-rebrand tracker #149), which is both cheaper and exact — the before pre-rebrand tracker #149
// classification conservatively synced on every deletion because the gate
// could not tell whether a newline was dying.
func (e *Editor) noteDeferredEdit() {
	if !e.deferTextSync || e.deferredSyncPending {
		return
	}
	if e.deferredPerEditSync() {
		e.deferredSyncPending = true
	}
}

// deferredPerEditSync reports whether some active feature needs the full
// current text after every edit, forcing a per-edit sync point: completion
// and signature help re-query on each keystroke, the protected/redaction
// gates (both fycoder's and the fork's ProtectedRanges check) compare edit
// offsets against text-derived range offsets, and a keyboard-invoked hover
// card dismisses on the first edit. Editors using these features keep
// today's per-keystroke behavior; the deferred win applies to plain large-
// document editing.
func (e *Editor) deferredPerEditSync() bool {
	if e.completion != nil && e.completion.provider != nil {
		return true
	}
	if e.signature != nil && e.signature.provider != nil {
		return true
	}
	if e.protected != nil && len(e.protected.ranges) > 0 {
		return true
	}
	if e.redaction != nil && e.redaction.mode == Masked && len(e.redaction.ranges) > 0 {
		return true
	}
	if e.hover != nil && e.hover.keyboardShown {
		return true
	}
	return false
}

// consumeDeferredSync is the sync-point pump, called after every key, rune and
// shortcut and from the Entry's OnCursorChanged. It synchronises when an edit was
// flagged by noteDeferredEdit, when the caret changed rows (bounding the pre-rebrand
// tracker #130 anchor-tracking diff to a single row), or when the live line count
// changed: the O(1) Entry.LineCount comparison that lets mid-row deletions stay
// deferred (pre-rebrand tracker #149) while an edit that adds or removes a newline
// syncs immediately. SyncText is a cheap no-op when nothing is pending, and the
// bookkeeping is updated before syncing, so the OnChanged pipeline re-entering this
// function cannot loop.
func (e *Editor) consumeDeferredSync() {
	if !e.deferTextSync {
		return
	}
	row, lines := e.entry.CursorRow(), e.entry.LineCount()
	if !e.deferredSyncPending && row == e.deferredLastRow && lines == e.deferredLastLines {
		return
	}
	e.noteSynced()
	e.entry.SyncText()
}

// noteSynced makes the caret's row and the number of lines what the next edit is
// compared with.
func (e *Editor) noteSynced() {
	e.deferredSyncPending = false
	e.deferredLastRow, e.deferredLastLines = e.entry.CursorRow(), e.entry.LineCount()
}
