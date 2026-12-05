package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/lang"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// shownInformation shows an information dialog in a left-to-right window and
// returns it with its title label, which the dialog makes itself.
func shownInformation(t *testing.T, dir bellui.Direction) (*dialog, *widget.Label) {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(600, 400))

	dlg := NewInformation("مرحبا", "message", w)
	setter, ok := dlg.(interface{ SetDirection(bellui.Direction) })
	require.True(t, ok, "a Dialog has SetDirection through a type assertion")
	setter.SetDirection(dir)
	dlg.Show()

	d := dlg.(*dialog)
	title, ok := d.body.Objects[4].(*widget.Label)
	require.True(t, ok, "the title label")
	return d, title
}

// A dialog is shown over its window, outside any scope around the widget
// that opened it, and its title is not the app's to wrap, so it takes the
// direction the app gives it (#1744).
func TestDialog_SetDirectionFirstStrong(t *testing.T) {
	d, title := shownInformation(t, bellui.TextDirectionFirstStrong)
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(title), "the title's text is first-strong")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(d.content), "so is the content's")
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(title), "a text direction leaves layout as it is")

	d.Hide()
	d.Show()
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(title), "shown again")

	d.SetDirection(bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(title), "DirectionAuto takes it away")
}

func TestDialog_SetDirectionRTL(t *testing.T) {
	d, title := shownInformation(t, bellui.DirectionRTL)
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(title))
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(d.dismiss), "the buttons too")
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(d.win), "the pop-up itself sits in the window's direction")
}

func TestDialog_DirectionDefault(t *testing.T) {
	_, title := shownInformation(t, bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(title))
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(title))
}

// A dialog that builds its body again keeps the direction: a colour picker
// does, when its advanced section is opened (#1744).
func TestColorPicker_DirectionKeptWhenRebuilt(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(600, 600))
	p := NewColorPicker("Pick", "message", nil, w)
	p.SetDirection(bellui.TextDirectionFirstStrong)
	p.Show()
	before := p.body

	p.Advanced = true
	p.Refresh()
	require.NotSame(t, before, p.body, "the body was built again")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(p.body.Objects[4]), "the rebuilt title")
}
