package source

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

func TestReadAheadLimit(t *testing.T) {
	const song = 16000.0 // bytes per second: 128 kbit/s
	for _, tc := range []struct {
		name    string
		b       Buffer
		rate    float64
		started bool
		want    int64
	}{
		{"defaults, a low bitrate", Buffer{}, song, true, 1_440_000},
		{"defaults, a low bitrate before playback", Buffer{}, song, false, minAhead},
		{"defaults", Buffer{}, 40000, true, 3_600_000},
		{"defaults, before playback", Buffer{}, 40000, false, 600_000},
		{"defaults, a high bitrate", Buffer{}, 1e6, true, 4 << 20},
		{"defaults, no bitrate", Buffer{}, 0, true, 4 << 20},
		{"a longer Ahead", Buffer{Ahead: time.Minute}, song, true, 960_000},
		{"a longer Ahead leaves Prefetch", Buffer{Ahead: time.Minute}, 40000, false, 600_000},
		{"a shorter Ahead shortens Prefetch", Buffer{Ahead: 10 * time.Second}, 40000, false, 400_000},
		{"Prefetch", Buffer{Prefetch: 30 * time.Second}, 40000, false, 1_200_000},
		{"Prefetch is over once started", Buffer{Prefetch: 30 * time.Second}, 40000, true, 3_600_000},
		{"MaxBytes", Buffer{Ahead: time.Minute, MaxBytes: 500_000}, song, true, 500_000},
		{"the least", Buffer{MaxBytes: 1}, song, true, minAhead},
		{"the least, no bitrate", Buffer{MaxBytes: 1}, 0, true, minAhead},
		{"a time past the int64 range", Buffer{Ahead: 1 << 62, MaxBytes: 1 << 30}, 1e12, true, 1 << 30},
		{"negative fields are zero ones", Buffer{Prefetch: -1, Ahead: -1, MaxBytes: -1}, 40000, true, 3_600_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newReadAhead(tc.b)
			if tc.started {
				a.start()
			}
			if got := a.limit(tc.rate); got != tc.want {
				t.Errorf("limit = %d; want %d", got, tc.want)
			}
		})
	}
}

// h2Server serves size bytes over HTTP/2 and counts what it has handed over,
// which flow control stops at what the reader lets in.
func h2Server(t *testing.T, size int) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var sent atomic.Int64
	data := make([]byte, size)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("request over %s; want HTTP/2", r.Proto)
		}
		http.ServeContent(countingWriter{w, &sent}, r, "a.bin", time.Time{}, bytes.NewReader(data))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	goHTTPS(t, srv)
	c := *srv.Client()
	c.Transport = boundWindow(c.Transport.(*http.Transport))
	httpClient = &c
	return srv, &sent
}

type countingWriter struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w countingWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, err
}

// settled is n once it has stopped moving.
func settled(n *atomic.Int64) int64 {
	last := n.Load()
	for since := time.Now(); time.Since(since) < 300*time.Millisecond; time.Sleep(10 * time.Millisecond) {
		if v := n.Load(); v != last {
			last, since = v, time.Now()
		}
	}
	return last
}

// TestReadAheadFetchesWhatItIsTold is #1679: an open fetched 4 MiB, the HTTP/2
// client's own window, whatever was read. Now it is the least until the length
// is known, then Prefetch, then Ahead once playback starts, and an app can
// change it on the open response. What has been read makes room for as much
// again.
func TestReadAheadFetchesWhatItIsTold(t *testing.T) {
	const size = 16 << 20
	const rate = 64 << 10 // bytes per second, from the size and the duration
	srv, sent := h2Server(t, size)
	ahead := newReadAhead(Buffer{Prefetch: 10 * time.Second, Ahead: 20 * time.Second})
	r, err := newHTTPReader(srv.URL, ahead)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	// What is held at the least, and at the limits: the server's own buffers
	// and a read that ran past the limit come on top.
	const slack = 3 * minOwnBuffer
	check := func(what string, want int64) {
		t.Helper()
		got := settled(sent)
		t.Logf("%s: %d bytes sent; want about %d", what, got, want)
		if got < want-slack || got > want+slack {
			t.Errorf("%s: %d bytes sent; want about %d", what, got, want)
		}
	}
	check("opening", minAhead)
	r.decoding(size / rate * time.Second)
	check("before playback", 10*rate)
	ahead.start()
	check("playing", 20*rate)

	buf := make([]byte, 5*rate)
	if _, err := io.ReadFull(r, buf); err != nil {
		t.Fatal(err)
	}
	check("5 s played", 25*rate)
	ahead.set(Buffer{Ahead: 40 * time.Second})
	check("set longer", 45*rate)
	ahead.set(Buffer{Ahead: 10 * time.Second})
	if _, err := io.ReadFull(r, buf); err != nil {
		t.Fatal(err)
	}
	check("set shorter, 5 s played", 45*rate)
}

// TestReadAheadDropsWhatASeekLeaves: a seek away is one request at the target,
// and what had been fetched goes.
func TestReadAheadDropsWhatASeekLeaves(t *testing.T) {
	srv, sent := h2Server(t, 16<<20)
	r, err := newHTTPReader(srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	before := settled(sent)
	r.mu.Lock()
	old := r.fetch
	r.mu.Unlock()
	if _, err := r.Seek(8<<20, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(r, make([]byte, 10)); err != nil {
		t.Fatal(err)
	}
	if got := settled(sent) - before; got > minAhead+3*minOwnBuffer {
		t.Errorf("the seek fetched %d bytes; want about %d", got, minAhead)
	}
	if old.ctx.Err() == nil {
		t.Error("the response the seek left is still open")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fetch.start != 8<<20+10 {
		t.Errorf("holding from %d; want from the seek", r.fetch.start)
	}
}

// TestHTTPReaderMatchesTheFile reads and seeks at random over a server that
// drops connections at random, and checks every byte.
func TestHTTPReaderMatchesTheFile(t *testing.T) {
	data := make([]byte, 3<<20)
	rnd := rand.New(rand.NewSource(1))
	rnd.Read(data)
	var mu sync.Mutex
	drops := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n := int64(1 + rnd.Intn(400<<10))
		drops++
		mu.Unlock()
		http.ServeContent(&cutWriter{w, n}, r, "a.bin", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	oldDelays, oldSkip := httpRetryDelays, httpSkipLimit
	httpRetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	httpSkipLimit = 64 << 10
	t.Cleanup(func() { httpRetryDelays, httpSkipLimit = oldDelays, oldSkip })

	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0)
	pos := int64(0)
	own := rand.New(rand.NewSource(2))
	for i := 0; i < 600; i++ {
		if own.Intn(3) == 0 {
			if own.Intn(2) == 0 {
				pos = int64(own.Intn(len(data)))
			} else {
				pos = min(max(pos+int64(own.Intn(200<<10)-100<<10), 0), int64(len(data)))
			}
			if _, err := r.Seek(pos, io.SeekStart); err != nil {
				t.Fatal(err)
			}
		}
		p := make([]byte, own.Intn(100<<10))
		n, err := io.ReadFull(r, p)
		want := min(int64(len(p)), int64(len(data))-pos)
		if int64(n) != want || (err != nil && want == int64(len(p))) {
			t.Fatalf("read %d of %d at %d: %d, %v", i, len(p), pos, n, err)
		}
		if !bytes.Equal(p[:n], data[pos:pos+int64(n)]) {
			t.Fatalf("read %d at %d: %d wrong bytes", i, pos, n)
		}
		pos += int64(n)
	}
	mu.Lock()
	defer mu.Unlock()
	if drops < 50 {
		t.Errorf("only %d requests; want many dropped connections", drops)
	}
}

// cutWriter drops the connection after n bytes.
type cutWriter struct {
	http.ResponseWriter
	n int64
}

func (w *cutWriter) Write(p []byte) (int, error) {
	if int64(len(p)) < w.n {
		w.n -= int64(len(p))
		return w.ResponseWriter.Write(p)
	}
	_, _ = w.ResponseWriter.Write(p[:w.n])
	w.ResponseWriter.(http.Flusher).Flush()
	panic(http.ErrAbortHandler)
}

// TestReadAheadRidesOutAnOutage: a connection that drops is picked up again
// while there is still something to decode, so a gap longer than the retries a
// waiting Read gets is not heard. Nor does it end the retries: those start only
// when Read waits.
func TestReadAheadRidesOutAnOutage(t *testing.T) {
	data := make([]byte, 400<<10)
	rand.New(rand.NewSource(1)).Read(data)
	var away atomic.Bool
	var refused atomic.Int64
	gone := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if away.Load() {
			refused.Add(1)
			http.Error(w, "away", http.StatusServiceUnavailable)
			return
		}
		if r.Header.Get("Range") == "bytes=0-" {
			away.Store(true)
			close(gone)
			http.ServeContent(&cutWriter{w, 300 << 10}, r, "a.bin", time.Time{}, bytes.NewReader(data))
			return
		}
		http.ServeContent(w, r, "a.bin", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	oldDelays := httpRetryDelays
	httpRetryDelays = []time.Duration{20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
	t.Cleanup(func() { httpRetryDelays = oldDelays })

	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0) // no bitrate: the most, which is all of it
	<-gone
	got := make([]byte, len(data))
	if _, err := io.ReadFull(r, got[:100<<10]); err != nil {
		t.Fatal(err)
	}
	// Away for far longer than a waiting Read's retries, 60 ms.
	for deadline := time.Now().Add(5 * time.Second); refused.Load() < 6 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	if n := refused.Load(); n < 6 {
		t.Fatalf("%d attempts while the server was away; want the fetch to keep trying", n)
	}
	away.Store(false)
	if _, err := io.ReadFull(r, got[100<<10:]); err != nil {
		t.Fatalf("after the outage: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Error("wrong bytes")
	}
}

// TestAReadAfterAFailureTriesAgain: a Read that has been given the error does
// not leave the next one with it, as a seek after a lost connection needs.
func TestAReadAfterAFailureTriesAgain(t *testing.T) {
	data := make([]byte, 200<<10)
	rand.New(rand.NewSource(1)).Read(data)
	var away atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if away.Load() {
			http.Error(w, "away", http.StatusServiceUnavailable)
			return
		}
		n := int64(len(data) + 1)
		if r.Header.Get("Range") == "bytes=0-" {
			away.Store(true)
			n = 100 << 10
		}
		http.ServeContent(&cutWriter{w, n}, r, "a.bin", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	oldDelays := httpRetryDelays
	httpRetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	t.Cleanup(func() { httpRetryDelays = oldDelays })
	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0)
	got := make([]byte, len(data))
	n, err := io.ReadFull(r, got)
	var se *statusError
	if n != 100<<10 || !errors.As(err, &se) {
		t.Fatalf("read %d, %v; want what was sent before the server went away, and its 503", n, err)
	}
	if !errors.As(r.Err(), &se) {
		t.Errorf("Err = %v; want the 503", r.Err())
	}
	away.Store(false)
	if _, err := io.ReadFull(r, got[n:]); err != nil || !bytes.Equal(got, data) {
		t.Errorf("after it came back: %v, right bytes %v", err, bytes.Equal(got, data))
	}
	if err := r.Err(); err != nil {
		t.Errorf("Err = %v after a read that worked", err)
	}
}

// TestReadWaitingCutsAQuietDelayShort: the delays between a quiet fetch's
// attempts grow to seconds, and a Read that runs out does not wait for one.
func TestReadWaitingCutsAQuietDelayShort(t *testing.T) {
	data := make([]byte, 200<<10)
	var away atomic.Bool
	var refused atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if away.Load() {
			refused.Add(1)
			http.Error(w, "away", http.StatusServiceUnavailable)
			return
		}
		n := int64(len(data) + 1)
		if r.Header.Get("Range") == "bytes=0-" {
			n = 100 << 10
		}
		defer away.Store(n == 100<<10)
		http.ServeContent(&cutWriter{w, n}, r, "a.bin", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	oldDelays := httpRetryDelays
	httpRetryDelays = []time.Duration{20 * time.Second, time.Millisecond, time.Millisecond}
	t.Cleanup(func() { httpRetryDelays = oldDelays })

	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		r.mu.Lock()
		n := r.fetch.n
		r.mu.Unlock()
		if n == 100<<10 && away.Load() {
			break
		}
	}
	time.Sleep(50 * time.Millisecond) // in the first quiet delay, 20 s
	away.Store(false)
	start := time.Now()
	if _, err := io.ReadFull(r, make([]byte, len(data))); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("read the rest in %v; want the delay cut short", took)
	}
}

// TestWithBufferReadsThroughGo: a Buffer moves an http(s) file to the Go
// reader where FFmpeg would read it, seeks included, and leaves to FFmpeg what
// the reader cannot carry.
func TestWithBufferReadsThroughGo(t *testing.T) {
	codecset.NeedsMedia(t)
	data, err := os.ReadFile(reconnectMedia)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/m.mp4", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "m.mp4", time.Time{}, bytes.NewReader(data))
	})
	mux.HandleFunc("/unsized.mp4", func(w http.ResponseWriter, _ *http.Request) {
		w.(http.Flusher).Flush() // no Content-Length: chunked
		_, _ = w.Write(data)
	})
	mux.Handle("/hls/", http.StripPrefix("/hls/", http.FileServer(http.Dir("testdata/hls"))))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	old := httpsInGo
	httpsInGo = false // as off Android
	t.Cleanup(func() { httpsInGo = old })

	for _, tc := range []struct {
		name, url string
		buffer    bool
		want      bool
	}{
		{"a file", srv.URL + "/m.mp4", true, true},
		{"a file without a Buffer", srv.URL + "/m.mp4", false, false},
		{"no length", srv.URL + "/unsized.mp4", true, false},
		{"a playlist", srv.URL + "/hls/stream.m3u8", true, false},
		{"a path", reconnectMedia, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var opts []URLOption
			if tc.buffer {
				opts = append(opts, WithBuffer(Buffer{Ahead: time.Second}))
			}
			s, err := NewFFmpegSourceURL(tc.url, opts...)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, got := s.dec.(*readerDecoder); got != tc.want {
				t.Errorf("read through Go: %v; want %v", got, tc.want)
			}
			if got := s.SetBuffer(Buffer{}); got != tc.want {
				t.Errorf("SetBuffer = %v; want %v", got, tc.want)
			}
			frames, _ := decodeAll(t, s, 20*time.Second)
			if frames == 0 || s.Err() != nil {
				t.Errorf("decoded %d frames, error %v", frames, s.Err())
			}
		})
	}

	// A failure to open is the reader's to report, not one to hide by asking
	// FFmpeg for the same file.
	var se *statusError
	if _, err := NewFFmpegSourceURL(srv.URL+"/none.mp4", WithBuffer(Buffer{})); !errors.As(err, &se) {
		t.Errorf("opening a missing file: %v; want its 404", err)
	}
}

// TestABufferOutlivesAReopen: an interrupted source opens another reader, and
// what the app set, and that playback has started, go for that one too.
func TestABufferOutlivesAReopen(t *testing.T) {
	codecset.NeedsMedia(t)
	data, err := os.ReadFile(reconnectMedia)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "m.mp4", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	s, err := NewFFmpegSourceURL(srv.URL+"/m.mp4", WithBuffer(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	s.PlaybackStarted()
	if !s.SetBuffer(Buffer{Ahead: time.Hour, MaxBytes: 12345678}) {
		t.Fatal("SetBuffer refused")
	}
	first := s.dec.(*readerDecoder).r
	s.Interrupt()
	s.Seek(0)
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	second := s.dec.(*readerDecoder).r
	if second == first {
		t.Fatal("the interrupt did not reopen the source")
	}
	if got := second.ahead.limit(1e9); got != 12345678 {
		t.Errorf("the new reader's limit is %d; want the one set", got)
	}
	s.ahead.mu.Lock()
	if _, ok := s.ahead.readers[first]; ok || len(s.ahead.readers) != 1 {
		t.Errorf("%d readers registered, the closed one among them: %v", len(s.ahead.readers), ok)
	}
	s.ahead.mu.Unlock()
	s.Close()
	s.ahead.mu.Lock()
	defer s.ahead.mu.Unlock()
	if n := len(s.ahead.readers); n != 0 {
		t.Errorf("%d readers still registered after Close", n)
	}
}

// TestBoundedClientBoundsTheWindow: the client the reader uses in an app.
func TestBoundedClientBoundsTheWindow(t *testing.T) {
	tr, ok := boundedClient().Transport.(*http.Transport)
	if !ok || tr.HTTP2 == nil || tr.HTTP2.MaxReceiveBufferPerStream != streamWindow {
		t.Fatalf("transport %#v; want an HTTP/2 window of %d", boundedClient().Transport, streamWindow)
	}
	if tr == http.DefaultTransport {
		t.Error("it is http.DefaultTransport itself, which the app uses for other things")
	}
}

// TestAQuietServerIsOnlyADropToAWaitingRead: a link that goes silent while
// there is still something to decode keeps its response, which a slow link with
// a lost packet needs. Measured with hack/slowlinkprobe, counting that silence
// ended songs that played on before. A Read that runs out is given the timeout.
func TestAQuietServerIsOnlyADropToAWaitingRead(t *testing.T) {
	data := make([]byte, 200<<10)
	rand.New(rand.NewSource(1)).Read(data)
	resume := make(chan struct{})
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) > 1 {
			http.ServeContent(w, r, "a.bin", time.Time{}, bytes.NewReader(data))
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		for _, part := range [][]byte{data[:100<<10], data[100<<10 : 150<<10], data[150<<10:]} {
			_, _ = w.Write(part)
			w.(http.Flusher).Flush()
			select {
			case <-resume:
			case <-r.Context().Done():
			}
		}
	}))
	t.Cleanup(srv.Close)
	oldTimeout := httpReadTimeout
	httpReadTimeout = 100 * time.Millisecond
	t.Cleanup(func() { httpReadTimeout = oldTimeout })
	r, err := newHTTPReader(srv.URL, newReadAhead(Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.decoding(0)

	got := make([]byte, len(data))
	time.Sleep(5 * httpReadTimeout) // silent, and nothing waits
	if _, err := io.ReadFull(r, got[:100<<10]); err != nil {
		t.Fatal(err)
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("%d requests while nothing waited; want the response kept", n)
	}
	resume <- struct{}{}
	if _, err := io.ReadFull(r, got[100<<10:]); err != nil { // silent again, and Read waits
		t.Fatal(err)
	}
	if n := requests.Load(); n != 2 {
		t.Errorf("%d requests; want a second, once Read had waited for the timeout", n)
	}
	if !bytes.Equal(got, data) {
		t.Error("wrong bytes")
	}
}

// TestBoundWindowKeepsTheTransport: the app's own dialling is used, and a
// smaller window kept.
func TestBoundWindowKeepsTheTransport(t *testing.T) {
	dialled := false
	own := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		dialled = true
		return nil, errors.New("the app's dial")
	}}
	if _, err := boundWindow(own).DialContext(context.Background(), "tcp", "x:1"); err == nil || !dialled {
		t.Errorf("dialling = %v, through the app's dial: %v", err, dialled)
	}
	var asked int
	sized := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return bufferedConn{asked: &asked}, nil
	}}
	if _, err := boundWindow(sized).DialContext(context.Background(), "tcp", "x:1"); err != nil || asked != streamWindow {
		t.Errorf("the socket's read buffer was set to %d (%v); want %d", asked, err, streamWindow)
	}
	if boundWindow(&http.Transport{}).DialContext != nil {
		t.Error("a transport with no DialContext was given one, which turns its HTTP/2 off")
	}
	if tr := boundWindow(&http.Transport{HTTP2: &http.HTTP2Config{MaxReceiveBufferPerStream: 64 << 10}}); tr.HTTP2.MaxReceiveBufferPerStream != 64<<10 {
		t.Errorf("a smaller window became %d", tr.HTTP2.MaxReceiveBufferPerStream)
	}
}

type bufferedConn struct {
	net.Conn
	asked *int
}

func (c bufferedConn) SetReadBuffer(n int) error { *c.asked = n; return nil }

// TestASeekHoldsReadingAhead: nothing is read ahead at the place a seek leaves,
// and the seek done, reading ahead goes on.
func TestASeekHoldsReadingAhead(t *testing.T) {
	codecset.NeedsMedia(t)
	data, err := os.ReadFile(reconnectMedia)
	if err != nil {
		t.Fatal(err)
	}
	var s *FFmpegSource
	var seeking atomic.Bool
	var limits atomic.Int64 // the limit at the seek's first request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seeking.Load() {
			limits.CompareAndSwap(0, s.ahead.limit(1e9))
		}
		http.ServeContent(w, r, "m.mp4", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	if s, err = NewFFmpegSourceURL(srv.URL+"/m.mp4", WithBuffer(Buffer{})); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	decodeAll(t, s, 10*time.Second)
	seeking.Store(true)
	s.Seek(0)
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	if got := limits.Load(); got != minAhead {
		t.Errorf("limit while seeking = %d; want the least, %d", got, minAhead)
	}
	if got := s.ahead.limit(1e9); got != defaultMaxBytes {
		t.Errorf("limit after the seek = %d; want the buffer's, %d", got, defaultMaxBytes)
	}
}
