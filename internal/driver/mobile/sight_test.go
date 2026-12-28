//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/widget"
)

type watcher struct {
	widget.BaseWidget
	told []bool
}

func (w *watcher) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(belluicanvas.NewRectangle(nil))
}
func (w *watcher) Appeared()    { w.told = append(w.told, true) }
func (w *watcher) Disappeared() { w.told = append(w.told, false) }

// Test_mobileDriver_Sight: an object is told when the app goes to the
// background and comes back, and when another window covers its own (#2165).
func Test_mobileDriver_Sight(t *testing.T) {
	d := &driver{app: silentApp{}}
	w := d.CreateWindow("first").(*window)
	see := &watcher{}
	see.ExtendBaseWidget(see)
	w.SetContent(see)
	// told runs what the loop does before it waits.
	told := func(want ...bool) {
		t.Helper()
		d.checkSight()
		assert.Equal(t, want, see.told)
		see.told = nil
		if len(want) > 0 {
			assert.Equal(t, want[len(want)-1], d.IsOnScreen(see))
		}
	}
	cross := func(from, to lifecycle.Stage) {
		d.handleLifecycle(lifecycle.Event{From: from, To: to}, w)
	}

	tree.Settle()
	told()
	w.Show()
	told(true)
	cross(lifecycle.StageDead, lifecycle.StageFocused)
	told()
	cross(lifecycle.StageFocused, lifecycle.StageVisible) // under a system dialog
	told()
	cross(lifecycle.StageVisible, lifecycle.StageAlive)
	told(false)
	cross(lifecycle.StageAlive, lifecycle.StageFocused)
	told(true)

	second := d.CreateWindow("second").(*window)
	told()
	second.SetContent(widget.NewLabel("second"))
	second.Show()
	told(false)
	second.Close()
	told(true)
	w.Hide()
	told(false)
}
