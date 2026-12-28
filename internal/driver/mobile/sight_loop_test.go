//go:build gl && !wasm && (!windows || !ci)

package mobile

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
)

// The loop tells the objects when the app goes to the background, which no
// frame follows.
func Test_mobileDriver_SightFromTheLoop(t *testing.T) {
	d, w, a, on := newLoopDriver(t)
	see := &watcher{}
	see.ExtendBaseWidget(see)
	last := func() (v bool) {
		on(func() { v = len(see.told) > 0 && see.told[len(see.told)-1] })
		return v
	}
	on(func() { w.SetContent(see) })
	require.True(t, waitFor(2*time.Second, last), "told that it appeared")

	a.Send(lifecycle.Event{From: lifecycle.StageVisible, To: lifecycle.StageAlive})
	assert.True(t, waitFor(2*time.Second, func() bool { return !last() }), "told nothing as the app went")
	on(func() { assert.False(t, d.IsOnScreen(see)) })
}
