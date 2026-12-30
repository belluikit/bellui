package tables

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// setWidths gives g new defs for its columns a, b and c.
func setWidths(g *DataGrid, a, b, c float32) {
	g.SetColumnDefs([]*ColumnDef{{Field: "a", Width: a}, {Field: "b", Width: b}, {Field: "c", Width: c}})
	g.ResolveColumns()
}

func colWidths(g *DataGrid) []float32 {
	return g.visibleLayout().columnWidths()
}

func threeColumns(t *testing.T) *DataGrid {
	return resizeGrid(t, 600, []*ColumnDef{{Field: "a", Width: 150}, {Field: "b", Width: 150}, {Field: "c"}})
}

// A new def's width was ignored: every column whose ID was there before kept
// the width it had, so an app could set a column's width only once (#1655).
func TestDataGrid_NewDefWidth(t *testing.T) {
	g := threeColumns(t)
	setWidths(g, 90, 150, 0)
	assert.Equal(t, []float32{90, 150, 100}, colWidths(g), "the new width, and back to the default's")

	g.columnDefs[1].Width = 70 // the same def, changed in place
	g.ResolveColumns()
	assert.Equal(t, []float32{90, 70, 100}, colWidths(g))

	g.SetDefaultColDef(&DefaultColumnDef{Width: 60})
	g.ResolveColumns()
	assert.Equal(t, []float32{90, 70, 60}, colWidths(g), "a def with no width follows the default")
}

func TestDataGrid_NewDefWidthKeepsTheUsers(t *testing.T) {
	for name, drag := range map[string]func(*DataGrid){
		"the header's drag": func(g *DataGrid) { dragBorder(g, 1, 30) },
		"the grid's drag": func(g *DataGrid) {
			g.resizeCol, g.dragStartSize, g.dragStartPos = 1, 150, geo.NewPos(300, 5)
			g.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: geo.NewPos(330, 5)}})
			g.resizeCol = -1
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := threeColumns(t)
			drag(g)
			setWidths(g, 150, 150, 0)
			assert.Equal(t, []float32{150, 180, 100}, colWidths(g), "the same defs")
			setWidths(g, 90, 90, 0)
			assert.Equal(t, []float32{90, 180, 100}, colWidths(g), "new widths")
			setWidths(g, 80, 80, 0)
			assert.Equal(t, []float32{80, 180, 100}, colWidths(g), "and again")

			g.API().SetColumnWidth("b", 110)
			assert.Equal(t, []float32{80, 110, 100}, colWidths(g), "the app's own width replaces the user's")
			setWidths(g, 80, 70, 0)
			assert.Equal(t, []float32{80, 70, 100}, colWidths(g), "and the def's replaces it")
		})
	}
}

// Widths the app set itself last until its defs ask for others.
func TestDataGrid_APIWidths(t *testing.T) {
	g := threeColumns(t)
	dragBorder(g, 0, 10)
	g.API().SizeColumnsToFit()
	fit := colWidths(g)
	assert.NotEqual(t, []float32{160, 150, 100}, fit)
	setWidths(g, 150, 150, 0)
	assert.Equal(t, fit, colWidths(g), "the same defs")
	setWidths(g, 90, 150, 0)
	assert.Equal(t, []float32{90, fit[1], fit[2]}, colWidths(g), "a new width")
}

// A saved width is the user's where it is not the def's.
func TestDataGrid_NewDefWidthAfterGridState(t *testing.T) {
	g := threeColumns(t)
	dragBorder(g, 1, 30)
	state := g.API().GetGridState()

	g = threeColumns(t)
	g.API().SetGridState(state)
	assert.Equal(t, []float32{150, 180, 100}, colWidths(g))
	setWidths(g, 90, 90, 0)
	assert.Equal(t, []float32{90, 180, 100}, colWidths(g))
}
