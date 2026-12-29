package widget

import (
	"reflect"

	"github.com/belluikit/bellui/v2"
)

// sameResource reports whether a and b are the same resource, so that setting it
// again changes nothing. A resource of a type that can't be compared never is.
func sameResource(a, b bellui.Resource) bool {
	if a == nil || b == nil {
		return a == b
	}
	return reflect.TypeOf(a) == reflect.TypeOf(b) && reflect.ValueOf(a).Comparable() &&
		reflect.ValueOf(b).Comparable() && a == b
}
