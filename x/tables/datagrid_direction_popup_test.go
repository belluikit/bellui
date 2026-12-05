package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/lang"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// The grid's popups sit in the window's overlays, outside any direction
// scope around the grid, so each takes the grid's directions as it opens:
// the layout one of an RTL scope and the text one of a first-strong scope
// inside it (#1744).
func TestDataGrid_PopUpsFollowScope(t *testing.T) {
	data := []map[string]any{{"name": "Alice"}, {"name": "Bob"}}
	g := newTestGrid(t, data, []*ColumnDef{{Field: "name", HeaderName: "Name"}})
	lang.SetLocaleForTests(t, "en-US")
	g.TrailingSwipeActions = func(int) []RowSwipeAction { return []RowSwipeAction{{Label: "Delete"}} }
	inner := container.NewDirectionScope(g, bellui.TextDirectionFirstStrong)
	w := test.NewTempWindow(t, container.NewDirectionScope(inner, bellui.DirectionRTL))
	w.Resize(geo.NewSize(400, 300))
	c := w.Canvas()

	for name, open := range map[string]func(){
		"filter popup":        func() { g.ShowFilterPopup(0, geo.NewPos(10, 10)) },
		"header context menu": func() { g.showHeaderContextMenu(&event.PointEvent{AbsolutePosition: geo.NewPos(10, 10)}, 0) },
		"row swipe menu":      func() { require.True(t, g.showRowSwipeMenu(0, geo.NewPos(10, 60))) },
	} {
		t.Run(name, func(t *testing.T) {
			open()
			top := c.Overlays().Top()
			require.NotNil(t, top, "the popup is open")
			defer c.Overlays().Remove(top)
			obj := firstLeaf(t, top)
			assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(obj), "the grid's layout direction")
			assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(obj), "and its text direction")
		})
	}
}

// firstLeaf is an object inside overlay: a popup's content, or a menu's first
// item.
func firstLeaf(t *testing.T, overlay core.CanvasObject) core.CanvasObject {
	t.Helper()
	switch o := overlay.(type) {
	case *widget.PopUp:
		return o.Content
	case core.Widget: // a menu's overlay container
		for _, c := range test.TempWidgetRenderer(t, o).Objects() {
			if m, ok := c.(*widget.PopUpMenu); ok && len(m.Items) > 0 {
				return m.Items[0]
			}
		}
	}
	t.Fatalf("no content in %T", overlay)
	return nil
}
