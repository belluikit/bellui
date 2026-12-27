package analytics

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
)

// slowStore is a memStore whose Save waits for release once it has started.
type slowStore struct {
	memStore
	started chan struct{} // receives one value per Save entered
	release func()        // lets saves through
	held    chan struct{} // closed by release
	saves   int           // Saves finished; guarded by memStore.mu
}

// newSlowStore releases its saves at the end of the test at the latest, so a
// failed test does not hang.
func newSlowStore(t *testing.T) *slowStore {
	held := make(chan struct{})
	s := &slowStore{started: make(chan struct{}, 1024), held: held, release: sync.OnceFunc(func() { close(held) })}
	t.Cleanup(s.release)
	return s
}

func (s *slowStore) Save(data []byte) error {
	s.started <- struct{}{}
	<-s.held
	err := s.memStore.Save(data)
	s.mu.Lock()
	s.saves++
	s.mu.Unlock()
	return err
}

func (s *slowStore) saveCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saves
}

func waitFor(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for " + what)
	}
}

// savedNames is the names of the events in the store.
func savedNames(t *testing.T, s Store) []string {
	t.Helper()
	data, err := s.Load()
	require.NoError(t, err)
	if data == nil {
		return nil
	}
	events, err := unmarshalSpool(data)
	require.NoError(t, err)
	var names []string
	for _, e := range events {
		names = append(names, e.Name)
	}
	return names
}

func newSlowTracker(t *testing.T, sink Sink, store Store) *tracker {
	t.Helper()
	// The clock and the batch size keep the worker from flushing on its own.
	tr := New(sink, WithClock(newFakeClock()), WithStore(store), WithBatchSize(1<<30)).(*tracker)
	if s, ok := store.(*slowStore); ok {
		t.Cleanup(func() { s.release(); _ = tr.Close() })
	} else {
		t.Cleanup(func() { _ = tr.Close() })
	}
	return tr
}

// Track returns while the spool is being written, and what was tracked during
// the write is saved by one more (#681).
func TestTrack_DoesNotWaitForTheSave(t *testing.T) {
	store := newSlowStore(t)
	tr := newSlowTracker(t, newFakeSink(), store)
	tr.mu.Lock()
	tr.enabled = true // no SetEnabled: its flush would save too
	tr.mu.Unlock()

	tr.Track("first", nil)
	waitFor(t, store.started, "the first save")
	tracked := make(chan struct{})
	go func() {
		defer close(tracked)
		for range 200 {
			tr.Track("more", nil)
		}
	}()
	waitFor(t, tracked, "Track during a save")
	assert.Zero(t, store.saveCount(), "the save is still in progress")

	store.release()
	require.Eventually(t, func() bool { return len(savedNames(t, store)) == 201 }, 5*time.Second, time.Millisecond,
		"the events are saved without a flush or a Close")
	assert.Equal(t, 2, store.saveCount(), "one save covers what was tracked during the first")
	require.NoError(t, tr.Close())
	assert.Equal(t, 2, store.saveCount(), "nothing changed, so Close has nothing to save")
}

// A tracker saves again after its save loop has ended.
func TestTrack_SavesAfterAnIdlePeriod(t *testing.T) {
	store := newSlowStore(t)
	store.release()
	tr := newSlowTracker(t, newFakeSink(), store)
	tr.mu.Lock()
	tr.enabled = true
	tr.mu.Unlock()
	for i, name := range []string{"a", "b", "c"} {
		tr.Track(name, nil)
		require.Eventually(t, func() bool {
			tr.mu.Lock()
			defer tr.mu.Unlock()
			return !tr.saving
		}, 5*time.Second, time.Millisecond)
		assert.Len(t, savedNames(t, store), i+1)
	}
}

// Withdrawing consent during a save leaves nothing on disk: it waits for the
// save, then clears.
func TestDisableDuringSave_ClearsSpool(t *testing.T) {
	store := newSlowStore(t)
	tr := newSlowTracker(t, newFakeSink(), store)
	tr.mu.Lock()
	tr.enabled = true
	tr.mu.Unlock()
	tr.Track("a", nil)
	waitFor(t, store.started, "the save")
	tr.Track("b", nil) // wants another save

	disabled := make(chan struct{})
	go func() {
		defer close(disabled)
		tr.SetEnabled(false)
	}()
	select {
	case <-disabled:
		t.Fatal("SetEnabled(false) cleared the spool with a save still writing it")
	case <-time.After(50 * time.Millisecond):
	}
	store.release()
	waitFor(t, disabled, "SetEnabled(false)")
	require.Eventually(t, func() bool {
		tr.mu.Lock()
		defer tr.mu.Unlock()
		return !tr.saving
	}, 5*time.Second, time.Millisecond)
	assert.False(t, store.saved(), "no save may follow the clear")
}

// A save that was wanted when consent was withdrawn does not happen after.
func TestDisableBeforeAWantedSave_SavesNothing(t *testing.T) {
	store := &memStore{}
	tr := newSlowTracker(t, newFakeSink(), store)
	tr.mu.Lock()
	tr.enabled = true
	tr.saving = true // no save loop: the save is made below
	tr.mu.Unlock()
	tr.Track("a", nil)
	tr.SetEnabled(false)
	tr.saveNow()
	assert.False(t, store.saved(), "no save may follow the clear")
}

// spoolReadingSink records what is on disk when a batch is sent.
type spoolReadingSink struct {
	t      *testing.T
	store  Store
	onDisk []string
}

func (s *spoolReadingSink) Send([]Event) error {
	s.onDisk = savedNames(s.t, s.store)
	return nil
}

// A batch is on disk before it is sent, and off it when Flush returns.
func TestFlush_SavesBeforeTheSendAndAfter(t *testing.T) {
	store := &memStore{}
	sink := &spoolReadingSink{t: t, store: store}
	tr := newSlowTracker(t, sink, store)
	tr.mu.Lock()
	tr.enabled = true
	tr.saving = true // no save loop: the flush itself must save
	tr.mu.Unlock()
	tr.Track("a", nil)
	tr.Track("b", nil)
	require.NoError(t, tr.Flush())
	assert.Equal(t, []string{"a", "b"}, sink.onDisk, "a crash during the send must find the batch")
	assert.Empty(t, savedNames(t, store), "a delivered batch would be sent again")
}

// Close returns with the queue on disk.
func TestClose_Saves(t *testing.T) {
	store := &memStore{}
	tr := newSlowTracker(t, newFakeSink(), store)
	tr.mu.Lock()
	tr.enabled = true
	tr.saving = true // no save loop: Close itself must save
	tr.mu.Unlock()
	tr.Track("a", nil)
	require.NoError(t, tr.Close())
	assert.Equal(t, []string{"a"}, savedNames(t, store))
}

// Clear reports a spool it could not remove, under either name, and not one
// that was never there.
func TestBelluiStore_ClearReportsAFailedRemoval(t *testing.T) {
	for _, name := range []string{spoolFileName, legacySpoolFileName} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			fs := &flakyStorage{Storage: bellui.CurrentApp().Storage()}
			s := newBelluiStore(fs)
			require.NoError(t, s.Clear())
			t.Cleanup(func() { fs.removeErr = nil; _ = s.Clear() })

			fs.removeErr = errors.New("remove failed")
			require.NoError(t, s.Clear(), "there is no spool to remove")

			w, err := fs.Create(name)
			require.NoError(t, err)
			_, err = w.Write([]byte("events = []"))
			require.NoError(t, err)
			require.NoError(t, w.Close())
			require.ErrorIs(t, s.Clear(), fs.removeErr)

			fs.removeErr = nil
			require.NoError(t, s.Clear())
			assert.False(t, docExists(fs, name))
		})
	}
}
