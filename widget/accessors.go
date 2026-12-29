package widget

import (
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/same"
)

// sameResource reports whether a and b are the same resource, so that setting it
// again changes nothing. A resource of a type that can't be compared never is.
func sameResource(a, b bellui.Resource) bool {
	return same.Value(a, b)
}

// sameTime reports whether a and b are the same moment in the same place, so
// that they are the same date and time of day too.
func sameTime(a, b time.Time) bool {
	return a.Equal(b) && a.Location().String() == b.Location().String()
}
