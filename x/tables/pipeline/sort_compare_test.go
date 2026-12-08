package pipeline

import (
	"fmt"
	"math"
	"testing"
)

func sortValues(t *testing.T, ascending bool, vals ...any) []any {
	t.Helper()
	idx := make([]int, len(vals))
	for i := range idx {
		idx[i] = i
	}
	tr := NewSortTransform(SortField{ValueGetter: func(r any) any { return r }, Ascending: ascending})
	out := tr.Apply(idx, NewSliceSource(vals))
	got := make([]any, len(out))
	for i, j := range out {
		got[i] = vals[j]
	}
	return got
}

// Extreme ints sort by value: av-bv wrapped for MinInt against a positive
// number (#1828).
func TestSort_ExtremeInts(t *testing.T) {
	got := fmt.Sprint(sortValues(t, true, 5, math.MaxInt, math.MinInt, -3, 0))
	want := fmt.Sprint([]any{math.MinInt, -3, 0, 5, math.MaxInt})
	if got != want {
		t.Errorf("sorted %s, want %s", got, want)
	}
}

// A NaN sorts first, as nil does, and the rest of the column still sorts.
// NaN used to compare equal to every number, which left the column unsorted.
func TestSort_NaNDoesNotUnsortTheColumn(t *testing.T) {
	nan := math.NaN()
	got := fmt.Sprint(sortValues(t, true, 3.0, nan, 1.0, 2.0, nan, 0.5, 5.0, nan, 4.0))
	if want := "[NaN NaN NaN 0.5 1 2 3 4 5]"; got != want {
		t.Errorf("sorted %s, want %s", got, want)
	}
	got = fmt.Sprint(sortValues(t, true, float32(2), float32(nan), float32(1)))
	if want := "[NaN 1 2]"; got != want {
		t.Errorf("float32 sorted %s, want %s", got, want)
	}
}

// Every integer type sorts; only int, int64 and the floats used to.
func TestSort_AllIntegerTypes(t *testing.T) {
	cases := [][]any{
		{int8(3), int8(-1), int8(2)},
		{int16(3), int16(-1), int16(2)},
		{int32(3), int32(-1), int32(2)},
		{int64(3), int64(-1), int64(2)},
		{uint(3), uint(0), uint(2)},
		{uint8(3), uint8(0), uint8(2)},
		{uint16(3), uint16(0), uint16(2)},
		{uint32(3), uint32(0), uint32(2)},
		{uint64(math.MaxUint64), uint64(0), uint64(2)},
	}
	for _, vals := range cases {
		got := sortValues(t, true, vals...)
		want := []any{vals[1], vals[2], vals[0]}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%T sorted %v, want %v", vals[0], got, want)
		}
	}
}

// nil sorts before values, and values of different types keep their order
// (a stable sort of equal elements), as before.
func TestSort_NilAndMixedTypes(t *testing.T) {
	if got := fmt.Sprint(sortValues(t, true, 2, nil, 1)); got != "[<nil> 1 2]" {
		t.Errorf("sorted %s, want [<nil> 1 2]", got)
	}
	if got := fmt.Sprint(sortValues(t, false, 2, nil, 1)); got != "[2 1 <nil>]" {
		t.Errorf("descending sorted %s, want [2 1 <nil>]", got)
	}
	if got := fmt.Sprint(sortValues(t, true, "b", 1, "a")); got != "[b 1 a]" {
		t.Errorf("mixed types sorted %s, want them left in place", got)
	}
}

// Each ValueGetter runs once per row, not twice per comparison.
func TestSort_ReadsEachKeyOnce(t *testing.T) {
	const n = 1000
	vals := make([]any, n)
	for i := range vals {
		vals[i] = (i * 7919) % n
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	calls := [2]int{}
	tr := NewSortTransform(
		SortField{ValueGetter: func(r any) any { calls[0]++; return r.(int) % 10 }, Ascending: true},
		SortField{ValueGetter: func(r any) any { calls[1]++; return r }, Ascending: false},
	)
	out := tr.Apply(idx, NewSliceSource(vals))
	if calls != [2]int{n, n} {
		t.Errorf("ValueGetter calls = %v, want [%d %d]", calls, n, n)
	}
	for i := 1; i < n; i++ {
		a, b := vals[out[i-1]].(int), vals[out[i]].(int)
		if a%10 > b%10 || (a%10 == b%10 && a < b) {
			t.Fatalf("rows %d and %d out of order: %d then %d", i-1, i, a, b)
		}
	}
}
