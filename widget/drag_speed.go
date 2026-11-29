package widget

import "time"

// dragSpeed measures how fast a drag was moving when the finger lifted, as
// Android's VelocityTracker does: over the samples of the last
// carouselVelocityWindow, and zero when the finger had stopped for
// carouselStoppedAfter. Carousel, WheelPicker and SwipeArea share it.
type dragSpeed struct {
	samples []dragSample
	// lag is how late the last move was handled: the time it was handled
	// less the time the platform saw it (#752). The release has no event to
	// read a time from, so it is taken to have been handled as late.
	lag time.Duration
}

type dragSample struct {
	at time.Time
	d  float32 // the drag's accumulated travel at that time
}

// reset forgets the samples of the last gesture.
func (s *dragSpeed) reset() { s.samples, s.lag = s.samples[:0], 0 }

// add records that the drag had travelled d by a move the platform saw at
// at (the DragEvent's Time) and that was handled at now. The samples are
// stamped with the platform's time, so a stall in the app's main loop, which
// hands over the moves behind it late and all together, does not make the
// finger look slow (#752). A move with no time (zero, from an app or a test)
// counts as seen when it was handled.
func (s *dragSpeed) add(now, at time.Time, d float32) {
	if at.IsZero() || at.After(now) {
		at = now
	}
	s.lag = now.Sub(at)
	s.samples = append(s.samples, dragSample{at: at, d: d})
	for len(s.samples) > 2 && at.Sub(s.samples[0].at) > carouselVelocityWindow {
		s.samples = s.samples[1:]
	}
}

// at is the drag's speed, in points per second, over the last
// carouselVelocityWindow before a release handled at now; zero when the
// finger had stopped. The release is taken to have been handled as late as
// the last move was, which holds when both came in the same delayed batch.
func (s *dragSpeed) at(now time.Time) float32 {
	now = now.Add(-s.lag)
	n := len(s.samples)
	if n < 2 {
		return 0
	}
	last := s.samples[n-1]
	if now.Sub(last.at) > carouselStoppedAfter {
		return 0
	}
	first := s.samples[0]
	for _, p := range s.samples[:n-1] {
		if now.Sub(p.at) <= carouselVelocityWindow {
			first = p
			break
		}
	}
	dt := last.at.Sub(first.at).Seconds()
	if dt <= 0 {
		return 0
	}
	return (last.d - first.d) / float32(dt)
}
