//go:build accessibility && !wasm

package mobile

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// nodesOfRole returns the gathered nodes with the given wire role.
func nodesOfRole(nodes []mobileA11yNode, role int) []mobileA11yNode {
	var out []mobileA11yNode
	for _, n := range nodes {
		if n.role == role {
			out = append(out, n)
		}
	}
	return out
}

// textLabels returns the labels of the plain-text nodes.
func textLabels(nodes []mobileA11yNode) []string {
	var out []string
	for _, n := range nodes {
		if n.role == mobileRoleText {
			out = append(out, n.label)
		}
	}
	return out
}

// A touched table cell reads its text (#1965). The cell takes the text of the
// label inside it, and the label is no stop of its own, so swiping reads each
// text once.
func TestMobileA11yGather_TableCellReadsItsText(t *testing.T) {
	w := newA11yTestWindow(t)
	table := widget.NewTable(
		func() (int, int) { return 3, 2 },
		func() core.CanvasObject { return widget.NewLabel("template") },
		func(id widget.TableCellID, o core.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("r%dc%d", id.Row, id.Col))
		})
	w.SetContent(table)
	w.Resize(geo.NewSize(400, 400))

	nodes, _ := w.mobileA11yGather()
	cells := nodesOfRole(nodes, mobileRoleCell)
	require.Len(t, cells, 6)
	var got []string
	for _, c := range cells {
		got = append(got, c.label)
	}
	assert.Equal(t, []string{"r0c0", "r0c1", "r1c0", "r1c1", "r2c0", "r2c1"}, got)
	assert.Empty(t, textLabels(nodes), "a cell's text is read once, by the cell")
}

func TestMobileA11yGather_ListRowReadsItsText(t *testing.T) {
	w := newA11yTestWindow(t)
	list := widget.NewList(
		func() int { return 3 },
		func() core.CanvasObject { return widget.NewLabel("template") },
		func(id widget.ListItemID, o core.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("item %d", id))
		})
	w.SetContent(list)
	w.Resize(geo.NewSize(300, 400))

	nodes, _ := w.mobileA11yGather()
	rows := nodesOfRole(nodes, mobileRoleListItem)
	require.Len(t, rows, 3)
	for i, r := range rows {
		assert.Equal(t, fmt.Sprintf("item %d", i), r.label)
	}
	assert.Empty(t, textLabels(nodes), "a row's text is read once, by the row")
}

func TestMobileA11yGather_GridWrapItemReadsItsText(t *testing.T) {
	w := newA11yTestWindow(t)
	grid := widget.NewGridWrap(
		func() int { return 2 },
		func() core.CanvasObject { return widget.NewLabel("template") },
		func(id widget.GridWrapItemID, o core.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("tile %d", id))
		})
	w.SetContent(grid)
	w.Resize(geo.NewSize(400, 400))

	nodes, _ := w.mobileA11yGather()
	items := nodesOfRole(nodes, mobileRoleListItem)
	require.Len(t, items, 2)
	assert.Equal(t, "tile 0", items[0].label)
	assert.Equal(t, "tile 1", items[1].label)
	assert.Empty(t, textLabels(nodes))
}

func TestMobileA11yGather_TreeRowReadsItsText(t *testing.T) {
	w := newA11yTestWindow(t)
	tree := widget.NewTreeWithStrings(map[string][]string{
		"":      {"Fruit"},
		"Fruit": {"Apple"},
	})
	tree.OpenBranch("Fruit")
	w.SetContent(tree)
	w.Resize(geo.NewSize(300, 400))

	nodes, _ := w.mobileA11yGather()
	rows := nodesOfRole(nodes, mobileRoleTreeItem)
	require.Len(t, rows, 2)
	assert.Equal(t, "Fruit", rows[0].label)
	assert.Equal(t, "Apple", rows[1].label)
	assert.Empty(t, textLabels(nodes))
}

// Several texts in one cell are read in order, and a button or checkbox in
// the cell stays a stop of its own, with its own name.
func TestMobileA11yGather_CellKeepsItsControls(t *testing.T) {
	w := newA11yTestWindow(t)
	table := widget.NewTable(
		func() (int, int) { return 1, 1 },
		func() core.CanvasObject {
			return container.NewHBox(widget.NewLabel("Invoice"), widget.NewLabel("12"),
				widget.NewButton("Open", nil), widget.NewCheck("Paid", nil))
		},
		func(widget.TableCellID, core.CanvasObject) {})
	w.SetContent(table)
	w.Resize(geo.NewSize(600, 300))

	nodes, _ := w.mobileA11yGather()
	cells := nodesOfRole(nodes, mobileRoleCell)
	require.Len(t, cells, 1)
	assert.Equal(t, "Invoice, 12", cells[0].label)
	assert.Empty(t, textLabels(nodes))
	buttons := nodesOfRole(nodes, mobileRoleButton)
	require.Len(t, buttons, 1)
	assert.Equal(t, "Open", buttons[0].label)
	checks := nodesOfRole(nodes, mobileRoleCheckbox)
	require.Len(t, checks, 1)
	assert.Equal(t, "Paid", checks[0].label)
}

// A label outside any cell or row is still a stop of its own.
func TestMobileA11yGather_TextOutsideACellStays(t *testing.T) {
	w := newA11yTestWindow(t)
	w.SetContent(container.NewVBox(widget.NewLabel("Heading text"), widget.NewButton("Go", nil)))
	w.Resize(geo.NewSize(300, 300))

	nodes, _ := w.mobileA11yGather()
	assert.Equal(t, []string{"Heading text"}, textLabels(nodes))
}

// Text inside a container with a role of its own, such as a card, is read by
// the cell too, and only by the cell.
func TestMobileA11yGather_CellReadsTextInsideACard(t *testing.T) {
	w := newA11yTestWindow(t)
	list := widget.NewList(
		func() int { return 1 },
		func() core.CanvasObject {
			return widget.NewCard("", "", container.NewVBox(widget.NewLabel("Ada"), widget.NewLabel("Engineer")))
		},
		func(widget.ListItemID, core.CanvasObject) {})
	w.SetContent(list)
	w.Resize(geo.NewSize(300, 400))

	nodes, _ := w.mobileA11yGather()
	rows := nodesOfRole(nodes, mobileRoleListItem)
	require.Len(t, rows, 1)
	assert.Equal(t, "Ada, Engineer", rows[0].label)
	assert.Empty(t, textLabels(nodes), "the card's texts are read once, by the row")
}

// nestedItem is an item with a label inside, standing in for a list placed
// inside a table cell.
type nestedItem struct {
	widget.BaseWidget
	text, name string
}

func (n *nestedItem) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewLabel(n.text))
}
func (n *nestedItem) AccessibleRole() core.AccessibleRole { return core.RoleListItem }
func (n *nestedItem) AccessibleLabel() string             { return n.name }

// The search for a cell's text stops at an element with a role of its own: an
// item nested in the cell keeps its text, and the cell takes only its own.
func TestMobileA11yGather_CellLeavesANestedItemsText(t *testing.T) {
	w := newA11yTestWindow(t)
	table := widget.NewTable(
		func() (int, int) { return 1, 1 },
		func() core.CanvasObject {
			inner := &nestedItem{text: "inner"}
			inner.ExtendBaseWidget(inner)
			return container.NewVBox(widget.NewLabel("outer"), inner)
		},
		func(widget.TableCellID, core.CanvasObject) {})
	w.SetContent(table)
	w.Resize(geo.NewSize(400, 400))

	nodes, _ := w.mobileA11yGather()
	cells := nodesOfRole(nodes, mobileRoleCell)
	require.Len(t, cells, 1)
	assert.Equal(t, "outer", cells[0].label)
	items := nodesOfRole(nodes, mobileRoleListItem)
	require.Len(t, items, 1)
	assert.Equal(t, "inner", items[0].label)
}

// An item that names itself keeps its name; only an unnamed one is named by
// its text.
func TestMobileA11yGather_NamedItemKeepsItsName(t *testing.T) {
	w := newA11yTestWindow(t)
	item := &nestedItem{text: "inside", name: "Own name"}
	item.ExtendBaseWidget(item)
	w.SetContent(container.NewVBox(item))
	w.Resize(geo.NewSize(300, 300))

	nodes, _ := w.mobileA11yGather()
	items := nodesOfRole(nodes, mobileRoleListItem)
	require.Len(t, items, 1)
	assert.Equal(t, "Own name", items[0].label)
}
