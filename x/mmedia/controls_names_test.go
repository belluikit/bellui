package mmedia

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
)

// The transport's buttons are icons, and had no name; the sliders had none either
// (bellui#2286). The names of play and mute say what a press does.
func TestTransportControls_AreNamed(t *testing.T) {
	tc := NewTransportControls()
	names := func() (got []string) {
		for _, o := range []core.CanvasObject{tc.playBtn, tc.stopBtn, tc.seekBar, tc.muteBtn, tc.volumeBar} {
			n, _ := core.SnapshotAccessible(o)
			got = append(got, n.Label)
		}
		return got
	}
	assert.Equal(t, []string{"Play", "Stop", "Position", "Mute", "Volume"}, names())
	tc.SetPlaying(true)
	tc.SetVolume(0)
	assert.Equal(t, []string{"Pause", "Stop", "Position", "Unmute", "Volume"}, names())
	tc.SetPlaying(false)
	tc.SetVolume(0.5)
	assert.Equal(t, []string{"Play", "Stop", "Position", "Mute", "Volume"}, names())
}
