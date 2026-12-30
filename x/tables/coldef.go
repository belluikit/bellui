package tables

import (
	"reflect"
	"strings"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/x/tables/v2/cell"
	"github.com/belluikit/bellui/x/tables/v2/export"
	"github.com/belluikit/bellui/x/tables/v2/pipeline"
)

// ColumnDef defines the configuration for a single column in the data grid.
type ColumnDef struct {
	// Field is the key used to extract the value from row data.
	// Supports dot notation for nested fields (e.g. "address.city"),
	// walking string-keyed maps and exported struct fields (through any
	// pointers) one segment at a time. A map row holding the whole dotted
	// string as a literal key resolves to that entry instead.
	Field string

	// HeaderName is the display text shown in the column header.
	// Defaults to Field if empty; set HideHeaderText for a header that
	// shows no text.
	HeaderName string

	// HideHeaderText leaves the column's header cell blank, for a column
	// whose cells say what it is (an icon column, say). Only the painted
	// label goes: the column keeps its name (Header) for assistive tech,
	// export, the filter popup and group-aggregate labels, and its header
	// cell still sorts, resizes and shows the sort arrow.
	HideHeaderText bool

	// ColID is a unique identifier for this column. Defaults to Field if empty.
	ColID string

	// Type determines the default renderer, editor, filter, and comparator.
	Type ColumnType

	// ExportType declares the column's field type for typed exports
	// (PXF). When set, it wins — including over ValueFormatter, which
	// stays a display/CSV concern while PXF exports the raw typed
	// value. When unset, the unambiguous ColumnTypes map directly:
	// ColumnText to export.FieldString, ColumnBoolean to
	// export.FieldBool, ColumnDate to export.FieldTimestamp, and any
	// column with a ValueFormatter to export.FieldString (formatted
	// cells export as strings). ColumnNumber and ColumnCustom have no
	// unambiguous field type — PXF export fails for them unless
	// ExportType is set; types are never inferred from values.
	ExportType export.FieldType

	// Width is the fixed width in pixels. Zero means use default or Flex.
	Width float32
	// MinWidth is the minimum allowed column width.
	MinWidth float32
	// MaxWidth is the maximum allowed column width. Zero means no max.
	MaxWidth float32
	// Align is where the column places its text, in its cells and its
	// header; AlignAuto keeps the column type's own (#1670).
	Align ColumnAlign

	// Flex is the flex grow factor. Zero means no flex. A main-band column
	// with Flex takes a share of the width the band's other columns leave, by
	// its factor, within MinWidth and MaxWidth; when even the minimums don't
	// fit, the band scrolls. A column the user drags, or the app sizes with
	// SetColumnWidth, stops flexing. Pinned columns don't flex (#1659).
	Flex float32

	// Sortable controls whether this column can be sorted. Nil inherits from DefaultColumnDef.
	Sortable *bool
	// SortingOrder is the directions a header tap moves this column through,
	// in order, as AG Grid's sortingOrder: the first tap gives the first, each
	// later tap the next, round again. SortNone in it is the tap that clears
	// the sort; without it, the column never goes back to unsorted, as a
	// list that always comes in this column's order wants. Nil inherits from
	// DefaultColumnDef, and there nil is ascending, descending, none.
	SortingOrder []SortDirection
	// Resizable controls whether this column can be resized by dragging. Nil inherits.
	Resizable *bool
	// Filterable controls whether this column can be filtered. Nil inherits.
	Filterable *bool
	// Editable controls whether cells in this column can be edited. Nil inherits.
	Editable *bool

	// Pinned indicates which side this column is pinned to.
	Pinned PinSide
	// Hidden hides the column from display.
	Hidden bool

	// ValueGetter extracts a cell value from the row data.
	// If nil, the default getter uses Field as a map key or struct field name.
	ValueGetter func(rowData any) any

	// ValueFormatter formats the cell value for display.
	// If nil, the value is converted to string using fmt.Sprint.
	ValueFormatter func(value any) string

	// AggFunc aggregates this column over each row group's rows when the grid
	// is grouped (GridAPI.SetRowGroupColumn); the group header row shows the
	// result in this column and includes it in its accessible label. Nil
	// means no aggregate. Wrap the function with bellui.Ptr, since AggSum is
	// the zero value: AggFunc: bellui.Ptr(pipeline.AggAvg).
	//
	// The cell values are read as numbers (any Go integer or float type); a
	// value of any other type, nil and "" included, is blank and skipped:
	// AggAvg, AggMin and AggMax are taken over the other rows, AggSum adds
	// nothing for it, and AggFirst and AggLast take the first and last row
	// with a number. AggCount counts the group's rows, blank ones included.
	// When every cell in a group is blank, AggAvg, AggMin, AggMax, AggFirst
	// and AggLast have no value and the header leaves the column empty; AggSum
	// shows 0. A collapsed group still aggregates all of its rows. The
	// aggregate, a float64, is shown through ValueFormatter when set (which
	// must therefore accept a float64), else through a NumberRenderer's
	// Format, else rounded to two decimals. A count is always shown as a
	// whole number, never through the formatter.
	AggFunc *pipeline.AggFunc

	// CellRenderer overrides the default cell renderer for this column.
	CellRenderer cell.RendererFactory

	// Editor overrides the inline cell editor for this column (e.g.
	// cell.NewSelectEditor for a dropdown of candidate values). If nil, a
	// plain text Entry is used.
	Editor cell.EditorFactory

	// CanEdit gates editing per cell. On an editable column, a non-nil
	// CanEdit is consulted with the row's data before an editor is created;
	// returning false refuses the edit and no editor appears. It further
	// restricts Editable — it cannot make a non-editable column editable.
	// Nil means the column's Editable setting alone decides.
	CanEdit func(rowData any) bool

	// Comparator provides a custom sort comparator.
	// Returns negative if a < b, zero if equal, positive if a > b.
	Comparator func(a, b any) int

	// ColSpan returns the number of columns this cell should span for a given row.
	// If nil or returns 1, the cell occupies a single column.
	ColSpan func(row int) int

	// RowSpan is not implemented yet: the grid ignores it and every cell
	// occupies a single row, whatever it returns (#1737). It is meant to
	// return the number of rows this cell spans for a given row.
	RowSpan func(row int) int

	// TooltipGetter returns tooltip text for a cell. If nil, no tooltip is shown.
	TooltipGetter func(rowData any) string

	// Movable controls whether this column can be reordered by drag. Nil inherits.
	Movable *bool

	// RowDragHandle makes this column the rows' drag handle (#1512): its cells
	// draw a grip, and a drag that starts on one moves its row up or down, by
	// mouse or by touch, while GridOptions.RowDragEnabled is set and no sort,
	// grouping, pivot or tree data orders the rows (the grip is drawn
	// disabled then). With a handle the mouse moves rows only from it; without
	// one, a mouse drag anywhere on a row does. On touch a row can also be
	// held and then dragged up or down from anywhere (a sideways drag after
	// a hold swipes the row, #1590). The column shows no value, so it
	// needs no Field; give it a narrow Width.
	RowDragHandle bool

	// HeaderComponent is not implemented yet: the grid ignores it and draws
	// the column's header as text (HeaderName), whatever it returns (#1732).
	// It is meant to return a custom widget for this column's header.
	HeaderComponent func() core.CanvasObject

	// Children defines sub-columns for a column group.
	// When Children is set, this is a column group header.
	Children []*ColumnDef

	// OpenByDefault is not implemented yet: the grid ignores it, and a column
	// group starts expanded whatever it holds (#1737). Collapse a group with
	// [DataGrid.ToggleColumnGroup]. It is meant to say whether the group
	// starts expanded; as written, its zero value would collapse every group
	// that doesn't set it, so building it needs that settled first.
	OpenByDefault bool
}

// DefaultColumnDef provides shared defaults applied to all columns.
type DefaultColumnDef struct {
	Sortable bool
	// SortingOrder is every column's ColumnDef.SortingOrder unless it sets
	// its own; nil is ascending, descending, none.
	SortingOrder []SortDirection
	Resizable    bool
	Filterable   bool
	Editable     bool
	MinWidth     float32
	MaxWidth     float32
	Width        float32
	Flex         float32
}

// ID returns the effective column ID, falling back to Field.
func (c *ColumnDef) ID() string {
	if c.ColID != "" {
		return c.ColID
	}
	return c.Field
}

// Header returns the effective header name, falling back to Field.
func (c *ColumnDef) Header() string {
	if c.HeaderName != "" {
		return c.HeaderName
	}
	return c.Field
}

// IsGroup returns true if this column definition has children (is a column group).
func (c *ColumnDef) IsGroup() bool {
	return len(c.Children) > 0
}

// isSortable returns the effective sortable setting, using the default if nil.
func (c *ColumnDef) isSortable(def *DefaultColumnDef) bool {
	if c.Sortable != nil {
		return *c.Sortable
	}
	if def != nil {
		return def.Sortable
	}
	return true
}

// defaultSortingOrder is a header tap's cycle when no column says otherwise.
var defaultSortingOrder = []SortDirection{SortAscending, SortDescending, SortNone}

// sortingOrder returns the effective sorting order, using the default if nil.
func (c *ColumnDef) sortingOrder(def *DefaultColumnDef) []SortDirection {
	switch {
	case len(c.SortingOrder) > 0:
		return c.SortingOrder
	case def != nil && len(def.SortingOrder) > 0:
		return def.SortingOrder
	}
	return defaultSortingOrder
}

// nextDirection is the direction a tap moves a column to from cur, along
// order: the first for a column not sorted (or one whose direction order
// doesn't hold), else the one after cur, round again.
func nextDirection(order []SortDirection, cur SortDirection) SortDirection {
	if cur != SortNone {
		for i, d := range order {
			if d == cur {
				return order[(i+1)%len(order)]
			}
		}
	}
	for _, d := range order {
		if d != SortNone {
			return d
		}
	}
	return SortNone
}

// isResizable returns the effective resizable setting, using the default if nil.
func (c *ColumnDef) isResizable(def *DefaultColumnDef) bool {
	if c.Resizable != nil {
		return *c.Resizable
	}
	if def != nil {
		return def.Resizable
	}
	return true
}

// isFilterable returns the effective filterable setting, using the default if nil.
func (c *ColumnDef) isFilterable(def *DefaultColumnDef) bool {
	if c.Filterable != nil {
		return *c.Filterable
	}
	if def != nil {
		return def.Filterable
	}
	return true
}

// valueGetter returns the effective value getter for this column.
func (c *ColumnDef) valueGetter() func(any) any {
	if c.ValueGetter != nil {
		return c.ValueGetter
	}
	field := c.Field
	return func(rowData any) any {
		return defaultFieldAccess(rowData, field)
	}
}

// defaultFieldAccess resolves ColumnDef.Field against a row. Dot notation
// walks nested values one segment at a time (e.g. "address.city"), except
// that a map row holding the whole dotted field as a literal key resolves to
// that entry. Each segment resolves a map key for string-keyed map values or
// an exported struct field (through any pointers) otherwise. Any segment that
// fails to resolve — non-map/struct value, missing key, missing/unexported
// field, nil pointer — yields nil, and display/sort/filter treat the cell as
// empty; set ColumnDef.ValueGetter for rows that need custom access.
func defaultFieldAccess(rowData any, field string) any {
	if strings.Contains(field, ".") {
		if m, ok := rowData.(map[string]any); ok {
			if v, ok := m[field]; ok {
				return v
			}
		}
		if m, ok := rowData.(map[string]string); ok {
			if v, ok := m[field]; ok {
				return v
			}
		}
	}
	value := rowData
	for field != "" {
		var segment string
		segment, field, _ = strings.Cut(field, ".")
		value = fieldSegment(value, segment)
		if value == nil {
			return nil
		}
	}
	return value
}

// fieldSegment resolves one dot-notation segment against a value: a map key
// for string-keyed maps, an exported struct field (through any pointers)
// otherwise, nil when neither applies.
func fieldSegment(value any, name string) any {
	if m, ok := value.(map[string]any); ok {
		return m[name]
	}
	if m, ok := value.(map[string]string); ok {
		return m[name]
	}
	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		if f := v.FieldByName(name); f.IsValid() && f.CanInterface() {
			return f.Interface()
		}
	case reflect.Map:
		if v.Type().Key().Kind() == reflect.String {
			key := reflect.ValueOf(name).Convert(v.Type().Key())
			if e := v.MapIndex(key); e.IsValid() {
				return e.Interface()
			}
		}
	}
	return nil
}
