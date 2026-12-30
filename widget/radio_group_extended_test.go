package widget

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/stretchr/testify/assert"
)

type extendedRadioGroup struct {
	RadioGroup
}

func newextendedRadioGroup(opts []string, f func(string)) *extendedRadioGroup {
	ret := &extendedRadioGroup{}
	ret.options = opts
	ret.onChanged = f
	ret.ExtendBaseWidget(ret)

	return ret
}

func TestRadioGroup_Extended_Selected(t *testing.T) {
	selected := ""
	radio := newextendedRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})
	extendedRadioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "Hi", selected)
}

func TestRadioGroup_Extended_Unselected(t *testing.T) {
	selected := "Hi"
	radio := newextendedRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})
	radio.selected = selected
	extendedRadioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "", selected)
}

func TestRadioGroup_Extended_Append(t *testing.T) {
	radio := newextendedRadioGroup([]string{"Hi"}, nil)

	assert.Len(t, radio.options, 1)
	assert.Len(t, cache.Renderer(radio).(*radioGroupRenderer).items, 1)

	radio.options = append(radio.options, "Another")
	radio.Refresh()

	assert.Len(t, radio.options, 2)
	assert.Len(t, cache.Renderer(radio).(*radioGroupRenderer).items, 2)
}

func TestRadioGroup_Extended_Remove(t *testing.T) {
	radio := newextendedRadioGroup([]string{"Hi", "Another"}, nil)

	assert.Len(t, radio.options, 2)
	assert.Len(t, cache.Renderer(radio).(*radioGroupRenderer).items, 2)

	radio.options = radio.options[:1]
	radio.Refresh()

	assert.Len(t, radio.options, 1)
	assert.Len(t, cache.Renderer(radio).(*radioGroupRenderer).items, 1)
}

func TestRadioGroup_Extended_SetSelected(t *testing.T) {
	radio := newextendedRadioGroup([]string{"Hi", "Another"}, nil)

	radio.SetSelected("Another")

	assert.Equal(t, "Another", radio.selected)
}

func TestRadioGroup_Extended_Disable(t *testing.T) {
	selected := ""
	radio := newextendedRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})

	radio.Disable()
	extendedRadioGroupTestTapItem(t, radio, 0)

	assert.Equal(t, "", selected, "RadioGroup should have been disabled.")
}

func TestRadioGroup_Extended_Enable(t *testing.T) {
	selected := ""
	radio := newextendedRadioGroup([]string{"Hi"}, func(sel string) {
		selected = sel
	})

	radio.Disable()
	extendedRadioGroupTestTapItem(t, radio, 0)
	assert.Equal(t, "", selected, "Radio should have been disabled.")

	radio.Enable()
	extendedRadioGroupTestTapItem(t, radio, 0)
	assert.Equal(t, "Hi", selected, "Radio should have been re-enabled.")
}

func TestRadioGroup_Extended_Hovered(t *testing.T) {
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
			radio := newextendedRadioGroup(tt.options, nil)
			radio.horizontal = tt.isHorizontal
			item1 := test.TempWidgetRenderer(t, radio).Objects()[0].(*radioItem)
			render1 := cache.Renderer(item1).(*radioItemRenderer)
			render2 := cache.Renderer(test.TempWidgetRenderer(t, radio).Objects()[1].(*radioItem)).(*radioItemRenderer)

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

func TestRadioGroupRenderer_Extended_ApplyTheme(t *testing.T) {
	radio := newextendedRadioGroup([]string{"Test"}, func(string) {})
	render := cache.Renderer(test.TempWidgetRenderer(t, radio).Objects()[0].(*radioItem)).(*radioItemRenderer)

	textSize := render.label.TextSize()
	customTextSize := textSize
	test.WithTestTheme(t, func() {
		render.Refresh()
		customTextSize = render.label.TextSize()
	})

	assert.NotEqual(t, textSize, customTextSize)
}

func extendedRadioGroupTestTapItem(t *testing.T, radio *extendedRadioGroup, item int) {
	t.Helper()
	renderer := test.TempWidgetRenderer(t, radio)
	radioItem := renderer.Objects()[item].(*radioItem)
	radioItem.Tapped(&event.PointEvent{Position: geo.NewPos(theme.Padding(), theme.Padding())})
}
