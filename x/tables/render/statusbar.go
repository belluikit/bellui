package render

import (
	"fmt"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// StatusBarAccess is the interface the StatusBar needs from the DataGrid.
type StatusBarAccess interface {
	RowCount() int
	TotalRowCount() int
	SelectedRowCount() int
	CurrentPage() int
	PageCount() int
	IsPaginated() bool
}

// StatusBar is a bottom bar showing row count, selection, and pagination info.
type StatusBar struct {
	widget.BaseWidget

	grid StatusBarAccess
}

// NewStatusBar creates a new status bar.
func NewStatusBar(grid StatusBarAccess) *StatusBar {
	sb := &StatusBar{grid: grid}
	sb.ExtendBaseWidget(sb)
	return sb
}

// Grid returns the grid the widget draws for.
func (sb *StatusBar) Grid() StatusBarAccess { return sb.grid }

func (sb *StatusBar) CreateRenderer() core.WidgetRenderer {
	sb.ExtendBaseWidget(sb)
	r := &statusBarRenderer{
		bar:   sb,
		label: canvas.NewText("", nil),
		bg:    canvas.NewRectangle(nil),
	}
	// The bar draws from its first frame: the grid lays it out but refreshes it
	// only from its own Refresh, so a renderer that waited for a Refresh drew
	// nothing until then (#1500).
	r.objects = []core.CanvasObject{r.bg, r.label}
	r.update()
	return r
}

type statusBarRenderer struct {
	bar     *StatusBar
	label   *canvas.Text
	bg      *canvas.Rectangle
	objects []core.CanvasObject
}

func (r *statusBarRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	r.label.Move(geo.NewPos(8, 2))
	r.label.Resize(geo.NewSize(size.Width-16, size.Height-4))
}

func (r *statusBarRenderer) MinSize() geo.Size {
	return geo.NewSize(100, 24)
}

func (r *statusBarRenderer) Refresh() {
	r.update()
}

// update sets the colours and the text from the grid's current state.
func (r *statusBarRenderer) update() {
	tc := resolveColors(r.bar.grid)
	r.bg.SetFillColor(tc.HeaderBg)
	r.label.SetColor(tc.Foreground)

	grid := r.bar.grid
	text := fmt.Sprintf("%d rows", grid.RowCount())

	total := grid.TotalRowCount()
	if total != grid.RowCount() {
		text = fmt.Sprintf("%d of %d rows", grid.RowCount(), total)
	}

	selected := grid.SelectedRowCount()
	if selected > 0 {
		text += fmt.Sprintf("  |  %d selected", selected)
	}

	if grid.IsPaginated() {
		text += fmt.Sprintf("  |  Page %d of %d", grid.CurrentPage()+1, grid.PageCount())
	}

	r.label.SetText(text)
	r.label.SetTextSize(11)
}

func (r *statusBarRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *statusBarRenderer) Destroy() {}
