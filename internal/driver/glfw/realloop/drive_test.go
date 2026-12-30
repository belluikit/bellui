//go:build darwin && !ci

package realloop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dev/drive"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// The calls a test makes of dev/drive do the same on a real window (#2226).
func TestDriveARealWindow(t *testing.T) {
	var w bellui.Window
	bellui.DoAndWait(func() {
		name := widget.NewEntry()
		agree := widget.NewCheck("I agree", nil)
		greeting := widget.NewLabel("nobody yet")
		form := widget.NewForm(widget.NewFormItem("Name", name), widget.NewFormItem("", agree))
		save := widget.NewButton("Save", func() { greeting.SetText("Hello " + name.Text()) })
		off := widget.NewButton("Off", nil)
		off.Disable()
		w = testApp.NewWindow("drive")
		w.SetContent(container.NewVBox(form, save, off, greeting))
		w.Resize(geo.NewSize(360, 260))
		w.Show()
	})
	defer bellui.DoAndWait(w.Hide)

	ui, err := drive.On(w)
	require.NoError(t, err)
	before, err := ui.Picture()
	require.NoError(t, err)

	require.NoError(t, ui.Fill(drive.Field("Name"), "Ada"))
	e, err := ui.Get(drive.Field("Name"))
	require.NoError(t, err)
	assert.Equal(t, "Ada", e.Value)
	assert.True(t, e.Focused())

	require.NoError(t, ui.Fill(drive.Field("Name"), "Grace"), "it replaces what was there")
	require.NoError(t, ui.Click(drive.Field("I agree")))
	e, err = ui.Get(drive.Query{Role: core.RoleCheckbox})
	require.NoError(t, err)
	assert.True(t, e.Checked())

	require.NoError(t, ui.Click(drive.Button("Save")))
	_, err = ui.Get(drive.Text("Hello Grace"))
	require.NoError(t, err)
	assert.ErrorContains(t, ui.Click(drive.Button("Off")), "is disabled")

	ui.Press(event.KeyTab, 0)
	after, err := ui.Picture()
	require.NoError(t, err)
	assert.NotEqual(t, before, after, "the picture shows the change")
}
