package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/widget"
)

// focusRow makes the buttons of a bar, or the chips of a group, one stop for Tab.
type focusRow[T widget.RowItem] = widget.FocusRow[T]

// newRowButton creates an icon button of row.
func newRowButton(row *focusRow[*IconButton], icon bellui.Resource, tapped func()) *IconButton {
	b := NewIconButton(icon, tapped)
	b.row = row
	return b
}

// spaceKey is the part of taking the keyboard focus that is the same for every
// widget that Space presses and that takes no text.
type spaceKey struct {
	focused bool
}

// TypedRune does nothing: the widget takes no text.
//
// Since: 2.0
func (k *spaceKey) TypedRune(rune) {}

// ActivatedByKey reports that Space presses the widget.
//
// Since: 2.0
func (k *spaceKey) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

// NoSoftKeyboard reports true: the widget takes keys but never text, so a phone
// shows no on-screen keyboard for it.
//
// Since: 2.0
func (k *spaceKey) NoSoftKeyboard() bool { return true }

// dropFocus takes the keyboard focus away from whatever has it, for a click on w.
func dropFocus(w core.CanvasObject) { widget.DropFocus(w) }
