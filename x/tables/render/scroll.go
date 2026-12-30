package render

import (
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
)

// ScrollContainer wraps a CellsWidget in a Bellui scroll container.
// It exposes the OnScrolled callback for viewport updates.
type ScrollContainer struct {
	scroll *container.Scroll
	cells  *CellsWidget

	onScrolled func(geo.Position)
	moving     bool    // ScrollTo is moving it, and tells of it itself
	keeping    bool    // the offset is moving with the cells' leading edge
	keptY      float32 // the vertical offset while it is
}

// NewScrollContainer creates a scroll container wrapping the cells widget.
// The scroll handles both directions but the vertical scrollbar position
// is managed by the DataGrid layout.
func NewScrollContainer(cells *CellsWidget) *ScrollContainer {
	scroll := container.NewScroll(cells)
	sc := &ScrollContainer{
		scroll: scroll,
		cells:  cells,
	}
	cells.scroller = sc
	scroll.SetOnScrolled(func(pos geo.Position) {
		if !sc.moving && (!sc.keeping || pos.Y != sc.keptY) {
			sc.tell(pos)
		}
	})
	return sc
}

// keepLeadingOffset keeps the scroll's distance from the cells' leading edge
// when they change width. Right to left that edge is the right one, where
// column 0 is, so the cells grow and shrink at their left end, and the Scroll,
// which measures its offset from the left, must move by as much (#779). The
// grid's offset, ScrollOffsetX, is measured from the leading edge, so it stays
// as it is and the grid is not told, unless the cells also became too short for
// the vertical offset. The Scroll resizes the cells in its layout,
// in its own direction.
func (sc *ScrollContainer) keepLeadingOffset() {
	if !lang.IsRTLDirection() || sc.cells.grid == nil {
		return
	}
	far := sc.cells.Size().Width - sc.scroll.Size().Width
	defer func(was bool) { sc.keeping = was }(sc.keeping)
	sc.keeping, sc.keptY = true, sc.scroll.Offset().Y
	sc.scroll.ScrollToOffset(geo.NewPos(geo.Max(0, far-sc.cells.grid.ScrollOffsetX()), sc.keptY))
}

// Scroll returns the scroll container around the cells.
func (sc *ScrollContainer) Scroll() *container.Scroll { return sc.scroll }

// SetOnScrolled sets the callback invoked when the scroll position changes.
func (sc *ScrollContainer) SetOnScrolled(fn func(pos geo.Position)) {
	sc.onScrolled = fn
}

// ScrollTo scrolls to the given position, as far as the cells go, and calls the
// OnScrolled callback if that is another one.
//
// The callback comes before the Scroll moves, as moving lays the cells out, and
// that keeps them where the grid says it is (keepLeadingOffset). It comes again
// when the Scroll ends up elsewhere: at the last row, or right to left with
// cells of another width.
func (sc *ScrollContainer) ScrollTo(pos geo.Position) {
	if sc.scroll.Offset() == pos {
		return
	}
	sc.tell(pos)
	sc.moving = true
	sc.scroll.ScrollToOffset(pos)
	sc.moving = false
	if at := sc.scroll.Offset(); at != pos {
		sc.tell(at)
	}
}

func (sc *ScrollContainer) tell(pos geo.Position) {
	if sc.onScrolled != nil {
		sc.onScrolled(pos)
	}
}

// Offset returns the current scroll offset.
func (sc *ScrollContainer) Offset() geo.Position {
	return sc.scroll.Offset()
}
