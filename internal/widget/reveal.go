package widget

// revealed is the field that shows its password, and how to hide it. There is
// one at most: a field hides its password when it loses the focus. Main
// goroutine only.
var revealed struct {
	field any
	hide  func()
}

// SetRevealed records that field shows its password, which hide hides.
func SetRevealed(field any, hide func()) {
	revealed.field, revealed.hide = field, hide
}

// ClearRevealed records that field shows its password no longer. Another field
// may show its own by now: one shown by its button takes the focus after that.
func ClearRevealed(field any) {
	if revealed.field == field {
		revealed.field, revealed.hide = nil, nil
	}
}

// HideRevealedIn hides the password field shows, if it is the one showing one.
func HideRevealedIn(field any) {
	if field != nil && revealed.field == field {
		revealed.hide()
	}
}

// HideRevealed hides the password a field shows, if one does. A driver calls it
// when the app goes to the background without the focused widget losing the
// focus (#1952).
func HideRevealed() {
	if revealed.hide != nil {
		revealed.hide()
	}
}
