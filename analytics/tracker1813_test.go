package analytics

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The lifecycle hooks run on the main goroutine, so they must not wait for a
// send: a slow network froze the window at every focus loss (#1813). They
// still put the queue on disk before they return.
func TestLifecycleHooks_DoNotWaitForTheSend(t *testing.T) {
	for _, hook := range []string{"exitedForeground", "stopped"} {
		t.Run(hook, func(t *testing.T) {
			sink := newFakeSink()
			sink.block = make(chan struct{})
			tr, _, store, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
			tr.SetEnabled(true)
			waitFlush(t, flushCh)
			lc := &fakeLifecycle{}
			Attach(tr, lc)
			tr.Track("queued", nil)

			returned := make(chan struct{})
			go func() {
				defer close(returned)
				if hook == "stopped" {
					lc.stopped()
				} else {
					lc.exitedFg()
				}
			}()
			select {
			case <-returned:
			case <-time.After(2 * time.Second):
				close(sink.block)
				t.Fatal("the hook waited for the sink")
			}
			store.mu.Lock()
			saved := bytes.Contains(store.data, []byte("queued"))
			store.mu.Unlock()
			assert.True(t, saved, "the queue was not on disk when the hook returned")

			close(sink.block)
			waitFlush(t, flushCh)
			names := []string{}
			for _, e := range sink.allEvents() {
				names = append(names, e.Name)
			}
			assert.Contains(t, names, "queued", "the worker sent the queue")
		})
	}
}

// Track and Identify keep copies of the caller's maps: a write to the map
// after the call raced the worker encoding it (#1813).
func TestTrackAndIdentify_CopyTheMaps(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	props := map[string]any{"k": "v"}
	traits := map[string]any{"plan": "free"}
	tr.Track("e", props)
	tr.Identify("u1", traits)
	props["k"] = "changed"
	traits["plan"] = "changed"
	require.NoError(t, tr.Flush())

	events := sink.allEvents()
	require.Len(t, events, 2)
	assert.Equal(t, "v", events[0].Props["k"])
	assert.Equal(t, "free", events[1].Traits["plan"])
}

// Close stops the worker even when its command channel is full. The stop was
// a command on that channel, dropped when it was full, and the worker went on
// sending after Close (#1813).
func TestClose_StopsTheWorkerWithAFullChannel(t *testing.T) {
	sink := newFakeSink()
	sink.block = make(chan struct{})
	sink.started = make(chan struct{})
	tr, _, _, _ := newTestTracker(t, sink, WithBatchSize(1))
	tr.SetEnabled(true)
	tr.Track("e", nil)
	select {
	case <-sink.started: // the worker is inside a slow send
	case <-time.After(2 * time.Second):
		t.Fatal("no send started")
	}
	for range 2 * cap(tr.ctrlCh) {
		tr.Track("more", nil) // each asks for a flush: the channel fills
	}
	require.Equal(t, cap(tr.ctrlCh), len(tr.ctrlCh), "the channel is full")

	require.NoError(t, tr.Close())
	close(sink.block)
	select {
	case <-tr.done:
	case <-time.After(2 * time.Second):
		t.Fatal("the worker outlived Close")
	}
	assert.Equal(t, 1, sink.callCount(), "a send started after Close")
}

// The background edge sends even inside a failed send's backoff window: it
// may be the app's last chance before it is frozen. The send moved to the
// worker, whose flushes respect the window (#1813).
func TestBackgroundEdge_SendsDuringBackoff(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)
	lc := &fakeLifecycle{}
	Attach(tr, lc)

	sink.mu.Lock()
	sink.failNext = 1
	sink.mu.Unlock()
	tr.Track("e", nil)
	require.Error(t, tr.Flush(), "the failure arms the backoff")
	calls := sink.callCount()

	lc.exitedFg()
	require.NoError(t, waitFlush(t, flushCh))
	assert.Equal(t, calls+1, sink.callCount(), "the background edge did not send")
}
