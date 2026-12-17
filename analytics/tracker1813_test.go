package analytics

import (
	"errors"
	"fmt"
	"slices"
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
			saved := spoolHasEvent(t, store.data, "queued")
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

// limitedSink is a fakeSink with a batch limit, which can fail one call.
type limitedSink struct {
	*fakeSink
	max        int
	failOnCall int // 1-based; 0 never fails
	n          int
	// blockOnCall makes that call (1-based) report on entered, then wait
	// for release.
	blockOnCall       int
	entered, released chan struct{}
}

func (s *limitedSink) MaxBatch() int { return s.max }

func (s *limitedSink) Send(batch []Event) error {
	s.fakeSink.mu.Lock()
	s.n++
	fail := s.n == s.failOnCall
	block := s.n == s.blockOnCall
	s.fakeSink.mu.Unlock()
	if block {
		close(s.entered)
		<-s.released
	}
	if fail {
		s.fakeSink.mu.Lock()
		s.fakeSink.calls++
		s.fakeSink.mu.Unlock()
		return errors.New("limited sink failure")
	}
	return s.fakeSink.Send(batch)
}

// spoolHasEvent reports whether the spool holds an event with this name. It
// decodes the spool and compares names rather than searching its text: every
// spooled event also carries the session ID, whose random base-36 digits spell
// a short name like "e00" about once in 5,000 runs (#2012).
func spoolHasEvent(t *testing.T, spool []byte, name string) bool {
	t.Helper()
	if len(spool) == 0 {
		return false // nothing saved yet
	}
	events, err := unmarshalSpool(spool)
	require.NoError(t, err)
	return slices.Contains(eventNamesOf(events), name)
}

func trackNumbered(tr *tracker, n int) {
	for i := 0; i < n; i++ {
		tr.Track(fmt.Sprintf("e%02d", i), nil)
	}
}

func batchSizes(s *fakeSink) []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	sizes := make([]int, len(s.batches))
	for i, b := range s.batches {
		sizes[i] = len(b)
	}
	return sizes
}

// A sink with a batch limit gets no more than that per Send, and one flush
// drains the whole queue in order (#1813, owner's decision (b)).
func TestBatchLimit_ChunksAndDrainsInOneFlush(t *testing.T) {
	sink := &limitedSink{fakeSink: newFakeSink(), max: 25}
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	trackNumbered(tr, 60)
	require.NoError(t, tr.Flush())

	assert.Equal(t, []int{25, 25, 10}, batchSizes(sink.fakeSink))
	names := eventNamesOf(sink.allEvents())
	require.Len(t, names, 60)
	for i, n := range names {
		assert.Equal(t, fmt.Sprintf("e%02d", i), n, "sent in order, once each")
	}
	tr.mu.Lock()
	assert.Empty(t, tr.queue)
	tr.mu.Unlock()
}

// A failed chunk and the ones after it stay queued; the chunks before it are
// not sent again, and leave the spool.
func TestBatchLimit_FailedChunkKeepsOnlyTheRest(t *testing.T) {
	sink := &limitedSink{fakeSink: newFakeSink(), max: 25, failOnCall: 2}
	tr, _, store, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	trackNumbered(tr, 60)
	require.Error(t, tr.Flush())

	assert.Equal(t, []int{25}, batchSizes(sink.fakeSink), "the first chunk went out")
	tr.mu.Lock()
	require.Len(t, tr.queue, 35, "the failed chunk and the rest are queued")
	assert.Equal(t, "e25", tr.queue[0].Name, "oldest first")
	assert.Positive(t, tr.attempt, "the failure arms the backoff")
	tr.mu.Unlock()
	store.mu.Lock()
	spool := store.data
	store.mu.Unlock()
	assert.False(t, spoolHasEvent(t, spool, "e00"), "a delivered chunk leaves the spool")
	assert.True(t, spoolHasEvent(t, spool, "e25"), "an undelivered one stays")

	require.NoError(t, tr.Flush())
	assert.Equal(t, []int{25, 25, 10}, batchSizes(sink.fakeSink))
	names := eventNamesOf(sink.allEvents())
	require.Len(t, names, 60, "nothing delivered twice")
	for i, n := range names {
		assert.Equal(t, fmt.Sprintf("e%02d", i), n)
	}
}

// A sink without the capability, or with a limit of zero, gets the whole
// queue in one Send, as before.
func TestBatchLimit_NoneMeansOneSend(t *testing.T) {
	for name, sink := range map[string]Sink{
		"no capability": newFakeSink(),
		"zero limit":    &limitedSink{fakeSink: newFakeSink(), max: 0},
	} {
		t.Run(name, func(t *testing.T) {
			tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
			tr.SetEnabled(true)
			waitFlush(t, flushCh)
			trackNumbered(tr, 60)
			require.NoError(t, tr.Flush())
			fs, ok := sink.(*fakeSink)
			if !ok {
				fs = sink.(*limitedSink).fakeSink
			}
			assert.Equal(t, []int{60}, batchSizes(fs))
		})
	}
}

// The background edge drains a large offline spool in one flush: there is no
// per-flush cap.
func TestBatchLimit_BackgroundEdgeDrainsLargeSpool(t *testing.T) {
	sink := &limitedSink{fakeSink: newFakeSink(), max: 25}
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(5000), WithMaxSpool(5000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)
	lc := &fakeLifecycle{}
	Attach(tr, lc)

	trackNumbered(tr, 999)
	lc.exitedFg() // + session_end = 1000
	require.NoError(t, waitFlush(t, flushCh))

	sizes := batchSizes(sink.fakeSink)
	assert.Len(t, sizes, 40, "1000 events in 40 sends of 25")
	for _, n := range sizes {
		assert.LessOrEqual(t, n, 25)
	}
	assert.Len(t, sink.allEvents(), 1000)
}

func eventNamesOf(events []Event) []string {
	names := make([]string, len(events))
	for i, e := range events {
		names[i] = e.Name
	}
	return names
}

// While a later chunk is in flight, the spool already lacks the delivered
// ones and still has the one being sent, so a crash then neither resends nor
// loses anything. Events tracked during the drain wait for the next flush.
func TestBatchLimit_SpoolDuringDrainAndLateEvents(t *testing.T) {
	sink := &limitedSink{
		fakeSink: newFakeSink(), max: 25,
		blockOnCall: 2, entered: make(chan struct{}), released: make(chan struct{}),
	}
	tr, _, store, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	waitFlush(t, flushCh)
	trackNumbered(tr, 60)

	done := make(chan error, 1)
	go func() { done <- tr.Flush() }()
	select {
	case <-sink.entered:
	case err := <-done:
		t.Fatalf("the flush ended (%v) without a second send", err)
	case <-time.After(2 * time.Second):
		t.Fatal("the flush never sent a second chunk")
	}
	store.mu.Lock()
	spool := store.data
	store.mu.Unlock()
	assert.False(t, spoolHasEvent(t, spool, "e00"), "the delivered chunk left the spool")
	assert.True(t, spoolHasEvent(t, spool, "e25"), "the chunk in flight is still on disk")

	for i := 0; i < 30; i++ {
		tr.Track(fmt.Sprintf("late%02d", i), nil)
	}
	close(sink.released)
	require.NoError(t, <-done)

	assert.Equal(t, []int{25, 25, 10}, batchSizes(sink.fakeSink), "the flush drained what was queued when it began")
	tr.mu.Lock()
	assert.Len(t, tr.queue, 30, "events tracked meanwhile wait for the next flush")
	tr.mu.Unlock()
}
