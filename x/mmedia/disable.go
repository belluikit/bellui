package mmedia

import "github.com/belluikit/bellui/v2/core"

// Disabled means visible but inert (belluikit/player#641): the controls take
// no tap, drag, key or focus, and draw MD3's disabled look, while playback the
// app drives goes on. Play, Pause, Stop, Seek and SetVolume from code still
// work, and the seek bar and time still follow the position (#1278). The OS's
// media controls (lock screen, headset) are not the widget's and are not
// affected.
//
// VideoPlayer is not disableable: it takes no input (#1278, see its doc).

var (
	_ core.Disableable  = (*TransportControls)(nil)
	_ core.Disableable  = (*AudioPlayer)(nil)
	_ core.DisabledLook = (*TransportControls)(nil)
	_ core.DisabledLook = (*AudioPlayer)(nil)
)

// Disable makes every control inert: play/pause, stop, mute, the seek bar and
// the volume bar. A scrub preview showing is taken down.
//
// Since: 1.7
func (tc *TransportControls) Disable() {
	tc.DisableableWidget.Disable()
	for _, c := range tc.parts() {
		c.Disable()
	}
	if tc.previewShown {
		tc.endScrub()
	}
}

// Enable makes the controls take input again. The seek bar stays disabled
// for a source SetSeekable(false) marked live.
//
// Since: 1.7
func (tc *TransportControls) Enable() {
	tc.DisableableWidget.Enable()
	for _, c := range tc.parts() {
		if c == core.Disableable(tc.seekBar) && tc.unseekable {
			continue
		}
		c.Enable()
	}
}

// parts are the controls Disable and Enable switch.
func (tc *TransportControls) parts() []core.Disableable {
	return []core.Disableable{tc.playBtn, tc.stopBtn, tc.muteBtn, tc.seekBar, tc.volumeBar}
}

// DrawsDisabledLook reports that the controls' look is their buttons' and
// sliders' own; the paint walk dims the time label with the rest (#1393).
func (*TransportControls) DrawsDisabledLook() bool { return true }

// Disable makes the player's controls inert. Playback from code goes on.
//
// Since: 1.7
func (ap *AudioPlayer) Disable() {
	ap.DisableableWidget.Disable()
	ap.controls.Disable()
}

// Enable makes the player's controls take input again.
//
// Since: 1.7
func (ap *AudioPlayer) Enable() {
	ap.DisableableWidget.Enable()
	ap.controls.Enable()
}

// DrawsDisabledLook reports that the controls draw their own disabled look;
// the paint walk dims the title with the rest (#1393).
func (*AudioPlayer) DrawsDisabledLook() bool { return true }
