package tables

import (
	"image"
	"image/draw"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// The grid's popups sit in the window's overlays, outside any direction
// scope around the grid, so each takes the grid's directions as it opens:
// the layout one of an RTL scope and the text one of a first-strong scope
// inside it (#1744). The text one shows in the picture: a Latin text ending in
// punctuation is drawn otherwise where its direction is not that of its letters.
func TestDataGrid_PopUpsFollowScope(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	for name, open := range map[string]func(*DataGrid){
		"filter popup": func(g *DataGrid) { g.ShowFilterPopup(0, geo.NewPos(10, 10)) },
		"header context menu": func(g *DataGrid) {
			g.showHeaderContextMenu(&event.PointEvent{AbsolutePosition: geo.NewPos(10, 10)}, 0)
		},
		"row swipe menu": func(g *DataGrid) { require.True(t, g.showRowSwipeMenu(0, geo.NewPos(10, 60))) },
	} {
		t.Run(name, func(t *testing.T) {
			// picture is what the popup's first part looks like.
			picture := func(firstStrong bool) image.Image {
				data := []map[string]any{{"name": "Alice"}, {"name": "Bob"}}
				g := newTestGrid(t, data, []*ColumnDef{{Field: "name", HeaderName: "Name"}})
				g.SetTrailingSwipeActions(func(int) []RowSwipeAction { return []RowSwipeAction{{Label: "Delete!"}} })
				var inner core.CanvasObject = g
				if firstStrong {
					inner = container.NewDirectionScope(g, bellui.TextDirectionFirstStrong)
				}
				w := test.NewTempWindow(t, container.NewDirectionScope(inner, bellui.DirectionRTL))
				w.Resize(geo.NewSize(400, 300))
				c := w.Canvas()
				open(g)
				top := c.Overlays().Top()
				require.NotNil(t, top, "the popup is open")
				leaf := firstLeaf(t, top)
				assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(leaf), "the grid's layout direction")
				test.Frame(c)
				p, size := bellui.CurrentApp().Driver().AbsolutePositionForObject(leaf), leaf.Size()
				require.Positive(t, size.Height)
				out := image.NewNRGBA(image.Rect(0, 0, int(size.Width), int(size.Height)))
				draw.Draw(out, out.Bounds(), c.Capture(), image.Pt(int(p.X), int(p.Y)), draw.Src)
				return out
			}
			assert.False(t, samePixels(picture(false), picture(true)), "the popup's text took no direction from its letters")
			assert.True(t, samePixels(picture(true), picture(true)), "and nothing else tells the two apart")
		})
	}
}

func samePixels(a, b image.Image) bool { return reflect.DeepEqual(a, b) }

// firstLeaf is an object inside overlay: a popup's content, or a menu's first
// item.
func firstLeaf(t *testing.T, overlay core.CanvasObject) core.CanvasObject {
	t.Helper()
	switch o := overlay.(type) {
	case *widget.PopUp:
		return o.Content()
	case core.Widget: // a menu's overlay container
		for _, c := range drawnBy(o).Objects() {
			if m, ok := c.(*widget.PopUpMenu); ok && len(m.Items()) > 0 {
				return m.Items()[0]
			}
		}
	}
	t.Fatalf("no content in %T", overlay)
	return nil
}
