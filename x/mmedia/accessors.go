package mmedia

import "time"

// OnPlay is what the controls call when the user presses play.
//
// Since: 2.0
func (tc *TransportControls) OnPlay() func() { return tc.onPlay.handler }

// SetOnPlay changes [TransportControls.OnPlay].
//
// Since: 2.0
func (tc *TransportControls) SetOnPlay(play func()) { tc.onPlay.set(play, play != nil) }

// AddPlayListener calls played after [TransportControls.OnPlay], until remove is
// called.
//
// Since: 2.0
func (tc *TransportControls) AddPlayListener(played func()) (remove func()) {
	return tc.onPlay.add(played)
}

// OnPause is what the controls call when the user presses pause.
//
// Since: 2.0
func (tc *TransportControls) OnPause() func() { return tc.onPause.handler }

// SetOnPause changes [TransportControls.OnPause].
//
// Since: 2.0
func (tc *TransportControls) SetOnPause(pause func()) { tc.onPause.set(pause, pause != nil) }

// AddPauseListener calls paused after [TransportControls.OnPause], until remove
// is called.
//
// Since: 2.0
func (tc *TransportControls) AddPauseListener(paused func()) (remove func()) {
	return tc.onPause.add(paused)
}

// OnStop is what the controls call when the user presses stop.
//
// Since: 2.0
func (tc *TransportControls) OnStop() func() { return tc.onStop.handler }

// SetOnStop changes [TransportControls.OnStop].
//
// Since: 2.0
func (tc *TransportControls) SetOnStop(stop func()) { tc.onStop.set(stop, stop != nil) }

// AddStopListener calls stopped after [TransportControls.OnStop], until remove
// is called.
//
// Since: 2.0
func (tc *TransportControls) AddStopListener(stopped func()) (remove func()) {
	return tc.onStop.add(stopped)
}

// OnSeek is what the controls call with the position the user chose on the seek
// bar. A drag calls it once, when the user lets go.
//
// Since: 2.0
func (tc *TransportControls) OnSeek() func(time.Duration) { return tc.onSeek.handler }

// SetOnSeek changes [TransportControls.OnSeek].
//
// Since: 2.0
func (tc *TransportControls) SetOnSeek(seek func(time.Duration)) { tc.onSeek.set(seek, seek != nil) }

// AddSeekListener calls sought after [TransportControls.OnSeek], until remove is
// called.
//
// Since: 2.0
func (tc *TransportControls) AddSeekListener(sought func(time.Duration)) (remove func()) {
	return tc.onSeek.add(sought)
}

// OnVolume is what the controls call with the volume, 0 to 1, that the user set
// with the slider or the mute button. [TransportControls.SetVolume] doesn't call
// it.
//
// Since: 2.0
func (tc *TransportControls) OnVolume() func(float64) { return tc.onVolume.handler }

// SetOnVolume changes [TransportControls.OnVolume].
//
// Since: 2.0
func (tc *TransportControls) SetOnVolume(volume func(float64)) {
	tc.onVolume.set(volume, volume != nil)
}

// AddVolumeListener calls changed after [TransportControls.OnVolume], until
// remove is called.
//
// Since: 2.0
func (tc *TransportControls) AddVolumeListener(changed func(float64)) (remove func()) {
	return tc.onVolume.add(changed)
}

// OnScrub is what the controls call with the position under the pointer as it
// moves across the seek bar. It is not a seek: a player can show what is at that
// position before the user goes there. A drag of the thumb ends in
// [TransportControls.OnSeek].
//
// Since: 2.0
func (tc *TransportControls) OnScrub() func(time.Duration) { return tc.onScrub.handler }

// SetOnScrub changes [TransportControls.OnScrub].
//
// Since: 2.0
func (tc *TransportControls) SetOnScrub(scrub func(time.Duration)) {
	tc.onScrub.set(scrub, scrub != nil)
}

// AddScrubListener calls scrubbed after [TransportControls.OnScrub], until
// remove is called.
//
// Since: 2.0
func (tc *TransportControls) AddScrubListener(scrubbed func(time.Duration)) (remove func()) {
	return tc.onScrub.add(scrubbed)
}

// OnScrubEnd is what the controls call when the pointer leaves the seek bar.
//
// Since: 2.0
func (tc *TransportControls) OnScrubEnd() func() { return tc.onScrubEnd.handler }

// SetOnScrubEnd changes [TransportControls.OnScrubEnd].
//
// Since: 2.0
func (tc *TransportControls) SetOnScrubEnd(end func()) { tc.onScrubEnd.set(end, end != nil) }

// AddScrubEndListener calls ended after [TransportControls.OnScrubEnd], until
// remove is called.
//
// Since: 2.0
func (tc *TransportControls) AddScrubEndListener(ended func()) (remove func()) {
	return tc.onScrubEnd.add(ended)
}

// OnChosen is what the picker calls with the device the user picked. It runs on
// the main goroutine, so anything slow, such as [MediaPlayer.SetCaptureDevice],
// belongs in a goroutine of its own.
//
// Since: 2.0
func (s *CaptureSelect) OnChosen() func(CaptureDevice) { return s.onChosen.handler }

// SetOnChosen changes [CaptureSelect.OnChosen].
//
// Since: 2.0
func (s *CaptureSelect) SetOnChosen(chosen func(CaptureDevice)) {
	s.onChosen.set(chosen, chosen != nil)
}

// AddChosenListener calls chosen after [CaptureSelect.OnChosen], until remove is
// called.
//
// Since: 2.0
func (s *CaptureSelect) AddChosenListener(chosen func(CaptureDevice)) (remove func()) {
	return s.onChosen.add(chosen)
}

// ProbeDepth is how many indices [CaptureSelect.Scan] tries when this platform
// cannot enumerate. It is 0 until it is set, which stands for 4.
//
// Since: 2.0
func (s *CaptureSelect) ProbeDepth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.probeDepth
}

// SetProbeDepth changes [CaptureSelect.ProbeDepth], from the next scan on.
//
// Since: 2.0
func (s *CaptureSelect) SetProbeDepth(depth int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.probeDepth = depth
}
