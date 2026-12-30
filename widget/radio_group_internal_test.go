package widget

import (
	"image/color"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRadioGroup_MinSize(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)
	min := radio.MinSize()

	assert.Greater(t, min.Width, theme.InnerPadding())
	assert.Greater(t, min.Height, theme.InnerPadding())

	radio2 := NewRadioGroup([]string{"Hi", "H"}, nil)
	min2 := radio2.MinSize()

	assert.Equal(t, min.Width, min2.Width)
	assert.Greater(t, min2.Height, min.Height)
}

func TestRadioGroup_MinSize_Horizontal(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)
	min := radio.MinSize()

	radio2 := NewRadioGroup([]string{"Hi", "He"}, nil)
	radio2.horizontal = true
	min2 := radio2.MinSize()

	assert.Greater(t, min2.Width, min.Width)
	assert.Equal(t, min.Height, min2.Height)
}

func TestRadioGroup_Selected(t *testing.T) {
	selected := ""
	radio := NewRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})
	radioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "Hi", selected)
}

func TestRadioGroup_Unselected(t *testing.T) {
	selected := "Hi"
	radio := NewRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})
	radio.selected = selected
	radioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "", selected)
}

func TestRadioGroup_DisableWhenSelected(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)
	radio.SetSelected("Hi")
	render := radioGroupTestItemRenderer(t, radio, 0)
	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "primary_"))

	radio.Disable()
	assert.True(t, strings.HasPrefix(render.icon.Resource().Name(), "disabled_"))
}

func TestRadioGroup_DisableWhenNotSelected(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)
	render := radioGroupTestItemRenderer(t, radio, 0)

	radio.Disable()
	resName := render.over.Resource().Name()
	assert.True(t, strings.HasPrefix(resName, "disabled_"))
}

func TestRadioGroup_SelectedOther(t *testing.T) {
	selected := "Hi"
	radio := NewRadioGroup([]string{"Hi", "Hi2"}, func(sel string) {
		selected = sel
	})
	radioGroupTestTapItem(t, radio, 1)

	assert.Equal(t, "Hi2", selected)
}

func TestRadioGroup_Append(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)

	assert.Len(t, radio.options, 1)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 1)

	radio.options = append(radio.options, "Another")
	radio.Refresh()

	assert.Len(t, radio.options, 2)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 2)
}

func TestRadioGroup_Remove(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi", "Another"}, nil)

	assert.Len(t, radio.options, 2)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 2)

	radio.options = radio.options[:1]
	radio.Refresh()

	assert.Len(t, radio.options, 1)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 1)
}

func TestRadioGroup_SetSelected(t *testing.T) {
	changed := false

	radio := NewRadioGroup([]string{"Hi", "Another"}, func(_ string) {
		changed = true
	})

	radio.SetSelected("Another")

	assert.Equal(t, "Another", radio.selected)
	assert.True(t, changed)
}

func TestRadioGroup_SetSelectedWithSameOption(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi", "Another"}, nil)

	radio.selected = "Another"
	radio.Refresh()

	radio.SetSelected("Another")

	assert.Equal(t, "Another", radio.selected)
}

func TestRadioGroup_SetSelectedEmpty(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi", "Another"}, nil)

	radio.selected = "Another"
	radio.Refresh()

	radio.SetSelected("")

	assert.Equal(t, "", radio.selected)
}

func TestRadioGroup_DuplicatedOptions(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi", "Hi", "Hi", "Another", "Another"}, nil)

	assert.Len(t, radio.options, 5)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 5)

	radioGroupTestTapItem(t, radio, 1)
	assert.Equal(t, "Hi", radio.selected)
	assert.Equal(t, 1, radio.selectedIndex())
	item0 := test.TempWidgetRenderer(t, radio).Objects()[0].(*radioItem)
	assert.False(t, item0.focused)
	item1 := test.TempWidgetRenderer(t, radio).Objects()[0].(*radioItem)
	assert.False(t, item1.focused)
}

func TestRadioGroup_AppendDuplicate(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, nil)

	radio.Append("Hi")

	assert.Len(t, radio.options, 2)
	assert.Len(t, test.TempWidgetRenderer(t, radio).(*radioGroupRenderer).items, 2)
}

func TestRadioGroup_Disable(t *testing.T) {
	selected := ""
	radio := NewRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})

	radio.Disable()
	radioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "", selected, "RadioGroup should have been disabled.")
}

func TestRadioGroup_Enable(t *testing.T) {
	selected := ""
	radio := NewRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})

	radio.Disable()
	radioGroupTestTapItem(t, radio, 0)
	assert.Equal(t, "", selected, "Radio should have been disabled.")

	radio.Enable()
	radioGroupTestTapItem(t, radio, 0)
	assert.Equal(t, "Hi", selected, "Radio should have been re-enabled.")
}

func TestRadioGroup_Disabled(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi"}, func(string) {})
	assert.False(t, radio.Disabled())
	radio.Disable()
	assert.True(t, radio.Disabled())
	radio.Enable()
	assert.False(t, radio.Disabled())
}

func TestRadioGroup_Hovered(t *testing.T) {
	tests := []struct {
		name         string
		options      []string
		isHorizontal bool
	}{
		{
			name:         "Horizontal",
			options:      []string{"Hi", "Another"},
			isHorizontal: true,
		},
		{
			name:         "Vertical",
			options:      []string{"Hi", "Another"},
			isHorizontal: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			radio := NewRadioGroup(tt.options, nil)
			radio.horizontal = tt.isHorizontal
			item1 := test.TempWidgetRenderer(t, radio).Objects()[0].(*radioItem)
			render1 := radioGroupTestItemRenderer(t, radio, 0)
			render2 := radioGroupTestItemRenderer(t, radio, 1)

			assert.False(t, item1.hovered)
			assert.Equal(t, color.Transparent, render1.focusIndicator.FillColor())
			assert.Equal(t, color.Transparent, render2.focusIndicator.FillColor())

			radio.SetSelected("Hi")
			assert.Equal(t, color.Transparent, render1.focusIndicator.FillColor())
			assert.Equal(t, color.Transparent, render2.focusIndicator.FillColor())

			radio.SetSelected("Another")
			assert.Equal(t, color.Transparent, render1.focusIndicator.FillColor())
			assert.Equal(t, color.Transparent, render2.focusIndicator.FillColor())

			item1.HoverIn(&event.HoverEvent{
				PointEvent: event.PointEvent{
					Position: geo.NewPos(theme.Padding(), theme.Padding()),
				},
			})
			assert.True(t, item1.hovered)
			assert.Equal(t, theme.StateLayerHover(theme.Color(theme.ColorNameOnSurface)), render1.focusIndicator.FillColor())
			assert.Equal(t, color.Transparent, render2.focusIndicator.FillColor())

			item1.HoverOut()
			assert.False(t, item1.hovered)
			assert.Equal(t, color.Transparent, render1.focusIndicator.FillColor())
			assert.Equal(t, color.Transparent, render2.focusIndicator.FillColor())
		})
	}
}

func TestRadioGroup_Required(t *testing.T) {
	radio := NewRadioGroup([]string{"Hi", "There"}, func(string) {})
	radio.required = true
	assert.True(t, radio.required)
	assert.Equal(t, "", radio.selected, "the developer should select the default value if “none” is not wanted")

	radio = NewRadioGroup([]string{"Hi", "There"}, func(string) {})
	radio.SetSelected("There")
	radio.required = true
	assert.True(t, radio.required)
	assert.Equal(t, "There", radio.selected, "radio becoming required does not affect a valid selection")

	radio.SetSelected("")
	assert.True(t, radio.required)
	assert.Equal(t, "", radio.selected, "the developer should select the default value if “none” is not wanted")

	radio = NewRadioGroup([]string{"Hi", "There"}, func(string) {})
	radio.required = true
	radio.Resize(radio.MinSize())
	radio.SetSelected("Hi")
	require.Equal(t, "Hi", radio.selected)
	radioGroupTestTapItem(t, radio, 0)
	assert.Equal(t, "Hi", radio.selected, "tapping selected option of required radio does nothing")
	radioGroupTestTapItem(t, radio, 1)
	assert.Equal(t, "There", radio.selected)
}

func TestRadioGroupRenderer_ApplyTheme(t *testing.T) {
	radio := NewRadioGroup([]string{"Test"}, func(string) {})
	render := radioGroupTestItemRenderer(t, radio, 0)

	textSize := render.label.TextSize()
	customTextSize := textSize
	test.WithTestTheme(t, func() {
		render.Refresh()
		customTextSize = render.label.TextSize()
	})

	assert.NotEqual(t, textSize, customTextSize)
}

func radioGroupTestTapItem(t *testing.T, radio *RadioGroup, item int) {
	t.Helper()
	renderer := test.TempWidgetRenderer(t, radio)
	radioItem := renderer.Objects()[item].(*radioItem)
	radioItem.Tapped(&event.PointEvent{Position: geo.NewPos(theme.Padding(), theme.Padding())})
}

func radioGroupTestItemRenderer(t *testing.T, radio *RadioGroup, item int) *radioItemRenderer {
	t.Cleanup(func() { cache.DestroyRenderer(radio) })
	return cache.Renderer(test.TempWidgetRenderer(t, radio).Objects()[item].(core.Widget)).(*radioItemRenderer)
}
