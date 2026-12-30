package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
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
	title, ok := d.body.Objects()[4].(*widget.Label)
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

	p.Hide()
	p.SetAdvanced(true)
	p.Show()
	require.NotSame(t, before, p.body, "the body was built again")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(p.body.Objects()[4]), "the rebuilt title")

	p.SetAdvanced(false) // changes the open one
	test.Frame(w.Canvas())
	for i, part := range map[int]string{2: "the content", 3: "the buttons"} {
		assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(p.body.Objects()[i]), part)
	}
}

// titleText is the text object a title label draws, and its position in the
// dialog body.
func titleText(t *testing.T, title *widget.Label) (*canvas.Text, float32) {
	t.Helper()
	rt := test.TempWidgetRenderer(t, title).Objects()[0].(*widget.RichText)
	for _, o := range test.TempWidgetRenderer(t, rt).Objects() {
		if txt, ok := o.(*canvas.Text); ok && txt.Text() != "" {
			return txt, title.Position().X + rt.Position().X + txt.Position().X
		}
	}
	t.Fatal("the title draws no text")
	return nil, 0
}

// The title spans the top of the dialog, so a title aligned to its leading
// edge starts at the dialog's leading edge in either direction. It had no
// width, so a right-to-left title was drawn left of the dialog (#1744).
func TestDialog_TitleInsideRightToLeft(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T) (*dialog, *widget.Label){
		"right-to-left app": func(t *testing.T) (*dialog, *widget.Label) {
			test.NewTempApp(t)
			lang.SetLocaleForTests(t, "ar")
			w := test.NewTempWindow(t, widget.NewLabel("app"))
			w.Resize(geo.NewSize(600, 400))
			d := NewInformation("مرحبا", "message", w).(*dialog)
			d.Show()
			return d, d.body.Objects()[4].(*widget.Label)
		},
		"RTL direction": func(t *testing.T) (*dialog, *widget.Label) {
			return shownInformation(t, bellui.DirectionRTL)
		},
		"first-strong Arabic title": func(t *testing.T) (*dialog, *widget.Label) {
			return shownInformation(t, bellui.TextDirectionFirstStrong)
		},
	} {
		t.Run(name, func(t *testing.T) {
			d, title := setup(t)
			width := d.body.Size().Width
			txt, x := titleText(t, title)
			assert.GreaterOrEqual(t, x, float32(0), "the title starts inside the dialog")
			assert.InDelta(t, width-theme.InnerPadding(), x+txt.Size().Width, 1, "and ends at its right edge")
			if icon := d.body.Objects()[0]; name != "first-strong Arabic title" {
				assert.Less(t, icon.Position().X, float32(0), "the icon overhangs the top-left corner")
			}
		})
	}
}

// Left to right, the title starts at the left edge and the icon sits in the
// top-right corner, as before.
func TestDialog_TitleLeftToRight(t *testing.T) {
	d, title := shownInformation(t, bellui.DirectionAuto)
	_, x := titleText(t, title)
	assert.InDelta(t, theme.InnerPadding(), x, 1, "the title starts at the left edge")
	icon := d.body.Objects()[0]
	assert.Greater(t, icon.Position().X+icon.Size().Width, d.body.Size().Width, "the icon overhangs the top-right corner")
}

// SetDirection on a dialog already shown re-aligns the text it has laid out.
func TestDialog_SetDirectionWhileShown(t *testing.T) {
	d, title := shownInformation(t, bellui.DirectionAuto)
	_, before := titleText(t, title)
	d.SetDirection(bellui.TextDirectionFirstStrong)
	txt, after := titleText(t, title)
	assert.Less(t, before, d.body.Size().Width/2, "the Arabic title started at the left")
	assert.InDelta(t, d.body.Size().Width-theme.InnerPadding(), after+txt.Size().Width, 1, "and now ends at the right edge")
}
