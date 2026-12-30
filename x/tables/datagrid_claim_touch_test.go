//go:build (ci || android || ios || mobile) && !wasm

// The page Scroll is Draggable only where bellui's scroller_mobile.go is
// built, and these tests are about which Draggable a touch drag reaches.

package tables

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/test/touch"

	"github.com/belluikit/bellui/x/tables/v2/render"
)

var (
	_ event.DragClaimer = (*DataGrid)(nil)
	_ event.DragClaimer = (*render.HeaderWidget)(nil)
)

// A 300x300 grid of 1000 rows at the top of a page 400 high whose content is
// 900 high (#1266): a swipe on the grid scrolls its body while the body can
// move that way, and the page once it cannot, from the body or the header.
func TestDataGrid_SwipeInAPageScrollsTheBodyThenThePage(t *testing.T) {
	g := newTestGrid(t, manyRows(1000), []*ColumnDef{{ColID: "n", Field: "n"}})
	rest := canvas.NewRectangle(color.Transparent)
	rest.SetMinSize(geo.NewSize(300, 600))
	page := container.NewVScroll(container.NewVBox(container.NewGridWrap(geo.NewSize(300, 300), g), rest))
	w := test.NewTempWindow(t, page)
	w.Resize(geo.NewSize(300, 400))
	page.Resize(geo.NewSize(300, 400))
	require.Equal(t, float32(300), g.Size().Height)
	h := touch.NewScreen(w.Canvas())

	body := geo.NewPos(40, g.HeaderHeight()+150)
	header := geo.NewPos(40, g.HeaderHeight()/2)

	h.Swipe(1, body, body.SubtractXY(0, 80))
	assert.Equal(t, float32(80), g.scrollContent.Offset().Y, "the body took the swipe")
	assert.Zero(t, page.Offset().Y, "the page did not")

	// At the body's end, the next upward swipe goes to the page.
	g.scrollContent.ScrollTo(geo.NewPos(0, 1e9))
	g.scrollContent.Scroll().Refresh()
	bottom := g.scrollContent.Offset().Y
	h.Swipe(2, body, body.SubtractXY(0, 80))
	assert.Equal(t, bottom, g.scrollContent.Offset().Y)
	assert.Equal(t, float32(80), page.Offset().Y, "the page took the swipe the body could not follow")

	// From the header too: it resizes columns only after a mouse press, so on
	// touch it leaves the swipe to the grid, which leaves it to the page.
	page.ScrollToTop()
	h.Swipe(3, header, header.SubtractXY(0, 60))
	assert.Equal(t, float32(60), page.Offset().Y, "a swipe on the header of a grid at its end scrolled the page")

	// Downward from the header, the body can move back, so it does.
	page.ScrollToTop()
	h.Swipe(4, header, header.AddXY(0, 60))
	assert.Equal(t, bottom-60, g.scrollContent.Offset().Y, "a swipe on the header scrolled the body")
	assert.Zero(t, page.Offset().Y)
}

// A disabled grid claims every drag and ignores it: nothing scrolls over it,
// as over a disabled List (#1251).
func TestDataGrid_DisabledClaimsEveryDrag(t *testing.T) {
	g := newTestGrid(t, manyRows(1000), []*ColumnDef{{ColID: "n", Field: "n"}})
	layOut(t, g)
	g.Disable()
	assert.True(t, g.ClaimsDrag(geo.Delta{DY: -20}))
	assert.True(t, g.ClaimsDrag(geo.Delta{DX: -20}))
	g.Enable()
	assert.True(t, g.ClaimsDrag(geo.Delta{DY: -20}), "an enabled grid at its top claims an upward drag")
	assert.False(t, g.ClaimsDrag(geo.Delta{DY: 20}), "and leaves a downward one to the page")
}
