//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
	"github.com/belluikit/bellui/v2/widget"
)

// A hardware keyboard's Ctrl+Tab leaves a multi-line Entry, which keeps plain
// Tab for itself (#340).
func Test_driver_CtrlTabLeavesMultiLineEntry(t *testing.T) {
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	entry := widget.NewMultiLineEntry()
	button := widget.NewButton("OK", func() {})
	c.SetContent(container.NewVBox(entry, button))
	c.Resize(geo.NewSize(200, 200))

	c.Focus(entry)
	d.typeDownCanvas(c, '\t', key.CodeTab, 0)
	assert.Equal(t, entry, c.Focused(), "plain Tab stays in the entry")

	d.typeDownCanvas(c, 0, key.CodeTab, key.ModControl)
	assert.Equal(t, button, c.Focused(), "Ctrl+Tab leaves the entry")

	c.Focus(entry)
	d.typeDownCanvas(c, 0, key.CodeTab, key.ModControl|key.ModShift)
	assert.Equal(t, button, c.Focused(), "Ctrl+Shift+Tab leaves backwards (wraps to the only other focusable)")
}

// Tab with a modifier types nothing. Ctrl+Tab in a single-line Entry is left
// for a shortcut, and Shift+Tab in a multi-line one, which keeps Tab, must not
// add the tab that plain Tab does (#1928).
func Test_driver_ModifiedTabTypesNothing(t *testing.T) {
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	single, multi := widget.NewEntry(), widget.NewMultiLineEntry()
	c.SetContent(container.NewVBox(single, multi))
	c.Resize(geo.NewSize(200, 200))

	c.Focus(single)
	d.typeDownCanvas(c, 0, key.CodeTab, key.ModControl)
	assert.Equal(t, single, c.Focused(), "Ctrl+Tab is not a focus key here")
	assert.Empty(t, single.Text())

	c.Focus(multi)
	d.typeDownCanvas(c, 0, key.CodeTab, key.ModShift)
	assert.Equal(t, multi, c.Focused(), "Shift+Tab stays in an entry that keeps Tab")
	assert.Empty(t, multi.Text())
	d.typeDownCanvas(c, 0, key.CodeTab, 0)
	assert.Equal(t, "\t", multi.Text())
}
