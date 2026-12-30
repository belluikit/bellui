package tables

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/x/tables/v2/cell"
)

// textsIn gathers the canvas texts under obj by their text, walking clips,
// containers and widgets' renderers.
func textsIn(obj core.CanvasObject, m map[string]*canvas.Text) {
	switch o := obj.(type) {
	case *container.Clip:
		textsIn(o.Content(), m)
	case *bellui.Container:
		for _, child := range o.Objects() {
			textsIn(child, m)
		}
	case *canvas.Text:
		if o.Text() != "" {
			m[o.Text()] = o
		}
	case core.Widget:
		for _, child := range drawnBy(o).Objects() {
			textsIn(child, m)
		}
	}
}

// A column's Align places its cells' text and its header's title (#1670):
// centred text and number cells and titles, and a column left at AlignAuto
// as before: a number at the end, its title at the start.
func TestDataGrid_ColumnAlign(t *testing.T) {
	data := []map[string]any{{"name": "Ana", "likes": 7, "plays": 42}}
	g := newTestGrid(t, data, []*ColumnDef{
		{Field: "name", HeaderName: "Name", Width: 120, Align: AlignCenter},
		{Field: "likes", HeaderName: "Likes", Type: ColumnNumber, Width: 80, Align: AlignCenter},
		{Field: "plays", HeaderName: "Plays", Type: ColumnNumber, Width: 80},
	})
	w := test.NewWindow(g)
	t.Cleanup(w.Close)
	w.Resize(geo.NewSize(400, 300))

	texts := map[string]*canvas.Text{}
	textsIn(g.headerWidget, texts)
	textsIn(g.cellsWidget, texts)
	checks := 0
	for text, want := range map[string]bellui.TextAlign{
		"Name": bellui.TextAlignCenter, "Likes": bellui.TextAlignCenter, "Plays": bellui.TextAlignLeading,
		"Ana": bellui.TextAlignCenter, "7": bellui.TextAlignCenter, "42": bellui.TextAlignTrailing,
	} {
		got, ok := texts[text]
		if !ok {
			t.Errorf("%q: not drawn", text)
			continue
		}
		if got.Alignment() != want {
			t.Errorf("%q: aligned %v, want %v", text, got.Alignment(), want)
		}
		checks++
	}
	if checks != 6 {
		t.Fatalf("checked %d texts, want 6", checks)
	}
}

// The alignment wrapper keeps what a screen reader hears: a number column's
// value is read as its renderer formats it.
func TestDataGrid_ColumnAlignKeepsTheReadValue(t *testing.T) {
	r := alignRenderer(&cell.NumberRenderer{Format: "%.1f"}, bellui.TextAlignCenter)
	tv, ok := r.(cell.AccessibleValueTexter)
	if !ok {
		t.Fatal("the wrapped number renderer lost its AccessibleValueTexter")
	}
	if got := tv.TextForValue(2.5); got != "2.5" {
		t.Errorf("read %q, want 2.5", got)
	}
	if _, ok := alignRenderer(plainRenderer{}, bellui.TextAlignCenter).(cell.AccessibleValueTexter); ok {
		t.Error("a wrapped renderer that has none gained an AccessibleValueTexter")
	}
}

// plainRenderer is a renderer with no AccessibleValueTexter.
type plainRenderer struct{}

func (plainRenderer) CreateCell() core.CanvasObject             { return canvas.NewText("", nil) }
func (plainRenderer) UpdateCell(core.CanvasObject, cell.Params) {}
