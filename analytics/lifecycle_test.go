package analytics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	intapp "github.com/belluikit/bellui/v2/internal/app"
)

// fakeLifecycle is a minimal bellui.Lifecycle that captures the hooks so a test
// can drive the transitions.
type fakeLifecycle struct {
	started, stopped     func()
	foreground, exitedFg func()
}

var _ bellui.Lifecycle = (*fakeLifecycle)(nil)

func (l *fakeLifecycle) SetOnStarted(f func())           { l.started = f }
func (l *fakeLifecycle) SetOnStopped(f func())           { l.stopped = f }
func (l *fakeLifecycle) SetOnEnteredForeground(f func()) { l.foreground = f }
func (l *fakeLifecycle) SetOnExitedForeground(f func())  { l.exitedFg = f }

func TestAttach_SessionAndBackgroundFlush(t *testing.T) {
	sink := newFakeSink()
	tr, clk, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	lc := &fakeLifecycle{}
	Attach(tr, lc)

	// Started → session_start recorded, ticker resumed.
	lc.started()
	tr.mu.Lock()
	require.Len(t, tr.queue, 1)
	assert.Equal(t, "session_start", tr.queue[0].Name)
	tr.mu.Unlock()

	// Interval works while foregrounded.
	clk.Advance(DefaultInterval)
	clk.Tick()
	waitFlush(t, flushCh)
	assert.Equal(t, 1, sink.callCount(), "foreground interval flush")

	// Background edge → session_end + immediate flush + ticker suspended.
	tr.Track("mid", nil)
	lc.exitedFg()
	waitFlush(t, flushCh) // the worker sends it, not the hook (#1813)
	events := sink.allEvents()
	require.NotEmpty(t, events)
	assert.Equal(t, "session_end", events[len(events)-1].Name, "background flush delivered session_end")

	callsAfterBg := sink.callCount()
	clk.Advance(DefaultInterval)
	clk.Tick() // suspended: must not flush
	tr.mu.Lock()
	empty := len(tr.queue) == 0
	tr.mu.Unlock()
	assert.True(t, empty, "background flush drained the queue")
	assert.Equal(t, callsAfterBg, sink.callCount(), "no interval flush while backgrounded")
}

func TestDefaultTracker_NopSafe(t *testing.T) {
	// The package default is a safe no-op until SetDefault is called.
	Track("x", nil)
	Identify("id", nil)
	SetEnabled(true)
	assert.NoError(t, Flush())

	prev := Default()
	t.Cleanup(func() { SetDefault(prev) })

	sink := newFakeSink()
	tr, _, _, _ := newTestTracker(t, sink)
	SetDefault(tr)
	assert.Same(t, tr, Default().(*tracker))

	SetDefault(nil) // restores nop
	assert.NoError(t, Flush())
}

// TestAttach_KeepsAppHandlers pins #1863: on a lifecycle that can add
// handlers, Attach runs beside the app's handlers, set before or after it.
func TestAttach_KeepsAppHandlers(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	lc := &intapp.Lifecycle{}
	var ran []string
	lc.SetOnStarted(func() { ran = append(ran, "started-before") })
	lc.SetOnExitedForeground(func() { ran = append(ran, "exited-before") })
	Attach(tr, lc)
	lc.SetOnStopped(func() { ran = append(ran, "stopped-after") })
	lc.SetOnEnteredForeground(func() { ran = append(ran, "entered-after") })

	lc.OnStarted()()
	lc.OnEnteredForeground()()
	lc.OnExitedForeground()()
	waitFlush(t, flushCh)
	lc.OnStopped()()

	assert.Equal(t, []string{"started-before", "entered-after", "exited-before", "stopped-after"}, ran,
		"the app's handlers all ran")
	names := eventNames(sink.allEvents())
	assert.Contains(t, names, "session_start", "the tracker's started handler ran")
	assert.Contains(t, names, "session_end", "the tracker's background handler ran")
}

// TestAttach_AgainMovesAndCloseDetaches: Attach adds rather than replaces, so
// attaching twice must not run the tracker twice, and Close takes its handlers
// away.
func TestAttach_AgainMovesAndCloseDetaches(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	first, second := &intapp.Lifecycle{}, &intapp.Lifecycle{}
	Attach(tr, first)
	Attach(tr, first)
	first.OnStarted()()
	assert.Equal(t, 1, countQueued(tr, "session_start"), "attaching twice runs the tracker once")

	Attach(tr, second)
	assert.Nil(t, first.OnStarted(), "attaching elsewhere leaves the first lifecycle")
	require.NotNil(t, second.OnStarted())

	require.NoError(t, tr.Close())
	assert.Nil(t, second.OnStarted(), "Close removes the tracker's handlers")
	assert.Nil(t, second.OnStopped())
}

func countQueued(tr *tracker, name string) int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	n := 0
	for _, e := range tr.queue {
		if e.Name == name {
			n++
		}
	}
	return n
}

func eventNames(events []Event) []string {
	names := make([]string, len(events))
	for i, e := range events {
		names[i] = e.Name
	}
	return names
}
