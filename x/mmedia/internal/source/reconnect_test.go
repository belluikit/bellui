package source

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/goffmpeg"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

const reconnectMedia = "testdata/sample_stream.mp4" // index at the front

// decodeAll decodes s to its end and counts what it delivered.
func decodeAll(t *testing.T, s *FFmpegSource, within time.Duration) (frames, audioBytes int) {
	t.Helper()
	s.SetVideoCallback(func(VideoFrame) { frames++ })
	s.SetAudioCallback(func(b []byte) { audioBytes += len(b) })
	done := make(chan struct{})
	go func() {
		defer close(done)
		for !s.HasEnded() {
			s.Decode(0)
		}
	}()
	select {
	case <-done:
	case <-time.After(within):
		t.Fatalf("decoding did not finish within %v", within)
	}
	return frames, audioBytes
}

// failFirst serves data honouring Range, except that the first request sends
// the first half and then fails as fail says.
func failFirst(t *testing.T, data []byte, fail func(http.ResponseWriter, *http.Request)) (*httptest.Server, func() int) {
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n++
		first := n == 1
		mu.Unlock()
		if !first {
			http.ServeContent(w, r, "s.mp4", time.Time{}, bytes.NewReader(data))
			return
		}
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data[:len(data)/2])
		w.(http.Flusher).Flush()
		fail(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, func() int { mu.Lock(); defer mu.Unlock(); return n }
}

// TestURLSourceRidesOutANetworkFailure pins the http options of #839: a
// connection that drops, or goes silent without closing, is picked up again
// from where it stopped, and the whole file decodes. Without them a drop ended
// the stream partway and a stall blocked the read forever.
func TestURLSourceRidesOutANetworkFailure(t *testing.T) {
	codecset.NeedsMedia(t)
	data, err := os.ReadFile(reconnectMedia)
	if err != nil {
		t.Fatal(err)
	}
	control, err := NewFFmpegSourceURL(reconnectMedia)
	if err != nil {
		t.Fatal(err)
	}
	wantFrames, wantAudio := decodeAll(t, control, 10*time.Second)
	control.Close()

	for _, tc := range []struct {
		name string
		fail func(http.ResponseWriter, *http.Request)
	}{
		{"dropped", func(w http.ResponseWriter, _ *http.Request) {
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				_ = conn.(*net.TCPConn).Close()
			}
		}},
		{"stalled", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, requests := failFirst(t, data, tc.fail)
			s, err := NewFFmpegSourceURL(srv.URL + "/s.mp4")
			if err != nil {
				t.Fatalf("NewFFmpegSourceURL: %v", err)
			}
			defer s.Close()
			frames, audio := decodeAll(t, s, 20*time.Second)
			t.Logf("%s: %d frames, %d audio bytes over %d requests; the file has %d and %d",
				tc.name, frames, audio, requests(), wantFrames, wantAudio)
			if err := s.Err(); err != nil {
				t.Fatalf("ended on %v; want it to reconnect and finish", err)
			}
			if requests() < 2 {
				t.Errorf("%d request(s); want a reconnect after the failure", requests())
			}
			if frames != wantFrames || audio != wantAudio {
				t.Errorf("decoded %d frames and %d audio bytes; want the file's %d and %d",
					frames, audio, wantFrames, wantAudio)
			}
		})
	}
}

// dropOne serves data, the whole of it every time and ignoring Range, except
// that request number drop (from 1) is closed after cut bytes. With length
// false it sends no Content-Length, as a live stream does. Only FFmpeg's
// requests count, not the check whether a stream is a file.
func dropOne(t *testing.T, data []byte, drop, cut int, length bool) (*httptest.Server, func() int) {
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if !isCheck(r) {
			n++
		}
		dropThis := n == drop && !isCheck(r)
		mu.Unlock()
		if length {
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		} else {
			w.(http.Flusher).Flush() // chunked
		}
		if !dropThis {
			_, _ = w.Write(data)
			return
		}
		_, _ = w.Write(data[:cut])
		w.(http.Flusher).Flush()
		if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
			_ = conn.(*net.TCPConn).Close()
		}
	}))
	t.Cleanup(srv.Close)
	return srv, func() int { mu.Lock(); defer mu.Unlock(); return n }
}

// isCheck is true of a request sniffSeek makes, rather than FFmpeg.
func isCheck(r *http.Request) bool {
	return strings.HasPrefix(r.UserAgent(), "Go-http-client")
}

// coverMP3 is an MP3 because MP3 is frames with no index: bytes from the file's
// start, spliced into the stream, decode as more audio. An MP4 fails to parse
// them, which would hide the splice.
const coverMP3 = "testdata/cover.mp3"

// TestURLSourceFailsADropFromAServerWithoutRange pins #868. A server that
// ignores Range answered a reconnect with the file from byte 0, and FFmpeg
// played that as the continuation: after a seek near the end, the position ran
// on past the duration, with no error. Such a server cannot resume a file, so a
// drop has to end in an error.
func TestURLSourceFailsADropFromAServerWithoutRange(t *testing.T) {
	data, err := os.ReadFile(coverMP3)
	if err != nil {
		t.Fatal(err)
	}
	srv, requests := dropOne(t, data, 1, len(data)/4, true)
	s, err := NewFFmpegSourceURL(srv.URL + "/s.mp3")
	if err != nil {
		t.Fatalf("NewFFmpegSourceURL: %v", err)
	}
	defer s.Close()
	// The plain seek, as a VBR file makes it. A CBR file's first seek opens
	// it again with fast seek (#1098), leaving the dropped connection unread.
	s.seekChecked = true
	dur := s.Duration()
	s.Seek(dur - 500*time.Millisecond)
	last := 0.0
	for !s.HasEnded() {
		s.Decode(0)
		if s.dec != nil {
			last = max(last, s.dec.Position())
		}
	}
	t.Logf("duration %v, last position %.2fs, %d request(s), error %v", dur, last, requests(), s.Err())
	if last > dur.Seconds()+0.1 {
		t.Errorf("decoded on to %.2fs, past the %v duration: the file's start was spliced in", last, dur)
	}
	if s.Err() == nil {
		t.Error("the drop ended with no error; want it reported")
	}
}

// TestURLSourceFailsADropOfALiveStream is the other half of #868's fix: a
// stream with no length (live radio) keeps reconnect_streamed, without which a
// drop read as a clean end of the stream, so the player said OnEnd. The open
// that finds no duration is request 1; the stream that plays, and drops, is 2.
func TestURLSourceFailsADropOfALiveStream(t *testing.T) {
	song, err := os.ReadFile(coverMP3)
	if err != nil {
		t.Fatal(err)
	}
	// A minute of its audio frames, so the drop comes well after FFmpeg's
	// probe. The ID3 tag, which holds the cover art, would break the join.
	data := bytes.Repeat(mp3Frames(t, song), 20)
	srv, requests := dropOne(t, data, 2, len(data)/2, false)
	s, err := NewFFmpegSourceURL(srv.URL + "/live")
	if err != nil {
		t.Fatalf("NewFFmpegSourceURL: %v", err)
	}
	defer s.Close()
	if d := s.Duration(); d != 0 {
		t.Fatalf("Duration = %v; the test needs a stream FFmpeg cannot size", d)
	}
	_, audio := decodeAll(t, s, 20*time.Second)
	t.Logf("%d audio bytes over %d request(s), error %v", audio, requests(), s.Err())
	if s.Err() == nil {
		t.Error("a dropped live stream ended with no error, which the player reports as OnEnd")
	}
}

// mp3Frames is song without its ID3v2 tag (and an ID3v1 one, if any): the
// MPEG audio frames alone, which can be repeated into a longer stream.
func mp3Frames(t *testing.T, song []byte) []byte {
	t.Helper()
	if len(song) < 10 || string(song[:3]) != "ID3" {
		t.Fatal("want an MP3 with an ID3v2 tag")
	}
	// The tag's size is a syncsafe integer: 7 bits a byte.
	size := int(song[6])<<21 | int(song[7])<<14 | int(song[8])<<7 | int(song[9])
	frames := song[10+size:]
	if n := len(frames); n > 128 && string(frames[n-128:n-125]) == "TAG" {
		frames = frames[:n-128]
	}
	if frames[0] != 0xff || frames[1]&0xe0 != 0xe0 {
		t.Fatalf("no MPEG frame sync after the tag: % x", frames[:2])
	}
	return frames
}

// TestURLSourceReportsASeekTheServerCannotDo is #869 through real FFmpeg, as
// measured: after a drop on a server that ignores Range, FFmpeg cannot seek
// back, and dec.Seek fails with ENOSYS (-78 on macOS, -38 on Linux and
// Android). That error was dropped.
func TestURLSourceReportsASeekTheServerCannotDo(t *testing.T) {
	song, err := os.ReadFile(coverMP3)
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat(mp3Frames(t, song), 20)
	srv, _ := dropOne(t, data, 1, len(data)/2, true)
	s, err := NewFFmpegSourceURL(srv.URL + "/s.mp3")
	if err != nil {
		t.Fatalf("NewFFmpegSourceURL: %v", err)
	}
	defer s.Close()
	// The plain seek, as a VBR file makes it. A CBR file's first seek opens
	// it again with fast seek (#1098), leaving the dropped connection unread.
	s.seekChecked = true
	decodeAll(t, s, 20*time.Second)
	if s.Err() == nil {
		t.Fatal("the drop ended with no error; the seek below needs a dropped stream")
	}
	s.Seek(time.Second)
	t.Logf("ended %v, Err %v", s.HasEnded(), s.Err())
	if !s.HasEnded() || s.Err() == nil || !strings.Contains(s.Err().Error(), "cannot seek to 1s") {
		t.Fatalf("after a seek back the server cannot serve: ended %v, Err %v; want the seek's error",
			s.HasEnded(), s.Err())
	}
	// #1098: said in words, without FFmpeg's number, which stays reachable.
	var averr goffmpeg.AVError
	if strings.Contains(s.Err().Error(), strconv.Itoa(errnoENOSYS)) ||
		!errors.As(s.Err(), &averr) || int(averr) != -errnoENOSYS {
		t.Errorf("Err %q: want ENOSYS inside and not in the message", s.Err())
	}
}

// TestHTTPSInGoPlaysOnFromTheLivePoint is #1682: a live stream that drops plays
// on from what the station sends next. It was silent until the station had sent
// again as much as had been played, at the speed it broadcasts. A file with no
// length is still picked up where it stopped, with its start dropped (#868), or by a range.
func TestHTTPSInGoPlaysOnFromTheLivePoint(t *testing.T) {
	song, err := os.ReadFile(coverMP3)
	if err != nil {
		t.Fatal(err)
	}
	video, err := os.ReadFile(reconnectMedia) // its index is first, and says how long it is
	if err != nil {
		t.Fatal(err)
	}
	live := bytes.Repeat(mp3Frames(t, song), 40)
	for _, tc := range []struct {
		name string
		data []byte
		live bool
		// ranged is a server that honours Range without saying how long the
		// stream is.
		ranged bool
	}{
		{"live", live, true, false},
		{"a file with a duration", video, false, false},
		{"a file with ranges", live, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "a file with a duration" {
				codecset.NeedsMedia(t)
			}
			cut := len(tc.data)/2 + 123 // in the middle of a frame
			var mu sync.Mutex
			var ranges []string
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				ranges = append(ranges, r.Header.Get("Range"))
				n := len(ranges)
				mu.Unlock()
				data := tc.data
				if tc.ranged {
					from, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(ranges[n-1], "bytes="), "-"))
					w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/*", from, len(data)-1))
					w.WriteHeader(http.StatusPartialContent)
					data = data[from:]
				}
				w.(http.Flusher).Flush() // chunked: no length
				if n == 1 {
					_, _ = w.Write(tc.data[:cut])
					w.(http.Flusher).Flush()
					panic(http.ErrAbortHandler)
				}
				_, _ = w.Write(data)
			}))
			t.Cleanup(srv.Close)
			goHTTPS(t, srv)
			s, err := NewFFmpegSourceURL(srv.URL + "/stream")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if got := s.Duration() > 0; got != (tc.name == "a file with a duration") {
				t.Fatalf("Duration = %v, which is not what the case is about", s.Duration())
			}
			_, audio := decodeAll(t, s, 20*time.Second)
			if err := s.Err(); err != nil {
				t.Fatalf("ended on %v; want it to play on", err)
			}
			mu.Lock()
			got := append([]string(nil), ranges...)
			mu.Unlock()
			whole := decodedBytes(t, tc.data)
			t.Logf("requests %q; %d audio bytes, the whole is %d", got, audio, whole)
			if len(got) != 2 {
				t.Fatalf("%d requests; want the stream and one after the drop", len(got))
			}
			want := float64(whole)
			if tc.live {
				want *= 1.5 // the half before the drop, and all that was sent after
				if got[1] != "" {
					t.Errorf("asked a live stream for %q; it has no bytes but the next", got[1])
				}
			}
			// A frame or two is lost where the streams join.
			if r := float64(audio) / want; r < 0.98 || r > 1.02 {
				t.Errorf("decoded %d audio bytes; want about %.0f", audio, want)
			}
		})
	}
}

// decodedBytes is how much audio data decodes to.
func decodedBytes(t *testing.T, data []byte) int {
	t.Helper()
	s, err := NewFFmpegSource(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, audio := decodeAll(t, s, 20*time.Second)
	return audio
}

// TestAFileWithALengthIsNotLive: a server that says how long the file is and
// ignores Range has its start dropped after a drop, whether FFmpeg can tell the
// duration or not.
func TestAFileWithALengthIsNotLive(t *testing.T) {
	data := make([]byte, 300<<10)
	rand.New(rand.NewSource(1)).Read(data)
	drop := make(chan struct{})
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		if requests.Add(1) > 1 {
			_, _ = w.Write(data)
			return
		}
		_, _ = w.Write(data[:len(data)/2])
		w.(http.Flusher).Flush()
		<-drop
		panic(http.ErrAbortHandler)
	}))
	t.Cleanup(srv.Close)
	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0)
	close(drop)
	got := make([]byte, len(data))
	if _, err := io.ReadFull(r, got); err != nil || !bytes.Equal(got, data) {
		t.Errorf("read error %v, right bytes %v", err, bytes.Equal(got, data))
	}
	if n := requests.Load(); n != 2 {
		t.Errorf("%d requests; want one after the drop", n)
	}
}

// TestAFailureAfterAJoinStillEnds: only what the decoder refuses after a join is
// skipped, and only so much of it. A station that comes back with something
// else, or not at all, ends in an error, as one that never dropped does.
func TestAFailureAfterAJoinStillEnds(t *testing.T) {
	song, err := os.ReadFile(coverMP3)
	if err != nil {
		t.Fatal(err)
	}
	live := bytes.Repeat(mp3Frames(t, song), 40)
	oldDelays := httpRetryDelays
	httpRetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	t.Cleanup(func() { httpRetryDelays = oldDelays })
	var requests atomic.Int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := requests.Add(1)
		if n > 2 {
			http.NotFound(w, nil)
			return
		}
		w.(http.Flusher).Flush()
		_, _ = w.Write(live[:len(live)/2+123])
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}))
	t.Cleanup(srv.Close)
	goHTTPS(t, srv)
	s, err := NewFFmpegSourceURL(srv.URL + "/live")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, audio := decodeAll(t, s, 20*time.Second)
	var se *statusError
	if err := s.Err(); !errors.As(err, &se) || se.code != http.StatusNotFound {
		t.Errorf("ended on %v after %d audio bytes; want the 404", err, audio)
	}
	if n := requests.Load(); n != 3 {
		t.Errorf("%d requests; want the 404 to be the last", n)
	}

	// A decoder that refuses everything is given up on.
	d := &refusingDecoder{}
	s = newFFmpegSource(&readerDecoder{IDecoder: d, r: &httpReader{ctx: context.Background(), joined: true}})
	s.hasAudio = true
	s.Decode(0)
	if s.Err() == nil || !s.HasEnded() || d.calls != maxBroken+1 {
		t.Errorf("ended %v on %v after %d packets; want an error after %d", s.HasEnded(), s.Err(), d.calls, maxBroken+1)
	}
	// And at once where nothing was joined.
	d = &refusingDecoder{}
	s = newFFmpegSource(&readerDecoder{IDecoder: d, r: &httpReader{ctx: context.Background()}})
	s.hasAudio = true
	s.Decode(0)
	if s.Err() == nil || d.calls != 1 {
		t.Errorf("%v after %d packets; want the first refusal to end it", s.Err(), d.calls)
	}
	// Or where the reader says why.
	d = &refusingDecoder{}
	s = newFFmpegSource(&readerDecoder{IDecoder: d, r: &httpReader{ctx: context.Background(), joined: true, err: io.ErrUnexpectedEOF}})
	s.hasAudio = true
	s.Decode(0)
	if !errors.Is(s.Err(), io.ErrUnexpectedEOF) || d.calls != 1 {
		t.Errorf("%v after %d packets; want the reader's error at once", s.Err(), d.calls)
	}
	// Packets refused now and then, over a long listen, are not counted together.
	d = &refusingDecoder{everyOther: true}
	s = newFFmpegSource(&readerDecoder{IDecoder: d, r: &httpReader{ctx: context.Background(), joined: true}})
	s.hasAudio = true
	for range 2 * maxBroken {
		s.Decode(0)
	}
	if s.Err() != nil || s.HasEnded() {
		t.Errorf("ended %v on %v after %d packets, half of them good", s.HasEnded(), s.Err(), d.calls)
	}
}

// refusingDecoder refuses every packet, or every other one.
type refusingDecoder struct {
	goffmpeg.IDecoder
	everyOther bool
	calls      int
}

func (d *refusingDecoder) Next() (goffmpeg.MediaType, error) {
	d.calls++
	if d.everyOther && d.calls%2 == 0 {
		return goffmpeg.MediaTypeAudio, nil
	}
	return goffmpeg.MediaTypeNone, goffmpeg.AVError(-1094995529)
}
func (d *refusingDecoder) GetAudio() ([]byte, error)     { return nil, nil }
func (d *refusingDecoder) Position() float64             { return 0 }
func (d *refusingDecoder) VideoInfo() goffmpeg.VideoInfo { return goffmpeg.VideoInfo{} }
func (d *refusingDecoder) AudioInfo() goffmpeg.AudioInfo { return goffmpeg.AudioInfo{} }
