package pipeline

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/audio"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

// A video opened without its sound plays its picture to the end and never
// opens the audio device (#1102). The device here refuses to open and counts
// the attempts, so a pipeline that reached for it would fail to build. The
// clip has a sound track: 4 s of video, 100 frames, and AAC.
func TestWithoutAudioPlaysThePictureWithNoDevice(t *testing.T) {
	codecset.NeedsMedia(t)
	opens := 0
	withAudioOutput(t, func(int) (*audio.Output, error) {
		opens++
		return nil, errors.New("no audio device")
	})
	const clip = "../source/testdata/sample.mp4"
	if _, err := NewPipelineURL(clip); err == nil || opens != 1 {
		t.Fatalf("with its sound the clip built (err %v) after %d device opens: the test measures nothing", err, opens)
	}
	opens = 0

	p, err := NewPipelineWithoutAudioURL(clip)
	if err != nil {
		t.Fatalf("NewPipelineWithoutAudioURL: %v", err)
	}
	defer p.Close()
	if opens != 0 || p.HasAudio() || p.audioOutput != nil {
		t.Fatalf("device opens %d, HasAudio %v, output %v: want the sound left out", opens, p.HasAudio(), p.audioOutput)
	}
	if !p.HasVideo() {
		t.Fatal("HasVideo() = false")
	}

	var shown int
	p.SetOnFrame(func(*image.RGBA) { shown++ })
	ended := make(chan struct{})
	p.SetOnEnd(func() { close(ended) })
	p.Play()
	select {
	case <-ended:
	case <-time.After(15 * time.Second):
		t.Fatalf("the video did not end; %+v", p.Stats())
	}
	if st := p.Stats(); st.FramesDecoded != 100 || st.FramesRendered == 0 {
		t.Errorf("stats %+v: want all 100 frames decoded and some shown", st)
	}
	if now := p.CurrentTime(); now != p.Duration() {
		t.Errorf("time %v at the end, want the %v duration", now, p.Duration())
	}
	if opens != 0 {
		t.Errorf("the audio device was asked for %d times while playing", opens)
	}
}

// Media with no video, opened without its sound, has nothing to play, and is
// refused rather than built as a pipeline that plays nothing.
func TestWithoutAudioRefusesMediaWithNoVideo(t *testing.T) {
	withAudioOutput(t, detachedDevice)
	_, err := NewPipelineWithoutAudioURL("../source/testdata/long.mp3")
	if !errors.Is(err, ErrNoVideoToShow) {
		t.Errorf("NewPipelineWithoutAudioURL(an MP3) = %v, want ErrNoVideoToShow", err)
	}
}
