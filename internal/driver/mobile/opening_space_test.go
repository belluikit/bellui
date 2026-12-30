//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/key"
	"github.com/belluikit/bellui/v2/widget"
)

// On a hardware keyboard, a Space that opens a field is not typed into it, and
// a letter is (#1924).
func Test_driver_SpaceThatMovesTheFocus(t *testing.T) {
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	entry := widget.NewEntry()
	button := widget.NewButton("open", func() { c.Focus(entry) })
	opener := &keyOpener{open: func() { c.Focus(entry) }}
	closer := &keyOpener{open: func() { c.Unfocus() }}
	c.SetContent(container.NewVBox(button, opener, closer, entry))
	c.Resize(geo.NewSize(200, 300))

	c.Focus(button)
	d.typeDownCanvas(c, ' ', key.CodeSpacebar, 0)
	assert.Equal(t, event.Focusable(entry), c.Focused())
	assert.Empty(t, entry.Text())
	d.typeDownCanvas(c, ' ', key.CodeSpacebar, 0)
	assert.Equal(t, " ", entry.Text(), "the next Space is typed")

	entry.SetText("")
	c.Focus(opener)
	d.typeDownCanvas(c, 'k', key.CodeK, 0)
	assert.Equal(t, event.Focusable(entry), c.Focused())
	assert.Equal(t, "k", entry.Text())

	c.Focus(closer)
	assert.NotPanics(t, func() { d.typeDownCanvas(c, 'k', key.CodeK, 0) }, "a key that leaves nothing focused")
	assert.Nil(t, c.Focused())
}

type keyOpener struct {
	widget.Label
	open func()
}

func (k *keyOpener) FocusGained()             {}
func (k *keyOpener) FocusLost()               {}
func (k *keyOpener) TypedRune(rune)           {}
func (k *keyOpener) TypedKey(*event.KeyEvent) { k.open() }
