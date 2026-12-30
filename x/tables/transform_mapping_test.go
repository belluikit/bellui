package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// A grid moved by a transform anchors the keyboard's context menu under the
// focused cell where it is drawn, not where layout put it (#1010).
func TestDataGrid_KeyboardContextMenuFollowsTransform(t *testing.T) {
	g := newTestGrid(t, manyRows(5), []*ColumnDef{{ColID: "n", Field: "n", Width: 120}})
	box := newShiftBox(geo.NewTranslation(40, 30), g)
	w := test.NewTempWindow(t, bellui.NewContainer(nil, box))
	w.Resize(geo.NewSize(400, 400))
	box.Resize(geo.NewSize(300, 300))
	g.Resize(geo.NewSize(250, 250))

	var anchor geo.Position
	g.SetOnCellContextMenu(func(_ CellID, at geo.Position) { anchor = at })
	g.currentFocus = CellID{Row: 1, Col: 0}
	g.contextMenuFocusedCell()
	require.NotZero(t, anchor, "no menu was asked for")

	pos, size := g.cellWidgetRect(CellID{Row: 1, Col: 0})
	laidOut := bellui.CurrentApp().Driver().AbsolutePositionForObject(g)
	assert.Equal(t, laidOut.AddXY(40, 30).Add(geo.NewPos(pos.X, pos.Y+size.Height)), anchor)
}
