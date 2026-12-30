package render

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// FloatingFilterAccess is the interface the FloatingFilterRow needs from the
// DataGrid. Like the header, the row renders ALL visible columns (pinned + main
// + right) and shares the body's region geometry (RegionLayoutAccess) rather
// than the main-only ColumnCount/ColumnWidths.
type FloatingFilterAccess interface {
	RegionLayoutAccess
	// OnFloatingFilterChanged receives an absolute display-column index.
	OnFloatingFilterChanged(col int, text string)
}

// floatingFilterTexts is a grid that says what each column is filtered by, so
// the row's fields show a filter set elsewhere: restored from a saved state, or
// typed in the filter popup (#2074).
type floatingFilterTexts interface {
	FloatingFilterText(col int) string
}

// FloatingFilterRow renders inline filter Entry widgets below the column headers.
// Its columns share the body's region layout: the main band scrolls horizontally
// with the content while the pinned-left/right bands stay fixed.
type FloatingFilterRow struct {
	widget.BaseWidget

	grid     FloatingFilterAccess
	viewport *Viewport
	entries  []*widget.Entry
	// texts is the filter text each entry was last known to show.
	texts []string
}

// NewFloatingFilterRow creates a floating filter row.
func NewFloatingFilterRow(grid FloatingFilterAccess, viewport *Viewport) *FloatingFilterRow {
	f := &FloatingFilterRow{
		grid:     grid,
		viewport: viewport,
	}
	f.ExtendBaseWidget(f)
	return f
}

// Grid returns the grid the widget draws for.
func (f *FloatingFilterRow) Grid() FloatingFilterAccess { return f.grid }

// HoldsFocusable reports whether o is one of the row's filter entries.
func (f *FloatingFilterRow) HoldsFocusable(o any) bool {
	for _, e := range f.entries {
		if any(e) == o {
			return true
		}
	}
	return false
}

func (f *FloatingFilterRow) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	return &floatingFilterRenderer{row: f}
}

// syncTexts shows each column's filter text in its entry, when it is another
// than the entry was last known to show, without reporting it as typed.
func (f *FloatingFilterRow) syncTexts(colCount int) {
	grid, ok := f.grid.(floatingFilterTexts)
	if !ok {
		return
	}
	for col := range colCount {
		text := grid.FloatingFilterText(col)
		if text == f.texts[col] {
			continue
		}
		f.texts[col] = text
		e := f.entries[col]
		report := e.OnChanged()
		e.SetOnChanged(nil)
		e.SetText(text)
		e.SetOnChanged(report)
	}
}

type floatingFilterRenderer struct {
	row     *FloatingFilterRow
	objects []core.CanvasObject

	// bands lays the entries out in the body's three column bands, clipping the
	// scrolling main band so its entries cannot render — or receive pointer
	// events — outside the main region (shared with the header renderer).
	bands regionBands
}

func (r *floatingFilterRenderer) Layout(size geo.Size) {
	r.rebuild(size)
}

func (r *floatingFilterRenderer) MinSize() geo.Size {
	return geo.NewSize(0, 30)
}

func (r *floatingFilterRenderer) Refresh() {
	r.rebuild(r.row.Size())
}

func (r *floatingFilterRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *floatingFilterRenderer) Destroy() {}

func (r *floatingFilterRenderer) rebuild(size geo.Size) {
	grid := r.row.grid
	colCount := grid.HeaderColumnCount()

	// Ensure one entry per visible column. Each entry's OnChanged reports its own
	// absolute display-column index (stable for the entry's lifetime), which is
	// what OnFloatingFilterChanged expects.
	for len(r.row.entries) < colCount {
		absCol := len(r.row.entries)
		e := widget.NewEntry()
		e.SetPlaceHolder("Filter...")
		e.SetOnChanged(func(text string) {
			r.row.texts[absCol] = text
			grid.OnFloatingFilterChanged(absCol, text)
		})
		r.row.entries = append(r.row.entries, e)
		r.row.texts = append(r.row.texts, "")
	}
	r.row.syncTexts(colCount)

	// Lay the entries out in the three bands (pinned-left / clipped main /
	// pinned-right); the shared helper owns the geometry and the clip.
	place := func(absCol int, x, w float32, dst []core.CanvasObject) []core.CanvasObject {
		entry := r.row.entries[absCol]
		syncDisabled(entry, gridDisabled(grid))
		entry.Move(geo.NewPos(x, 0))
		entry.Resize(geo.NewSize(w, size.Height))
		return append(dst, entry)
	}
	r.objects = r.bands.layout(grid, size, place)
	theme.MatchScope(r.row, r.objects...) // see CellsRenderer.refreshCells (#758)
}
