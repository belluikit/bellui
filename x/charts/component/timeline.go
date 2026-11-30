// Package component provides the timeline playback controller.
package component

import (
	"time"

	"github.com/belluikit/bellui"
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
	Config  TimelineConfig
	Current int  // current step index
	Total   int  // total number of steps
	Playing bool // auto-advancing
	ticker  *time.Ticker
	stopCh  chan struct{}
	onStep  func(index int) // callback to apply step

	autoPlayed  bool           // AutoPlay has started playback, once
	watchers    map[int]func() // called when Current or Playing has changed
	nextWatcher int
}

// watch has f called when Current or Playing has changed, until the returned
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
	if cfg.Interval <= 0 {
		cfg.Interval = 2 * time.Second
	}
	return &TimelineState{
		Config: cfg,
		Total:  total,
		onStep: onStep,
	}
}

// Play starts auto-advancing through steps. Each step, and its callback, runs
// on the UI thread; call Play, Stop and the step methods from there too.
func (ts *TimelineState) Play() {
	if ts.Playing || ts.Total <= 0 {
		return
	}
	ts.Playing = true
	ticker := time.NewTicker(ts.Config.Interval)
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
					if !ts.Config.Loop && ts.Current >= ts.Total-1 {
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
	if ts.Playing {
		ts.Playing = false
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
	if ts.Total <= 0 {
		return
	}
	ts.Current++
	if ts.Current >= ts.Total {
		if ts.Config.Loop {
			ts.Current = 0
		} else {
			ts.Current = ts.Total - 1
			return
		}
	}
	ts.stepped()
}

// Prev goes back one step.
func (ts *TimelineState) Prev() {
	if ts.Total <= 0 {
		return
	}
	ts.Current--
	if ts.Current < 0 {
		ts.Current = 0
	}
	ts.stepped()
}

func (ts *TimelineState) stepped() {
	if ts.onStep != nil {
		ts.onStep(ts.Current)
	}
	ts.changed()
}

// GoTo jumps to a specific step.
func (ts *TimelineState) GoTo(index int) {
	if ts.Total <= 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= ts.Total {
		index = ts.Total - 1
	}
	ts.Current = index
	ts.stepped()
}
