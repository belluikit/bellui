// Package same compares two values of an interface type, for the setters that do
// nothing when they get the value they have (#2126).
package same

import "reflect"

// Value reports whether a and b are the same, without the panic == has for a
// type that can't be compared, such as a struct that holds a slice. Two of such
// a type never are the same.
func Value(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}
	return reflect.TypeOf(a) == reflect.TypeOf(b) && reflect.ValueOf(a).Comparable() &&
		reflect.ValueOf(b).Comparable() && a == b
}
