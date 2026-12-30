package tables

import (
	"slices"

	"github.com/belluikit/bellui/v2/geo"
)

// Flex columns (#1659): a main-band column whose def has Flex > 0 takes a
// share of the width the band has left, by its factor, so a grid can have
// fixed columns and one that fills the rest at any width. The share is worked
// out in layout, from the grid's own width, so it follows the window.

// applyFlex sizes the main band's flex columns for a grid of the given size, and
// reports whether any width changed. The band's content is the checkbox
// column, then each column's width with the cell padding between two columns
// (render.Viewport.ContentSize); the space it may fill is the grid's width
// less the pinned bands, as bandAnchors places them. Each flex column stays
// within its def's MinWidth and MaxWidth, and one held at a bound leaves its
// share to the others. When even the minimums don't fit, the band is wider
// than the grid and scrolls, as a band of fixed columns does. A column the
// user dragged, or the app sized with SetColumnWidth, keeps that width.
// Pinned columns don't flex.
func (g *DataGrid) applyFlex(size geo.Size) bool {
	layout := g.visibleLayout()
	pad := g.cellPadding()
	var flex []*resolvedColumn
	left := size.Width - g.selectionColumnWidth()
	if w := layout.pinnedLeftWidth(pad); w > 0 {
		left -= w + pad
	}
	if w := layout.pinnedRightWidth(pad); w > 0 {
		// pinned-right keeps clear of the vertical bar's gutter (#1257)
		left -= w + pad + g.vScrollGutter(size)
	}
	// the gap after the last column, for the vertical scrollbar (#1672)
	left -= g.mainTrailingGap()
	for i, col := range layout.main {
		if i > 0 {
			left -= pad
		}
		if col.def.Flex > 0 && !col.userSized && !col.appSized {
			flex = append(flex, col)
			continue
		}
		left -= col.width
	}
	if len(flex) == 0 {
		return false
	}
	// Share what's left by factor; a column its bound holds takes its bound
	// and leaves the rest to the others, until every share is within bounds.
	sized := make(map[*resolvedColumn]float32, len(flex))
	for open := flex; len(open) > 0; {
		total := float32(0)
		for _, col := range open {
			total += col.def.Flex
		}
		var still []*resolvedColumn
		held := false
		for _, col := range open {
			w := left * col.def.Flex / total
			switch d := col.def; {
			case d.MinWidth > 0 && w < d.MinWidth:
				sized[col], held = d.MinWidth, true
			case d.MaxWidth > 0 && w > d.MaxWidth:
				sized[col], held = d.MaxWidth, true
			default:
				sized[col] = w
				still = append(still, col)
			}
		}
		if !held {
			break
		}
		for col, w := range sized {
			if !slices.Contains(still, col) && slices.Contains(open, col) {
				left -= w
			}
		}
		open = still
	}
	changed := false
	for _, col := range flex {
		w := sized[col]
		if w < 0 {
			w = 0
		}
		if col.width != w {
			col.width, changed = w, true
		}
	}
	return changed
}
