package mmedia

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
)

// Disabled means visible but inert (belluikit/player#641): the controls take
// no tap, drag, key or focus, and draw MD3's disabled look, while playback the
// app drives goes on. Play, Pause, Stop, Seek and SetVolume from code still
// work, and the seek bar and time still follow the position (#1278). The OS's
// media controls (lock screen, headset) are not the widget's and are not
// affected.
//
// VideoPlayer is not disableable: it takes no input (#1278, see its doc).
//
// Both types embed widget.BaseWidget and keep their own disabled flag, as
// widget.NavigationDrawer does, rather than embedding widget.DisableableWidget:
// that moved BaseWidget a level down, and a struct literal naming it stops
// compiling, which a v1 module's minor release may not do (gorelease caught it
// before v1.7.0; TestDisableableKeepBaseWidget pins it). What
// DisableableWidget's Disable adds besides the flag is dropping a focus held
// inside the widget. Neither type takes focus itself, and every part that can
// is disabled here and drops its own.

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
	setDisabled(&tc.disabled, tc, true)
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
	setDisabled(&tc.disabled, tc, false)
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
	setDisabled(&ap.disabled, ap, true)
	ap.controls.Disable()
}

// Enable makes the player's controls take input again.
//
// Since: 1.7
func (ap *AudioPlayer) Enable() {
	setDisabled(&ap.disabled, ap, false)
	ap.controls.Enable()
}

// DrawsDisabledLook reports that the controls draw their own disabled look;
// the paint walk dims the title with the rest (#1393).
func (*AudioPlayer) DrawsDisabledLook() bool { return true }

// Disabled reports whether the controls are disabled.
//
// Since: 1.7
func (tc *TransportControls) Disabled() bool { return tc.disabled }

// Disabled reports whether the player is disabled.
//
// Since: 1.7
func (ap *AudioPlayer) Disabled() bool { return ap.disabled }

// setDisabled sets a widget's flag on the main goroutine and redraws it when
// the flag changed, as widget.DisableableWidget does.
func setDisabled(flag *bool, w core.Widget, to bool) {
	bellui.RunOnMain(func() {
		if *flag == to {
			return
		}
		*flag = to
		w.Refresh()
	})
}
