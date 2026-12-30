package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/tree"
)

// The renderer of a widget on no canvas is destroyed at the end of the update
// it was made in, and one on a canvas is kept (#2154).
func TestUnplacedWidgetsAreReleased(t *testing.T) {
	testClearAll()
	t.Cleanup(testClearAll)
	c := &dummyCanvas{}
	destroyed := map[string]bool{}
	widget := func(name string) *dummyWidget {
		return &dummyWidget{onDestroy: func() { destroyed[name] = true }}
	}
	gone, shown := widget("gone"), widget("shown")
	for _, w := range []*dummyWidget{gone, shown} {
		Renderer(w)
	}
	tree.SetRoot(shown, c)
	t.Cleanup(func() { tree.ClearRoot(shown, c); tree.Settle() })

	tree.Settle()

	assert.Equal(t, map[string]bool{"gone": true}, destroyed)
	assert.True(t, IsRendered(shown))
	assert.False(t, IsRendered(gone))
}
