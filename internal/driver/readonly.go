package driver

import (
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
)

// IsReadOnly reports whether obj says the user cannot change it, through the
// state it gives assistive tech. Such an object takes the focus like an
// editable one, but needs no soft keyboard (#1922).
func IsReadOnly(obj event.Focusable) bool {
	s, ok := obj.(core.AccessibleStateful)
	return ok && s.AccessibleState().Has(core.StateReadOnly)
}
