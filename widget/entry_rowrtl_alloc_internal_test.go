package widget

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// heapAllocated is the heap bytes f allocates.
func heapAllocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// A caret move or a keystroke in a large entry reads the caret's row, not the
// whole document: asking whether a row may hold right-to-left text converted
// the document's one segment to runes, four bytes a character, several times
// per keystroke (#1901). In a right-to-left UI every row may reorder, so the
// row's styled runs are read too, and they came from the same conversion.
func TestEntry_RowDirectionReadsTheRowOnly(t *testing.T) {
	doc := strings.Repeat(strings.Repeat("a", 49)+"\n", 20000) // 1,000,000 bytes
	for _, locale := range []string{"en-US", "ar"} {
		t.Run(locale, func(t *testing.T) {
			lang.SetLocaleForTests(t, locale)
			if locale == "ar" {
				bellui.SetLayoutDirection(bellui.DirectionRTL)
				t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
			}
			require.Equal(t, locale == "ar", lang.IsRTLDirection(), "the UI direction under test")
			e := NewMultiLineEntry()
			e.SetText(doc)
			w := test.NewWindow(e)
			defer w.Close()
			w.Resize(geo.NewSize(400, 300))
			p := e.textProvider()
			p.updateRowBounds()
			require.True(t, p.lazyCanEdit(), "the lazy path is in use, or this tests nothing")
			e.CursorRow, e.CursorColumn = 100, 3
			e.TypedRune('x')

			moved := heapAllocated(func() {
				e.CursorRow = 200
				e.CursorPosition()
				e.Refresh()
			})
			assert.Less(t, moved, uint64(len(doc))/4, "a caret move allocates far less than the document")

			typed := heapAllocated(func() { e.TypedRune('y') })
			// a keystroke still builds the document string once (Entry.Text)
			assert.Less(t, typed, uint64(len(doc))*3/2, "a keystroke allocates about one document")
			t.Logf("%s: caret move %d bytes, keystroke %d bytes", locale, moved, typed)
		})
	}
}

// Read from the buffer, a row of Arabic deep in a large document still reports
// right-to-left text, and its neighbours do not; so does a row typed under
// DeferTextSync, which the segment's text does not hold yet.
func TestEntry_RowHasRTLFromTheBuffer(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	lines := make([]string, 20000)
	for i := range lines {
		lines[i] = strings.Repeat("a", 49)
	}
	lines[150] = "abc مرحبا def"
	e := NewMultiLineEntry()
	e.DeferTextSync = true
	e.SetText(strings.Join(lines, "\n"))
	w := test.NewWindow(e)
	defer w.Close()
	w.Resize(geo.NewSize(400, 300))
	p := e.textProvider()
	p.updateRowBounds()
	require.True(t, p.lazyCanEdit(), "the lazy path is in use, or this tests nothing")

	assert.True(t, p.rowHasRTL(p.rowBoundary(150)))
	assert.False(t, p.rowHasRTL(p.rowBoundary(149)))
	assert.False(t, p.rowHasRTL(p.rowBoundary(151)))

	e.CursorRow, e.CursorColumn = 300, 0
	e.TypedRune('ש')
	require.True(t, p.deferredDirty, "typed into the buffer, not yet the text")
	assert.True(t, p.rowHasRTL(p.rowBoundary(300)), "the deferred edit is seen")
}
