package render

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// ScrollTo past the last row stops there, and that is the last the grid hears.
func TestScrollContainer_ScrollToTellsWhereItStopped(t *testing.T) {
	test.NewTempApp(t)
	vp := &Viewport{TotalRows: 100, TotalCols: 1, ColWidths: []float32{100}, DefaultRowHeight: 20}
	vp.RecomputeColPositions()
	vp.RecomputeRowPositions()
	sc := NewScrollContainer(NewCellsWidget(&fakeGrid{rows: 100, cols: 1}, vp, NewCellPool()))
	sc.Scroll.Resize(geo.NewSize(100, 200))
	var told []geo.Position
	sc.SetOnScrolled(func(p geo.Position) { told = append(told, p) })

	end := geo.NewPos(0, vp.ContentSize().Height-200)
	sc.ScrollTo(geo.NewPos(0, 1e6))
	assert.Equal(t, end, sc.Offset())
	require.NotEmpty(t, told)
	assert.Equal(t, end, told[len(told)-1])

	told = nil
	sc.ScrollTo(end)
	assert.Empty(t, told, "it is there already")

	sc.ScrollTo(geo.NewPos(0, 40))
	assert.Equal(t, []geo.Position{geo.NewPos(0, 40)}, told, "once, where nothing stops it")
}
