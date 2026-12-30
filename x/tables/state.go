package tables

import (
	"fmt"
	"maps"
	"slices"

	"github.com/belluikit/bellui/v2/core"
)

// GridState represents the serializable state of a DataGrid for save/restore.
//
// It leaves out what the grid can't save, or an app can read and set itself:
//   - a filter set with [GridAPI.SetColumnFilter], which is a func;
//   - the quick filter ([GridAPI.GetQuickFilter]), which the app's own search
//     field usually sets;
//   - the scroll position ([DataGrid.GetScrollOffset]), which counts only once
//     the grid is laid out;
//   - which column the rows are grouped by ([GridAPI.SetRowGroupColumn]) and
//     which column groups are collapsed ([DataGrid.IsGroupCollapsed]);
//   - which detail rows are expanded, unless [MasterDetailConfig.RowID] names
//     them.
type GridState struct {
	Columns    []ColumnState `json:"columns"`
	SortModel  []SortItem    `json:"sortModel,omitempty"`
	PageNumber int           `json:"pageNumber,omitempty"`

	// CollapsedRowGroups lists the collapsed row groups by key, the key
	// [GridAPI.ToggleGroup] takes, sorted. It is nil when the rows aren't
	// grouped, and restoring nil leaves the groups as they are, so a state
	// saved before this field existed changes none. An empty list expands
	// every group.
	//
	// Since: 1.19
	CollapsedRowGroups []string `json:"collapsedRowGroups,omitzero"`

	// TextFilters holds the text the user filters each column by, typed in the
	// filter popup or the floating filter row, by column ID. Restoring nil
	// leaves the filters as they are, so a state saved before this field
	// existed changes none. An empty map clears the text filters, and leaves
	// those set with [GridAPI.SetColumnFilter].
	//
	// Since: 1.19
	TextFilters map[string]string `json:"textFilters,omitzero"`

	// ExpandedTreeNodes lists the expanded tree nodes, sorted: the text, as
	// [fmt.Sprint] writes it, of the ID that the getID of [GridAPI.SetTreeData]
	// returns. It is nil without tree data. Restoring nil leaves the nodes as
	// they are, and an empty list collapses every node. The rows must be there
	// when it is restored: a node whose row isn't stays collapsed.
	//
	// Since: 1.19
	ExpandedTreeNodes []string `json:"expandedTreeNodes,omitzero"`

	// ExpandedDetails lists the rows whose detail is expanded, sorted, by
	// [MasterDetailConfig.RowID]; it is nil without one. Restoring nil leaves
	// the details as they are, and an empty list collapses every detail. The
	// rows must be there when it is restored, as for ExpandedTreeNodes.
	//
	// Since: 1.19
	ExpandedDetails []string `json:"expandedDetails,omitzero"`
}

// ColumnState stores the state of a single column.
type ColumnState struct {
	ColID  string  `json:"colId"`
	Width  float32 `json:"width,omitempty"`
	Pinned PinSide `json:"pinned,omitempty"`
	Hidden bool    `json:"hidden,omitempty"`
	Index  int     `json:"index"`

	// WidthSetBy says whose width Width is, so a flex column that nobody
	// sized goes on flexing when the state is restored.
	//
	// Since: 1.19
	WidthSetBy WidthSetter `json:"widthSetBy,omitempty"`
}

// WidthSetter says who gave a column its width.
//
// Since: 1.19
type WidthSetter int

const (
	// WidthSetUnknown is a state that doesn't say, such as one saved before
	// 1.19. Restored, a width other than the one the column's def asks for
	// counts as the user's.
	WidthSetUnknown WidthSetter = iota
	// WidthSetByGrid is the def's width, a flex column's share, or a width
	// from [GridAPI.SizeColumnsToFit].
	WidthSetByGrid
	// WidthSetByUser is a width the user dragged the column to.
	WidthSetByUser
	// WidthSetByApp is a width from [GridAPI.SetColumnWidth].
	WidthSetByApp
)

// widthSetBy says whose width the column has.
func (c *resolvedColumn) widthSetBy() WidthSetter {
	switch {
	case c.userSized:
		return WidthSetByUser
	case c.appSized:
		return WidthSetByApp
	}
	return WidthSetByGrid
}

// restoreWidth gives the column the width a saved state has for it.
func (c *resolvedColumn) restoreWidth(cs ColumnState) {
	c.width = cs.Width
	if cs.WidthSetBy == WidthSetUnknown {
		c.userSized = cs.Width != c.defWidth
		return
	}
	c.userSized = cs.WidthSetBy == WidthSetByUser
	c.appSized = cs.WidthSetBy == WidthSetByApp
}

// collapsedRowGroups lists the collapsed row groups' keys, sorted; nil when
// the rows aren't grouped.
func (g *DataGrid) collapsedRowGroups() []string {
	if g.groupTransform == nil {
		return nil
	}
	keys := []string{}
	for key, collapsed := range g.groupTransform.Collapsed {
		if collapsed {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

// restoreRowGroups collapses the row groups keys names and expands the rest.
// The caller rebuilds the pipeline.
func (g *DataGrid) restoreRowGroups(keys []string) {
	if keys == nil || g.groupTransform == nil {
		return
	}
	g.groupTransform.ExpandAll()
	for _, key := range keys {
		g.groupTransform.Collapsed[key] = true
	}
}

// textFilters is the text each column is filtered by, by column ID.
func (g *DataGrid) textFilters() map[string]string {
	texts := map[string]string{}
	for id, f := range g.filterModel {
		if f.text != "" {
			texts[id] = f.text
		}
	}
	return texts
}

// restoreTextFilters replaces the columns' text filters with texts, leaving
// out columns the grid doesn't have. The caller rebuilds the pipeline.
func (g *DataGrid) restoreTextFilters(texts map[string]string) {
	if texts == nil {
		return
	}
	maps.DeleteFunc(g.filterModel, func(_ string, f filterState) bool { return f.text != "" })
	for id, text := range texts {
		if text != "" && slices.Contains(g.colOrder, id) {
			g.filterModel[id] = newTextFilter(text)
		}
	}
}

// expandedTreeNodes lists the expanded tree nodes' IDs as text, sorted; nil
// without tree data.
func (g *DataGrid) expandedTreeNodes() []string {
	if g.treeTransform == nil {
		return nil
	}
	ids := []string{}
	for id, expanded := range g.treeTransform.Expanded {
		if expanded {
			ids = append(ids, fmt.Sprint(id))
		}
	}
	slices.Sort(ids)
	return ids
}

// restoreTreeNodes expands the tree nodes ids names and collapses the rest.
// The transform keys a node by the ID itself, whose type its text doesn't
// tell, so the IDs come from the rows. The caller rebuilds the pipeline.
func (g *DataGrid) restoreTreeNodes(ids []string) {
	if ids == nil || g.treeTransform == nil {
		return
	}
	g.treeTransform.CollapseAll()
	named := textSet(ids)
	if len(named) == 0 {
		return
	}
	src := g.pipe.Source()
	for row := range src.Length() {
		if id := g.treeTransform.GetID(src.Row(row)); named[fmt.Sprint(id)] {
			g.treeTransform.Expanded[id] = true
		}
	}
}

// detailIDs lists the IDs of the rows whose detail is expanded, sorted; nil
// when the grid has no details or the app gives no IDs.
func (g *DataGrid) detailIDs() []string {
	if !g.masterDetailActive() || g.masterDetail.RowID == nil {
		return nil
	}
	ids := []string{}
	n := g.pipe.Source().Length()
	for row, expanded := range g.expandedDetails {
		if !expanded || row >= n { // a row since removed has no ID to ask for
			continue
		}
		if id := g.masterDetail.RowID(row); id != "" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// restoreDetails expands the detail of the rows ids names and collapses the
// rest. The caller rebuilds the pipeline, which works out the row heights.
func (g *DataGrid) restoreDetails(ids []string) {
	if ids == nil || !g.masterDetailActive() || g.masterDetail.RowID == nil {
		return
	}
	expanded := make(expandedDetails)
	if named := textSet(ids); len(named) > 0 {
		for row := range g.pipe.Source().Length() {
			if id := g.masterDetail.RowID(row); id != "" && named[id] && g.isRowMaster(row) {
				expanded[row] = true
			}
		}
	}
	g.expandedDetails = expanded
	maps.DeleteFunc(g.detailContent, func(row int, _ core.CanvasObject) bool { return !expanded[row] })
}

func textSet(texts []string) map[string]bool {
	set := make(map[string]bool, len(texts))
	for _, text := range texts {
		set[text] = true
	}
	return set
}
