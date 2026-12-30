package container

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The bar lists every tab's button and hides the ones that don't fit, which
// are exactly the ones in the overflow menu (#2154). Resizing only shows and
// hides them.
func TestAppTabs_OverflowButtonsAreListedHidden(t *testing.T) {
	for name, loc := range map[string]TabLocation{"top": TabLocationTop, "leading": TabLocationLeading} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			tabs := NewAppTabs(makeTabItems(8)...)
			tabs.SetTabLocation(loc)
			w := test.NewTempWindow(t, tabs)
			r := cache.Renderer(tabs).(*appTabsRenderer)
			box := r.buttons
			counts := map[int]bool{}

			for _, size := range []float32{900, 300, 200, 420, 150, 900, 260} {
				w.Resize(geo.NewSize(size, size))
				require.Same(t, box, kids.Of(r.bar)[0])
				require.Len(t, kids.Of(box), 8)
				shown := len(buttonsIn(box))
				counts[shown] = true
				for i, item := range tabs.items {
					assert.Same(t, item.button, kids.Of(box)[i])
					assert.Equal(t, i < shown, item.button.Visible(), "button %d of %d shown, size %v", i, shown, size)
					assert.Equal(t, w.Canvas(), bellui.CurrentApp().Driver().CanvasForObject(item.button), "button %d", i)
				}
				assert.Equal(t, r.fittingTabs(tabs.Size()), shown, "a hidden button is measured as if shown")
				assert.Equal(t, shown < 8, r.action.Visible())
				if shown == 8 {
					continue
				}

				tabs.SelectIndex(7)
				test.Tap(r.action)
				require.Len(t, tabs.popUpMenu.Items(), 8-shown)
				tabs.popUpMenu.Hide()
				start := r.bar.Position().Add(r.action.Position())
				if r.verticalBar() {
					assert.Equal(t, start.Y, r.indicator.Position().Y, "the indicator marks the overflow button")
				} else {
					assert.Equal(t, start.X, r.indicator.Position().X, "the indicator marks the overflow button")
				}
				tabs.SelectIndex(0)
			}
			assert.Greater(t, len(counts), 2, "the sizes change how many fit: %v", counts)
		})
	}
}

// A button in the overflow menu has the theme and direction of the tabs.
func TestAppTabs_OverflowButtonsKeepThemeAndDirection(t *testing.T) {
	test.NewTempApp(t)
	tabs := NewAppTabs(makeTabItems(8)...)
	w := test.NewTempWindow(t, NewThemeOverride(NewDirectionScope(tabs, bellui.DirectionRTL), theme.DenseTheme()))
	w.Resize(geo.NewSize(250, 200))
	last := tabs.items[7].button
	require.False(t, last.Visible())
	pad := theme.SizeNameInnerPadding
	require.NotEqual(t, theme.Current().Size(pad), theme.DenseTheme().Size(pad))
	assert.Equal(t, theme.DenseTheme().Size(pad), last.Theme().Size(pad))
	assert.Equal(t, bellui.DirectionRTL, driver.ResolvedDirectionOf(last))
}

// A drag along the bar never picks a button in the overflow menu, which keeps
// the place it had when it was last in the bar.
func TestAppTabs_DragSkipsOverflowButtons(t *testing.T) {
	test.NewTempApp(t)
	tabs := NewAppTabs(makeTabItems(8)...)
	tabs.SetDragToSelect(true)
	w := test.NewTempWindow(t, tabs)
	w.Resize(geo.NewSize(900, 200)) // every button is in the bar, and placed
	w.Resize(geo.NewSize(300, 200))
	r := cache.Renderer(tabs).(*appTabsRenderer)
	shown := len(buttonsIn(r.buttons))
	require.Less(t, shown, 8)
	require.Greater(t, shown, 1)

	r.drag.at = 5000
	assert.Equal(t, r.tabCenter(shown-1), r.dragCenter())
	assert.Equal(t, shown-1, r.nearestEnabledTab(5000))
	r.placeDragIndicator()
	assert.Equal(t, r.tabCenter(shown-1)+r.buttonsOffset(), indicatorCenter(r))
}
