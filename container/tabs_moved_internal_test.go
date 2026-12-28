package container

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A tab moved to other tabs gets a button of theirs. It brought the old one,
// which selected in the old tabs and stayed hidden if it was in their overflow.
func TestTabs_MovedItemGetsItsOwnButton(t *testing.T) {
	for name, build := range map[string]func(...*TabItem) baseTabs{
		"app": func(items ...*TabItem) baseTabs { return NewAppTabs(items...) },
		"doc": func(items ...*TabItem) baseTabs { return NewDocTabs(items...) },
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			from := NewAppTabs(makeTabItems(8)...)
			test.NewTempWindow(t, from).Resize(geo.NewSize(200, 200))
			moved := from.Items[7]
			moved.disable()
			require.False(t, moved.button.Visible())
			from.Remove(moved)

			to := build(NewTabItem("First", widget.NewLabel("first")), moved)
			test.NewTempWindow(t, to).Resize(geo.NewSize(600, 200))
			assert.True(t, moved.button.Visible())
			assert.True(t, moved.button.Disabled(), "a disabled tab stays disabled")
			moved.enable()
			test.Tap(moved.button)
			assert.Equal(t, 1, to.selected())
		})
	}
}
