//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A widget is told that its window was hidden in the loop's next turn, and not
// only when the idle loop does its next tick, up to idleTick later.
func TestEventLoop_TellsSightWithoutATick(t *testing.T) {
	if onLoop(t, TestEventLoop_TellsSightWithoutATick) {
		return
	}
	w := createWindow("Turn")
	defer w.Close()
	see := &watcher{told: make(chan bool, 8)}
	see.ExtendBaseWidget(see)
	w.SetContent(see)
	w.window.Show()
	shown, told := arrives(see.told, 5*time.Second)
	require.True(t, told && shown, "not told that it was shown")
	over := after(5 * time.Second)
	turnLoop(func() bool { return d.idle(time.Now()) || over() })
	require.True(t, d.idle(time.Now()), "the loop has no rest")

	w.window.Hide()
	l := newEventLoop(d)
	ticked := l.lastTick
	wakeMainLoop() // so that the turn does not wait
	l.turn()
	assert.Equal(t, ticked, l.lastTick, "the turn did a tick, which tells it too")
	require.NotEmpty(t, see.told, "not told in that turn")
	assert.False(t, <-see.told)
}

// An idle loop does a tick when the last is idleTick ago, and then not again at
// once.
func TestEventLoop_IdleTick(t *testing.T) {
	if onLoop(t, TestEventLoop_IdleTick) {
		return
	}
	over := after(5 * time.Second)
	turnLoop(func() bool { return d.idle(time.Now()) || over() })
	require.True(t, d.idle(time.Now()), "the loop has no rest")

	l := newEventLoop(d)
	l.lastTick = l.lastTick.Add(-idleTick)
	before := time.Now()
	l.turn()
	ticked := l.lastTick
	assert.False(t, ticked.Before(before), "no tick, though one was due")
	wakeMainLoop()
	l.turn()
	assert.Equal(t, ticked, l.lastTick, "a second tick at once")
}
