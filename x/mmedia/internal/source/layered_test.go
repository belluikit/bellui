package source

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The layers of the layered-source tests; see mklayers.sh beside them. Two
// unrelated pink noises, so each can be found in their sum by
// cross-correlation, in two encodings whose packets are of different lengths.
const (
	layerMP3 = "testdata/layer_mp3.mp3"
	layerAAC = "testdata/layer_aac.m4a"
)

// deviceRate and deviceChannels are what the layers are converted to, as the
// pipeline asks for the device's format.
const (
	deviceRate     = 48000
	deviceChannels = 2
)

// toDevice asks src for the device's format, as the pipeline does.
func toDevice(t *testing.T, src Source) {
	t.Helper()
	if err := src.SetAudioChannels(deviceChannels); err != nil {
		t.Fatal(err)
	}
	if err := src.SetAudioSampleRate(deviceRate); err != nil {
		t.Fatal(err)
	}
}

// ownDecode is path decoded on its own from the start, channel 0, at the
// device's format: what a layer's audio is checked against.
func ownDecode(t *testing.T, path string) []float64 {
	t.Helper()
	src, err := NewFFmpegSourceURL(path)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	src.IgnoreVideo()
	toDevice(t, src)
	var pcm []float64
	src.SetAudioCallback(func(d []byte) {
		for f := 0; f+2*deviceChannels <= len(d); f += 2 * deviceChannels {
			pcm = append(pcm, float64(int16(binary.LittleEndian.Uint16(d[f:]))))
		}
	})
	for !src.HasEnded() {
		src.Decode(0)
	}
	return pcm
}

// layered opens paths as layers, read through Go from memory as Player reads
// a downloaded song, unless asPaths, and converted to the device's format.
func layered(t *testing.T, asPaths bool, readers []io.Reader, paths ...string) *LayeredSource {
	t.Helper()
	var srcs []*FFmpegSource
	var names []string
	for i, p := range paths {
		var src *FFmpegSource
		var err error
		switch {
		case readers != nil && readers[i] != nil:
			src, err = NewFFmpegSource(readers[i])
		case asPaths:
			src, err = NewFFmpegSourceURL(p)
		default:
			var b []byte
			if b, err = os.ReadFile(p); err == nil {
				src, err = NewFFmpegSource(bytes.NewReader(b))
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		srcs = append(srcs, src)
		names = append(names, p[strings.LastIndex(p, "/")+1:])
	}
	s, err := NewLayeredSource(srcs, names)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	toDevice(t, s)
	return s
}

// collect decodes s until it has emitted frames frames, or has ended, and
// returns each layer's channel 0.
func collect(s *LayeredSource, frames int) [][]float64 {
	out := make([][]float64, s.Layers())
	s.SetAudioCallback(func(d []byte) {
		wide := 2 * deviceChannels * s.Layers()
		for f := 0; f+wide <= len(d); f += wide {
			for i := range out {
				out[i] = append(out[i], float64(int16(binary.LittleEndian.Uint16(d[f+i*2*deviceChannels:]))))
			}
		}
	})
	for len(out[0]) < frames && !s.HasEnded() {
		s.Decode(0)
	}
	return out
}

// corrAt is the normalized correlation of got with want from at.
func corrAt(got, want []float64, at int) float64 {
	_, c := peak(got, want, at, 1)
	return c
}

// mix adds the layers up, as the output does at full volume.
func mix(layers [][]float64) []float64 {
	sum := make([]float64, len(layers[0]))
	for _, l := range layers {
		for i, v := range l {
			sum[i] += v
		}
	}
	return sum
}

// minCorr is the least correlation a layer's match in the mix must have. Each
// layer is half of an equal mix, which caps a perfect match at 0.71; a codec,
// and after a seek a resampler started at another phase, take it lower,
// measured down to 0.46. The other layer, unrelated noise, scores about 0.05.
const minCorr = 0.3

// peak cross-correlates got against want from at, for lags within ±maxLag,
// and returns the lag of the peak and its height, normalized to 1 for a
// perfect copy. A lag of 0 means got[0] is want[at].
func peak(got, want []float64, at, maxLag int) (lag int, corr float64) {
	n := len(got)
	corr = math.Inf(-1)
	for l := -maxLag; l <= maxLag; l++ {
		var s, eg, ew float64
		for i := 0; i < n; i++ {
			j := at + l + i
			if j < 0 || j >= len(want) {
				continue
			}
			s += got[i] * want[j]
			eg += got[i] * got[i]
			ew += want[j] * want[j]
		}
		if c := s / (math.Sqrt(eg*ew) + 1); c > corr {
			lag, corr = l, c
		}
	}
	return lag, corr
}

// TestLayersLandOnTheSameSampleAtEverySeek is #1544's alignment pin: two
// layers in encodings whose packets differ in length, MP3 (1152 samples) and
// AAC (1024), mixed, and seeked to many targets. At each, the mix is
// cross-correlated against each layer's own decode from the start, and the
// peak must be at the target's sample in both. FFmpegSource.Seek, which stops
// at the first packet at or past the target, put the two up to a packet
// apart, 24 ms. A lag of 1 sample is allowed: a seek starts a fresh
// 44.1-to-48 kHz resampler, whose phase differs from a decode that ran from
// the start by under a sample.
//
// The second half of each window is checked on its own as well, so a layer
// that started right and then lost or gained samples would not pass on the
// strength of its start.
func TestLayersLandOnTheSameSampleAtEverySeek(t *testing.T) {
	refs := [][]float64{ownDecode(t, layerMP3), ownDecode(t, layerAAC)}
	targets := []time.Duration{
		0, time.Millisecond, 12 * time.Millisecond, 23 * time.Millisecond, // inside the first packets
		24 * time.Millisecond, 26 * time.Millisecond, 30 * time.Millisecond, 50 * time.Millisecond,
		250 * time.Millisecond, 251 * time.Millisecond, 300 * time.Millisecond, // around seekLead
		777 * time.Millisecond, 1234567 * time.Microsecond, 2 * time.Second, 2612245 * time.Microsecond, // an MP3 packet's start
		3 * time.Second, 3500 * time.Millisecond, 4321 * time.Millisecond, 5 * time.Second, 5600 * time.Millisecond,
		1 * time.Second, 100 * time.Millisecond, // back again
	}
	const window = 4800 // 100 ms
	for _, asPaths := range []bool{false, true} {
		name := "readers"
		if asPaths {
			name = "paths"
		}
		t.Run(name, func(t *testing.T) {
			s := layered(t, asPaths, nil, layerMP3, layerAAC)
			for _, target := range targets {
				s.Seek(target)
				got := collect(s, window)
				if len(got[0]) < window {
					t.Fatalf("seek to %v: %d frames before the end, want %d", target, len(got[0]), window)
				}
				m := mix(got)[:window]
				at := int(math.Round(target.Seconds() * deviceRate))
				for i, ref := range refs {
					for _, half := range []struct {
						what string
						from int
					}{{"from the target", 0}, {"its second 50 ms", window / 2}} {
						if half.from == 0 {
							// The first 10 ms on their own, at the lag found
							// below: a layer that starts a packet late, its gap
							// filled with silence, is found at the right lag
							// over 100 ms but does not match here.
							if c := corrAt(m[:480], ref, at); c < minCorr {
								t.Errorf("seek to %v, layer %d: the first 10 ms match its own decode at %.3f; want above %v, not a gap",
									target, i, c, minCorr)
							}
						}
						lag, corr := peak(m[half.from:], ref, at+half.from, 1500)
						if lag < -1 || lag > 1 || corr < minCorr {
							t.Errorf("seek to %v, layer %d, %s: the mix matches its own decode at a lag of %d samples (correlation %.3f); want 0 or ±1, above %v",
								target, i, half.what, lag, corr, minCorr)
						}
					}
				}
			}
		})
	}
}

// TestLayersStartTogether: decoded from the start with no seek, as a song
// does when it is played, both layers start on sample 0. The first decode is
// also where each layer's timestamp offset is measured (calibrate).
func TestLayersStartTogether(t *testing.T) {
	refs := [][]float64{ownDecode(t, layerMP3), ownDecode(t, layerAAC)}
	s := layered(t, false, nil, layerMP3, layerAAC)
	got := collect(s, 3*deviceRate)
	m := mix(got)
	for i, ref := range refs {
		for _, at := range []int{0, deviceRate, 2 * deviceRate} {
			lag, corr := peak(m[at:at+4800], ref, at, 1500)
			if lag != 0 || corr < minCorr {
				t.Errorf("layer %d at %d s: lag %d (correlation %.3f), want 0", i, at/deviceRate, lag, corr)
			}
		}
	}
}

// TestEncodingsThatRecordTheirDelayStartTogether pins the lead-in the docs
// describe (NewAudioPlaybackLayers): an MP3 with a LAME header and an M4A of
// the same audio, each decoded on its own, start on the same sample, because
// FFmpeg removes the encoder delay (1105 samples) and the priming (1024) that
// each file records.
func TestEncodingsThatRecordTheirDelayStartTogether(t *testing.T) {
	mp3, m4a := ownDecode(t, layerMP3), ownDecode(t, "testdata/layer_mp3.m4a")
	for _, at := range []int{0, deviceRate, 4 * deviceRate} {
		if lag, corr := peak(mp3[at:at+4800], m4a, at, 1500); lag != 0 || corr < 0.6 {
			t.Errorf("at %d s the MP3 matches the M4A of the same audio at a lag of %d samples (correlation %.3f); want 0",
				at/deviceRate, lag, corr)
		}
	}
}

// TestAnInterruptedSourcePlaysAgainFromASeek: Stop and Close interrupt the
// source, and Stop then rewinds it, which a following Play decodes from. The
// layers come back reopened and on the same sample. Opened by path, so the
// interrupt reaches FFmpeg's I/O and the seek reopens each decoder.
func TestAnInterruptedSourcePlaysAgainFromASeek(t *testing.T) {
	refs := [][]float64{ownDecode(t, layerMP3), ownDecode(t, layerAAC)}
	s := layered(t, true, nil, layerMP3, layerAAC)
	collect(s, deviceRate)
	s.Interrupt()
	emitted := 0
	s.SetAudioCallback(func(d []byte) { emitted += len(d) })
	s.Decode(0)
	if emitted != 0 || s.HasEnded() {
		t.Fatalf("emitted %d bytes, ended %v, after Interrupt; want nothing until a seek", emitted, s.HasEnded())
	}
	for _, target := range []time.Duration{0, 2 * time.Second} {
		s.Seek(target)
		m := mix(collect(s, 4800))
		at := int(math.Round(target.Seconds() * deviceRate))
		for i, ref := range refs {
			if lag, corr := peak(m, ref, at, 1500); lag < -1 || lag > 1 || corr < minCorr {
				t.Errorf("after an interrupt, seek to %v, layer %d: lag %d (correlation %.3f); want 0 or ±1", target, i, lag, corr)
			}
		}
	}
}

// stallReader is a song in memory whose reads block once they reach stallAt,
// until release is closed: a network read that stalls.
type stallReader struct {
	*bytes.Reader
	stallAt int64
	stalled chan struct{} // closed when a read first blocks
	release chan struct{}
	once    sync.Once
	armed   atomic.Bool // set once the file is open: an MP4's index is at its end
}

func newStallReader(t *testing.T, path string, at int64) *stallReader {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return &stallReader{Reader: bytes.NewReader(b), stallAt: at, stalled: make(chan struct{}), release: make(chan struct{})}
}

func (r *stallReader) Read(p []byte) (int, error) {
	if pos, _ := r.Seek(0, io.SeekCurrent); r.armed.Load() && pos+int64(len(p)) > r.stallAt {
		select {
		case <-r.release:
		default:
			r.once.Do(func() { close(r.stalled) })
			<-r.release
		}
	}
	return r.Reader.Read(p)
}

// TestAStalledLayerHoldsTheOthers is #1544's stall pin: while one layer's read
// blocks, the source emits nothing, so the other layer does not run on
// without it; once it returns, both go on from where they were, together.
func TestAStalledLayerHoldsTheOthers(t *testing.T) {
	refs := [][]float64{ownDecode(t, layerMP3), ownDecode(t, layerAAC)}
	stall := newStallReader(t, layerAAC, 40000) // about 4.7 s into the 6 s file
	s := layered(t, false, []io.Reader{nil, stall}, layerMP3, layerAAC)
	stall.armed.Store(true)

	var mu sync.Mutex
	layers := make([][]float64, 2)
	s.SetAudioCallback(func(d []byte) {
		mu.Lock()
		defer mu.Unlock()
		wide := 4 * deviceChannels
		for f := 0; f+wide <= len(d); f += wide {
			for i := range layers {
				layers[i] = append(layers[i], float64(int16(binary.LittleEndian.Uint16(d[f+i*2*deviceChannels:]))))
			}
		}
	})
	emitted := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(layers[0])
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for !s.HasEnded() {
			s.Decode(0)
		}
	}()

	select {
	case <-stall.stalled:
	case <-time.After(5 * time.Second):
		t.Fatal("the AAC layer's read never reached the stall")
	}
	held := emitted()
	time.Sleep(300 * time.Millisecond)
	if now := emitted(); now != held {
		t.Fatalf("emitted %d frames while the AAC layer's read was blocked; want none: the MP3 layer ran on without it", now-held)
	}
	if held >= len(refs[0]) {
		t.Fatalf("all %d frames were emitted before the stall: the test measures nothing", held)
	}
	t.Logf("held at %.2f s", float64(held)/deviceRate)
	close(stall.release)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("did not end after the read returned")
	}
	if err := s.Err(); err != nil {
		t.Fatalf("ended on %v", err)
	}

	m := mix(layers)
	if len(m) != len(refs[0]) {
		t.Errorf("emitted %d frames in all; want the song's %d", len(m), len(refs[0]))
	}
	// Either side of where it was held, and on to the end.
	for _, at := range []int{held - 4800, held, held + 4800, len(m) - 4800} {
		for i, ref := range refs {
			lag, corr := peak(m[at:at+4800], ref, at, 1500)
			if lag != 0 || corr < minCorr {
				t.Errorf("layer %d at %.2f s, after the stall: lag %d (correlation %.3f), want 0", i, float64(at)/deviceRate, lag, corr)
			}
		}
	}
}

// failReader is a song in memory whose reads fail past failAt.
type failReader struct {
	*bytes.Reader
	failAt int64
	armed  atomic.Bool // set once the file is open: an MP4's index is at its end
}

var errLayerRead = errors.New("connection reset")

func (r *failReader) Read(p []byte) (int, error) {
	if pos, _ := r.Seek(0, io.SeekCurrent); r.armed.Load() && pos+int64(len(p)) > r.failAt {
		return 0, errLayerRead
	}
	return r.Reader.Read(p)
}

// TestAFailedLayerFailsThePlayback is ADR-0052 D4 (belluikit/player): a layer
// whose read fails stops the source with an error naming the layer, rather
// than the song playing on without it.
func TestAFailedLayerFailsThePlayback(t *testing.T) {
	b, err := os.ReadFile(layerAAC)
	if err != nil {
		t.Fatal(err)
	}
	fail := &failReader{Reader: bytes.NewReader(b), failAt: 40000}
	s := layered(t, false, []io.Reader{nil, fail}, layerMP3, layerAAC)
	fail.armed.Store(true)
	got := collect(s, 10*deviceRate)
	if !s.HasEnded() {
		t.Fatal("did not end")
	}
	// The decoder can find the packet cut short before the read error
	// reaches it, and report that instead ("invalid data"); either is the
	// layer failing.
	err = s.Err()
	if err == nil || !strings.Contains(err.Error(), `layer "layer_aac.m4a"`) {
		t.Fatalf("ended with %v; want an error naming the layer", err)
	}
	t.Logf("ended with %v", err)
	if n := len(got[0]); n >= 6*deviceRate {
		t.Errorf("emitted %d frames, the whole song, before failing", n)
	}
}

// TestTheSongLayerSetsTheLength is ADR-0052 D5: the playback is as long as the
// first layer. A longer layer is cut at its end, and a shorter one is silent
// after its own, including when a seek lands past it.
func TestTheSongLayerSetsTheLength(t *testing.T) {
	const long = "testdata/long.mp3" // 60 s

	t.Run("a longer layer is cut", func(t *testing.T) {
		s := layered(t, true, nil, layerMP3, long)
		if d := s.Duration(); d < 5900*time.Millisecond || d > 6100*time.Millisecond {
			t.Errorf("duration %v; want the song's 6 s", d)
		}
		got := collect(s, 70*deviceRate)
		if !s.HasEnded() || s.Err() != nil {
			t.Fatalf("ended %v, error %v", s.HasEnded(), s.Err())
		}
		if n, want := len(got[0]), len(ownDecode(t, layerMP3)); n != want {
			t.Errorf("emitted %d frames; want the song's %d", n, want)
		}
	})

	for _, shorter := range []string{layerAAC, layerMP3} {
		t.Run("a shorter layer goes silent: "+shorter, func(t *testing.T) { shorterLayer(t, long, shorter) })
	}
}

func shorterLayer(t *testing.T, long, shorter string) {
	{
		s := layered(t, true, nil, long, shorter)
		short := len(ownDecode(t, shorter))
		s.Seek(5 * time.Second)
		got := collect(s, 2*deviceRate)
		at := short - 5*deviceRate
		if energy(got[1][:at-100]) == 0 {
			t.Error("the shorter layer is silent before its end")
		}
		if e := energy(got[1][at:]); e != 0 {
			t.Errorf("the shorter layer has energy %v after its end; want silence", e)
		}
		if energy(got[0][at:]) == 0 {
			t.Error("the song is silent after the shorter layer's end")
		}

		s.Seek(30 * time.Second)
		got = collect(s, deviceRate)
		if s.Err() != nil {
			t.Fatalf("a seek past the shorter layer's end failed: %v", s.Err())
		}
		if len(got[0]) < deviceRate || energy(got[1]) != 0 || energy(got[0]) == 0 {
			t.Errorf("past the shorter layer's end: %d frames, song energy %v, layer energy %v; want the song alone",
				len(got[0]), energy(got[0]), energy(got[1]))
		}
	}
}

func energy(x []float64) float64 {
	var e float64
	for _, v := range x {
		e += v * v
	}
	return e
}
