package pipeline

import (
	"errors"
	"strings"
	"testing"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

// The layers of the layered-source tests (source/testdata/mklayers.sh).
const (
	layerMP3 = "../source/testdata/layer_mp3.mp3"
	layerAAC = "../source/testdata/layer_aac.m4a"
)

// TestALayeredPipelineSetsUpItsOutput: the output is built for the layers,
// at the volumes given, and a layer volume set on the pipeline reaches it.
func TestALayeredPipelineSetsUpItsOutput(t *testing.T) {
	withAudioOutput(t, detachedDevice)
	p, err := NewLayeredAudioPipeline([]LayerInput{
		{Name: "song", URL: layerMP3, Volume: 1},
		{Name: "vocals", URL: layerAAC, Volume: 0.25},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.HasVideo() || !p.HasAudio() {
		t.Errorf("video %v, audio %v; want audio only", p.HasVideo(), p.HasAudio())
	}
	if got := p.LayerVolume(1); got != 0.25 {
		t.Errorf("layer 1 at %v; want the 0.25 it was given", got)
	}
	p.SetLayerVolume(1, 0.75)
	if got := p.LayerVolume(1); got != 0.75 {
		t.Errorf("layer 1 at %v after SetLayerVolume(1, 0.75)", got)
	}
}

// TestALayerThatWillNotOpenFailsThePipeline is ADR-0052 D4 at open: the
// error names the layer.
func TestALayerThatWillNotOpenFailsThePipeline(t *testing.T) {
	withAudioOutput(t, detachedDevice)
	_, err := NewLayeredAudioPipeline([]LayerInput{
		{Name: "song", URL: layerMP3, Volume: 1},
		{Name: "vocals", URL: "../source/testdata/no-such-file.m4a", Volume: 1},
	})
	if err == nil {
		t.Fatal("opened with a layer that does not exist")
	}
	if want := `layer "vocals"`; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not name the layer (%s)", err, want)
	}
}

// TestALayeredPipelineRefusesAnotherShapeOfSource: the output's ring is as
// wide as the layers it was built for, so SwapSource refuses a source with
// another number of them, before anything stops.
func TestALayeredPipelineRefusesAnotherShapeOfSource(t *testing.T) {
	withAudioOutput(t, detachedDevice)
	p, err := NewLayeredAudioPipeline([]LayerInput{{Name: "song", URL: layerMP3, Volume: 1}, {Name: "vocals", URL: layerAAC, Volume: 1}})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	plain, err := source.NewFFmpegSourceURL(layerMP3)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	plain.IgnoreVideo()
	if err := p.SwapSource(plain); !errors.Is(err, ErrSwapMedia) {
		t.Errorf("swapping a plain source into a layered pipeline: %v; want ErrSwapMedia", err)
	}
}
