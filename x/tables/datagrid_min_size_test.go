package tables

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// A VBox gives a grid the height SetMinSize set, where a Resize before
// layout is overwritten by the header-and-three-rows minimum (#1796,
// player#988).
func TestDataGridSetMinSizeHoldsInAVBox(t *testing.T) {
	data := []map[string]any{{"name": "a"}, {"name": "b"}}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "name", HeaderName: "Name"}})
	below := widget.NewLabel("below")
	box := container.NewVBox(g, below)

	g.Resize(geo.NewSize(400, 300))
	box.Resize(geo.NewSize(700, 900))
	natural := g.MinSize()
	if h := g.Size().Height; h != natural.Height || h >= 300 {
		t.Fatalf("without SetMinSize the grid is %v tall in a VBox (min %v), want its own minimum below 300 (the case this fixes)", h, natural.Height)
	}

	g.SetMinSize(geo.NewSize(0, 300))
	box.Resize(geo.NewSize(700, 901))
	if h := g.Size().Height; h != 300 {
		t.Errorf("after SetMinSize(0, 300) the grid is %v tall in a VBox, want 300", h)
	}
	if w := g.MinSize().Width; w != natural.Width {
		t.Errorf("min width = %v, want the grid's own %v kept for an axis left at 0", w, natural.Width)
	}
	if y := below.Position().Y; y < 300 {
		t.Errorf("the label below starts at %v, inside the grid's 300", y)
	}

	g.SetMinSize(geo.NewSize(0, 60))
	if h := g.MinSize().Height; h != 60 {
		t.Errorf("min height = %v after SetMinSize(0, 60), want 60: a smaller height is allowed", h)
	}
	g.SetMinSize(geo.Size{})
	if got := g.MinSize(); got != natural {
		t.Errorf("after SetMinSize(0, 0) MinSize = %v, want the grid's own %v", got, natural)
	}
}
