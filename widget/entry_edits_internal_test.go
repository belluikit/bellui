package widget

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// newLazyEntry builds a shown multi-line entry with the lazy single-segment
// fast path active (the newDeferSyncEntry sibling without DeferTextSync).
func newLazyEntry(t *testing.T, text string) (*Entry, bellui.Window) {
	t.Helper()
	e := NewMultiLineEntry()
	e.SetText(text)
	w := test.NewWindow(e)
	w.Resize(geo.NewSize(400, 300))
	p := e.textProvider()
	p.updateRowBounds()
	require.True(t, p.lazyCanEdit(), "expected the lazy fast path to be active")
	return e, w
}

func TestEntrySelectionRange(t *testing.T) {
	e := NewMultiLineEntry()
	e.SetText("héllo\nwörld")

	_, ok := e.SelectionRange()
	assert.False(t, ok, "no selection yet")

	// Forward selection: anchor before caret.
	e.Select(0, 2, 1, 3)
	r, ok := e.SelectionRange()
	require.True(t, ok)
	assert.Equal(t, TextRange{Start: 2, End: 9}, r)
	assert.Equal(t, "llo\nwör", e.SelectedText())
	assert.Len(t, []rune(e.SelectedText()), r.End-r.Start)
	// The caret is at the End side; the anchor is recoverable by elimination.
	assert.Equal(t, r.End, e.CursorTextOffset())

	// Backward selection normalizes to Start <= End, caret at the Start side.
	e.Select(1, 3, 0, 2)
	r, ok = e.SelectionRange()
	require.True(t, ok)
	assert.Equal(t, TextRange{Start: 2, End: 9}, r)
	assert.Equal(t, r.Start, e.CursorTextOffset())

	e.Unselect()
	_, ok = e.SelectionRange()
	assert.False(t, ok, "cleared selection")
}

func TestEntryInsertText(t *testing.T) {
	e := NewEntry()
	e.SetText("héllo")
	e.cursorColumn = 2

	changed := 0
	e.onChanged = func(string) { changed++ }

	e.InsertText("ab c")
	assert.Equal(t, "héab cllo", e.text)
	assert.Equal(t, 6, e.CursorTextOffset())
	assert.Equal(t, 1, changed, "a multi-rune insert notifies once")

	// One edit, one undo step.
	e.Undo()
	assert.Equal(t, "héllo", e.text)
	e.Redo()
	assert.Equal(t, "héab cllo", e.text)

	e.InsertText("")
	assert.Equal(t, "héab cllo", e.text, "empty insert is a no-op")

	e.readOnly = true
	e.InsertText("x")
	assert.Equal(t, "héab cllo", e.text, "read-only rejects the insert")
}

func TestEntryInsertText_ReplacesSelectionAndGates(t *testing.T) {
	e := NewEntry()
	e.SetText("abcdef")
	e.Select(0, 1, 0, 3)

	e.beforeChange = func(sel TextRange, next string) bool {
		assert.Equal(t, TextRange{Start: 1, End: 3}, sel)
		return next != "veto"
	}
	e.InsertText("veto")
	assert.Equal(t, "abcdef", e.text, "vetoed insert leaves text untouched")
	assert.Equal(t, "bc", e.SelectedText(), "vetoed insert leaves the selection")

	e.InsertText("X")
	assert.Equal(t, "aXdef", e.text)
	assert.Equal(t, 2, e.CursorTextOffset())
}

func TestEntryApplyEdits_BlockIndent(t *testing.T) {
	// The pre-rebrand tracker #433 consumer scenario: indent every selected line as one undo step.
	e := NewMultiLineEntry()
	e.SetText("aa\nbb\ncc")

	changed := 0
	var lastChanged string
	e.onChanged = func(s string) { changed++; lastChanged = s }

	ok := e.ApplyEdits([]TextEdit{
		{Start: 0, End: 0, Text: "\t"},
		{Start: 3, End: 3, Text: "\t"},
		{Start: 6, End: 6, Text: "\t"},
	})
	require.True(t, ok)
	assert.Equal(t, "\taa\n\tbb\n\tcc", e.text)
	assert.Equal(t, 1, changed, "the batch notifies once")
	assert.Equal(t, "\taa\n\tbb\n\tcc", lastChanged)
	assert.Equal(t, 9, e.CursorTextOffset(), "caret after the last inserted indent")

	// The whole batch is exactly one undo step.
	assert.True(t, e.undoStack.CanUndo())
	e.Undo()
	assert.Equal(t, "aa\nbb\ncc", e.text)
	assert.False(t, e.undoStack.CanUndo(), "one undo press reverted the whole batch")
	assert.Equal(t, 6, e.CursorTextOffset(), "undo caret at the last edit's original offset")

	e.Redo()
	assert.Equal(t, "\taa\n\tbb\n\tcc", e.text)
	assert.Equal(t, 3, changed, "undo and redo notified once each")
}

func TestEntryApplyEdits_ReplaceAndDelete(t *testing.T) {
	e := NewEntry()
	e.SetText("abcdef")

	// Given out of order; replace + pure deletion in one batch.
	ok := e.ApplyEdits([]TextEdit{
		{Start: 4, End: 5}, // delete "e"
		{Start: 1, End: 2, Text: "XX"},
	})
	require.True(t, ok)
	assert.Equal(t, "aXXcdf", e.text)
	assert.Equal(t, 5, e.CursorTextOffset(), "caret at the last edit, shifted by earlier deltas")

	e.Undo()
	assert.Equal(t, "abcdef", e.text)
	e.Redo()
	assert.Equal(t, "aXXcdf", e.text)
	assert.Equal(t, 5, e.CursorTextOffset())
}

func TestEntryApplyEdits_ClearsSelection(t *testing.T) {
	e := NewMultiLineEntry()
	e.SetText("aa\nbb")
	e.Select(0, 0, 1, 2)

	require.True(t, e.ApplyEdits([]TextEdit{{Start: 0, End: 0, Text: "\t"}}))
	_, ok := e.SelectionRange()
	assert.False(t, ok, "a batch edit drops the selection")
	assert.Equal(t, "", e.SelectedText())
}

func TestEntryApplyEdits_SameOffsetInsertsKeepOrder(t *testing.T) {
	e := NewEntry()
	e.SetText("abcd")

	require.True(t, e.ApplyEdits([]TextEdit{
		{Start: 2, End: 2, Text: "X"},
		{Start: 2, End: 2, Text: "Y"},
	}))
	assert.Equal(t, "abXYcd", e.text)
}

func TestEntryApplyEdits_ClampsAndSwapsBounds(t *testing.T) {
	e := NewEntry()
	e.SetText("abcd")

	require.True(t, e.ApplyEdits([]TextEdit{
		{Start: 3, End: 1, Text: "Z"},    // reversed bounds
		{Start: 4, End: 99, Text: "end"}, // End clamped to the document
	}))
	assert.Equal(t, "aZdend", e.text)
}

func TestEntryApplyEdits_Rejections(t *testing.T) {
	e := NewEntry()
	e.SetText("abcdef")

	assert.False(t, e.ApplyEdits(nil), "empty batch")
	assert.False(t, e.ApplyEdits([]TextEdit{{Start: 2, End: 2}}), "all-no-op batch")
	assert.False(t, e.ApplyEdits([]TextEdit{
		{Start: 1, End: 4, Text: "x"},
		{Start: 3, End: 5, Text: "y"},
	}), "overlapping ranges")
	assert.Equal(t, "abcdef", e.text)
	assert.False(t, e.undoStack.CanUndo(), "rejected batches never reach the undo stack")

	e.readOnly = true
	assert.False(t, e.ApplyEdits([]TextEdit{{Start: 0, End: 1, Text: "x"}}), "read-only")
	e.readOnly = false

	// Touching ranges are not overlapping.
	assert.True(t, e.ApplyEdits([]TextEdit{
		{Start: 1, End: 3, Text: "x"},
		{Start: 3, End: 5, Text: "y"},
	}))
	assert.Equal(t, "axyf", e.text)
}

func TestEntryApplyEdits_VetoIsAtomic(t *testing.T) {
	e := NewEntry()
	e.SetText("abcdef")

	changed := 0
	e.onChanged = func(string) { changed++ }

	// BeforeChange vetoes the second edit: nothing may be applied.
	e.beforeChange = func(sel TextRange, next string) bool { return sel.Start < 3 }
	assert.False(t, e.ApplyEdits([]TextEdit{
		{Start: 0, End: 1, Text: "x"},
		{Start: 4, End: 5, Text: "y"},
	}))
	assert.Equal(t, "abcdef", e.text)
	assert.Zero(t, changed)
	assert.False(t, e.undoStack.CanUndo())
	e.beforeChange = nil

	// A protected range overlapping any edit rejects the whole batch too.
	e.protectedRanges = []ProtectedRange{{Start: 4, End: 6}}
	assert.False(t, e.ApplyEdits([]TextEdit{
		{Start: 0, End: 1, Text: "x"},
		{Start: 4, End: 5, Text: "y"},
	}))
	assert.Equal(t, "abcdef", e.text)
	assert.False(t, e.undoStack.CanUndo())
}

func TestEntryApplyEdits_Deferred(t *testing.T) {
	e, w := newDeferSyncEntry(t, "aa\nbb\ncc")
	defer w.Close()

	changed := 0
	e.onChanged = func(string) { changed++ }
	p := e.textProvider()

	require.True(t, e.ApplyEdits([]TextEdit{
		{Start: 0, End: 0, Text: "\t"},
		{Start: 3, End: 3, Text: "\t"},
		{Start: 6, End: 6, Text: "\t"},
	}))

	// The batch stayed in the buffer: Text and notifications wait for a sync
	// point while rendering reads the live content.
	assert.True(t, p.deferText, "still deferred after the batch")
	assert.False(t, p.splicing)
	assert.Equal(t, "aa\nbb\ncc", e.text)
	assert.Zero(t, changed)
	assert.True(t, p.deferredDirty)
	assert.Equal(t, "\taa\n\tbb\n\tcc", p.buf.String())

	got := e.SyncText()
	assert.Equal(t, "\taa\n\tbb\n\tcc", got)
	assert.Equal(t, 1, changed, "the sync point notifies once for the whole batch")

	// Still one undo step; history replay defers like any other edit.
	e.Undo()
	assert.Equal(t, "aa\nbb\ncc", p.buf.String())
	assert.Equal(t, "aa\nbb\ncc", e.SyncText())
	assert.False(t, e.undoStack.CanUndo())
}

func TestEntryApplyEdits_KeepsLazyFastPath(t *testing.T) {
	e, w := newLazyEntry(t, "aa\nbb\ncc")
	defer w.Close()
	p := e.textProvider()
	builds := p.lazyFullBuilds

	require.True(t, e.ApplyEdits([]TextEdit{
		{Start: 0, End: 0, Text: "\t"},
		{Start: 3, End: 4, Text: "B"},
	}))
	assert.Equal(t, "\taa\nBb\ncc", e.text)
	assert.False(t, p.deferText, "the batch left the entry undeferred")
	assert.False(t, p.splicing, "and out of its batch")

	// The identity chain survived the batch: subsequent edits stay incremental.
	e.cursorRow, e.cursorColumn = 0, 0
	e.TypedRune('x')
	e.Undo()
	e.Redo()
	assert.Equal(t, builds, p.lazyFullBuilds, "batch edits must not degrade to full rebuilds")
}

// allocated is the heap bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// scatteredInserts is n inserts of a character and a newline spread through
// a document of size runes, so each edit also adds a line.
func scatteredInserts(n, size int) []TextEdit {
	edits := make([]TextEdit, n)
	for i := range edits {
		at := (i + 1) * size / (n + 1)
		edits[i] = TextEdit{Start: at, End: at, Text: "x\n"}
	}
	return edits
}

// One batch builds the document string at most once, whatever its size, and
// so does replaying it: more edits do not cost more documents (#1851). Before,
// each splice built the whole string again, and each splice that added a rope
// chunk copied the chunk spine and its index, so 50 more edits into a 4 MB
// document cost 50 more documents. What an edit still costs is the chunk it
// rebuilds and its undo record, the same at any document size.
func TestEntryApplyEdits_BuildsTheDocumentOnce(t *testing.T) {
	doc := strings.Repeat(strings.Repeat("a", 49)+"\n", 80000) // 4,000,000 bytes
	size := len(doc)

	measure := func(n int) (apply, undo, redo uint64) {
		e, w := newLazyEntry(t, doc)
		defer w.Close()
		edits := scatteredInserts(n, size)
		apply = allocated(func() { require.True(t, e.ApplyEdits(edits)) })
		undo = allocated(e.Undo)
		redo = allocated(e.Redo)
		assert.Len(t, e.text, size+2*n, "the edits all landed")
		assert.Equal(t, 80000+n+1, e.LineCount())
		assert.True(t, e.textProvider().lazyCanEdit(), "the identity chain holds after the replay")
		return apply, undo, redo
	}

	a10, u10, r10 := measure(10)
	a60, u60, r60 := measure(60)
	t.Logf("10 edits: apply %d, undo %d, redo %d bytes; 60 edits: apply %d, undo %d, redo %d", a10, u10, r10, a60, u60, r60)
	for _, c := range []struct {
		name      string
		few, many uint64
	}{{"apply", a10, a60}, {"undo", u10, u60}, {"redo", r10, r60}} {
		assert.Less(t, c.many, c.few+uint64(size)/2, "%s: 50 more edits cost less than half a document more", c.name)
	}
}
