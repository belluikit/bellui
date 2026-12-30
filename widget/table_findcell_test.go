package widget

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// findCellByWalking is the walk findX and findY did before #1831: one step
// per cell before the target.
func findCellByWalking(i int, size, padding float32, custom map[int]float32) (offset, length float32) {
	for j := 0; j <= i; j++ {
		if length > 0 {
			offset += length + padding
		}
		length = size
		if l, ok := custom[j]; ok {
			length = l
		}
	}
	return offset, length
}

// findCell gives the walk's answer, including for cells with no length,
// which take no padding. With no custom size it gets there without the walk
// (#1831).
func TestFindCell_MatchesTheWalk(t *testing.T) {
	r := rand.New(rand.NewPCG(1831, 1))
	for trial := 0; trial < 500; trial++ {
		size := float32(r.IntN(40))
		padding := float32(r.IntN(8))
		custom := map[int]float32{}
		for n := r.IntN(6); n > 0 && trial%3 != 0; n-- { // a third have none
			custom[r.IntN(60)] = float32(r.IntN(3)) * float32(r.IntN(50)) // some zero
		}
		for i := -1; i < 64; i++ {
			wantOff, wantLen := findCellByWalking(i, size, padding, custom)
			gotOff, gotLen := findCell(i, size, padding, custom)
			if math.Abs(float64(gotOff-wantOff)) > 1e-3 || gotLen != wantLen {
				t.Fatalf("cell %d (size %v, padding %v, custom %v): got (%v, %v), want (%v, %v)",
					i, size, padding, custom, gotOff, gotLen, wantOff, wantLen)
			}
		}
	}
}

// With no custom size, a cell is where visibleRowHeights draws it,
// float32(i) × (size + padding), even a million rows down, where the walk's
// float32 sum had drifted by thousands of pixels (#1831).
func TestFindCell_FarDownIsWhereTheRendererDrawsIt(t *testing.T) {
	const size, padding = 30, 4
	const i = 999_999
	off, _ := findCell(i, size, padding, nil)
	if want := float32(i) * (size + padding); off != want {
		t.Errorf("row %d is at %v, want %v", i, off, want)
	}
}

// ScrollTo a row far down a long table shows that row. The walk's drift put
// the view hundreds of rows away from it (#1831).
func TestTable_ScrollToFarDownShowsTheRow(t *testing.T) {
	test.NewTempApp(t)
	const rows = 1_000_000
	tb := NewTable(func() (int, int) { return rows, 2 },
		func() core.CanvasObject { return NewLabel("cell") },
		func(TableCellID, core.CanvasObject) {})
	w := test.NewTempWindow(t, tb)
	w.Resize(geo.NewSize(300, 300))

	target := TableCellID{Row: rows - 1000, Col: 0}
	tb.ScrollTo(target)
	_, _, minRow, maxRow := tb.visibleRowHeights(tb.templateSize().Height, rows)
	if target.Row < minRow || target.Row >= maxRow {
		t.Errorf("after ScrollTo row %d the visible rows are %d to %d", target.Row, minRow, maxRow-1)
	}
}
