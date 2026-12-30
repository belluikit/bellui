package mmedia

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/audio"
)

// The layers of the layered-source tests: 6 s each, two unrelated noises
// (internal/source/testdata/mklayers.sh).
const (
	layerMP3 = "internal/source/testdata/layer_mp3.mp3"
	layerAAC = "internal/source/testdata/layer_aac.m4a"
)

// TestNewAudioPlaybackLayersChecksItsLayers: each layer needs a name of its
// own, and a URL or a Reader but not both; anything else is an error naming
// the layer, before anything is opened.
func TestNewAudioPlaybackLayersChecksItsLayers(t *testing.T) {
	song := Layer{Name: "song", URL: layerMP3, Volume: 1}
	for _, c := range []struct {
		name   string
		layers []Layer
		want   string
	}{
		{"no layers", nil, "needs a layer"},
		{"no name", []Layer{song, {URL: layerAAC}}, "layer 1 has no name"},
		{"the same name", []Layer{song, {Name: "song", URL: layerAAC}}, `two layers are named "song"`},
		{"neither", []Layer{song, {Name: "vocals"}}, `layer "vocals" needs a URL or a Reader`},
		{"both", []Layer{song, {Name: "vocals", URL: layerAAC, Reader: strings.NewReader("")}}, `layer "vocals" needs a URL or a Reader`},
	} {
		t.Run(c.name, func(t *testing.T) {
			pb, err := NewAudioPlaybackLayers(c.layers)
			if err == nil {
				pb.Close()
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q; want it to say %q", err, c.want)
			}
		})
	}
}

// TestLayerVolumeIsByName: SetLayerVolume and LayerVolume find a layer by its
// name, and ignore one that is not a layer, as a playback that is not layered
// ignores them.
func TestLayerVolumeIsByName(t *testing.T) {
	aac, err := os.ReadFile(layerAAC)
	if err != nil {
		t.Fatal(err)
	}
	pb, err := NewAudioPlaybackLayers([]Layer{
		{Name: "song", URL: layerMP3, Volume: 1},
		{Name: "vocals", Reader: bytes.NewReader(aac), Volume: 0.5},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer pb.Close()
	if got := pb.LayerVolume("vocals"); got != 0.5 {
		t.Errorf("vocals at %v; want the 0.5 it was given", got)
	}
	pb.SetLayerVolume("vocals", 0.2)
	pb.SetLayerVolume("drums", 0.9)
	if got := pb.LayerVolume("vocals"); got != 0.2 {
		t.Errorf("vocals at %v after SetLayerVolume(vocals, 0.2)", got)
	}
	if got := pb.LayerVolume("song"); got != 1 {
		t.Errorf("song at %v; a volume set on another layer, or on none, moved it", got)
	}
	if got := pb.LayerVolume("drums"); got != 0 {
		t.Errorf("a layer that does not exist is at %v; want 0", got)
	}

	f, err := os.Open(layerMP3)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	plain, err := NewAudioPlayback(f)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	plain.SetLayerVolume("song", 0.3) // ignored
	if got := plain.LayerVolume("song"); got != 0 {
		t.Errorf("a playback with no layers has a layer at %v", got)
	}
}

// TestALayeredPlaybackIsOnePlayback is #1544's "one playback" on the real
// device: a seek is reported once, the position and the level follow the mix,
// a layer's volume is heard changing while it plays, and the end comes once,
// at the song's length. It skips with no device, where nothing plays.
//
// It also measures how soon a layer's volume change is heard, which is what
// adding the layers up at the pull is for: it logs the time from the call to
// the level moving. The level follows the audio the player has played, so this
// does not count the device's own delay after that (#1530).
func TestALayeredPlaybackIsOnePlayback(t *testing.T) {
	if out, err := audio.NewOutput(2); err != nil {
		t.Skipf("no audio device: %v", err)
	} else {
		out.Stop()
	}
	aac, err := os.ReadFile(layerAAC)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var seeks [][2]time.Duration
	var errs []error
	ended := make(chan struct{}, 4)
	pb, err := NewAudioPlaybackLayers([]Layer{
		{Name: "song", URL: layerMP3, Volume: 1},
		{Name: "vocals", Reader: bytes.NewReader(aac), Volume: 1},
	},
		WithOnSeek(func(from, to time.Duration) {
			mu.Lock()
			seeks = append(seeks, [2]time.Duration{from, to})
			mu.Unlock()
		}),
		WithOnError(func(err error) {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}),
		WithOnEnd(func() { ended <- struct{}{} }),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer pb.Close()
	if d := pb.Duration(); d < 5900*time.Millisecond || d > 6100*time.Millisecond {
		t.Errorf("duration %v; want the song's 6 s", d)
	}

	pb.Play()
	waitFor(t, "the level to rise", 3*time.Second, func() bool { return pb.Level() > 0.05 })

	// Silence both layers, then bring one back: the level is the mix's.
	mutedAt := time.Now()
	pb.SetLayerVolume("song", 0)
	pb.SetLayerVolume("vocals", 0)
	waitFor(t, "the level to fall with both layers silenced", time.Second, func() bool { return pb.Level() < 0.002 })
	heardMute := time.Since(mutedAt)
	backAt := time.Now()
	pb.SetLayerVolume("vocals", 1)
	waitFor(t, "the level to rise with the vocals back", time.Second, func() bool { return pb.Level() > 0.05 })
	heardBack := time.Since(backAt)
	t.Logf("a layer volume change was heard after %v (silence) and %v (back)", heardMute.Round(time.Millisecond), heardBack.Round(time.Millisecond))
	if heardMute > 500*time.Millisecond || heardBack > 500*time.Millisecond {
		t.Errorf("layer volume heard after %v and %v; want within the player's buffer, not the decoder's second ahead", heardMute, heardBack)
	}
	pb.SetLayerVolume("song", 1)

	pb.Seek(4500 * time.Millisecond)
	mu.Lock()
	if len(seeks) != 1 || seeks[0][1] != 4500*time.Millisecond {
		t.Errorf("OnSeek reported %v for one seek to 4.5 s; want one, to 4.5 s", seeks)
	}
	mu.Unlock()
	if now := pb.CurrentTime(); now < 4500*time.Millisecond || now > 4700*time.Millisecond {
		t.Errorf("position %v right after a seek to 4.5 s", now)
	}

	select {
	case <-ended:
	case <-time.After(4 * time.Second):
		t.Fatalf("no end 4 s after a seek to 4.5 s of 6 s; position %v", pb.CurrentTime())
	}
	if now := pb.CurrentTime(); now < 5900*time.Millisecond {
		t.Errorf("ended at %v; want the song's 6 s", now)
	}
	time.Sleep(300 * time.Millisecond)
	if n := len(ended); n != 0 {
		t.Errorf("%d more ends after the first", n)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(errs) != 0 {
		t.Errorf("errors: %v", errs)
	}
}

// waitFor polls cond until it holds, failing the test after d.
func waitFor(t *testing.T, what string, d time.Duration, cond func() bool) {
	t.Helper()
	for end := time.Now().Add(d); !cond(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited %v for %s", d, what)
		}
	}
}
