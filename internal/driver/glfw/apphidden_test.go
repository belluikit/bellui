//go:build !wasm

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// hiddenRig is a driver with windows that exist only as state, and a record of
// what a listener was told.
type hiddenRig struct {
	d    *gLDriver
	told []bool
}

func newHiddenRig(t *testing.T, windows int) (*hiddenRig, []*window) {
	t.Helper()
	was := platformAppHidden
	platformAppHidden = func() bool { return false }
	t.Cleanup(func() { platformAppHidden = was })

	r := &hiddenRig{d: &gLDriver{}}
	r.d.AddAppHiddenListener(func(hidden bool) { r.told = append(r.told, hidden) })
	ws := make([]*window, windows)
	for i := range ws {
		ws[i] = &window{driver: r.d, created: true, visible: true}
		r.d.addWindow(ws[i])
	}
	return r, ws
}

// check runs the loop's check and returns what the listener was told by it.
func (r *hiddenRig) check() []bool {
	r.told = nil
	r.d.checkAppHidden()
	return r.told
}

// TestAppHidden_AllWindows is #2054: an app is hidden when the last of its
// windows is minimized or hidden, and shown when the first is back.
func TestAppHidden_AllWindows(t *testing.T) {
	r, ws := newHiddenRig(t, 2)
	assert.Empty(t, r.check(), "both windows shown")

	ws[0].iconifyChanged(nil, true)
	assert.Empty(t, r.check(), "one of two minimized")
	ws[1].iconifyChanged(nil, true)
	assert.Equal(t, []bool{true}, r.check(), "both minimized")
	assert.True(t, r.d.AppHidden())
	assert.Empty(t, r.check(), "told once")

	ws[0].iconifyChanged(nil, false)
	assert.Equal(t, []bool{false}, r.check(), "one restored")
	assert.False(t, r.d.AppHidden())

	ws[0].visible = false
	assert.Equal(t, []bool{true}, r.check(), "one hidden, the other minimized")
}

// TestAppHidden_OneStep: a window hidden as another is shown does not hide the
// app in between.
func TestAppHidden_OneStep(t *testing.T) {
	r, ws := newHiddenRig(t, 2)
	ws[1].visible = false
	assert.Empty(t, r.check())
	ws[0].visible = false
	ws[1].visible = true
	assert.Empty(t, r.check())
}

func TestAppHidden_PlatformHidesApp(t *testing.T) {
	r, ws := newHiddenRig(t, 1)
	hidden := true
	platformAppHidden = func() bool { return hidden }
	assert.Equal(t, []bool{true}, r.check(), "Cmd-H")

	ws[0].iconified = true
	hidden = false
	assert.Empty(t, r.check(), "unhidden, its window still minimized")
	ws[0].iconified = false
	assert.Equal(t, []bool{false}, r.check())
}

// TestAppHidden_OwnedWindow: a window goes with the window that owns it, and
// the platform sends no event for it.
func TestAppHidden_OwnedWindow(t *testing.T) {
	r, ws := newHiddenRig(t, 3)
	ws[1].parent = ws[0]
	ws[2].parent = ws[1]
	ws[0].iconified = true
	assert.Equal(t, []bool{true}, r.check(), "the owner minimized, two levels up")

	ws[0].closing = true
	assert.Equal(t, []bool{false}, r.check(), "an owner closing no longer counts")

	ws[1].parent = ws[2] // each owns the other: the check must still end
	assert.Empty(t, r.check())
}

// TestAppHidden_NoWindows: with no window to go by, before the first is shown
// and while the app quits, nothing is reported.
func TestAppHidden_NoWindows(t *testing.T) {
	r, ws := newHiddenRig(t, 1)
	ws[0].created, ws[0].visible = false, false
	assert.Empty(t, r.check(), "not shown yet")

	ws[0].created, ws[0].visible = true, true
	assert.Empty(t, r.check(), "the first window")

	ws[0].closing, ws[0].visible = true, false
	assert.Empty(t, r.check(), "closing")
	r.d.windows = nil
	assert.Empty(t, r.check(), "gone")
}

// TestAppHidden_RemoveListener: a listener may remove itself while it runs,
// without the next one missing the event.
func TestAppHidden_RemoveListener(t *testing.T) {
	r, ws := newHiddenRig(t, 1)
	var first, last int
	var remove func()
	remove = r.d.AddAppHiddenListener(func(bool) { first++; remove() })
	r.d.AddAppHiddenListener(func(bool) { last++ })

	ws[0].iconified = true
	assert.Equal(t, []bool{true}, r.check())
	ws[0].iconified = false
	assert.Equal(t, []bool{false}, r.check())
	assert.Equal(t, 1, first)
	assert.Equal(t, 2, last)
	remove() // again: nothing to remove
}
