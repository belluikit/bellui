package component

import (
	"time"

	"github.com/belluikit/bellui/v2"
)

// TimelineConfig configures timeline playback through a sequence of chart states.
type TimelineConfig struct {
	// Interval between auto-advance steps (default 2s).
	Interval time.Duration
	// AutoPlay starts playback when the timeline's TimelineControls are first
	// shown (default false). A timeline without controls starts with Play.
	AutoPlay bool
	// Loop restarts from the beginning after reaching the end (default false).
	Loop bool
}

// TimelineState manages playback state.
type TimelineState struct {
	config  TimelineConfig
	current int
	total   int
	playing bool
	ticker  *time.Ticker
	stopCh  chan struct{}
	onStep  func(index int) // callback to apply step

	autoPlayed  bool           // AutoPlay has started playback, once
	watchers    map[int]func() // called when something controls show has changed
	nextWatcher int
}

// watch has f called when something controls show has changed, until the returned
// function is called.
func (ts *TimelineState) watch(f func()) (stop func()) {
	if ts.watchers == nil {
		ts.watchers = make(map[int]func())
	}
	id := ts.nextWatcher
	ts.nextWatcher++
	ts.watchers[id] = f
	return func() { delete(ts.watchers, id) }
}

func (ts *TimelineState) changed() {
	for _, f := range ts.watchers {
		f()
	}
}

// NewTimelineState creates a timeline state with the given step count and callback.
func NewTimelineState(total int, cfg TimelineConfig, onStep func(int)) *TimelineState {
	cfg.Interval = intervalOf(cfg)
	return &TimelineState{
		config: cfg,
		total:  max(0, total),
		onStep: onStep,
	}
}

func intervalOf(cfg TimelineConfig) time.Duration {
	if cfg.Interval <= 0 {
		return 2 * time.Second
	}
	return cfg.Interval
}

// Current returns the index of the step on show. GoTo, Next and Prev change it.
func (ts *TimelineState) Current() int { return ts.current }

// Playing reports whether the timeline steps by itself. Play and Stop change it.
func (ts *TimelineState) Playing() bool { return ts.playing }

// Total returns the number of steps.
func (ts *TimelineState) Total() int { return ts.total }

// SetTotal changes the number of steps, as when there is more data. A step on show
// that is gone gives way to the last one. Without any steps it stops playing.
func (ts *TimelineState) SetTotal(total int) {
	total = max(0, total)
	if ts.total == total {
		return
	}
	ts.total = total
	if total == 0 {
		ts.current = 0
		ts.Stop()
	} else if ts.current >= total {
		ts.GoTo(total - 1)
		return
	}
	ts.changed()
}

// Config returns how the timeline plays.
func (ts *TimelineState) Config() TimelineConfig { return ts.config }

// SetConfig changes how the timeline plays, also while it does: the next step comes
// after the new interval. AutoPlay counts when the controls are first shown.
func (ts *TimelineState) SetConfig(cfg TimelineConfig) {
	cfg.Interval = intervalOf(cfg)
	if ts.config == cfg {
		return
	}
	if ts.ticker != nil && cfg.Interval != ts.config.Interval {
		ts.ticker.Reset(cfg.Interval)
	}
	ts.config = cfg
	ts.changed()
}

// Play starts auto-advancing through steps. Each step, and its callback, runs
// on the UI thread; call Play, Stop and the step methods from there too.
func (ts *TimelineState) Play() {
	if ts.playing || ts.total <= 0 {
		return
	}
	ts.playing = true
	ticker := time.NewTicker(ts.config.Interval)
	stop := make(chan struct{})
	ts.ticker, ts.stopCh = ticker, stop
	ts.changed()
	go func() {
		for {
			select {
			case <-ticker.C:
				// Advance on the UI thread: onStep updates the chart, and the
				// app reads Current and Playing there too. The goroutine used
				// to call Next itself (#343).
				bellui.Do(func() {
					if ts.stopCh != stop { // stopped, or restarted, since this tick
						return
					}
					ts.Next()
					if !ts.config.Loop && ts.current >= ts.total-1 {
						ts.Stop()
					}
				})
			case <-stop:
				return
			}
		}
	}()
}

// Stop halts auto-advance.
func (ts *TimelineState) Stop() {
	if ts.playing {
		ts.playing = false
		defer ts.changed()
	}
	if ts.ticker != nil {
		ts.ticker.Stop()
		ts.ticker = nil
	}
	if ts.stopCh != nil {
		// Closing rather than sending: a send the goroutine was not waiting
		// for was dropped, and the goroutine then waited forever.
		close(ts.stopCh)
		ts.stopCh = nil
	}
}

// Next advances to the next step.
func (ts *TimelineState) Next() {
	if ts.total <= 0 {
		return
	}
	ts.current++
	if ts.current >= ts.total {
		if ts.config.Loop {
			ts.current = 0
		} else {
			ts.current = ts.total - 1
			return
		}
	}
	ts.stepped()
}

// Prev goes back one step.
func (ts *TimelineState) Prev() {
	if ts.total <= 0 {
		return
	}
	ts.current--
	if ts.current < 0 {
		ts.current = 0
	}
	ts.stepped()
}

func (ts *TimelineState) stepped() {
	if ts.onStep != nil {
		ts.onStep(ts.current)
	}
	ts.changed()
}

// GoTo jumps to a specific step.
func (ts *TimelineState) GoTo(index int) {
	if ts.total <= 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= ts.total {
		index = ts.total - 1
	}
	ts.current = index
	ts.stepped()
}
