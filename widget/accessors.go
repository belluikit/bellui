package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/same"
)

// sameResource reports whether a and b are the same resource, so that setting it
// again changes nothing. A resource of a type that can't be compared never is.
func sameResource(a, b bellui.Resource) bool {
	return same.Value(a, b)
}
