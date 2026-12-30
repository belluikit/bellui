package driver

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
)

// IsReadOnly reports whether obj says the user cannot change it, through the
// state it gives assistive tech. Such an object takes the focus like an
// editable one, but needs no soft keyboard (#1922).
func IsReadOnly(obj event.Focusable) bool {
	s, ok := obj.(core.AccessibleStateful)
	return ok && s.AccessibleState().Has(core.StateReadOnly)
}

// KeysOnly reports whether obj says that it takes keys but never text, as a
// calendar does.
func KeysOnly(obj event.Focusable) bool {
	k, ok := obj.(interface{ NoSoftKeyboard() bool })
	return ok && k.NoSoftKeyboard()
}

// NoSoftKeyboard reports whether obj takes the focus without a soft keyboard:
// it is read-only, or it takes keys only. A hardware keyboard's keys still
// reach it. Any other object may be waiting for text, so it gets one (#666,
// #2121).
func NoSoftKeyboard(obj event.Focusable) bool {
	return KeysOnly(obj) || IsReadOnly(obj)
}
