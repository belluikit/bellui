//go:build mobile

package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
)

// A finger landing in an Entry with a selection leaves the selection as it
// is: a touch has no Shift to extend it with. The long-press or tap that
// follows decides. Extending it at touch-down showed the old selection
// stretched to the finger for the half second before a second long-press
// fired (#1564, pixel143).
func TestEntry_TouchDownLeavesTheSelection(t *testing.T) {
	e := selHostEntry(t)
	at := selRowPoint(e, 3, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	assert.Equal(t, "hello", e.SelectedText(), "the touch-down changed the selection")
	e.sel.LongPressed(&event.PointEvent{Position: at})
	assert.Equal(t, "lazy", e.SelectedText())
}

// A tap in an Entry with a selection collapses it and puts the caret where
// the finger landed.
func TestEntry_TapInASelectionPutsTheCaretThere(t *testing.T) {
	e := selHostEntry(t)
	at := selRowPoint(e, 2, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	e.sel.Tapped(&event.PointEvent{Position: at})
	e.sel.TouchUp(&mobile.TouchEvent{})
	assert.Equal(t, "", e.SelectedText())
	assert.Equal(t, 2, e.cursorRow, "the caret went to the tapped row")
}
