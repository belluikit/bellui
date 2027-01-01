//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/widget"
)

// watcher reports what it is told.
type watcher struct {
	widget.BaseWidget
	told chan bool
}

func (w *watcher) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}
func (w *watcher) Appeared()    { w.told <- true }
func (w *watcher) Disappeared() { w.told <- false }

// TestAppeared_RealWindow hides, minimizes and restores a real window, and
// hides the app, with nothing else that would draw a frame (#2165).
func TestAppeared_RealWindow(t *testing.T) {
	if onLoop(t, TestAppeared_RealWindow) {
		return
	}
	w := createWindow("Sight")
	defer w.Close()
	see := &watcher{told: make(chan bool, 8)}
	see.ExtendBaseWidget(see)
	w.SetContent(see)

	wait := func(want bool, after string) {
		t.Helper()
		got, told := arrives(see.told, 5*time.Second)
		require.True(t, told, "told nothing: %s", after)
		assert.Equal(t, want, got, after)
		assert.Equal(t, want, d.IsOnScreen(see), after)
		pause(200 * time.Millisecond) // macOS can only minimize a window it has put up
	}
	inLoop(w.window.Show)
	wait(true, "shown")
	inLoop(w.window.Hide)
	wait(false, "hidden")
	inLoop(w.window.Show)
	wait(true, "shown again")

	was := platformAppHidden
	inLoop(func() { platformAppHidden = func() bool { return true } })
	wait(false, "the app hidden")
	inLoop(func() { platformAppHidden = was })
	wait(true, "the app shown again")

	if build.IsWayland {
		return // it does not tell a window that it was minimized
	}
	inLoop(func() { w.viewport.Iconify() })
	wait(false, "minimized")
	inLoop(func() { w.viewport.Restore() })
	wait(true, "restored")
	assert.Empty(t, see.told, "told more than once")
}
