package source

import (
	"errors"
	"fmt"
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
// A seek lands each layer on the target's sample, whatever its encoding,
// because FFmpegSource.Seek does (audioPlace): MP3 packets are 1152 samples
// and AAC ones 1024, and stopping at a packet put two layers up to one apart.
// Each layer's time starts at its own first decoded sample; see audioPlace for
// the files whose start is late by their encoder delay.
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

// layer is one decoder of a LayeredSource and what it has decoded, at the
// device's format.
type layer struct {
	src *FFmpegSource

	buf  []byte // decoded, waiting to be emitted
	done bool   // ended cleanly: silent from the end of buf
}

// layerChunk is how many frames Decode emits at a time: 21 ms at 48 kHz.
const layerChunk = 1024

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
		src.SetAudioCallback(func(data []byte) { l.buf = append(l.buf, data...) })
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

// Seek moves every layer to the sample at pos (FFmpegSource.Seek).
func (s *LayeredSource) Seek(pos time.Duration) {
	s.stopped.Store(false)
	s.format()
	s.ended, s.err = false, nil
	for i, l := range s.layers {
		l.buf, l.done = l.buf[:0], false
		l.src.Seek(pos)
		if s.stopped.Load() {
			return
		}
		if l.src.HasEnded() {
			if err := l.src.Err(); err != nil {
				s.fail(i, err)
				return
			}
			l.done = true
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

// SetBuffer implements Buffered, for every layer read through Go. It reports
// false when none is.
func (s *LayeredSource) SetBuffer(b Buffer) bool {
	any := false
	for _, l := range s.layers {
		any = l.src.SetBuffer(b) || any
	}
	return any
}

// PlaybackStarted implements Buffered.
func (s *LayeredSource) PlaybackStarted() {
	for _, l := range s.layers {
		l.src.PlaybackStarted()
	}
}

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
