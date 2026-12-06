package tables

// FilterModel is not implemented yet: nothing in the grid takes or returns
// one (#1737). A column's filter is a function, set with
// [GridAPI.SetColumnFilter], and can't be saved this way. It is meant to
// hold the serializable state of a column filter.
type FilterModel struct {
	Type   string // "text", "number", "date", "set"
	Filter any    // Filter-specific configuration
}
