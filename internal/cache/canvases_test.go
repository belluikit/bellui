package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// TestReleaseUnkept is #1075: the renderer of a widget on no canvas is
// destroyed.
func TestReleaseUnkept(t *testing.T) {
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

	released := ReleaseUnkept()

	assert.Equal(t, map[string]bool{"gone": true}, destroyed)
	assert.Equal(t, []core.CanvasObject{gone}, released)
	assert.True(t, IsRendered(shown))
	assert.False(t, IsRendered(gone))
}
