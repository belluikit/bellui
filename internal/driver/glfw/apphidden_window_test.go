//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/internal/build"
)

// TestAppHidden_RealWindow minimizes and restores a real window and waits for
// the loop to tell a listener: the GLFW callback is connected, and the loop
// checks (#2054). hack/apphiddenprobe covers the rest on each platform.
func TestAppHidden_RealWindow(t *testing.T) {
	if onLoop(t, TestAppHidden_RealWindow) {
		return
	}
	if build.IsWayland {
		t.Skip("Wayland does not tell a window that it was minimized")
	}
	w := createWindow("App hidden")
	defer w.Close()

	told := make(chan bool, 8)
	var remove func()
	var others []*window
	inLoop(func() {
		w.window.created = true // createWindow skips the Show that sets it
		w.window.Show()
		// Windows other tests left open would keep the app in sight.
		for _, win := range d.windows {
			if o := win.(*window); o != w.window && o.visible {
				o.visible = false
				others = append(others, o)
			}
		}
		remove = d.AddAppHiddenListener(func(hidden bool) { told <- hidden })
	})
	defer inLoop(func() {
		remove()
		for _, o := range others {
			o.visible = true
		}
	})

	wait := func(want bool, after string) {
		t.Helper()
		got, ok := arrives(told, 5*time.Second)
		require.True(t, ok, "the listener was told nothing after the window was %s", after)
		assert.Equal(t, want, got, after)
	}
	inLoop(func() { w.viewport.Iconify() })
	wait(true, "minimized")
	inLoop(func() { w.viewport.Restore() })
	wait(false, "restored")
}
