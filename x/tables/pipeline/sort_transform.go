package pipeline

import (
	"cmp"
	"sort"

	"github.com/belluikit/bellui/v2/lang"
)

// SortField defines a sort key and direction.
type SortField struct {
	// ValueGetter extracts the sortable value from row data.
	ValueGetter func(rowData any) any
	// Ascending indicates sort direction.
	Ascending bool
	// Comparator compares two values. Returns <0, 0, or >0.
	// If nil, a default comparator is used.
	Comparator func(a, b any) int
}

// SortTransform reorders rows by one or more sort fields.
type SortTransform struct {
	Fields []SortField
}

// NewSortTransform creates a sort transform.
func NewSortTransform(fields ...SortField) *SortTransform {
	return &SortTransform{Fields: fields}
}

func (t *SortTransform) Apply(indices []int, source DataSource) []int {
	if len(t.Fields) == 0 {
		return indices
	}

	// Each row's sort keys, read once: the comparison used to call every
	// ValueGetter twice per comparison, O(n log n) calls instead of n.
	type keyed struct {
		index int
		keys  []any
	}
	rows := make([]keyed, len(indices))
	keys := make([]any, len(indices)*len(t.Fields))
	for i, idx := range indices {
		row := source.Row(idx)
		k := keys[i*len(t.Fields) : (i+1)*len(t.Fields)]
		for f, field := range t.Fields {
			k[f] = field.ValueGetter(row)
		}
		rows[i] = keyed{index: idx, keys: k}
	}

	sort.SliceStable(rows, func(i, j int) bool {
		for f, field := range t.Fields {
			valA, valB := rows[i].keys[f], rows[j].keys[f]

			var c int
			if field.Comparator != nil {
				c = field.Comparator(valA, valB)
			} else {
				c = defaultCompare(valA, valB)
			}

			if c == 0 {
				continue
			}
			if !field.Ascending {
				c = -c
			}
			return c < 0
		}
		return false
	})

	result := make([]int, len(rows))
	for i, r := range rows {
		result[i] = r.index
	}
	return result
}

// defaultCompare orders two values of the same kind: strings by locale-aware
// collation, numbers numerically, false before true. nil sorts before any
// value, and so does a NaN, which cmp.Compare puts first. Values of
// different or unknown types compare equal.
func defaultCompare(a, b any) int {
	switch av := a.(type) {
	case string:
		if bv, ok := b.(string); ok {
			// Locale-aware collation: byte order mis-sorts most non-English
			// text (German "äpfel" belongs with "a", Swedish "ö" after "z").
			// Per-ColumnDef Comparator overrides still win (handled by caller).
			return lang.Compare(av, bv)
		}
	case int:
		return compareAs(av, b)
	case int8:
		return compareAs(av, b)
	case int16:
		return compareAs(av, b)
	case int32:
		return compareAs(av, b)
	case int64:
		return compareAs(av, b)
	case uint:
		return compareAs(av, b)
	case uint8:
		return compareAs(av, b)
	case uint16:
		return compareAs(av, b)
	case uint32:
		return compareAs(av, b)
	case uint64:
		return compareAs(av, b)
	case float32:
		return compareAs(av, b)
	case float64:
		return compareAs(av, b)
	case bool:
		if bv, ok := b.(bool); ok {
			if av == bv {
				return 0
			}
			if !av {
				return -1
			}
			return 1
		}
	}

	// Nil handling
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	return 0
}

// compareAs compares a with b when b has a's type. cmp.Compare cannot
// overflow, as a subtraction did, and orders NaN before every number, so a
// NaN no longer leaves the rest of a column unsorted.
func compareAs[T cmp.Ordered](a T, b any) int {
	bv, ok := b.(T)
	if !ok {
		if b == nil {
			return 1 // a value sorts after nil
		}
		return 0
	}
	return cmp.Compare(a, bv)
}
