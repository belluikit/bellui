package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Collapsing a column group and expanding it again put its columns back to
// their defs' widths, dropping the ones the user had dragged them to.
func TestDataGrid_CollapsedGroupKeepsWidths(t *testing.T) {
	inner := &ColumnDef{ColID: "in", Children: []*ColumnDef{{Field: "c", Width: 100}}}
	group := &ColumnDef{ColID: "g", Children: []*ColumnDef{{Field: "b", Width: 150}, inner}}
	g := resizeGrid(t, 600, []*ColumnDef{{Field: "a", Width: 150}, group})
	dragBorder(g, 1, 30)
	dragBorder(g, 2, 20)
	before := colWidths(g)
	assert.Equal(t, []float32{150, 180, 120}, before)

	g.ToggleColumnGroup("g")
	assert.Len(t, colWidths(g), 1)
	g.ResolveColumns() // while collapsed
	g.ToggleColumnGroup("g")
	assert.Equal(t, before, colWidths(g))

	g.CollapseAllGroups()
	g.ExpandAllGroups()
	assert.Equal(t, before, colWidths(g))

	// A column taken out of the defs is forgotten.
	group.Children = group.Children[:1]
	g.ResolveColumns()
	group.Children = append(group.Children, inner)
	g.ResolveColumns()
	assert.Equal(t, []float32{150, 180, 100}, colWidths(g))
}
