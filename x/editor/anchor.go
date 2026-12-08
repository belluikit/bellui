package editor

import "slices"

// Anchor-tracking (pre-rebrand tracker #130): protected ranges, redactions and fold regions are all
// caller-managed (row, col) ranges. Before this file, fycoder re-derived their
// rune offsets from the current text on each edit — robust to edits that keep
// the line count, but an insert/delete of a line above a range drifted it until
// the host re-published. Here the editor tracks every text change and shifts
// the stored ranges themselves, so line-count shifts no longer need a host
// re-publish.
//
// The edit is recovered from the OnChanged text pair rather than observed at
// the edit sites: a common prefix/suffix diff of old vs. new yields the single
// contiguous splice every interactive path produces (typing, paste, IME
// commit, InsertText). That one seam also covers the paths that never fire
// BeforeChange — undo and redo replay history verbatim — and an ApplyEdits
// batch coalesces into one covering splice, which shifts ranges outside it
// exactly and treats the batch's interior conservatively as replaced text.
// Programmatic SetText is a document swap, not an edit: tracking resets and
// the host re-publishes ranges as before.
//
// Gravity at range boundaries follows pre-rebrand tracker #108's atomic-edge behavior: a range
// does not absorb text inserted exactly at its start or end (the insert lands
// outside; the range shifts or stays), while an edit strictly inside a range
// resizes it. A deletion that swallows a range drops it; one that eats its
// head or tail truncates it.

// shiftSpan maps an anchored span [as, ae) through the splice replacing
// [es, eeOld) with [es, eeNew). keep is false when the deletion swallowed the
// span entirely. Offsets are rune indices into the pre-edit text; the returned
// span indexes the post-edit text.
func shiftSpan(as, ae, es, eeOld, eeNew int) (newStart, newEnd int, keep bool) {
	delta := eeNew - eeOld
	switch {
	case eeOld <= as:
		// Splice entirely before the span — including an insert exactly at its
		// start, which the span does not absorb (boundary gravity): shift whole.
		return as + delta, ae + delta, true
	case es >= ae:
		// Splice entirely after — including an insert exactly at the end, which
		// does not extend the span: untouched.
		return as, ae, true
	case es >= as && eeOld <= ae:
		// Edit strictly inside (or flush with one edge): the span resizes.
		return as, ae + delta, true
	case es < as && eeOld >= ae:
		// The deletion swallowed the span.
		return 0, 0, false
	case es < as:
		// The span's head was eaten: what survives starts where the replacement
		// text ends.
		return eeNew, ae + delta, true
	default:
		// The span's tail was eaten: truncate at the splice.
		return as, es, true
	}
}

// shiftRange maps one (row, col) range through the splice sp, with oldIdx and
// newIdx indexing the texts before and after it. keep is false when the edit
// swallowed the range. A range that flattens to empty is returned untouched
// (it protects, masks or folds nothing).
func shiftRange(oldIdx, newIdx *lineIndex, sp splice, r TextRange) (nr TextRange, keep bool) {
	s, e := oldIdx.rangeOffsets(r)
	if s >= e {
		return r, true
	}
	ns, ne, keep := shiftSpan(s, e, sp.start, sp.oldEnd, sp.newEnd)
	if !keep {
		return TextRange{}, false
	}
	// Even at the same flat offsets, the (row, col) shape may change when
	// the splice rewrites line structure before the span on its line.
	return newIdx.rangeAt(ns, ne), true
}

// shiftRanges maps caller-managed ranges through the splice sp. It returns
// the ranges re-anchored against the new text, without the ones the edit
// swallowed, and whether anything differs from the input.
func shiftRanges(oldIdx, newIdx *lineIndex, sp splice, ranges []TextRange) ([]TextRange, bool) {
	out := make([]TextRange, 0, len(ranges))
	for _, r := range ranges {
		if nr, keep := shiftRange(oldIdx, newIdx, sp, r); keep {
			out = append(out, nr)
		}
	}
	return out, !slices.Equal(out, ranges)
}

// trackAnchors shifts every anchored range set through the edit that produced
// newText. Called from the Entry's OnChanged before the redaction reconcile so
// the re-derived caret-bar offsets see the already-shifted spans. Programmatic
// SetText (suppressChange) resets the snapshot without shifting: it is a
// document swap and hosts re-publish ranges for it, as before anchor-tracking.
func (e *Editor) trackAnchors(newText string) {
	oldText := e.anchorText
	e.anchorText = newText
	if e.suppressChange || oldText == newText {
		return
	}
	protected := e.protected != nil && len(e.protected.ranges) > 0
	redacted := e.redaction != nil && len(e.redaction.ranges) > 0
	folded := e.fold != nil && len(e.fold.regions) > 0
	tokens := e.semantic != nil && len(e.semantic.tokens) > 0
	if !protected && !redacted && !folded && !tokens {
		return
	}
	// One splice and one index per text for every range set: each range used
	// to decode the whole document again (#1823).
	sp, changed := spliceOf(oldText, newText)
	if !changed {
		return
	}
	oldIdx := e.lineIndexFor(oldText)
	newIdx := e.lineIndexFor(newText)

	if protected {
		if shifted, dirty := shiftRanges(oldIdx, newIdx, sp, e.protected.ranges); dirty {
			e.protected.ranges = shifted
		}
	}
	if redacted {
		if shifted, dirty := shiftRanges(oldIdx, newIdx, sp, e.redaction.ranges); dirty {
			// The caller's OnChanged reconcile re-derives the caret-bar offsets
			// from these shifted spans; the repaint re-reads Spans() live.
			e.redaction.ranges = shifted
			e.RefreshDecorators()
		}
	}
	if folded {
		if shifted, dirty := shiftFoldRegions(oldIdx, newIdx, sp, e.fold.regions); dirty {
			e.fold.regions = shifted
			e.fold.apply() // re-derive HiddenRanges from the shifted regions
		}
	}
	// Semantic-token overlay (#179): shift the published tokens so the foreground
	// follows the text until the host republishes on the next analyze pass.
	if tokens && e.semantic.shift(oldIdx, newIdx, sp) {
		e.entry.Refresh()
	}
}

// shiftFoldRegions is shiftRanges for fold regions: each region's Range
// shifts, and its Kind, Collapsed and Summary stay.
func shiftFoldRegions(oldIdx, newIdx *lineIndex, sp splice, regions []FoldRegion) ([]FoldRegion, bool) {
	out := make([]FoldRegion, 0, len(regions))
	dirty := false
	for _, fr := range regions {
		nr, keep := shiftRange(oldIdx, newIdx, sp, fr.Range)
		if !keep || nr != fr.Range {
			dirty = true
		}
		if keep {
			fr.Range = nr
			out = append(out, fr)
		}
	}
	return out, dirty
}
