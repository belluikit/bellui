package analytics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	intapp "github.com/belluikit/bellui/v2/internal/app"
)

// TestSetProps_SessionEvents pins #1947: the app's properties are on the
// tracker's own session events, which no caller of Track can reach.
func TestSetProps_SessionEvents(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, flushCh := newTestTracker(t, sink, WithBatchSize(1000))
	SetProps(tr, map[string]any{"$app_version": "951284e", "$os": "Android"}) // works while disabled
	tr.SetEnabled(true)
	waitFlush(t, flushCh)

	lc := &intapp.Lifecycle{}
	Attach(tr, lc)
	lc.OnStarted()()
	lc.OnExitedForeground()()
	waitFlush(t, flushCh)

	events := sink.allEvents()
	require.Equal(t, []string{"session_start", "session_end"}, eventNames(events))
	for _, e := range events {
		assert.Equal(t, map[string]any{"$app_version": "951284e", "$os": "Android"}, e.Props, e.Name)
	}
}

func TestSetProps_EventWinsAndMapsStayApart(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, _ := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)

	app := map[string]any{"os": "Android", "screen": "app"}
	SetProps(tr, app)
	app["os"] = "changed later"

	own := map[string]any{"screen": "home", "empty": nil}
	tr.Track("a", own)
	assert.Equal(t, map[string]any{"screen": "home", "empty": nil}, own, "the caller's map is not written to")

	SetProps(tr, map[string]any{"empty": "app", "build": 2}) // replaces, does not merge
	tr.Track("b", map[string]any{"empty": nil})
	tr.Track("c", nil)
	SetProps(tr, nil)
	tr.Track("d", nil)
	require.NoError(t, tr.Flush())

	events := sink.allEvents()
	require.Equal(t, []string{"a", "b", "c", "d"}, eventNames(events))
	assert.Equal(t, map[string]any{"os": "Android", "screen": "home", "empty": nil}, events[0].Props)
	assert.Equal(t, map[string]any{"empty": nil, "build": 2}, events[1].Props, "a nil the caller passed wins too")
	assert.Equal(t, map[string]any{"empty": "app", "build": 2}, events[2].Props)
	assert.Empty(t, events[3].Props)
}

// TestSetProps_IdentifyAndReset: identity traits are not event properties, and
// signing out does not change what the app is.
func TestSetProps_IdentifyAndReset(t *testing.T) {
	sink := newFakeSink()
	tr, _, _, _ := newTestTracker(t, sink, WithBatchSize(1000))
	tr.SetEnabled(true)
	SetProps(tr, map[string]any{"os": "Android"})

	tr.Identify("u1", map[string]any{"plan": "pro"})
	Reset(tr)
	tr.Track("after", nil)
	require.NoError(t, tr.Flush())

	events := sink.allEvents()
	require.Len(t, events, 2)
	assert.Nil(t, events[0].Props)
	assert.Equal(t, map[string]any{"plan": "pro"}, events[0].Traits)
	assert.Equal(t, map[string]any{"os": "Android"}, events[1].Props)
}

// TestSetProps_SpooledEventKeepsItsOwn: an event left on disk by one version
// of an app is sent by the next one with the version that recorded it.
func TestSetProps_SpooledEventKeepsItsOwn(t *testing.T) {
	store := &memStore{}
	offline := newFakeSink()
	offline.failNext = 1000 // SetEnabled has the worker flush
	old := New(offline, WithStore(store), WithBatchSize(1000))
	SetProps(old, map[string]any{"version": "1"})
	old.SetEnabled(true)
	old.Track("left", nil)
	require.NoError(t, Close(old))

	sink := newFakeSink()
	next := New(sink, WithStore(store), WithBatchSize(1000))
	t.Cleanup(func() { _ = Close(next) })
	SetProps(next, map[string]any{"version": "2"})
	next.SetEnabled(true)
	next.Track("new", nil)
	require.NoError(t, next.Flush())

	events := sink.allEvents()
	require.Equal(t, []string{"left", "new"}, eventNames(events))
	assert.Equal(t, map[string]any{"version": "1"}, events[0].Props)
	assert.Equal(t, map[string]any{"version": "2"}, events[1].Props)
}

func TestSetProps_OtherTrackersIgnored(t *testing.T) {
	assert.NotPanics(t, func() { SetProps(nopTracker{}, map[string]any{"a": 1}) })
}
