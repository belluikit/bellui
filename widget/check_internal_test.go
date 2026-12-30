package widget

import (
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func TestCheckSize(t *testing.T) {
	check := NewCheck("Hi", nil)
	min := check.MinSize()

	assert.Greater(t, min.Width, theme.InnerPadding())
	assert.Greater(t, min.Height, theme.InnerPadding())
}

func TestCheckChecked(t *testing.T) {
	checked := false
	check := NewCheck("Hi", func(on bool) {
		checked = on
	})
	test.Tap(check)

	assert.True(t, checked)
}

func TestCheckUnChecked(t *testing.T) {
	checked := true
	check := NewCheck("Hi", func(on bool) {
		checked = on
	})
	check.checked = checked
	test.Tap(check)

	assert.False(t, checked)
}

func TestCheck_DisabledWhenChecked(t *testing.T) {
	check := NewCheck("Hi", nil)
	check.SetChecked(true)
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)

	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "primary_"))

	check.Disable()
	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "disabled_"))
}

func TestCheck_DisabledWhenUnchecked(t *testing.T) {
	check := NewCheck("Hi", nil)
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)
	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "onSurfaceVariant_"))

	check.Disable()
	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "disabled_"))
}

func TestCheckIsDisabledByDefault(t *testing.T) {
	checkedStateFromCallback := false
	NewCheck("", func(on bool) {
		checkedStateFromCallback = on
	})

	assert.False(t, checkedStateFromCallback)
}

func TestCheckIsEnabledAfterUpdating(t *testing.T) {
	checkedStateFromCallback := false
	check := NewCheck("", func(on bool) {
		checkedStateFromCallback = on
	})

	check.SetChecked(true)

	assert.True(t, checkedStateFromCallback)
}

func TestCheckStateIsCorrectAfterMultipleUpdates(t *testing.T) {
	checkedStateFromCallback := false
	check := NewCheck("", func(on bool) {
		checkedStateFromCallback = on
	})

	expectedCheckedState := false
	for i := 0; i < 5; i++ {
		check.SetChecked(expectedCheckedState)
		assert.Equal(t, expectedCheckedState, checkedStateFromCallback)

		expectedCheckedState = !expectedCheckedState
	}
}

func TestCheck_Disable(t *testing.T) {
	checked := false
	check := NewCheck("Test", func(on bool) {
		checked = on
	})

	check.Disable()
	check.checked = checked
	test.Tap(check)
	assert.False(t, checked, "Check box should have been disabled.")
}

func TestCheck_Enable(t *testing.T) {
	checked := false
	check := NewCheck("Test", func(on bool) {
		checked = on
	})

	check.Disable()
	check.checked = checked
	test.Tap(check)
	assert.False(t, checked, "Check box should have been disabled.")

	check.Enable()
	test.Tap(check)
	assert.True(t, checked, "Check box should have been re-enabled.")
}

func TestCheck_Focused(t *testing.T) {
	check := NewCheck("Test", func(on bool) {})
	w := test.NewWindow(check)
	defer w.Close()
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)
	indicator := func() color.Color { test.Frame(w.Canvas()); return render.focusIndicator.FillColor() }

	assert.False(t, check.focused)
	assert.Equal(t, color.Transparent, indicator())

	check.SetChecked(true)
	assert.False(t, check.focused)
	assert.Equal(t, color.Transparent, indicator())

	test.Tap(check)
	if bellui.CurrentDevice().IsMobile() {
		assert.False(t, check.focused)
	} else {
		assert.True(t, check.focused)
		assert.Equal(t, theme.StateLayerFocus(theme.Color(theme.ColorNamePrimary)), indicator())
	}

	check.Disable()
	assert.True(t, check.Disabled())
	assert.Equal(t, color.Transparent, indicator())

	// A disabled widget gives up its focus, so enabling it does not bring the
	// focus back (#1221).
	check.Enable()
	assert.False(t, check.focused)

	check.Hide()
	assert.False(t, check.focused)

	check.Show()
	assert.False(t, check.focused)
}

func TestCheck_Hovered(t *testing.T) {
	check := NewCheck("Test", func(on bool) {})
	w := test.NewWindow(check)
	defer w.Close()
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)
	indicator := func() color.Color { test.Frame(w.Canvas()); return render.focusIndicator.FillColor() }

	check.SetChecked(true)
	assert.False(t, check.hovered)
	assert.Equal(t, color.Transparent, indicator())

	check.HoverIn(&event.HoverEvent{})
	assert.True(t, check.hovered)
	assert.Equal(t, theme.StateLayerHover(theme.Color(theme.ColorNameOnSurface)), indicator())

	test.Tap(check)
	assert.True(t, check.hovered)
	if !bellui.CurrentDevice().IsMobile() {
		assert.Equal(t, theme.StateLayerFocus(theme.Color(theme.ColorNamePrimary)), indicator())
	}

	check.Disable()
	assert.True(t, check.Disabled())
	assert.True(t, check.hovered)
	assert.Equal(t, color.Transparent, indicator())

	// Disabling dropped the focus (#1221), so enabled again it shows only the
	// hover.
	check.Enable()
	assert.True(t, check.hovered)
	assert.Equal(t, theme.StateLayerHover(theme.Color(theme.ColorNameOnSurface)), indicator())

	check.HoverOut()
	assert.False(t, check.hovered)
	assert.Equal(t, color.Transparent, indicator())
}

func TestCheck_HoveredOutsideActiveArea(t *testing.T) {
	check := NewCheck("Test", func(on bool) {})
	w := test.NewWindow(check)
	defer w.Close()
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)

	check.SetChecked(true)
	assert.False(t, check.hovered)
	assert.Equal(t, color.Transparent, render.focusIndicator.FillColor())

	ms := check.MinSize()
	check.HoverIn(&event.HoverEvent{PointEvent: event.PointEvent{
		Position: geo.NewPos(ms.Width+2, 1),
	}})
	assert.False(t, check.hovered)
	assert.Equal(t, color.Transparent, render.focusIndicator.FillColor())
}

func TestCheck_TappedOutsideActiveArea(t *testing.T) {
	check := NewCheck("Test", func(on bool) {})
	w := test.NewWindow(check)
	defer w.Close()

	check.SetChecked(true)

	ms := check.MinSize()
	check.Tapped(&event.PointEvent{
		Position: geo.NewPos(ms.Width+2, 1),
	})
	assert.True(t, check.checked)
}

func TestCheck_TypedRune(t *testing.T) {
	check := NewCheck("Test", func(on bool) {})
	w := test.NewWindow(check)
	defer w.Close()
	assert.False(t, check.checked)

	test.Tap(check)
	if !bellui.CurrentDevice().IsMobile() {
		assert.True(t, check.focused)
	}
	assert.True(t, check.checked)

	test.Type(check, " ")
	assert.False(t, check.checked)

	check.Disable()
	test.Type(check, " ")
	assert.False(t, check.checked)
}

func TestCheck_Disabled(t *testing.T) {
	check := NewCheck("Test", func(bool) {})
	assert.False(t, check.Disabled())
	check.Disable()
	assert.True(t, check.Disabled())
	check.Enable()
	assert.False(t, check.Disabled())
}

func TestCheckRenderer_ApplyTheme(t *testing.T) {
	check := &Check{}
	v := bellui.CurrentApp().Settings().ThemeVariant()
	render := test.TempWidgetRenderer(t, check).(*checkRenderer)

	textSize := render.label.TextSize()
	customTextSize := textSize
	test.WithTestTheme(t, func() {
		th := test.NewTheme()
		render.applyTheme(th, v)
		customTextSize = render.label.TextSize()
	})

	assert.NotEqual(t, textSize, customTextSize)
}
