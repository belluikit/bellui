package source

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

// longNoise is a minute and a half of noise in MP3 frames, 730 KB, or as a
// WAV, or a minute in Ogg Opus, 210 KB: larger than FFmpeg's read buffer, and different everywhere near any
// target, so where a seek landed can be told. The MP3 is CBR with no tag, or
// with the Xing one of a VBR file.
func longNoise(t *testing.T, kind string) []byte {
	t.Helper()
	if kind == "opus" {
		data, err := os.ReadFile(oggOpus)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	song, err := os.ReadFile(layerMP3)
	if err != nil {
		t.Fatal(err)
	}
	song = song[id3Size(song):]
	tag, err := parseMP3Frame(song) // the Info tag's frame
	if err != nil {
		t.Fatal(err)
	}
	frames := bytes.Repeat(song[tag.length:], 15)
	switch kind {
	case "mp3":
		return frames
	case "vbr":
		xing := bytes.Replace(bytes.Clone(song[:tag.length]), []byte("Info"), []byte("Xing"), 1)
		i := bytes.Index(xing, []byte("Xing"))
		binary.BigEndian.PutUint32(xing[i+8:], uint32(15*binary.BigEndian.Uint32(xing[i+8:])))
		binary.BigEndian.PutUint32(xing[i+12:], uint32(len(frames)+tag.length))
		return append(xing, frames...)
	}
	pcm := ownDecode(t, layerMP3)
	var b bytes.Buffer
	n := uint32(15 * len(pcm) * 2)
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, 36+n)
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, []uint32{16, 1<<16 | 1, deviceRate, 2 * deviceRate, 16<<16 | 2})
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, n)
	for range 15 {
		for _, v := range pcm {
			_ = binary.Write(&b, binary.LittleEndian, int16(v))
		}
	}
	return b.Bytes()
}

// serveForward serves data from its start whatever Range asks for, a few KB
// at a time, as a network delivers it.
func serveForward(t *testing.T, data []byte) (url string, requests *atomic.Int32) {
	t.Helper()
	requests = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		for b := data; len(b) > 0; b = b[min(3000, len(b)):] {
			if _, err := w.Write(b[:min(3000, len(b))]); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/a", requests
}

// fileOf puts data in a file, for ownDecode.
func fileOf(t *testing.T, data []byte) string {
	t.Helper()
	path := t.TempDir() + "/a"
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestURLSeekWithoutRangeLands is #1689: where the server ignores Range, a
// seek in audio lands on the target's sample, forward and back. FFmpeg's own
// seek there failed at some targets, played the wrong audio at others with no
// error, and failed at every one behind it, which a song's rewind is.
//
// It runs through FFmpeg's http and through the Go reader, whose own requests
// the server answers from the start of the file as well.
func TestURLSeekWithoutRangeLands(t *testing.T) {
	// Forward in steps that put the target at many places in a read, then back.
	var targets []time.Duration
	for at := 1700 * time.Millisecond; at < 80*time.Second; at += 3713 * time.Millisecond {
		targets = append(targets, at)
	}
	targets = append(targets, 40*time.Second, 80*time.Second, 10*time.Second, 0, 33*time.Second, 0)

	for _, kind := range []string{"mp3", "vbr", "wav", "opus"} {
		data := longNoise(t, kind)
		ref := ownDecode(t, fileOf(t, data))
		for _, opts := range [][]URLOption{nil, {WithBuffer(Buffer{})}} {
			name := kind + " through FFmpeg"
			if opts != nil {
				name = kind + " through Go"
			}
			t.Run(name, func(t *testing.T) {
				url, requests := serveForward(t, data)
				src, err := NewFFmpegSourceURL(url, opts...)
				if err != nil {
					t.Fatal(err)
				}
				defer src.Close()
				toDevice(t, src)
				plainAudio(src, deviceRate/2) // playing, as a seek finds it
				opened := requests.Load()

				last := time.Duration(0)
				reopens := int32(0)
				for _, target := range targets {
					if at := int(target.Seconds() * deviceRate); at+4800 > len(ref) {
						continue // the Opus file is shorter
					}
					if target < last {
						reopens++
					}
					last = target
					src.Seek(target)
					if err := src.Err(); err != nil {
						t.Fatalf("seek to %v: %v", target, err)
					}
					got := plainAudio(src, 4800)
					if len(got) < 4800 {
						t.Fatalf("seek to %v: %d frames before the end", target, len(got))
					}
					at := int(math.Round(target.Seconds() * deviceRate))
					if lag, corr := peak(got[:1200], ref, at, 1300); lag < -1 || lag > 1 || corr < 0.6 {
						t.Errorf("seek to %v: a lag of %d samples (correlation %.3f); want 0 or ±1", target, lag, corr)
					}
				}
				if !src.forwardOnly {
					t.Error("the source did not see that the server ignores Range")
				}
				// What it costs: the open, with the check through FFmpeg's
				// http (#1694; the reader's open tells), and the open again
				// for each seek back. FFmpeg finds no duration in the Opus file
				// there, and opens it again as a file.
				want := int32(1)
				if opts == nil {
					want = 2
					if kind == "opus" {
						want = 3
					}
				}
				if opened != want {
					t.Errorf("%d requests to open and play; want %d", opened, want)
				}
				if got := requests.Load() - opened; got != reopens {
					t.Errorf("%d requests after the open's %d; want 1 for each of %d seeks back", got, opened, reopens)
				}
			})
		}
	}
}

// TestLayersSeekWithoutRange: a layered source's layers are seeked the same
// way, without the fast seek they are told not to use.
func TestLayersSeekWithoutRange(t *testing.T) {
	data := longNoise(t, "mp3")
	ref := ownDecode(t, fileOf(t, data))
	url, _ := serveForward(t, data)
	var srcs []*FFmpegSource
	for range 2 {
		src, err := NewFFmpegSourceURL(url)
		if err != nil {
			t.Fatal(err)
		}
		srcs = append(srcs, src)
	}
	s, err := NewLayeredSource(srcs, []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	toDevice(t, s)
	for _, target := range []time.Duration{70 * time.Second, 20 * time.Second} {
		s.Seek(target)
		got := collect(s, 4800)
		if err := s.Err(); err != nil {
			t.Fatalf("seek to %v: %v", target, err)
		}
		at := int(math.Round(target.Seconds() * deviceRate))
		for i := range got {
			if len(got[i]) < 4800 {
				t.Fatalf("seek to %v: layer %d has %d frames", target, i, len(got[i]))
			}
			if lag, corr := peak(got[i][:1200], ref, at, 1300); lag < -1 || lag > 1 || corr < 0.6 {
				t.Errorf("seek to %v: layer %d at a lag of %d (correlation %.3f); want 0 or ±1", target, i, lag, corr)
			}
		}
	}
}

// TestInterruptEndsAReadForward: a stop does not wait for a forward seek that
// is downloading its way to the target (#884), and the next seek works. Nor
// does a seek after the connection dropped fail for good: it opens it again.
func TestInterruptEndsAReadForward(t *testing.T) {
	data := longNoise(t, "mp3")
	ref := ownDecode(t, fileOf(t, data))
	var stall, drop atomic.Bool
	stall.Store(true)
	stalled := make(chan struct{}, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		if isCheck(r) {
			_, _ = w.Write(data)
			return
		}
		half := len(data) / 2
		_, _ = w.Write(data[:half])
		w.(http.Flusher).Flush()
		switch {
		case stall.Load():
			stalled <- struct{}{}
			<-r.Context().Done()
		case drop.Load():
			panic(http.ErrAbortHandler)
		default:
			_, _ = w.Write(data[half:])
		}
	}))
	defer srv.Close()
	src, err := NewFFmpegSourceURL(srv.URL + "/a.mp3")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	toDevice(t, src)

	done := make(chan struct{})
	go func() {
		defer close(done)
		src.Seek(80 * time.Second)
	}()
	<-stalled
	time.Sleep(300 * time.Millisecond) // for the seek to have read up to it
	start := time.Now()
	src.Interrupt()
	select {
	case <-done:
		if d := time.Since(start); d > time.Second {
			t.Errorf("Seek returned %v after Interrupt", d)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("Seek did not return after Interrupt")
	}

	if err := src.Err(); err != nil || src.HasEnded() {
		t.Errorf("after an interrupt: ended %v, %v; want neither", src.HasEnded(), err)
	}

	lands := func(target time.Duration) {
		t.Helper()
		src.Seek(target)
		got := plainAudio(src, 4800)
		if src.Err() != nil || len(got) < 4800 {
			t.Fatalf("seek to %v: %d frames, %v", target, len(got), src.Err())
		}
		at := int(math.Round(target.Seconds() * deviceRate))
		if lag, corr := peak(got[:1200], ref, at, 1300); lag < -1 || lag > 1 || corr < 0.6 {
			t.Errorf("seek to %v: a lag of %d (correlation %.3f); want 0 or ±1", target, lag, corr)
		}
	}
	stall.Store(false)
	lands(80 * time.Second)

	drop.Store(true)
	src.Seek(0)
	src.Seek(80 * time.Second)
	if src.Err() == nil {
		t.Fatal("a seek into a connection that dropped reported no error")
	}
	drop.Store(false)
	lands(80 * time.Second)
}

// longVideo is half a minute of video with noise for sound, larger than FFmpeg's
// read buffer; see mkvideo.sh. With how far off a seek's audio can be, in
// samples: a Matroska timestamp is in milliseconds.
var longVideo = []struct {
	path string
	lag  int
}{
	{"testdata/long_av.mp4", 1},
	{"testdata/long_av.mkv", 48},
}

// pictureAndAudio decodes on to the first picture, and audio frames.
func pictureAndAudio(src *FFmpegSource, frames int) (at time.Duration, sum uint32, pcm []float64) {
	at = -1
	src.SetVideoCallback(func(f VideoFrame) {
		if at >= 0 {
			return
		}
		at = f.PTS
		img := image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))
		if f.Read(img) == nil {
			sum = crc32.ChecksumIEEE(img.Pix)
		}
	})
	src.SetAudioCallback(func(d []byte) {
		for f := 0; f+2*deviceChannels <= len(d); f += 2 * deviceChannels {
			pcm = append(pcm, float64(int16(binary.LittleEndian.Uint16(d[f:]))))
		}
	})
	for (at < 0 || len(pcm) < frames) && !src.HasEnded() {
		src.Decode(0)
	}
	return at, sum, pcm
}

// TestVideoSeekWithoutRangeLands is #1691: where the server ignores Range, a
// seek in a video lands, forward and back, on the picture and the sample.
// FFmpeg's own seek back failed in an MP4, and went on from the wrong place with
// no error in an MKV.
func TestVideoSeekWithoutRangeLands(t *testing.T) {
	codecset.NeedsMedia(t)
	targets := []time.Duration{
		3 * time.Second, 3700 * time.Millisecond, 20 * time.Second, 24200 * time.Millisecond,
		9500 * time.Millisecond, 0, 15 * time.Second, 15100 * time.Millisecond, 2 * time.Second, 0,
	}
	for _, c := range longVideo {
		path := c.path
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		ref := ownDecode(t, path)
		pictures := map[time.Duration]uint32{}
		{
			src, err := NewFFmpegSourceURL(path)
			if err != nil {
				t.Fatal(err)
			}
			w, h := src.VideoSize()
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			src.SetVideoCallback(func(f VideoFrame) {
				if f.Read(img) == nil {
					pictures[f.PTS] = crc32.ChecksumIEEE(img.Pix)
				}
			})
			for !src.HasEnded() {
				src.Decode(0)
			}
			src.Close()
		}
		for _, opts := range [][]URLOption{nil, {WithBuffer(Buffer{})}} {
			for _, only := range []string{"", "audio", "video"} {
				t.Run(fmt.Sprintf("%s, Go reader %v, only %q", path, opts != nil, only), func(t *testing.T) {
					url, _ := serveForward(t, data)
					src, err := NewFFmpegSourceURL(url, opts...)
					if err != nil {
						t.Fatal(err)
					}
					defer src.Close()
					toDevice(t, src)
					switch only {
					case "audio":
						src.IgnoreVideo()
						plainAudio(src, deviceRate/2)
					case "video":
						src.IgnoreAudio()
						for range 10 {
							src.Decode(0)
						}
					default:
						pictureAndAudio(src, deviceRate/2)
					}
					for _, target := range targets {
						src.Seek(target)
						if err := src.Err(); err != nil {
							t.Fatalf("seek to %v: %v", target, err)
						}
						var pic time.Duration
						var sum uint32
						var pcm []float64
						switch only {
						case "audio":
							pcm = plainAudio(src, 4800)
						case "video":
							pic, sum, _ = pictureAndAudio(src, 0)
						default:
							pic, sum, pcm = pictureAndAudio(src, 4800)
						}
						// The audio decides where a seek is there, and the
						// pictures are up to a few behind it; none is shown
						// before its time. Not after, and not another.
						if only != "audio" && (pictures[pic] == 0 || pictures[pic] != sum || pic > target+40*time.Millisecond || pic < target-time.Second) {
							t.Errorf("seek to %v: the picture is %v's, the same %v", target, pic, pictures[pic] == sum)
						}
						if only == "video" {
							continue
						}
						if len(pcm) < 4800 {
							t.Fatalf("seek to %v: %d frames", target, len(pcm))
						}
						i := int(math.Round(target.Seconds() * deviceRate))
						if lag, corr := peak(pcm[:2400], ref, i, 4000); lag < -c.lag || lag > c.lag || corr < 0.6 {
							t.Errorf("seek to %v: the audio is at a lag of %d (correlation %.3f)", target, lag, corr)
						}
					}
				})
			}
		}
	}
}

// oggOpus is a minute of noise; see mkopus.sh.
const oggOpus = "testdata/noise.opus"

// TestAFileWithNoDurationIsNotLive is #1691: FFmpeg finds an Ogg file's
// duration by looking at its end, which it does not do where the server ignores
// Range. With none the file was taken for a live stream: a seek failed, a
// rewind played from the middle, and a drop was picked up from the file's
// start, played as what comes next.
func TestAFileWithNoDurationIsNotLive(t *testing.T) {
	data := longNoise(t, "opus")
	ref := ownDecode(t, oggOpus)
	url, requests := serveForward(t, data)
	src, err := NewFFmpegSourceURL(url)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	toDevice(t, src)
	if d := src.Duration(); d != 0 {
		t.Fatalf("Duration = %v; the test needs a file FFmpeg finds none for", d)
	}
	// The open that finds no duration, the question asked beside it, and the
	// open that plays. The question once came after the first open, with an
	// open for a live stream beside it.
	if n := requests.Load(); n != 3 {
		t.Errorf("%d requests to open; want 3", n)
	}

	// Played to its end, then again.
	for round := range 2 {
		got := plainAudio(src, 2*len(ref))
		if err := src.Err(); err != nil || len(got) != len(ref) {
			t.Fatalf("round %d: %d frames, %v; want the file's %d", round, len(got), err, len(ref))
		}
		if lag, corr := peak(got[:2400], ref, 0, 2000); lag < -1 || lag > 1 || corr < 0.6 {
			t.Errorf("round %d: starts at a lag of %d (correlation %.3f)", round, lag, corr)
		}
		src.Rewind()
	}

	// A seek past the end ends, as in a file with a duration.
	src.Seek(2 * time.Minute)
	if !src.HasEnded() || src.Err() != nil {
		t.Errorf("a seek past the end: ended %v, %v; want an end", src.HasEnded(), src.Err())
	}

	// A drop ends in an error, rather than the file's start again.
	srv, _ := dropOne(t, data, 2, len(data)/2, true) // FFmpeg's second: the one that plays
	dropped, err := NewFFmpegSourceURL(srv.URL + "/a")
	if err != nil {
		t.Fatal(err)
	}
	defer dropped.Close()
	toDevice(t, dropped)
	got := plainAudio(dropped, 2*len(ref))
	if err := dropped.Err(); err == nil || len(got) > len(ref)*6/10 {
		t.Errorf("a drop half-way: %d of %d frames, then %v; want half and an error", len(got), len(ref), err)
	}
}

// TestALiveStreamIsAskedAboutOnce: its open asks whether it is a file, and a
// seek, which fails as before, does not ask again.
func TestALiveStreamIsAskedAboutOnce(t *testing.T) {
	data := longNoise(t, "mp3")
	var checks atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isCheck(r) {
			checks.Add(1)
		}
		w.(http.Flusher).Flush() // chunked: no length
		_, _ = w.Write(data)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	src, err := NewFFmpegSourceURL(srv.URL + "/live")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	if src.Duration() != 0 || src.sized {
		t.Errorf("duration %v, taken for a file %v; want neither", src.Duration(), src.sized)
	}
	src.Seek(10 * time.Second)
	if n := checks.Load(); n != 1 {
		t.Errorf("asked %d times; want once", n)
	}
}

// TestAVideoSeekAfterADropOpensItAgain: the connection that failed has nothing
// more to skip to, whichever way the seek goes.
func TestAVideoSeekAfterADropOpensItAgain(t *testing.T) {
	codecset.NeedsMedia(t)
	path := longVideo[0].path
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ref := ownDecode(t, path)
	srv, _ := dropOne(t, data, 1, len(data)/2, true)
	src, err := NewFFmpegSourceURL(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	toDevice(t, src)
	plainAudio(src, len(ref))
	if src.Err() == nil {
		t.Fatal("the drop was not reported")
	}
	const target = 25 * time.Second
	src.Seek(target)
	got := plainAudio(src, 4800)
	if src.Err() != nil || len(got) < 4800 {
		t.Fatalf("a seek past the drop: %d frames, %v", len(got), src.Err())
	}
	if lag, corr := peak(got[:2400], ref, int(target.Seconds()*deviceRate), 2000); lag < -1 || lag > 1 || corr < 0.6 {
		t.Errorf("a seek past the drop: a lag of %d (correlation %.3f)", lag, corr)
	}
}
