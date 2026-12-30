package render

import (
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// gapGrid is a fakeGrid whose display row gap is a moved row's empty slot.
type gapGrid struct {
	*fakeGrid
	gap int
}

func (g gapGrid) RowIsGap(row int) bool { return row == g.gap }

// The slot a moved row will land in is empty in both bands (#1593): its
// background, never drawn selected, and no cells. The rows around it keep
// theirs.
func TestBands_DrawAMovedRowsGapEmpty(t *testing.T) {
	test.NewTempApp(t)
	fg := &fakeGrid{rows: 10, cols: 3, pinnedLeft: 1, selected: map[cellKey]bool{{2, -1}: true}}
	g := gapGrid{fakeGrid: fg, gap: 2}
	vp := newOverlayViewport(fg, 400, 300)
	tc := ResolveThemeColors()

	cw := NewCellsWidget(g, vp, NewCellPool())
	cr := NewCellsRenderer(cw)
	cr.Refresh()
	rowsWithHosts := map[int]bool{}
	for _, h := range collectHosts(cr.objects) {
		rowsWithHosts[h.row] = true
	}
	if rowsWithHosts[2] {
		t.Error("the main band realized cells in the gap")
	}
	if !rowsWithHosts[1] || !rowsWithHosts[3] {
		t.Errorf("the rows around the gap lost their cells: %v", rowsWithHosts)
	}
	y2, h2 := vp.RowY(2)
	for _, o := range cr.objects {
		if r, ok := o.(*canvas.Rectangle); ok && r.Visible() && r.Position().Y == y2 && r.Size().Height == h2 && r.FillColor() == tc.Selection {
			t.Error("the gap's background is drawn selected")
		}
	}

	pw := NewPinnedCellsWidget(g, PinnedLeft, NewCellPool(), vp)
	pw.Resize(geo.NewSize(100, 300))
	pr := test.WidgetRenderer(pw).(*pinnedCellsRenderer)
	pr.Refresh()
	pinnedRows := map[int]bool{}
	for _, h := range pr.visible {
		pinnedRows[h.row] = true
	}
	if pinnedRows[2] {
		t.Error("the pinned band realized cells in the gap")
	}
	if !pinnedRows[1] || !pinnedRows[3] {
		t.Errorf("the pinned rows around the gap lost their cells: %v", pinnedRows)
	}
}

// detailGapGrid gives the gap row a detail band and content, as an expanded
// master row being moved has.
type detailGapGrid struct {
	gapGrid
	content core.CanvasObject
}

func (g detailGapGrid) DetailContent(row int) core.CanvasObject {
	if row == g.gap {
		return g.content
	}
	return nil
}

// A moved row with an expanded detail band leaves an empty slot as tall as
// it, band included, and the band's content does not show in it (#1596).
func TestBands_DrawAGapWithADetailBandEmpty(t *testing.T) {
	test.NewTempApp(t)
	fg := &fakeGrid{rows: 10, cols: 3, masterActive: true, masterExpanded: map[int]bool{2: true}}
	content := canvas.NewText("detail of the moved row", nil)
	g := detailGapGrid{gapGrid: gapGrid{fakeGrid: fg, gap: 2}, content: content}
	vp := newOverlayViewport(fg, 400, 300)
	tc := ResolveThemeColors()

	cw := NewCellsWidget(g, vp, NewCellPool())
	cr := NewCellsRenderer(cw)
	cr.Refresh()
	for _, o := range cr.objects {
		if o == core.CanvasObject(content) {
			t.Fatal("the gap shows the moved row's detail content")
		}
	}
	y2, h2 := vp.RowY(2)
	var full bool
	for _, o := range cr.objects {
		if r, ok := o.(*canvas.Rectangle); ok && r.Visible() && r.Position().Y == y2 && r.FillColor() == tc.Background {
			full = full || r.Size().Height == h2
		}
	}
	if !full {
		t.Error("the gap's background does not cover the row's full height, band included")
	}
}
