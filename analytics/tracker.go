package analytics

import (
	"maps"
	"math/rand/v2"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
)

// worker control commands.
type ctrl int

const (
	ctrlFlush   ctrl = iota // size-triggered flush request
	ctrlSuspend             // suspend the interval ticker (backgrounded)
	ctrlResume              // (re)start the interval ticker (foregrounded)
)

// tracker is the concrete [Tracker].
type tracker struct {
	sink Sink
	cfg  config

	mu      sync.Mutex // guards the fields below
	enabled bool
	loaded  bool // spool has been drained from disk since enabling
	queue   []Event
	// inflight is the batch a send has taken out of queue, until the send's
	// outcome is known. The spool keeps it ahead of queue meanwhile, so a crash
	// mid-send still finds it on the next launch (#670).
	inflight []Event
	// queuePieces and inflightPieces hold each event's spool encoding, index
	// for index with queue and inflight, so a save joins them rather than
	// encoding every queued event again (#657). A nil piece (its encoding
	// failed) makes the save encode the whole spool instead.
	queuePieces    [][]byte
	inflightPieces [][]byte
	// backoff state
	attempt     int
	nextRetryAt time.Time
	sessionID   string
	userID      string
	// props are the app's own, added to every tracked event (see SetProps).
	props map[string]any
	// dirty says the queue has changed since the spool was last saved, and
	// saving that a saveLoop is running and will see it.
	dirty  bool
	saving bool

	flushMu sync.Mutex // serializes sink.Send across all flush paths
	// saveMu serializes the store. It is never taken with mu held: a save is
	// file I/O, and Track must not wait for it (#681).
	saveMu sync.Mutex

	ctrlCh chan ctrl
	// forceFlush makes the worker's next flush ignore the backoff window. It
	// is a flag, not a command, so it holds even when the signal that asks
	// for that flush finds ctrlCh full.
	forceFlush atomic.Bool
	// stop is closed by Close. A channel, not a command on ctrlCh: a full
	// ctrlCh dropped the stop, and the worker outlived Close (#1813).
	stop chan struct{}
	// done is closed when the worker returns.
	done         chan struct{}
	closeOnce    sync.Once
	persistErrer sync.Once // log a spool-persist failure at most once

	// detach removes the lifecycle handlers attach added; nil when it added
	// none. Guarded by mu.
	detach func()
}

var _ Tracker = (*tracker)(nil)

// New returns a consent-gated [Tracker] delivering batches to sink. The tracker
// starts DISABLED (see the package doc's consent invariant): call SetEnabled
// (true) once the app has consent.
//
// When no [WithStore] option is given, the spool is backed by the current app's
// storage sandbox if a [bellui.App] exists, otherwise by a non-persistent in-
// memory store.
func New(sink Sink, opts ...Option) Tracker {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.store == nil {
		cfg.store = defaultStore()
	}
	if cfg.rand == nil {
		cfg.rand = rand.Float64
	}
	t := &tracker{
		sink:   sink,
		cfg:    cfg,
		ctrlCh: make(chan ctrl, 8),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	t.sessionID = t.newSessionID()
	go t.run()
	return t
}

// defaultStore backs the spool with app storage when an app exists, else memory.
func defaultStore() Store {
	if app := bellui.CurrentApp(); app != nil {
		if s := app.Storage(); s != nil {
			return newBelluiStore(s)
		}
	}
	return &memStore{}
}

// newSessionID returns an ephemeral per-run identifier. It is NOT persisted as
// an identity and is regenerated every launch, so it is not a device/install ID.
func (t *tracker) newSessionID() string {
	return strconv.FormatInt(t.cfg.clock.Now().UnixNano(), 36) + "-" + strconv.FormatUint(rand.Uint64(), 36)
}

// Track implements [Tracker]. It never performs network I/O. It keeps a copy
// of props: the caller's map was kept, so a write to it after Track raced the
// worker encoding it, a fatal concurrent map access (#1813). The copy is
// shallow; a map or slice inside props is still shared.
func (t *tracker) Track(event string, props map[string]any) {
	t.enqueue(Event{
		Kind:      KindTrack,
		Name:      event,
		Props:     maps.Clone(props),
		Timestamp: t.cfg.clock.Now(),
	})
}

// Identify implements [Tracker]. It never performs network I/O.
func (t *tracker) Identify(id string, traits map[string]any) {
	t.mu.Lock()
	if !t.enabled {
		t.mu.Unlock()
		return
	}
	t.userID = id
	t.mu.Unlock()
	t.enqueue(Event{
		Kind:      KindIdentify,
		UserID:    id,
		Traits:    maps.Clone(traits), // as Track's props
		Timestamp: t.cfg.clock.Now(),
	})
}

// enqueue appends an event to the queue (dropping it when disabled), adding the
// app's properties to it, so e.Props must be a map the tracker owns. It asks for
// the spool to be saved, and — never synchronously sending — asks the worker to
// flush when the batch threshold is reached.
func (t *tracker) enqueue(e Event) {
	t.mu.Lock()
	if !t.enabled {
		t.mu.Unlock()
		return // consent gate: drop, nothing spooled, nothing sent
	}
	e.SessionID = t.sessionID
	if e.UserID == "" {
		e.UserID = t.userID
	}
	if e.Kind == KindTrack && len(t.props) > 0 {
		if e.Props == nil {
			e.Props = make(map[string]any, len(t.props))
		}
		for k, v := range t.props {
			if _, set := e.Props[k]; !set { // the event's own value wins
				e.Props[k] = v
			}
		}
	}
	piece, _ := spoolPiece(e)
	t.queue = append(t.queue, e)
	t.queuePieces = append(t.queuePieces, piece)
	t.evictLocked()
	t.saveSoonLocked()
	trigger := len(t.queue) >= t.cfg.batchSize
	t.mu.Unlock()

	if trigger {
		t.signal(ctrlFlush)
	}
}

// evictLocked enforces the spool cap, oldest-first.
func (t *tracker) evictLocked() {
	if over := len(t.queue) - t.cfg.maxSpool; over > 0 {
		t.queue = t.queue[over:]
		t.queuePieces = t.queuePieces[over:]
	}
}

// signal sends a worker command without blocking (drops if the buffer is full,
// which is safe: a flush is already pending in that case).
func (t *tracker) signal(c ctrl) {
	select {
	case t.ctrlCh <- c:
	default:
	}
}

// Flush implements [Tracker]. It is the one explicitly synchronous path.
func (t *tracker) Flush() error {
	return t.doFlush(true)
}

// SetEnabled implements [Tracker].
func (t *tracker) SetEnabled(enabled bool) {
	// Held throughout: a save in progress finishes before the spool is cleared
	// and none starts after, so events a user opted out of cannot come back.
	t.saveMu.Lock()
	defer t.saveMu.Unlock()
	t.mu.Lock()
	if enabled == t.enabled {
		t.mu.Unlock()
		return
	}
	t.enabled = enabled
	if enabled {
		// Drain any spool left by a previous run (oldest-first).
		if !t.loaded {
			t.loadSpoolLocked()
			t.loaded = true
		}
		t.mu.Unlock()
		t.signal(ctrlResume)
		t.signal(ctrlFlush)
		return
	}
	// Disabling: drop everything and clear the disk spool.
	t.queue, t.queuePieces = nil, nil
	t.inflight, t.inflightPieces = nil, nil
	t.attempt = 0
	t.nextRetryAt = time.Time{}
	t.loaded = false
	t.dirty = false
	store := t.cfg.store
	t.mu.Unlock()
	if err := store.Clear(); err != nil {
		bellui.LogError("analytics: failed to clear the spool", err)
	}
	t.signal(ctrlSuspend)
}

// loadSpoolLocked reads the persisted spool into the front of the queue.
func (t *tracker) loadSpoolLocked() {
	data, err := t.cfg.store.Load()
	if err != nil || len(data) == 0 {
		return
	}
	spooled, err := unmarshalSpool(data)
	if err != nil {
		return
	}
	// Spooled events are older, so they lead.
	pieces := make([][]byte, len(spooled), len(spooled)+len(t.queuePieces))
	for i, e := range spooled {
		pieces[i], _ = spoolPiece(e)
	}
	t.queue = append(spooled, t.queue...)
	t.queuePieces = append(pieces, t.queuePieces...)
	t.evictLocked()
}

// saveSoonLocked has the spool saved off this goroutine. Changes made during a
// save are saved together by the next one, so a burst of Tracks costs few
// writes. A crash loses what was queued since the last save (#681).
func (t *tracker) saveSoonLocked() {
	t.dirty = true
	if t.saving {
		return
	}
	t.saving = true
	go t.saveLoop()
}

// saveLoop saves the spool until nothing has changed. Only one runs at a time.
func (t *tracker) saveLoop() {
	for {
		t.saveNow()
		t.mu.Lock()
		if !t.dirty {
			t.saving = false
			t.mu.Unlock()
			return
		}
		t.mu.Unlock()
	}
}

// saveNow returns once every change made before the call is in the spool. It
// does file I/O, so it is for the paths that may wait: a flush, Close.
func (t *tracker) saveNow() {
	t.saveMu.Lock()
	defer t.saveMu.Unlock()

	t.mu.Lock()
	if !t.dirty {
		t.mu.Unlock()
		return
	}
	t.dirty = false
	events, pieces := t.spoolLocked()
	t.mu.Unlock()
	t.save(events, pieces)
}

// spoolLocked is what the disk spool should hold: any in-flight batch, then the
// queue, newest maxSpool events at most (the cap the queue's own eviction
// keeps, oldest first). The slices stay valid after mu is released: the queue
// is only appended to and resliced, never written in place.
func (t *tracker) spoolLocked() ([]Event, [][]byte) {
	events, pieces := t.queue, t.queuePieces
	if len(t.inflight) > 0 {
		events = append(append(make([]Event, 0, len(t.inflight)+len(t.queue)), t.inflight...), t.queue...)
		pieces = append(append(make([][]byte, 0, len(events)), t.inflightPieces...), t.queuePieces...)
	}
	if over := len(events) - t.cfg.maxSpool; over > 0 {
		events, pieces = events[over:], pieces[over:]
	}
	return events, pieces
}

// save checkpoints the disk spool. The caller holds saveMu.
func (t *tracker) save(events []Event, pieces [][]byte) {
	data, err := spoolData(events, pieces)
	if err != nil {
		return
	}
	// Best-effort checkpoint. A failure here means the spool is not durable
	// (crash-safety / next-launch drain won't work), so surface it once rather
	// than swallowing it silently — a silent swallow hid the store creation bug
	// in pre-rebrand tracker #699.
	if err := t.cfg.store.Save(data); err != nil {
		t.persistErrer.Do(func() {
			bellui.LogError("analytics: failed to persist spool (offline durability disabled)", err)
		})
	}
}

// spoolData is the spool for events: joined from their cached pieces, or
// encoded whole when a piece is missing.
func spoolData(events []Event, pieces [][]byte) ([]byte, error) {
	for _, p := range pieces {
		if p == nil {
			return marshalSpool(events)
		}
	}
	if len(pieces) != len(events) {
		return marshalSpool(events) // never expected; the slices move together
	}
	return joinSpool(pieces), nil
}

// backoff returns the retry delay for the given attempt (1-based), capped and
// full-jittered.
func (t *tracker) backoff(attempt int) time.Duration {
	d := t.cfg.backoffBase
	for i := 1; i < attempt && d < t.cfg.backoffMax; i++ {
		d *= 2
	}
	if d > t.cfg.backoffMax {
		d = t.cfg.backoffMax
	}
	// Full jitter: random in [0, d].
	return time.Duration(t.cfg.rand() * float64(d))
}

// doFlush attempts one batched send. It performs exactly one sink.Send call and
// returns the sink error. When force is false it respects the backoff gate.
func (t *tracker) doFlush(force bool) error {
	// The queue must be on disk before a send, and before waiting for another
	// flush's: the app may be killed meanwhile, and going to the background is
	// when one is sent.
	t.saveNow()
	t.flushMu.Lock()
	defer t.flushMu.Unlock()
	t.saveNow()
	// And so must the outcome when Flush returns, so that a delivered batch is
	// not sent again.
	defer t.saveNow()

	t.mu.Lock()
	if !t.enabled || len(t.queue) == 0 {
		t.mu.Unlock()
		return nil
	}
	now := t.cfg.clock.Now()
	if !force && !t.nextRetryAt.IsZero() && now.Before(t.nextRetryAt) {
		t.mu.Unlock()
		return nil // radio backoff: do not retry into a dead radio
	}
	// The flush drains what is queued now, one Send per chunk when the sink
	// has a batch limit (#1813). Events tracked during the sends wait for the
	// next flush, so a steady stream of them cannot keep this one going.
	remaining := len(t.queue)
	t.mu.Unlock()

	limit := 0
	if l, ok := t.sink.(BatchLimiter); ok {
		limit = l.MaxBatch()
	}
	for remaining > 0 {
		n := remaining
		if limit > 0 && n > limit {
			n = limit
		}
		sent, more, err := t.sendChunk(n, now)
		if err != nil || !more {
			return err
		}
		remaining -= sent
		if remaining > 0 {
			// Delivered chunks leave the spool before the next send, so a
			// crash mid-drain does not send them again.
			t.saveNow()
		}
	}
	return nil
}

// sendChunk sends the first n events of the queue, or all of it when it is
// shorter, and reports how many it sent. more is false when the flush must
// stop: the send failed, consent was withdrawn, or the queue is empty.
func (t *tracker) sendChunk(n int, now time.Time) (sent int, more bool, err error) {
	t.mu.Lock()
	if !t.enabled || len(t.queue) == 0 {
		t.mu.Unlock()
		return 0, false, nil
	}
	n = min(n, len(t.queue))
	// Take the chunk out of the queue up front so events appended during the
	// (unlocked) send are preserved, and concurrent eviction — which trims the
	// front, i.e. the very events being sent — cannot corrupt the post-send
	// accounting. On failure the chunk is returned to the front of the queue.
	// The chunk stays on disk until the outcome is known: it is kept as
	// inflight, which spoolLocked puts ahead of the queue, so a Track during
	// the send cannot save a spool without it, and a crash mid-send still
	// recovers it on the next launch (at-least-once, #670). New slices, so
	// that appends to the queue never write into the chunk's backing array.
	batch, batchPieces := t.queue[:n:n], t.queuePieces[:n:n]
	t.queue, t.queuePieces = t.queue[n:], t.queuePieces[n:]
	t.inflight, t.inflightPieces = batch, batchPieces
	t.mu.Unlock()

	// Network happens with mu released so Track never blocks behind a send.
	err = t.sink.Send(batch)

	t.mu.Lock()
	defer t.mu.Unlock()
	t.inflight, t.inflightPieces = nil, nil
	if !t.enabled {
		// Consent was withdrawn during the send: SetEnabled(false) already
		// dropped the queue and cleared the spool. Do not re-queue the in-flight
		// batch or ask for a save — it would write the now-nil queue as an
		// empty spool *after* SetEnabled's store.Clear(), resurrecting a
		// spool the user opted out of (a rare drain-race, but real).
		t.queue, t.queuePieces = nil, nil
		return 0, false, err
	}
	if err != nil {
		// Return the events to the front (oldest lead), re-bound the spool, and
		// schedule a backed-off retry. Chunks already delivered stay delivered.
		t.queue = append(batch, t.queue...)
		t.queuePieces = append(batchPieces, t.queuePieces...)
		t.evictLocked()
		t.attempt++
		t.nextRetryAt = now.Add(t.backoff(t.attempt))
		// The spool does not change: it already has the batch ahead of the queue.
		return 0, false, err
	}
	// Success: the chunk is already removed. Reset backoff and checkpoint
	// the (now shorter) spool.
	t.attempt = 0
	t.nextRetryAt = time.Time{}
	t.dirty = true // saved before the next chunk, or as doFlush returns
	return n, len(t.queue) > 0, nil
}

// run is the background worker: it owns the interval ticker and performs all
// non-explicit flushes. Track never runs here-synchronous network I/O — every
// send is on this goroutine or an explicit Flush caller.
func (t *tracker) run() {
	var ticker Ticker
	var tick <-chan time.Time
	stopTicker := func() {
		if ticker != nil {
			ticker.Stop()
			ticker = nil
			tick = nil
		}
	}
	defer stopTicker()
	defer close(t.done)

	for {
		select {
		case <-t.stop:
			return
		case c := <-t.ctrlCh:
			if t.stopped() { // select picks at random among ready cases
				return
			}
			switch c {
			case ctrlSuspend:
				stopTicker()
			case ctrlResume:
				if ticker == nil {
					ticker = t.cfg.clock.NewTicker(t.cfg.interval)
					tick = ticker.C()
				}
			case ctrlFlush:
				t.notify(t.doFlush(t.forceFlush.Swap(false)))
			}
		case <-tick:
			if t.stopped() {
				return
			}
			t.notify(t.doFlush(t.forceFlush.Swap(false)))
		}
	}
}

// stopped reports whether Close has been called.
func (t *tracker) stopped() bool {
	select {
	case <-t.stop:
		return true
	default:
		return false
	}
}

// notify feeds the test-only flush hook, if configured.
func (t *tracker) notify(err error) {
	if t.cfg.flushNotify != nil {
		select {
		case t.cfg.flushNotify <- err:
		default:
		}
	}
}

// Close stops the background worker and returns once the queue is in the spool.
// It does not flush; callers that want a final delivery should Flush first.
// Safe to call multiple times.
func (t *tracker) Close() error {
	defer t.saveNow()
	t.detachLifecycle()
	t.closeOnce.Do(func() {
		close(t.stop)
	})
	return nil
}

// attach wires the tracker's session lifecycle to a [bellui.Lifecycle].
func (t *tracker) attach(lc bellui.Lifecycle) {
	started := func() {
		t.startSession()
		t.signal(ctrlResume)
	}
	entered := func() {
		t.signal(ctrlResume)
	}
	exited := func() {
		// Background edge: track the session end, put the queue on disk
		// before the process may be frozen, have the worker send it now (the
		// workhorse), then suspend the interval timer.
		t.Track("session_end", nil)
		t.flushSoon()
		t.signal(ctrlSuspend)
	}
	stopped := t.flushSoon

	ol, ok := lc.(bellui.ObservableLifecycle)
	if !ok {
		// No way to run beside the app's handlers: take the four slots, and
		// say so, because the app loses any handler it set before (#1863).
		bellui.LogError("analytics: the lifecycle cannot add handlers, so Attach replaces "+
			"the app's started, stopped, foreground and background handlers", nil)
		t.detachLifecycle()
		lc.SetOnStarted(started)
		lc.SetOnEnteredForeground(entered)
		lc.SetOnExitedForeground(exited)
		lc.SetOnStopped(stopped)
		return
	}

	removers := []func(){
		ol.AddOnStarted(started),
		ol.AddOnEnteredForeground(entered),
		ol.AddOnExitedForeground(exited),
		ol.AddOnStopped(stopped),
	}
	t.mu.Lock()
	previous := t.detach
	t.detach = func() {
		for _, remove := range removers {
			remove()
		}
	}
	t.mu.Unlock()
	if previous != nil {
		// Attaching again moves the tracker; it does not run it twice.
		previous()
	}
}

// detachLifecycle removes the handlers attach added, if it added any.
func (t *tracker) detachLifecycle() {
	t.mu.Lock()
	detach := t.detach
	t.detach = nil
	t.mu.Unlock()
	if detach != nil {
		detach()
	}
}

// flushSoon saves the spool, then has the worker send it, ignoring the backoff
// window. The lifecycle hooks run on the main goroutine: they flushed there,
// so a send (30 s per request) froze the window at every focus loss on a slow
// network (#1813). Saving is local file I/O; the send is the worker's, and if
// the process is frozen first the spool sends it on the next launch.
func (t *tracker) flushSoon() {
	t.saveNow()
	t.forceFlush.Store(true)
	t.signal(ctrlFlush)
}

// startSession rotates the ephemeral session id and records a session_start.
func (t *tracker) startSession() {
	t.mu.Lock()
	t.sessionID = t.newSessionID()
	t.mu.Unlock()
	t.Track("session_start", nil)
}

// setProps replaces the app's properties (see [SetProps]).
func (t *tracker) setProps(props map[string]any) {
	props = maps.Clone(props) // as Track's props
	t.mu.Lock()
	t.props = props
	t.mu.Unlock()
}

// reset forgets the app's identity and rotates the session id (see [Reset]).
func (t *tracker) reset() {
	t.mu.Lock()
	t.userID = ""
	t.sessionID = t.newSessionID()
	t.mu.Unlock()
}
