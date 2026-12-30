package mmedia

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

const bufferTestSong = "internal/source/testdata/long.mp3"

// songServer serves bufferTestSong, and counts the requests that came from the
// Go reader: it asks for no compression, which FFmpeg's http does not mention.
func songServer(t *testing.T, path string) (url string, fromGo *atomic.Int64) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fromGo = new(atomic.Int64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") == "identity" {
			fromGo.Add(1)
		}
		http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/song", fromGo
}

// buffered is what every player has.
type buffered interface {
	SetNetworkBuffer(nb NetworkBuffer) error
	Close()
}

// Every URL constructor takes WithNetworkBuffer, which moves the file to the Go
// reader, and can then change it. Without it the file is FFmpeg's, and a
// change is refused rather than dropped.
func TestWithNetworkBuffer(t *testing.T) {
	codecset.NeedsMedia(t)
	for name, tc := range map[string]struct {
		path string
		open func(url string, opts ...Option) (buffered, error)
	}{
		"NewAudioPlaybackURL": {bufferTestSong, func(u string, o ...Option) (buffered, error) { return NewAudioPlaybackURL(u, o...) }},
		"NewAudioPlayerURL":   {bufferTestSong, func(u string, o ...Option) (buffered, error) { return NewAudioPlayerURL(u, o...) }},
		"NewAudioPlaybackLayers": {bufferTestSong, func(u string, o ...Option) (buffered, error) {
			return NewAudioPlaybackLayers([]Layer{{Name: "file", URL: bufferTestSong}, {Name: "song", URL: u, Volume: 1}}, o...)
		}},
		"NewMediaPlayerURL": {urlTestMedia, func(u string, o ...Option) (buffered, error) { return NewMediaPlayerURL(u, o...) }},
		"NewVideoPlayerURL": {urlTestMedia, func(u string, o ...Option) (buffered, error) { return NewVideoPlayerURL(u, o...) }},
		"NewVideoPlayerURL without audio": {urlTestMedia, func(u string, o ...Option) (buffered, error) {
			return NewVideoPlayerURL(u, append(o, WithoutAudio())...)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			url, fromGo := songServer(t, tc.path)
			plain, err := tc.open(url)
			if err != nil {
				t.Fatal(err)
			}
			defer plain.Close()
			if err := plain.SetNetworkBuffer(NetworkBuffer{}); !errors.Is(err, ErrNoNetworkBuffer) {
				t.Errorf("SetNetworkBuffer without the option = %v; want ErrNoNetworkBuffer", err)
			}
			if n := fromGo.Load(); n != 0 {
				t.Errorf("%d requests from the Go reader without the option", n)
			}

			p, err := tc.open(url, WithNetworkBuffer(NetworkBuffer{Ahead: time.Minute}))
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			if fromGo.Load() == 0 {
				t.Error("no request from the Go reader with the option")
			}
			if err := p.SetNetworkBuffer(NetworkBuffer{MaxBytes: 1 << 20}); err != nil {
				t.Errorf("SetNetworkBuffer = %v", err)
			}
		})
	}
}

// startedClip is a source that records when playback started.
type startedClip struct {
	*shortClip
	started atomic.Int64
}

func (c *startedClip) SetBuffer(source.Buffer) bool { return true }
func (c *startedClip) PlaybackStarted()             { c.started.Add(1) }

// Playing is what moves a buffer from Prefetch to Ahead; building a player, and
// setting its buffer, is not.
func TestPlayStartsAhead(t *testing.T) {
	clip := &startedClip{shortClip: &shortClip{frames: 15}}
	vp, err := newVideoPlayerFromPipeline(newTestPipeline(t, clip), buildOptions(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer vp.Close()
	if err := vp.SetNetworkBuffer(NetworkBuffer{}); err != nil {
		t.Fatal(err)
	}
	if n := clip.started.Load(); n != 0 {
		t.Fatalf("told playback started %d times before Play", n)
	}
	vp.Play()
	if n := clip.started.Load(); n != 1 {
		t.Errorf("told playback started %d times by Play; want once", n)
	}
}

// A constructor with nothing to fetch refuses the option rather than ignoring
// it, and so does a local file's SetNetworkBuffer.
func TestNetworkBufferRefused(t *testing.T) {
	codecset.NeedsMedia(t)
	opt := WithNetworkBuffer(NetworkBuffer{})
	song := func() *bytes.Reader {
		data, err := os.ReadFile(bufferTestSong)
		if err != nil {
			t.Fatal(err)
		}
		return bytes.NewReader(data)
	}
	for name, open := range map[string]func() error{
		"NewAudioPlayback": func() error { _, err := NewAudioPlayback(song(), opt); return err },
		"NewAudioPlayer":   func() error { _, err := NewAudioPlayer(song(), opt); return err },
		"NewMediaPlayer":   func() error { _, err := NewMediaPlayer(song(), opt); return err },
		"NewVideoPlayer":   func() error { _, err := NewVideoPlayer(song(), opt); return err },
		"capture": func() error {
			_, err := newCapturePlayer(captureFormat(), "no-such-device", []Option{opt})
			return err
		},
	} {
		if err := open(); err == nil || !strings.Contains(err.Error(), "WithNetworkBuffer") {
			t.Errorf("%s(WithNetworkBuffer) = %v; want an error naming WithNetworkBuffer", name, err)
		}
	}

	pb, err := NewAudioPlaybackURL(bufferTestSong, opt)
	if err != nil {
		t.Fatalf("a local file with the option: %v", err)
	}
	defer pb.Close()
	if err := pb.SetNetworkBuffer(NetworkBuffer{}); !errors.Is(err, ErrNoNetworkBuffer) {
		t.Errorf("a local file's SetNetworkBuffer = %v; want ErrNoNetworkBuffer", err)
	}
	if err := NewAudioPlayerFor(nil).SetNetworkBuffer(NetworkBuffer{}); !errors.Is(err, ErrNoNetworkBuffer) {
		t.Errorf("a detached widget's SetNetworkBuffer = %v; want ErrNoNetworkBuffer", err)
	}
}
