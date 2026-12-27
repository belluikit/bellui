package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// shownFileOpen shows the file dialog Bellui draws in a left-to-right window,
// with dir set before Show unless dir is DirectionAuto.
func shownFileOpen(t *testing.T, dir bellui.Direction) *FileDialog {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	UseNativeFileDialogs(false) // SetDirection reaches only the drawn dialog
	t.Cleanup(func() { UseNativeFileDialogs(true) })
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(800, 600))

	f := NewFileOpen(nil, w)
	f.SetDirection(dir)
	f.Show()
	require.NotNil(t, f.dialog, "the drawn dialog is shown")
	t.Cleanup(f.Hide)
	return f
}

// A file dialog is shown over its window, outside any scope around the
// widget that opened it, so it takes the direction the app gives it (#1746).
func TestFileDialog_SetDirectionFirstStrong(t *testing.T) {
	f := shownFileOpen(t, bellui.TextDirectionFirstStrong)
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(f.dialog.title), "the title")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(f.dialog.open), "the buttons")
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(f.dialog.open), "a text direction leaves layout as it is")

	f.Hide()
	f.Show()
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(f.dialog.title), "shown again")
}

func TestFileDialog_SetDirectionRTL(t *testing.T) {
	f := shownFileOpen(t, bellui.DirectionRTL)
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(f.dialog.title))
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(f.dialog.open))
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(f.dialog.win), "the pop-up itself sits in the window's direction")
}

// Set while the dialog is shown, the direction reaches it at once; set back
// to DirectionAuto, it is gone.
func TestFileDialog_SetDirectionWhileShown(t *testing.T) {
	f := shownFileOpen(t, bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(f.dialog.open), "the window's direction by default")
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(f.dialog.title))

	f.SetDirection(bellui.DirectionRTL)
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(f.dialog.open))

	f.SetDirection(bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(f.dialog.open), "DirectionAuto takes it away")
}
