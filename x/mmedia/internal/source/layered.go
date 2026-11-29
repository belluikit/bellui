package source

import (
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"time"
)

// Layered is an optional capability: a source whose audio is several layers
// side by side rather than one stream. Each frame it emits holds Layers()
// frames of Channels() samples, the first layer's first; the audio output
// adds them up as it plays, each at its own volume (audio.Output.SetLayers),
// so a change of a layer's volume is heard within the device's buffer rather
// than after the second of audio decoded ahead (#1544).
type Layered interface {
	Layers() int
}

// LayeredSource plays several files as one: one decoder per layer, kept to
// the same sample (#1544). The first layer is the song. Its length is the
// source's, a shorter layer goes silent at its end, and a longer one is cut.
//
// The layers stay in step by construction. They are decoded on one goroutine,
// one after another, and every frame emitted holds the same sample of each, so
// a layer whose read blocks holds the others with it. A layer that stops on an
// error stops the source with it (Err).
//
// A seek lands each layer on the exact sample. FFmpegSource.Seek stops at the
// first packet at or past the target, 1152 samples in MP3 and 1024 in AAC, so
// two encodings would land on different samples. Each layer is instead moved
// to before the target (SeekBefore), and what it decodes is trimmed to the
// target by the frames' timestamps; see place.
//
// Each layer's time starts at its own first decoded sample. FFmpeg removes an
// MP3's encoder delay and an AAC's priming only when the file says how long
// they are (a LAME header, an MP4 edit list), so a file that does not say
// starts that much late: measured, 25 ms for an MP3 with no LAME header and
// 23 ms for raw AAC (.aac).
type LayeredSource struct {
	layers   []*layer
	names    []string
	callback AudioCallback

	rate, channels int // of every layer, once the pipeline has asked (SetAudio*)

	out     []byte // the frames Decode emits, reused
	ended   bool
	err     error
	stopped atomic.Bool // Interrupt; cleared by Seek or Rewind
}

// layer is one decoder of a LayeredSource and what it has decoded: the audio
// from timeline frame at onward, at the device's format.
type layer struct {
	src *FFmpegSource

	// k turns a decoded frame's timestamp into where its audio starts in the
	// layer's own time: timestamp x rate - k. It is measured on the first
	// frames from the start (calibrate). It holds the encoder delay a
	// timestamp does not count (an MP3's 1105 samples) and the samples the
	// resampler keeps back, and the two cannot be told apart without asking
	// FFmpeg what it does not report.
	k          float64
	calibrated bool
	frame      time.Duration // how long a decoded frame lasts, from calibrate

	buf  []byte // decoded and placed, waiting to be emitted
	done bool   // ended cleanly: silent from the end of buf

	// After a seek, until place has found where the audio is: the target
	// frame, the first frame decoded since the seek, and its timestamp.
	placing  bool
	target   int64
	held     []byte
	heldPTS  float64
	heldSeen bool
	skip     int64 // frames still to drop before the target, once placed
}

// seekLead is how far before the target each layer is moved, at least: an
// MP3 decoder needs about three frames after a seek before its output is
// right (its bit reservoir; measured at 44.1 kHz, the first three frames are
// wrong and the fourth within 4%), and an AAC one needs one (the overlap with
// the frame before). 250 ms is ten MP3 frames at 44.1 kHz, and covers Opus's
// 80 ms preroll. A layer whose frames are long, as an 8 kHz MP3's 72 ms are,
// is moved leadFrames of them before instead (layer.lead).
const seekLead = 250 * time.Millisecond

// leadFrames is how many of a layer's own frames it is moved before a target,
// at least.
const leadFrames = 6

// layerChunk is how many frames Decode emits at a time: 21 ms at 48 kHz.
const layerChunk = 1024

// calibrationFrames is how many decoded frames from the start calibrate
// measures k over; the first is not used, see calibrate.
const calibrationFrames = 8

// NewLayeredSource plays srcs as layers of one source, the first being the
// song; names are what errors call them. It takes ownership of srcs: Close
// closes them. Each is made audio-only, and seeks without FFmpeg's fast seek
// (see DisableFastSeek).
func NewLayeredSource(srcs []*FFmpegSource, names []string) (*LayeredSource, error) {
	if len(srcs) == 0 {
		return nil, errors.New("mmedia: no layers")
	}
	if len(names) != len(srcs) {
		return nil, fmt.Errorf("mmedia: %d layer names for %d layers", len(names), len(srcs))
	}
	s := &LayeredSource{names: names}
	for i, src := range srcs {
		if !src.HasAudio() {
			return nil, fmt.Errorf("mmedia: layer %q has no audio", names[i])
		}
		src.IgnoreVideo()
		src.DisableFastSeek()
		l := &layer{src: src}
		src.SetAudioCallback(func(data []byte) { s.received(l, data) })
		s.layers = append(s.layers, l)
	}
	return s, nil
}

// Layers implements Layered.
func (s *LayeredSource) Layers() int { return len(s.layers) }

func (s *LayeredSource) HasVideo() bool                 { return false }
func (s *LayeredSource) HasAudio() bool                 { return true }
func (s *LayeredSource) VideoSize() (int, int)          { return 0, 0 }
func (s *LayeredSource) Framerate() float64             { return 30 }
func (s *LayeredSource) SetVideoCallback(VideoCallback) {}
func (s *LayeredSource) SetAudioCallback(f AudioCallback) {
	s.callback = f
}

// Duration is the first layer's: the song's.
func (s *LayeredSource) Duration() time.Duration { return s.layers[0].src.Duration() }

// SampleRate is the layers' rate, or 0 while they differ, so the pipeline
// asks for its own (SetAudioSampleRate) and every layer converts to it.
func (s *LayeredSource) SampleRate() int {
	r := s.layers[0].src.SampleRate()
	for _, l := range s.layers[1:] {
		if l.src.SampleRate() != r {
			return 0
		}
	}
	return r
}

// Channels is the layers' channel count, or 0 while they differ; see
// SampleRate.
func (s *LayeredSource) Channels() int {
	n := s.layers[0].src.Channels()
	for _, l := range s.layers[1:] {
		if l.src.Channels() != n {
			return 0
		}
	}
	return n
}

// SetAudioChannels has every layer emit n channels.
func (s *LayeredSource) SetAudioChannels(n int) error {
	var err error
	for i, l := range s.layers {
		if e := l.src.SetAudioChannels(n); e != nil {
			err = errors.Join(err, fmt.Errorf("layer %q: %w", s.names[i], e))
		}
	}
	return err
}

// SetAudioSampleRate has every layer emit audio at rate Hz.
func (s *LayeredSource) SetAudioSampleRate(rate int) error {
	var err error
	for i, l := range s.layers {
		if e := l.src.SetAudioSampleRate(rate); e != nil {
			err = errors.Join(err, fmt.Errorf("layer %q: %w", s.names[i], e))
		}
	}
	return err
}

// format is the rate and channels the layers emit, which the pipeline has set
// by the first Decode or Seek.
func (s *LayeredSource) format() {
	if s.rate == 0 {
		s.rate, s.channels = s.layers[0].src.SampleRate(), s.layers[0].src.Channels()
	}
}

// frameBytes is one frame of one layer.
func (s *LayeredSource) frameBytes() int { return 2 * s.channels }

// Decode emits the next layerChunk frames of every layer, side by side. A
// layer is decoded until it holds that much, so one whose read blocks holds
// the others.
func (s *LayeredSource) Decode(elapsed time.Duration) {
	if s.ended || s.stopped.Load() {
		return
	}
	s.format()
	if !s.calibrate(elapsed) {
		return
	}
	fb := s.frameBytes()
	for i, l := range s.layers {
		for !l.done && len(l.buf) < layerChunk*fb {
			if s.stopped.Load() {
				return // asked to stop, not a failure
			}
			if !s.decodeOne(i, elapsed) {
				return
			}
		}
	}
	n := layerChunk
	if song := s.layers[0]; song.done {
		n = min(n, len(song.buf)/fb)
	}
	if n == 0 {
		s.ended = true
		return
	}
	s.emit(n)
}

// decodeOne decodes one packet of layer i. It reports false when the source
// has stopped on the layer's error.
func (s *LayeredSource) decodeOne(i int, elapsed time.Duration) bool {
	l := s.layers[i]
	l.src.Decode(elapsed)
	if !l.src.HasEnded() {
		return true
	}
	if err := l.src.Err(); err != nil {
		s.fail(i, err)
		return false
	}
	l.done = true
	if l.placing { // ended before it could be placed: nothing at the target
		l.placing, l.held = false, nil
	}
	return true
}

// fail stops the source on layer i's error.
func (s *LayeredSource) fail(i int, err error) {
	if len(s.layers) > 1 {
		err = fmt.Errorf("mmedia: layer %q: %w", s.names[i], err)
	}
	s.err, s.ended = err, true
}

// emit passes on n frames of every layer, side by side, and drops them.
func (s *LayeredSource) emit(n int) {
	fb := s.frameBytes()
	wide := fb * len(s.layers)
	if cap(s.out) < n*wide {
		s.out = make([]byte, n*wide)
	}
	out := s.out[:n*wide]
	for i, l := range s.layers {
		have := min(n, len(l.buf)/fb)
		for f := 0; f < have; f++ {
			copy(out[f*wide+i*fb:f*wide+(i+1)*fb], l.buf[f*fb:])
		}
		for f := have; f < n; f++ {
			clear(out[f*wide+i*fb : f*wide+(i+1)*fb]) // past a shorter layer's end
		}
		l.buf = l.buf[:copy(l.buf, l.buf[have*fb:])]
	}
	if s.callback != nil {
		s.callback(out)
	}
}

// received is a layer's audio callback: data was just decoded, and its
// decoder's Position is its timestamp.
func (s *LayeredSource) received(l *layer, data []byte) {
	if !l.placing {
		s.keep(l, data)
		return
	}
	pts := l.src.dec.Position()
	if !l.heldSeen {
		l.held, l.heldPTS, l.heldSeen = append(l.held[:0], data...), pts, true
		return
	}
	s.place(l, pts, data)
}

// place puts the audio a layer decoded after a seek where it belongs, once it
// has two frames: the first, held, and next, at timestamp pts.
//
// Where a frame's audio begins is its timestamp x rate - k, but only in a
// decode that has run on from an earlier frame. The first frame after a seek
// starts a fresh resampler, which does not yet hold back the samples k counts,
// and an MP3's first frame of the file has a timestamp of 0 while its audio
// is short by the encoder delay. So the second frame is the one placed, and
// the first goes just before it. Measured on MP3 and AAC at 44.1 kHz, at
// targets from 0 to the end: placed this way, each layer matches its own
// decode from the start at lag 0, or 1 sample where the 44.1-to-48 kHz ratio
// rounds the other way.
func (s *LayeredSource) place(l *layer, pts float64, next []byte) {
	fb := int64(s.frameBytes())
	at := int64(math.Round(pts*float64(s.rate)-l.k)) - int64(len(l.held))/fb
	if pts <= l.heldPTS {
		// Not a later frame: the end's flush, which has no timestamp of its
		// own. The held frame is placed on its own, off by the resampler's
		// few samples, for a seek that landed in a layer's last frame.
		at = int64(math.Round(l.heldPTS*float64(s.rate) - l.k))
	}
	l.placing = false
	l.buf = l.buf[:0]
	l.skip = l.target - at
	if l.skip < 0 {
		// Audio begins after the target: the seek landed past it, which
		// only the start of a file has done (an MP4's first packet). Silence
		// fills the gap, so the layer still starts on its sample.
		l.buf = append(l.buf, make([]byte, -l.skip*fb)...)
		l.skip = 0
	}
	s.keep(l, l.held)
	s.keep(l, next)
	l.held = l.held[:0]
}

// keep adds data to a placed layer, less what is before the target.
func (s *LayeredSource) keep(l *layer, data []byte) {
	fb := int64(s.frameBytes())
	if drop := min(l.skip, int64(len(data))/fb); drop > 0 {
		data = data[drop*fb:]
		l.skip -= drop
	}
	if l.skip == 0 {
		l.buf = append(l.buf, data...)
	}
}

// calibrate measures each layer's k on its first frames from the start, the
// first time Decode or Seek runs, and keeps what it decoded: it is the
// start of the layer, at frame 0. It reports false when the source stopped
// meanwhile.
//
// k is the timestamp x rate less the frames decoded before it, averaged over
// the frames after the first (an MP3's first frame has a timestamp of 0 and
// is short by the encoder delay; see place). A layer too short to have a
// second frame keeps k at 0, and a seek in it is off by its resampler's few
// samples.
func (s *LayeredSource) calibrate(elapsed time.Duration) bool {
	fb := s.frameBytes()
	for i, l := range s.layers {
		if l.calibrated {
			continue
		}
		// Interrupted before it was calibrated: the decoder is good only
		// for closing until a seek reopens it, at the start (Interrupt).
		if l.src.interrupted.Load() {
			l.src.SeekBefore(0)
			if l.src.interrupted.Load() {
				return false
			}
		}
		l.buf, l.done = l.buf[:0], false
		var sum, first, last float64
		var n, frames, decoded int
		l.src.SetAudioCallback(func(data []byte) {
			pts := l.src.dec.Position()
			if frames > 0 {
				sum += pts*float64(s.rate) - float64(decoded)
				n++
				if n == 1 {
					first = pts
				}
				last = pts
			}
			decoded += len(data) / fb
			frames++
			l.buf = append(l.buf, data...)
		})
		for frames < calibrationFrames && !l.done {
			if s.stopped.Load() {
				l.src.SetAudioCallback(func(data []byte) { s.received(l, data) })
				return false
			}
			if !s.decodeOne(i, elapsed) {
				return false
			}
		}
		l.src.SetAudioCallback(func(data []byte) { s.received(l, data) })
		if n > 0 {
			l.k = sum / float64(n)
		}
		if n > 1 {
			l.frame = time.Duration((last - first) / float64(n-1) * float64(time.Second))
		}
		l.calibrated = true
	}
	return true
}

// Seek moves every layer to the frame at pos: before it (SeekBefore), and
// what they decode from there is trimmed to it (place).
func (s *LayeredSource) Seek(pos time.Duration) {
	s.stopped.Store(false)
	s.format()
	if !s.calibrate(0) {
		return
	}
	s.ended, s.err = false, nil
	target := int64(math.Round(pos.Seconds() * float64(s.rate)))
	for i, l := range s.layers {
		l.buf, l.held = l.buf[:0], l.held[:0]
		l.done, l.heldSeen, l.skip = false, false, 0
		l.placing, l.target = true, target
		from := max(0, pos-max(seekLead, leadFrames*l.frame))
		l.src.SeekBefore(from)
		if s.stopped.Load() {
			return
		}
		if l.src.HasEnded() {
			if err := l.src.Err(); err != nil {
				s.fail(i, err)
				return
			}
			l.done, l.placing = true, false
		}
	}
}

// Rewind returns every layer to its start.
func (s *LayeredSource) Rewind() { s.Seek(0) }

// HasEnded reports whether the song layer has played out, or a layer has
// stopped on an error.
func (s *LayeredSource) HasEnded() bool { return s.ended }

// Err implements ErrorSource: the error a layer stopped on, named after it.
func (s *LayeredSource) Err() error { return s.err }

// Interrupt implements Interruptible: every layer's blocked I/O returns, and
// Decode does nothing until the next Seek or Rewind. A layer read from a
// reader cannot be interrupted (FFmpegSource.Interrupt), so a read blocked in
// one returns only when the reader does.
func (s *LayeredSource) Interrupt() {
	s.stopped.Store(true)
	for _, l := range s.layers {
		l.src.Interrupt()
	}
}

// Close closes every layer.
func (s *LayeredSource) Close() {
	for _, l := range s.layers {
		l.src.Close()
	}
}
