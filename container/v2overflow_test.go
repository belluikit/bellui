//go:build v2tree

package container

import (
	"fmt"
	"testing"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
	"github.com/stretchr/testify/assert"
)

// Every button is listed; what doesn't fit is hidden, and a resize only shows
// and hides. The menu holds exactly the hidden ones.
func TestV2OverflowButtonsAreListedHidden(t *testing.T) {
	test.NewTempApp(t)
	for _, loc := range []TabLocation{TabLocationTop, TabLocationLeading} {
		tabs := NewAppTabs()
		for i := range 8 {
			tabs.Append(NewTabItem(fmt.Sprint("Tab ", i), widget.NewLabel("x")))
		}
		tabs.SetTabLocation(loc)
		w := test.NewTempWindow(t, tabs)
		seen := map[int]bool{}
		check := func(size float32) {
			w.Resize(geo.NewSize(size, size))
			tabs.Resize(geo.NewSize(size, size))
			r := cache.Renderer(tabs).(*appTabsRenderer)
			box := r.bar.Objects[0].(*bellui.Container)
			assert.Len(t, box.Objects, 8)
			shown := 0
			for i, o := range box.Objects {
				if o.Visible() {
					assert.Equal(t, shown, i, "a hidden button before a shown one")
					shown++
				}
				assert.Same(t, tree.Of(box), tree.Of(o).Parent())
			}
			assert.Equal(t, r.fittingTabs(tabs.Size()), shown, "size %v", size)
			assert.Equal(t, shown < 8, r.action.Visible())
			seen[shown] = true
			if shown < 8 {
				tabs.SelectIndex(7)
				test.Tap(r.action)
				assert.Len(t, tabs.popUpMenu.Items, 8-shown)
				tabs.popUpMenu.Hide()
				assert.Equal(t, float32(0), r.bar.Position().X)
			}
		}
		for _, size := range []float32{900, 300, 200, 420, 150, 900, 260} {
			check(size)
		}
		_ = tree.Canvas(tabs)
		assert.Greater(t, len(seen), 2, "the sizes did not change how many fit: %v", seen)
		// The same buttons stay linked however the bar is resized.
		before := tree.Links
		check(180)
		check(900)
		_ = tree.Canvas(tabs)
		t.Logf("links made by two resizes, menu included: %d; shown counts %v", tree.Links-before, seen)
	}
}

// A drag along the bar never lands on a button behind the overflow button,
// which keeps the place it had when it was last shown.
func TestV2DragSkipsHiddenButtons(t *testing.T) {
	test.NewTempApp(t)
	tabs := NewAppTabs()
	for i := range 8 {
		tabs.Append(NewTabItem(fmt.Sprint("Tab ", i), widget.NewLabel("x")))
	}
	tabs.DragToSelect = true
	w := test.NewTempWindow(t, tabs)
	w.Resize(geo.NewSize(900, 200)) // all shown, and placed
	w.Resize(geo.NewSize(300, 200))
	r := cache.Renderer(tabs).(*appTabsRenderer)
	shown := r.barState.shown
	assert.Less(t, shown, 8)
	assert.Equal(t, shown-1, r.nearestEnabledTab(5000), "the far end is the last shown tab")
	r.drag.at = 5000
	assert.Equal(t, r.tabCenter(shown-1), r.dragCenter())
}
