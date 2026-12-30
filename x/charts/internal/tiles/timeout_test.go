// An httptest server cannot listen inside a browser.
//go:build !wasm

package tiles

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// A tile whose request hangs is asked for again once the request times out.
// The default client had no timeout, so the tile stayed marked in flight and
// never loaded (#1824).
func TestCache_HungRequestIsRetried(t *testing.T) {
	var tilePNG bytes.Buffer
	if err := png.Encode(&tilePNG, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			select { // the first request hangs
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		_, _ = w.Write(tilePNG.Bytes())
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	c := NewCache(srv.URL+"/{z}/{x}/{y}.png", nil)
	c.client = &http.Client{Timeout: 100 * time.Millisecond}
	tc := coord.TileCoord{Z: 1}

	deadline := time.Now().Add(5 * time.Second)
	for c.Get(tc) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("the tile never loaded after %d request(s)", requests.Load())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if n := requests.Load(); n < 2 {
		t.Fatalf("loaded after %d request(s), want a retry", n)
	}
}

// The cache's default client has a timeout.
func TestCache_DefaultClientTimesOut(t *testing.T) {
	if c := NewCache("", nil); c.client == nil || c.client.Timeout <= 0 {
		t.Fatal("the tile client has no timeout")
	}
}
