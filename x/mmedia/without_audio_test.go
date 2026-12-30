package mmedia

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/audio"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/pipeline"
)

// refuseDevice makes every player built during the test fail to open the
// audio device, and counts how often one asked.
func refuseDevice(t *testing.T) *int {
	t.Helper()
	opens := new(int)
	t.Cleanup(pipeline.SetAudioOutputForTests(func(int) (*audio.Output, error) {
		*opens++
		return nil, errors.New("no audio device")
	}))
	return opens
}

// Every video constructor takes WithoutAudio and then never asks for the
// audio device, so a clip with a sound track opens where the device will not
// (#1102). Without the option the same clip fails on the device: that is
// what the option is for, and what shows the device really refuses here.
func TestWithoutAudioOpensNoDevice(t *testing.T) {
	codecset.NeedsMedia(t)
	opens := refuseDevice(t)
	if p, err := NewVideoPlayerURL(urlTestMedia); err == nil {
		p.Close()
		t.Fatal("NewVideoPlayerURL with sound built on a device that refuses: the test measures nothing")
	}
	*opens = 0

	file := func(t *testing.T) *os.File {
		f, err := os.Open(urlTestMedia)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	for name, open := range map[string]func(t *testing.T) (interface{ Close() }, error){
		"NewVideoPlayer":    func(t *testing.T) (interface{ Close() }, error) { return NewVideoPlayer(file(t), WithoutAudio()) },
		"NewVideoPlayerURL": func(*testing.T) (interface{ Close() }, error) { return NewVideoPlayerURL(urlTestMedia, WithoutAudio()) },
		"NewMediaPlayer":    func(t *testing.T) (interface{ Close() }, error) { return NewMediaPlayer(file(t), WithoutAudio()) },
		"NewMediaPlayerURL": func(*testing.T) (interface{ Close() }, error) { return NewMediaPlayerURL(urlTestMedia, WithoutAudio()) },
	} {
		t.Run(name, func(t *testing.T) {
			*opens = 0
			p, err := open(t)
			if err != nil {
				t.Fatalf("%s(WithoutAudio): %v", name, err)
			}
			p.Close()
			if *opens != 0 {
				t.Errorf("%s(WithoutAudio) asked for the audio device %d times", name, *opens)
			}
		})
	}
}

// The audio and capture constructors refuse WithoutAudio rather than
// ignoring it: an audio player has nothing left to play without its sound.
func TestWithoutAudioRefusedByAudioAndCapture(t *testing.T) {
	refuseDevice(t)
	const mp3 = "internal/source/testdata/long.mp3"
	for name, open := range map[string]func() error{
		"NewAudioPlayerURL": func() error { _, err := NewAudioPlayerURL(mp3, WithoutAudio()); return err },
		"NewAudioPlayer": func() error {
			f, err := os.Open(mp3)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = NewAudioPlayer(f, WithoutAudio())
			return err
		},
		"NewAudioPlaybackURL": func() error { _, err := NewAudioPlaybackURL(mp3, WithoutAudio()); return err },
		"NewAudioPlayback": func() error {
			f, err := os.Open(mp3)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = NewAudioPlayback(f, WithoutAudio())
			return err
		},
		"NewAudioPlaybackLayers": func() error {
			_, err := NewAudioPlaybackLayers([]Layer{{Name: "song", URL: mp3, Volume: 1}}, WithoutAudio())
			return err
		},
		"capture": func() error {
			_, err := newCapturePlayer(captureFormat(), "no-such-device", []Option{WithoutAudio()})
			return err
		},
	} {
		if err := open(); err == nil || !strings.Contains(err.Error(), "WithoutAudio") {
			t.Errorf("%s(WithoutAudio) = %v, want an error naming WithoutAudio", name, err)
		}
	}
}
