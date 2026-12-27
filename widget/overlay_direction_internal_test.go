package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The overlays below are shown on a canvas, with no opener a direction scope
// could reach them through, so each takes a direction the app gives it
// (#1746), as a dialog and the navigation drawer do (#1744).

func overlayWindow(t *testing.T) core.Canvas {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	w := test.NewTempWindow(t, NewLabel("app"))
	w.Resize(geo.NewSize(800, 600))
	return w.Canvas()
}

// sheetRow is a sheet's content: an icon leading a label.
func sheetRow() (core.CanvasObject, *Icon, *Label) {
	icon := NewIcon(theme.HomeIcon())
	label := NewLabel("الإعدادات")
	return &bellui.Container{Layout: layout.NewHBoxLayout(), Objects: []core.CanvasObject{icon, label}}, icon, label
}

type sheet interface {
	Show(core.Canvas)
	Hide()
}

func TestSheets_Direction(t *testing.T) {
	kinds := map[string]func(core.CanvasObject, bellui.Direction) sheet{
		"bottom": func(c core.CanvasObject, dir bellui.Direction) sheet {
			s := NewBottomSheet(c)
			s.Direction = dir
			return s
		},
		"side": func(c core.CanvasObject, dir bellui.Direction) sheet {
			s := NewSideSheet(c)
			s.Direction = dir
			return s
		},
	}
	for name, newSheet := range kinds {
		t.Run(name, func(t *testing.T) {
			c := overlayWindow(t)

			content, icon, label := sheetRow()
			s := newSheet(content, bellui.DirectionRTL)
			s.Show(c)
			assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(label))
			assert.Greater(t, icon.Position().X, label.Position().X, "the icon leads on the right")
			s.Hide()

			content, _, label = sheetRow()
			s = newSheet(content, bellui.TextDirectionFirstStrong)
			s.Show(c)
			assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(label))
			assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(label), "a text direction leaves layout as it is")
			// The canvas forgets the pop-up's direction when the sheet
			// closes; the next Show applies it again.
			s.Hide()
			s.Show(c)
			assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(label), "shown again")
			s.Hide()

			content, icon, label = sheetRow()
			s = newSheet(content, bellui.DirectionAuto)
			s.Show(c)
			assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(label))
			assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(label))
			assert.Less(t, icon.Position().X, label.Position().X, "the icon leads on the left")
			s.Hide()
		})
	}
}

// toastText is the text a shown toast draws.
func toastText(t *testing.T, toast *Toast) *canvas.Text {
	t.Helper()
	toast.mu.Lock()
	p := toast.popUp
	toast.mu.Unlock()
	require.NotNil(t, p, "the toast is shown")
	txt, ok := p.Content.(*bellui.Container).Objects[1].(*canvas.Text)
	require.True(t, ok, "the toast's text")
	return txt
}

func TestToast_SetDirection(t *testing.T) {
	c := overlayWindow(t)
	toast := ShowToast("مرحبا Hello", c)
	t.Cleanup(toast.Dismiss)
	txt := toastText(t, toast)
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(txt), "the canvas' direction by default")

	toast.SetDirection(bellui.TextDirectionFirstStrong)
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(txt), "the shown toast takes it")

	toast.SetDirection(bellui.DirectionRTL)
	assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(txt))

	toast.SetDirection(bellui.DirectionAuto)
	assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(txt), "DirectionAuto takes it away")
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(txt))
}

// A toast given a direction before Show takes it when shown.
func TestToast_DirectionBeforeShow(t *testing.T) {
	c := overlayWindow(t)
	toast := newToast("مرحبا Hello", MediumImportance, c)
	toast.SetDirection(bellui.TextDirectionFirstStrong)
	toast.Show()
	t.Cleanup(toast.Dismiss)
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(toastText(t, toast)))
}

// shownPicker is the picker a Show function put on top of c.
func shownPicker(t *testing.T, c core.Canvas) core.CanvasObject {
	t.Helper()
	p, ok := c.Overlays().Top().(*PopUp)
	require.True(t, ok, "a pop-up is shown")
	t.Cleanup(p.Hide)
	return p.Content.(*bellui.Container).Objects[0]
}

func TestPickers_Direction(t *testing.T) {
	day := time.Date(2026, 12, 5, 9, 30, 0, 0, time.UTC)
	families := []FontFamily{{Name: "Sans"}}
	shows := map[string]struct {
		plain func(core.Canvas)
		with  func(bellui.Direction, core.Canvas)
	}{
		"date": {
			func(c core.Canvas) { ShowDatePicker(day, nil, c) },
			func(d bellui.Direction, c core.Canvas) { ShowDatePickerWithDirection(day, nil, d, c) },
		},
		"time": {
			func(c core.Canvas) { ShowTimePicker(9, 30, true, nil, c) },
			func(d bellui.Direction, c core.Canvas) { ShowTimePickerWithDirection(9, 30, true, nil, d, c) },
		},
		"auto time": {
			func(c core.Canvas) { ShowAutoTimePicker(9, 30, nil, c) },
			func(d bellui.Direction, c core.Canvas) { ShowAutoTimePickerWithDirection(9, 30, nil, d, c) },
		},
		"date time": {
			func(c core.Canvas) { ShowDateTimePicker(day, true, nil, c) },
			func(d bellui.Direction, c core.Canvas) { ShowDateTimePickerWithDirection(day, true, nil, d, c) },
		},
		"auto date time": {
			func(c core.Canvas) { ShowAutoDateTimePicker(day, nil, c) },
			func(d bellui.Direction, c core.Canvas) { ShowAutoDateTimePickerWithDirection(day, nil, d, c) },
		},
		"font": {
			func(c core.Canvas) { ShowFontPickerPopup(FontPickerConfig{Family: "Sans", Size: 14}, families, nil, c) },
			func(d bellui.Direction, c core.Canvas) {
				ShowFontPickerPopupWithDirection(FontPickerConfig{Family: "Sans", Size: 14}, families, nil, d, c)
			},
		},
	}
	for name, show := range shows {
		t.Run(name, func(t *testing.T) {
			c := overlayWindow(t)

			show.with(bellui.DirectionRTL, c)
			assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(shownPicker(t, c)))

			show.with(bellui.TextDirectionFirstStrong, c)
			picker := shownPicker(t, c)
			assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(picker))
			assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(picker), "a text direction leaves layout as it is")

			show.plain(c)
			picker = shownPicker(t, c)
			assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(picker), "the canvas' direction without one")
			assert.Equal(t, bellui.DirectionLTR, driver.ResolvedDirectionOf(picker))
		})
	}
}
