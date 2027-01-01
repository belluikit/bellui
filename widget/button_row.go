package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
)

// buttonRow makes the icon buttons of a bar one stop for Tab, with the arrow keys
// moving the focus between them, as in a toolbar on the web. Tab comes to the
// button that had the focus last, or else to the first (#2136).
type buttonRow struct {
	// shown returns the buttons on the bar, in reading order.
	shown func() []*IconButton
	last  *IconButton
}

// newButton creates an icon button of the row.
func (r *buttonRow) newButton(icon bellui.Resource, tapped func()) *IconButton {
	b := NewIconButton(icon, tapped)
	b.row = r
	return b
}

// stop returns the button Tab comes to, or nil if there is none.
func (r *buttonRow) stop() *IconButton {
	buttons := r.shown()
	for _, b := range buttons {
		if b == r.last {
			return b
		}
	}
	if len(buttons) == 0 {
		return nil
	}
	return buttons[0]
}

// typedKey moves the focus from b for an arrow key, Home or End. It stays at the
// ends of the row.
func (r *buttonRow) typedKey(b *IconButton, key event.KeyName) {
	buttons := r.shown()
	at := -1
	for i := range buttons {
		if buttons[i] == b {
			at = i
		}
	}
	if at < 0 {
		return
	}
	to := at
	switch key {
	case event.KeyLeft, event.KeyRight:
		if (key == event.KeyRight) != isRTLAt(b) {
			to++
		} else {
			to--
		}
	case event.KeyHome:
		to = 0
	case event.KeyEnd:
		to = len(buttons) - 1
	}
	to = min(max(to, 0), len(buttons)-1)
	if to == at {
		return
	}
	if c := bellui.CurrentApp().Driver().CanvasForObject(b); c != nil {
		c.Focus(buttons[to])
	}
}
