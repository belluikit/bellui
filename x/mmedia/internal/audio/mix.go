package audio

import (
	"encoding/binary"
	"math"
	"sync/atomic"
)

// mixer adds up the layers of a layered source as the player pulls them
// (#1544). The ring holds each frame's layers side by side, as the source
// emits them, and each pull folds them into one frame of the device's
// channels, each layer at its own gain.
//
// The gains are applied here, at the pull, rather than when the source adds
// them up, because the decoder runs a second ahead of what is heard: a gain
// applied as it decodes was heard that much later, as the volume was until
// #1032. Here a change is heard after what the player holds, up to two of its
// chunks (playerChunk).
//
// A gain moves to a new value in a straight line over fadeTime, so a change
// does not step the wave, which is heard as a click.
type mixer struct {
	layers, channels int

	gains  []atomic.Uint64 // the gain each layer is moving to, float64 bits; set from any goroutine
	cur    []float64       // where each is now; the pull's own
	step   float64         // gain change per frame
	wide   []byte          // a pull's layered frames, reused
	target []float64       // the gains, as one pull reads them, reused
}

func newMixer(channels int, gains []float64) *mixer {
	m := &mixer{
		layers:   len(gains),
		channels: channels,
		gains:    make([]atomic.Uint64, len(gains)),
		cur:      make([]float64, len(gains)),
		target:   make([]float64, len(gains)),
		step:     1 / (fadeTime.Seconds() * DeviceSampleRate),
	}
	for i, g := range gains {
		g = clampGain(g)
		m.gains[i].Store(math.Float64bits(g))
		m.cur[i] = g // from the start, not faded to
	}
	return m
}

func clampGain(g float64) float64 { return math.Max(0, math.Min(1, g)) }

// set moves layer i's gain to g.
func (m *mixer) set(i int, g float64) {
	if i >= 0 && i < m.layers {
		m.gains[i].Store(math.Float64bits(clampGain(g)))
	}
}

// gain is the gain layer i is set to (not where a fade has got to).
func (m *mixer) gain(i int) float64 {
	if i < 0 || i >= m.layers {
		return 0
	}
	return math.Float64frombits(m.gains[i].Load())
}

// read fills b with whole device frames folded from the ring's layered ones,
// and silence past what the ring holds, as RingBuffer.read does. It reports
// how much of b came from the ring. Called under the puller's lock.
func (m *mixer) read(ring *RingBuffer, b []byte) int {
	out := 2 * m.channels
	in := out * m.layers
	frames := len(b) / out
	if cap(m.wide) < frames*in {
		m.wide = make([]byte, frames*in)
	}
	wide := m.wide[:frames*in]
	got := ring.read(wide) / in

	for i := range m.target {
		m.target[i] = math.Float64frombits(m.gains[i].Load())
	}
	for f := 0; f < got; f++ {
		for i, t := range m.target {
			if c := m.cur[i]; c < t {
				m.cur[i] = math.Min(t, c+m.step)
			} else if c > t {
				m.cur[i] = math.Max(t, c-m.step)
			}
		}
		for c := 0; c < m.channels; c++ {
			var sum float64
			for i, g := range m.cur {
				sum += g * float64(int16(binary.LittleEndian.Uint16(wide[f*in+i*out+c*2:])))
			}
			binary.LittleEndian.PutUint16(b[f*out+c*2:], uint16(clip16(sum)))
		}
	}
	n := got * out
	clear(b[n:])
	return n
}

// clip16 rounds v to a 16-bit sample, clipped. Layers that add up past full
// scale clip: stems of one song add up to the song, which fits.
func clip16(v float64) int16 {
	v = math.Round(v)
	if v > math.MaxInt16 {
		return math.MaxInt16
	}
	if v < math.MinInt16 {
		return math.MinInt16
	}
	return int16(v)
}
