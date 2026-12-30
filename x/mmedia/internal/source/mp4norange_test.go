package source

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

// fragmentedVideo is long_av.mp4 fragmented at each keyframe; see mkvideo.sh.
const fragmentedVideo = "testdata/long_av_frag.mp4"

// withWhole is a fragmented MP4 whose index says the whole file lasts d, in an
// mehd box, as packagers other than FFmpeg write. The fragments' offsets count
// from each fragment (default_base_moof), so a box more in the index moves
// none of them.
func withWhole(t *testing.T, data []byte, d time.Duration) []byte {
	t.Helper()
	at, size := mp4Moov(data)
	if at < 0 {
		t.Fatal("no index first")
	}
	moov := data[at : at+size]
	var scale uint64
	var out []byte
	for _, b := range boxes(moov[8:]) {
		if b.name == "mvhd" {
			scale = fullBoxField(b.body, 12, 20, 4)
		}
		if b.name == "mvex" {
			b.body = slices.Concat(mehd(0, uint64(d.Seconds()*float64(scale))), b.body)
		}
		out = append(out, mp4Box(b.name, b.body)...)
	}
	return slices.Concat(data[:at], mp4Box("moov", out), data[at+size:])
}

// TestAnMP4FromAServerWithoutRange is #1694. Through FFmpeg's http an MP4 with
// its index at the end was downloaded whole and then failed to play, with
// "input/output error", and through either reader a fragmented one reported
// its first fragment's 2.08 s as its duration.
func TestAnMP4FromAServerWithoutRange(t *testing.T) {
	codecset.NeedsMedia(t)
	video, err := os.ReadFile("testdata/long_av.mp4")
	if err != nil {
		t.Fatal(err)
	}
	frag, err := os.ReadFile(fragmentedVideo)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		data []byte
		// want is the duration, or for -1 FFmpeg's of a file read whole.
		want time.Duration
	}{
		{"index first", video, -1},
		{"index at the end", indexLast(t, video), -1},
		{"fragmented", frag, 0},
		{"fragmented, saying how long", withWhole(t, frag, 30*time.Second), 30 * time.Second},
	} {
		for _, opts := range [][]URLOption{nil, {WithBuffer(Buffer{})}} {
			name := c.name + " through FFmpeg"
			if opts != nil {
				name = c.name + " through Go"
			}
			t.Run(name, func(t *testing.T) {
				url, requests := serveForward(t, c.data)
				src, err := NewFFmpegSourceURL(url, opts...)
				if err != nil {
					t.Fatal(err)
				}
				defer src.Close()
				want := c.want
				if want < 0 {
					want = time.Duration(src.dec.Duration() * float64(time.Second))
					if want < 29*time.Second {
						t.Fatalf("FFmpeg's duration is %v; the test needs the file's", want)
					}
				}
				if got := src.Duration(); got != want {
					t.Errorf("Duration = %v; want %v", got, want)
				}
				if !src.IgnoresRange() {
					t.Error("the source did not see that the server ignores Range")
				}
				_, inGo := src.dec.(*readerDecoder)
				if goes := opts != nil || c.name == "index at the end"; inGo != goes {
					t.Errorf("read through Go: %v; want %v", inGo, goes)
				}
				toDevice(t, src)
				if got := plainAudio(src, deviceRate); len(got) < deviceRate {
					t.Errorf("played %d frames, then %v; want a second", len(got), src.Err())
				}
				// FFmpeg's open and the question asked beside it, and the
				// Go reader's open, which reads the end and then the media.
				if n := requests.Load(); opts == nil && c.name == "index at the end" && n < 4 {
					t.Errorf("%d requests; want FFmpeg's, the question, and the Go reader's", n)
				}
			})
		}
	}
}

// TestAFragmentedMP4WithRangesKeepsItsDuration: FFmpeg reads the whole file's
// duration where it can seek, so it is kept there.
func TestAFragmentedMP4WithRangesKeepsItsDuration(t *testing.T) {
	codecset.NeedsMedia(t)
	frag, err := os.ReadFile(fragmentedVideo)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "a.mp4", time.Time{}, bytes.NewReader(frag))
	}))
	defer srv.Close()
	for _, opts := range [][]URLOption{nil, {WithBuffer(Buffer{})}} {
		src, err := NewFFmpegSourceURL(srv.URL, opts...)
		if err != nil {
			t.Fatal(err)
		}
		if d := src.Duration(); d < 29*time.Second || src.IgnoresRange() {
			t.Errorf("Go reader %v: Duration = %v, ignores Range %v; want the whole file's, and no", opts != nil, d, src.IgnoresRange())
		}
		src.Close()
	}
}

// TestAnMP4WithItsIndexLastFailsInWords: when the Go reader cannot read it
// either, the open says why, rather than FFmpeg's input/output error at the
// first read. A build without cgo is the case: goffmpeg reads from Go only
// with cgo. Here the server refuses the Go reader instead.
func TestAnMP4WithItsIndexLastFailsInWords(t *testing.T) {
	codecset.NeedsMedia(t)
	video, err := os.ReadFile("testdata/long_av.mp4")
	if err != nil {
		t.Fatal(err)
	}
	data := indexLast(t, video)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isCheck(r) && r.Header.Get("Range") == "bytes=0-" { // the Go reader's open
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	src, err := NewFFmpegSourceURL(srv.URL + "/a.mp4?sig=secret")
	if err == nil {
		src.Close()
		t.Fatal("it opened")
	}
	var se *statusError
	msg := err.Error()
	if !strings.Contains(msg, "ignores requests for part of a file") || !strings.Contains(msg, "index after its media") ||
		!errors.As(err, &se) || se.code != http.StatusForbidden || strings.Contains(msg, "secret") {
		t.Errorf("open: %v; want why, with the reader's 403 and no signature", err)
	}
}

// TestAnMP4WithItsIndexLastSeeksBackThroughGo: a seek back opens it again,
// through the Go reader at once, not through FFmpeg's http first, which would
// download all of it again before failing.
func TestAnMP4WithItsIndexLastSeeksBackThroughGo(t *testing.T) {
	codecset.NeedsMedia(t)
	video, err := os.ReadFile("testdata/long_av.mp4")
	if err != nil {
		t.Fatal(err)
	}
	data := indexLast(t, video)
	var ffmpeg atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isCheck(r) {
			ffmpeg.Add(1)
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	src, err := NewFFmpegSourceURL(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	toDevice(t, src)
	plainAudio(src, 2*deviceRate)
	for _, target := range []time.Duration{time.Second, 0} {
		src.Seek(target)
		if got := plainAudio(src, deviceRate/2); len(got) < deviceRate/2 || src.Err() != nil {
			t.Fatalf("seek back to %v: %d frames, %v", target, len(got), src.Err())
		}
	}
	if _, ok := src.dec.(*readerDecoder); !ok {
		t.Error("not read through Go after the seeks")
	}
	if n := ffmpeg.Load(); n != 1 {
		t.Errorf("FFmpeg's http made %d requests; want only the first open's", n)
	}
}
