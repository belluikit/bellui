package render

import (
	"reflect"
	"testing"
)

// CellsWidget values compare with ==, as v1.6.0's did: x/tables is a v1
// module, and a minor release may not take that away. A func field added for
// #779 did, and gorelease caught it before v1.7.0.
//
// Not reflect.TypeFor[CellsWidget]().Comparable(): Go 1.27.4's linker panics
// on that without -race (golang/go#81990, backport golang/go#82246).
func TestCellsWidgetComparable(t *testing.T) {
	if !reflect.TypeOf((*CellsWidget)(nil)).Elem().Comparable() {
		t.Error("CellsWidget is not comparable: a field holds a func, map or slice; hold it through a pointer")
	}
}
