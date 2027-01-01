package tables

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/tables/v2/cell"
)

func editCoverColumns() []*ColumnDef {
	return []*ColumnDef{
		{Field: "p", Width: 80, Pinned: PinLeft},
		{Field: "a", Width: 120},
		{Field: "b", Width: 120},
	}
}

// editPicture draws a grid whose edited cell holds value, with an empty editor.
func editPicture(t *testing.T, value string, col int) image.Image {
	t.Helper()
	field := []string{"p", "a", "b"}[col]
	data := []map[string]any{{"p": "1", "a": "2", "b": "3"}, {"p": "4", "a": "5", "b": "6"}}
	data[1][field] = value
	g := newTestGrid(t, data, editCoverColumns())
	w := test.NewTempWindow(t, g)
	w.Canvas().(test.WindowlessCanvas).SetScale(2)
	w.Resize(geo.NewSize(400, 200))
	g.StartEditing(CellID{Row: 1, Col: col})
	require.True(t, g.IsEditing())
	g.editWidget.(*cell.Entry).SetText("")
	return w.Canvas().Capture()
}

// What the edited cell holds makes no difference to the picture: nothing of it shows
// around or through its editor (#2290).
func TestDataGrid_EditorCoversTheCell(t *testing.T) {
	for col, band := range []string{"pinned", "main", "main"} {
		assert.Equal(t, editPicture(t, "", col), editPicture(t, "MMMMM", col), "column %d, %s", col, band)
	}
}

// shownCellTexts are the texts of g's cells that are drawn.
func shownCellTexts(t *testing.T, g *DataGrid) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	walkGridTree(t, g, func(o core.CanvasObject) {
		if text, ok := o.(*canvas.Text); ok && text.Visible() {
			got[text.Text()] = true
		}
	})
	return got
}

// Only the edited cell goes, it keeps its value for a screen reader, follows the edit
// through a sort, and is back when the edit ends, however it ends.
func TestDataGrid_EditedCellHiddenOnlyWhileEdited(t *testing.T) {
	data := []map[string]any{{"p": "p0", "a": "a2", "b": "b0"}, {"p": "p1", "a": "a1", "b": "b1"}}
	g := newTestGrid(t, data, editCoverColumns())
	w := test.NewTempWindow(t, g)
	w.Resize(geo.NewSize(400, 200))
	shown := func(edited string) {
		t.Helper()
		got := shownCellTexts(t, g)
		for _, text := range []string{"p0", "a2", "b0", "p1", "a1", "b1"} {
			assert.Equal(t, text != edited, got[text], "%s, with %q edited", text, edited)
		}
	}
	shown("")

	g.StartEditing(CellID{Row: 0, Col: 1})
	g.editWidget.(*cell.Entry).SetText("typed")
	shown("a2")
	var values []string
	walkGridTree(t, g, func(o core.CanvasObject) {
		if a, ok := o.(core.Accessible); ok && a.AccessibleRole() == core.RoleTableCell && o.Visible() {
			values = append(values, a.AccessibleLabel())
		}
	})
	assert.Contains(t, values, "a2", "a screen reader still finds the value")

	g.cycleSortColumn("a", defaultSortingOrder)
	require.True(t, g.IsEditing())
	require.Equal(t, 1, g.editingCell.Row, "the sort moved the edited row")
	shown("a2")
	g.StopEditing()
	shown("")

	g.StartEditing(CellID{Row: 0, Col: 0})
	g.editWidget.(*cell.Entry).SetText("typed")
	shown("p1")
	g.editWidget.(*cell.Entry).SetText("p1")
	g.CommitEditing()
	shown("")
}
