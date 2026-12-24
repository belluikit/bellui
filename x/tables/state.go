package tables

import (
	"maps"
	"slices"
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
//   - which tree nodes and detail rows are expanded (#2075).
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
	// Since: 1.20
	CollapsedRowGroups []string `json:"collapsedRowGroups,omitzero"`

	// TextFilters holds the text the user filters each column by, typed in the
	// filter popup or the floating filter row, by column ID. Restoring nil
	// leaves the filters as they are, so a state saved before this field
	// existed changes none. An empty map clears the text filters, and leaves
	// those set with [GridAPI.SetColumnFilter].
	//
	// Since: 1.20
	TextFilters map[string]string `json:"textFilters,omitzero"`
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
	// Since: 1.20
	WidthSetBy WidthSetter `json:"widthSetBy,omitempty"`
}

// WidthSetter says who gave a column its width.
//
// Since: 1.20
type WidthSetter int

const (
	// WidthSetUnknown is a state that doesn't say, such as one saved before
	// 1.20. Restored, a width other than the one the column's def asks for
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
